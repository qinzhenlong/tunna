package client

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/tunna/tunna/internal/config"
	"github.com/tunna/tunna/internal/db"
	"github.com/tunna/tunna/pkg/tunnel"
)

// Client 表示代理客户端
type Client struct {
	db         *db.DB
	config     *config.Manager
	log        *logrus.Logger
	httpServer *http.Server
	semaphore  chan struct{} // 用于并发控制
	wg         sync.WaitGroup
}

// NewClient 创建一个新的代理客户端
// Client 不再需要全局配置 - 使用默认值进行服务器设置
// 项目特定配置按请求加载
func NewClient(database *db.DB, cfg *config.Manager, logger *logrus.Logger, listenAddress string, maxConcurrentRequests int) (*Client, error) {
	// 使用提供的值或默认值
	if listenAddress == "" {
		listenAddress = "0.0.0.0:8080"
	}
	if maxConcurrentRequests <= 0 {
		maxConcurrentRequests = 100
	}

	c := &Client{
		db:        database,
		config:    cfg,
		log:       logger,
		semaphore: make(chan struct{}, maxConcurrentRequests),
	}

	// 设置 HTTP 服务器
	mux := http.NewServeMux()
	mux.HandleFunc("/", c.handleRequest)

	c.httpServer = &http.Server{
		Addr:    listenAddress,
		Handler: mux,
	}

	return c, nil
}

// Start 启动代理客户端
func (c *Client) Start() error {
	c.log.Infof("Starting proxy client on %s", c.httpServer.Addr)
	return c.httpServer.ListenAndServe()
}

// Stop 停止代理客户端
func (c *Client) Stop(ctx context.Context) error {
	c.log.Info("Stopping proxy client...")
	c.wg.Wait()
	return c.httpServer.Shutdown(ctx)
}

// handleRequest 处理传入的 HTTP 请求
func (c *Client) handleRequest(w http.ResponseWriter, r *http.Request) {
	// 获取信号量以进行并发控制
	c.semaphore <- struct{}{}
	defer func() { <-c.semaphore }()

	// 固定使用 X-Tunnel-Target header，获取目标服务地址
	const targetHeaderName = "X-Tunnel-Target"
	targetHint := r.Header.Get(targetHeaderName)
	if targetHint == "" {
		http.Error(w, fmt.Sprintf("Missing %s header", targetHeaderName), http.StatusBadRequest)
		return
	}

	// 通过缓存的映射快速获取项目（使用双缓冲，无锁读取）
	project := c.config.GetProjectForTarget(targetHint)
	if project == "" {
		http.Error(w, fmt.Sprintf("No project found for target: %s", targetHint), http.StatusBadRequest)
		return
	}

	// 检查项目是否启用
	if !c.config.IsProjectEnabled(project) {
		http.Error(w, fmt.Sprintf("Project is disabled: %s", project), http.StatusForbidden)
		return
	}

	// 从缓存获取客户端配置
	clientCfg := c.config.GetClientConfigForProject(project)
	if clientCfg == nil {
		http.Error(w, fmt.Sprintf("Client config not found for project: %s", project), http.StatusBadRequest)
		return
	}

	// 检查 body 大小（使用项目特定的 agent 配置获取最大 body 大小）
	agentCfg := c.config.GetAgentConfigForProject(project)
	maxBodySize := int64(1 * 1024 * 1024) // 默认 1MB
	if agentCfg != nil {
		maxBodySize = int64(agentCfg.MaxBodySizeMB * 1024 * 1024)
	}
	if r.ContentLength > maxBodySize {
		http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
		return
	}

	// 将 HTTP 请求转换为隧道请求
	tunnelReq, err := tunnel.HTTPRequestToTunnel(r, targetHint)
	if err != nil {
		c.log.Errorf("Failed to convert request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 序列化请求
	reqData, err := tunnel.SerializeRequest(tunnelReq)
	if err != nil {
		c.log.Errorf("Failed to serialize request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 创建数据库请求
	dbReq := &db.TunnelRequest{
		ID:         uuid.New().String(),
		TargetHint: targetHint,
		Project:    project,
		Method:     tunnelReq.Method,
		Path:       tunnelReq.Path,
		Headers:    reqData,
		Body:       nil,   // Body 包含在 headers 中（已序列化）
		Encrypted:  false, // 加密功能已移除
		Status:     "pending",
	}

	// 写入数据库
	if err := c.db.CreateRequest(dbReq); err != nil {
		c.log.Errorf("Failed to create request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	c.log.Infof("Created request %s for target %s", dbReq.ID, targetHint)

	// 轮询响应
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(clientCfg.ResponseTimeout)*time.Second)
	defer cancel()

	// 从全局配置读取轮询间隔，如果未配置则默认为 50ms
	pollInterval := 50 * time.Millisecond // 默认值
	globalCfg := c.config.GetGlobalConfig()
	if globalCfg != nil && globalCfg.ClientPollIntervalMS > 0 {
		pollInterval = time.Duration(globalCfg.ClientPollIntervalMS) * time.Millisecond
	}

	resp, err := c.pollResponse(ctx, dbReq.ID, pollInterval)
	if err != nil {
		if err == context.DeadlineExceeded {
			c.log.Warnf("Request %s timed out", dbReq.ID)
			http.Error(w, "Gateway Timeout", http.StatusGatewayTimeout)
			return
		}
		c.log.Errorf("Failed to get response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 写入响应
	if err := tunnel.TunnelToHTTPResponse(resp, w); err != nil {
		c.log.Errorf("Failed to write response: %v", err)
	}
}

// pollResponse 轮询指定请求 ID 的响应
func (c *Client) pollResponse(ctx context.Context, requestID string, pollInterval time.Duration) (*tunnel.Response, error) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
			// 检查响应
			dbResp, err := c.db.GetResponse(requestID)
			if err != nil {
				// 响应尚未准备好，继续轮询
				continue
			}

			// 反序列化响应 - headers 字段包含序列化的响应
			respData := dbResp.Headers
			if len(dbResp.Body) > 0 {
				// 如果 body 是分开的，则合并
				respData = append(respData, dbResp.Body...)
			}

			// 加密功能已移除，直接使用原始数据

			// 反序列化
			resp, err := tunnel.DeserializeResponse(respData)
			if err != nil {
				return nil, fmt.Errorf("failed to deserialize response: %w", err)
			}

			// 从数据库设置状态码
			resp.StatusCode = dbResp.StatusCode
			if dbResp.ErrorMessage != "" {
				resp.ErrorMessage = dbResp.ErrorMessage
			}

			return resp, nil
		}
	}
}
