package agent

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/tunna/tunna/internal/config"
	"github.com/tunna/tunna/internal/db"
	"github.com/tunna/tunna/pkg/tunnel"
)

// Agent 表示代理代理
type Agent struct {
	db         *db.DB
	config     *config.Manager
	log        *logrus.Logger
	httpClient *http.Client
	agentID    string
	stopChan   chan struct{}
	wg         sync.WaitGroup
}

// NewAgent 创建一个新的代理代理
// Agent 不再需要全局配置 - 配置按项目按请求加载
func NewAgent(database *db.DB, cfg *config.Manager, logger *logrus.Logger) (*Agent, error) {
	a := &Agent{
		db:         database,
		config:     cfg,
		log:        logger,
		httpClient: nil, // HTTP 客户端使用项目特定的超时按请求创建
		agentID:    uuid.New().String(),
		stopChan:   make(chan struct{}),
	}

	return a, nil
}

// Start 启动代理代理
func (a *Agent) Start() error {
	a.log.Infof("Starting proxy agent (ID: %s)", a.agentID)

	// 启动处理循环（不需要全局配置）
	a.wg.Add(1)
	go a.processLoop()

	// 等待停止信号
	<-a.stopChan
	a.wg.Wait()

	return nil
}

// Stop 停止代理代理
func (a *Agent) Stop() {
	a.log.Info("Stopping proxy agent...")
	close(a.stopChan)
	a.wg.Wait()
}

// processLoop 持续处理待处理的请求
// 从全局配置读取轮询间隔和配置检查周期，支持热更新
func (a *Agent) processLoop() {
	defer a.wg.Done()

	// 从全局配置读取轮询间隔，如果未配置则默认为 50ms
	getPollInterval := func() time.Duration {
		globalCfg := a.config.GetGlobalConfig()
		if globalCfg != nil && globalCfg.AgentPollIntervalMS > 0 {
			return time.Duration(globalCfg.AgentPollIntervalMS) * time.Millisecond
		}
		return 50 * time.Millisecond // 默认值
	}

	// 从全局配置读取配置检查周期，如果未配置则默认为 1000ms (1秒)
	getConfigCheckInterval := func() time.Duration {
		globalCfg := a.config.GetGlobalConfig()
		if globalCfg != nil && globalCfg.AgentConfigCheckIntervalMS > 0 {
			return time.Duration(globalCfg.AgentConfigCheckIntervalMS) * time.Millisecond
		}
		return 1000 * time.Millisecond // 默认值 1秒
	}

	// 初始化请求处理 ticker
	pollInterval := getPollInterval()
	requestTicker := time.NewTicker(pollInterval)
	defer requestTicker.Stop()

	// 初始化配置检查 ticker（使用单独的 ticker，更及时地检查配置更新）
	configCheckInterval := getConfigCheckInterval()
	configTicker := time.NewTicker(configCheckInterval)
	defer configTicker.Stop()

	for {
		select {
		case <-a.stopChan:
			return
		case <-requestTicker.C:
			// 处理一批请求
			if err := a.processBatch(); err != nil {
				a.log.Errorf("Error processing batch: %v", err)
			}
		case <-configTicker.C:
			// 定期检查配置更新
			newPollInterval := getPollInterval()
			newConfigCheckInterval := getConfigCheckInterval()

			// 检查轮询间隔是否更新
			if newPollInterval != pollInterval {
				requestTicker.Stop()
				pollInterval = newPollInterval
				requestTicker = time.NewTicker(pollInterval)
				a.log.Infof("Agent poll interval updated to %v", pollInterval)
			}

			// 检查配置检查周期是否更新
			if newConfigCheckInterval != configCheckInterval {
				configTicker.Stop()
				configCheckInterval = newConfigCheckInterval
				configTicker = time.NewTicker(configCheckInterval)
				a.log.Infof("Agent config check interval updated to %v", configCheckInterval)
			}
		}
	}
}

// processBatch 处理一批待处理的请求
// 从全局配置读取批量大小，如果未配置则默认为 20
func (a *Agent) processBatch() error {
	// 从全局配置读取批量大小
	batchSize := 20 // 默认值
	globalCfg := a.config.GetGlobalConfig()
	if globalCfg != nil && globalCfg.AgentBatchSize > 0 {
		batchSize = globalCfg.AgentBatchSize
	}

	requests, err := a.db.GetPendingRequests(batchSize, a.agentID)
	if err != nil {
		return fmt.Errorf("failed to get pending requests: %w", err)
	}

	if len(requests) == 0 {
		return nil
	}

	a.log.Debugf("Processing batch of %d requests", len(requests))

	// 处理每个请求
	for _, req := range requests {
		go a.processRequest(req)
	}

	return nil
}

// processRequest 处理单个请求
func (a *Agent) processRequest(dbReq *db.TunnelRequest) {
	// 检查项目是否启用
	if !a.config.IsProjectEnabled(dbReq.Project) {
		a.handleError(dbReq.ID, fmt.Errorf("project is disabled: %s", dbReq.Project))
		return
	}

	// 获取项目特定的代理配置
	agentCfg := a.config.GetAgentConfigForProject(dbReq.Project)
	if agentCfg == nil {
		a.handleError(dbReq.ID, fmt.Errorf("agent config not found for project: %s", dbReq.Project))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(agentCfg.RequestTimeout)*time.Second)
	defer cancel()

	// 反序列化请求
	reqData := dbReq.Headers
	if len(dbReq.Body) > 0 {
		reqData = append(reqData, dbReq.Body...)
	}

	// 反序列化隧道请求
	tunnelReq, err := tunnel.DeserializeRequest(reqData)
	if err != nil {
		a.handleError(dbReq.ID, fmt.Errorf("failed to deserialize request: %w", err))
		return
	}

	// 获取项目的允许目标
	allowedTargets, err := a.config.GetTargetsForProject(dbReq.Project)
	if err != nil {
		a.handleError(dbReq.ID, fmt.Errorf("failed to get allowed targets: %w", err))
		return
	}

	if len(allowedTargets) == 0 {
		a.handleError(dbReq.ID, fmt.Errorf("no allowed targets configured for project: %s", dbReq.Project))
		return
	}

	if !a.isTargetAllowed(tunnelReq.TargetHint, allowedTargets) {
		projectInfo := ""
		if dbReq.Project != "" {
			projectInfo = fmt.Sprintf(" (project: %s)", dbReq.Project)
		}
		a.handleError(dbReq.ID, fmt.Errorf("target not in whitelist: %s%s", tunnelReq.TargetHint, projectInfo))
		return
	}

	// 查找此目标的基础 URL
	baseURL := a.findTargetURL(tunnelReq.TargetHint, allowedTargets)
	if baseURL == "" {
		a.handleError(dbReq.ID, fmt.Errorf("target URL not found: %s", tunnelReq.TargetHint))
		return
	}

	// 创建具有项目特定超时的 HTTP 客户端以避免并发修改
	httpClient := &http.Client{
		Timeout: time.Duration(agentCfg.RequestTimeout) * time.Second,
	}

	// 转换为 HTTP 请求
	httpReq, err := tunnel.TunnelToHTTPRequest(tunnelReq, baseURL)
	if err != nil {
		a.handleError(dbReq.ID, fmt.Errorf("failed to create HTTP request: %w", err))
		return
	}

	// 执行带超时的 HTTP 请求
	done := make(chan error, 1)
	var httpResp *http.Response
	go func() {
		var err error
		httpResp, err = httpClient.Do(httpReq.WithContext(ctx))
		done <- err
	}()

	select {
	case <-ctx.Done():
		// 请求超时，通过重置状态重试
		a.log.Warnf("Request %s timed out, retrying...", dbReq.ID)
		if err := a.db.RetryTimeoutRequest(dbReq.ID); err != nil {
			a.log.Errorf("Failed to retry timeout request: %v", err)
		}
		return
	case err := <-done:
		if err != nil {
			a.handleError(dbReq.ID, fmt.Errorf("HTTP request failed: %w", err))
			return
		}
	}
	defer httpResp.Body.Close()

	// 读取响应体
	body, err := readAllWithLimit(httpResp.Body, int64(agentCfg.MaxBodySizeMB*1024*1024))
	if err != nil {
		a.handleError(dbReq.ID, fmt.Errorf("failed to read response body: %w", err))
		return
	}

	// 将 HTTP 响应转换为隧道响应
	tunnelResp := &tunnel.Response{
		StatusCode: httpResp.StatusCode,
		Headers:    make(map[string]string),
		Body:       body,
	}

	// 复制 headers
	for key, values := range httpResp.Header {
		if len(values) > 0 {
			tunnelResp.Headers[key] = strings.Join(values, ",")
		}
	}

	// 序列化响应
	respData, err := tunnel.SerializeResponse(tunnelResp)
	if err != nil {
		a.handleError(dbReq.ID, fmt.Errorf("failed to serialize response: %w", err))
		return
	}

	// 创建数据库响应
	dbResp := &db.TunnelResponse{
		RequestID:    dbReq.ID,
		StatusCode:   tunnelResp.StatusCode,
		Headers:      respData,
		Body:         nil,
		ErrorMessage: "",
	}

	// 将响应写入数据库
	if err := a.db.CreateResponse(dbResp); err != nil {
		a.log.Errorf("Failed to create response: %v", err)
		return
	}

	a.log.Infof("Processed request %s -> %d", dbReq.ID, tunnelResp.StatusCode)
}

// handleError 处理请求处理错误
func (a *Agent) handleError(requestID string, err error) {
	a.log.Errorf("Error processing request %s: %v", requestID, err)

	// 创建错误响应
	tunnelResp := &tunnel.Response{
		StatusCode:   http.StatusInternalServerError,
		Headers:      make(map[string]string),
		Body:         []byte(err.Error()),
		ErrorMessage: err.Error(),
	}

	// 序列化响应
	respData, serializeErr := tunnel.SerializeResponse(tunnelResp)
	if serializeErr != nil {
		a.log.Errorf("Failed to serialize error response: %v", serializeErr)
		return
	}

	// 加密功能已移除，直接使用原始数据

	// 创建数据库响应
	dbResp := &db.TunnelResponse{
		RequestID:    requestID,
		StatusCode:   http.StatusInternalServerError,
		Headers:      respData,
		Body:         nil,
		ErrorMessage: err.Error(),
	}

	// 写入错误响应
	if err := a.db.CreateResponse(dbResp); err != nil {
		a.log.Errorf("Failed to create error response: %v", err)
		return
	}

	// 将请求状态更新为失败
	if err := a.db.UpdateRequestStatus(requestID, "failed"); err != nil {
		a.log.Warnf("Failed to update request status: %v", err)
	}
}

// isTargetAllowed 检查目标是否在白名单中
func (a *Agent) isTargetAllowed(targetHint string, allowedTargets []string) bool {
	for _, allowed := range allowedTargets {
		// 解析允许的目标（格式："http://host:port" 或只是 "target-name"）
		if strings.HasPrefix(allowed, "http://") || strings.HasPrefix(allowed, "https://") {
			// 完整 URL - 提取主机名或按原样使用
			if allowed == targetHint || strings.Contains(allowed, targetHint) {
				return true
			}
		} else {
			// 只是目标名称
			if allowed == targetHint {
				return true
			}
		}
	}
	return false
}

// findTargetURL 查找目标提示的基础 URL
func (a *Agent) findTargetURL(targetHint string, allowedTargets []string) string {
	for _, allowed := range allowedTargets {
		if strings.HasPrefix(allowed, "http://") || strings.HasPrefix(allowed, "https://") {
			// 如果目标提示匹配或包含在 URL 中
			if allowed == targetHint || strings.Contains(allowed, targetHint) {
				return allowed
			}
		} else if allowed == targetHint {
			// 如果只是一个名称，我们需要构造 URL
			// 目前，假设它是列表中的完整 URL
			return allowed
		}
	}
	return ""
}

// readAllWithLimit 从读取器读取所有数据，带大小限制
func readAllWithLimit(r io.Reader, limit int64) ([]byte, error) {
	limitedReader := io.LimitReader(r, limit+1) // 多读一个字节以检测溢出
	data, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("response body exceeds limit of %d bytes", limit)
	}
	return data, nil
}
