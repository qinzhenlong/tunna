package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/tunna/tunna/internal/client"
	"github.com/tunna/tunna/internal/config"
	"github.com/tunna/tunna/internal/db"
	"github.com/tunna/tunna/pkg/utils"
)

func main() {
	// 初始化日志记录器
	logger := logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	// 从环境变量读取日志级别，默认 info
	logLevel := utils.GetEnv("LOG_LEVEL", "info")
	switch logLevel {
	case "debug":
		logger.SetLevel(logrus.DebugLevel)
	case "info":
		logger.SetLevel(logrus.InfoLevel)
	case "warn":
		logger.SetLevel(logrus.WarnLevel)
	case "error":
		logger.SetLevel(logrus.ErrorLevel)
	default:
	logger.SetLevel(logrus.InfoLevel)
	}

	// 加载数据库配置（从环境变量读取）
	// 在 Docker 环境中，默认使用服务名 "mysql"；本地开发环境使用 "localhost"
	dbHost := utils.GetEnv("DB_HOST", "mysql")
	// Docker 环境默认禁用 TLS（MySQL 容器未配置证书）
	dbTLSEnabled := utils.GetEnvBool("DB_TLS_ENABLED", false)
	dbConfig := db.Config{
		Host:               dbHost,
		Port:               utils.GetEnvInt("DB_PORT", 3306),
		Database:           utils.GetEnv("DB_DATABASE", "tunna"),
		Username:           utils.GetEnv("DB_USERNAME", "root"),
		Password:           utils.GetEnv("DB_PASSWORD", ""),
		TLSEnabled:         dbTLSEnabled,
		ConnectionPoolSize: utils.GetEnvInt("DB_POOL_SIZE", 10),
	}

	// 连接数据库
	database, err := db.New(dbConfig, logger)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// 初始化配置管理器
	cfgManager, err := config.NewManager(database, logger, 5*time.Second)
	if err != nil {
		logger.Fatalf("Failed to initialize config manager: %v", err)
	}

	// 从全局配置获取客户端配置，环境变量作为后备
	listenAddress := "0.0.0.0:8080" // 默认值
	maxConcurrentRequests := 100    // 默认值

	globalCfg := cfgManager.GetGlobalConfig()
	if globalCfg != nil {
		if globalCfg.ClientListenAddress != "" {
			listenAddress = globalCfg.ClientListenAddress
		}
		if globalCfg.ClientMaxConcurrentRequests > 0 {
			maxConcurrentRequests = globalCfg.ClientMaxConcurrentRequests
		}
	} else {
		logger.Warnf("Global config not found, using environment variables or defaults")
	}

	// 如果全局配置未设置（为空或未加载），使用环境变量作为后备
	if globalCfg == nil || globalCfg.ClientListenAddress == "" {
		if envAddr := utils.GetEnv("CLIENT_LISTEN_ADDRESS", ""); envAddr != "" {
			listenAddress = envAddr
			logger.Infof("Using CLIENT_LISTEN_ADDRESS from environment: %s", listenAddress)
		}
	}
	if globalCfg == nil || globalCfg.ClientMaxConcurrentRequests == 0 {
		if envMax := utils.GetEnvInt("CLIENT_MAX_CONCURRENT_REQUESTS", 0); envMax > 0 {
			maxConcurrentRequests = envMax
			logger.Infof("Using CLIENT_MAX_CONCURRENT_REQUESTS from environment: %d", maxConcurrentRequests)
		}
	}

	logger.Infof("Client configuration: listen_address=%s, max_concurrent_requests=%d", listenAddress, maxConcurrentRequests)

	// 创建并启动客户端
	proxyClient, err := client.NewClient(database, cfgManager, logger, listenAddress, maxConcurrentRequests)
	if err != nil {
		logger.Fatalf("Failed to create proxy client: %v", err)
	}

	// 处理优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := proxyClient.Start(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start proxy client: %v", err)
		}
	}()

	<-sigChan
	logger.Info("Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := proxyClient.Stop(ctx); err != nil {
		logger.Errorf("Error during shutdown: %v", err)
	}
}

// 环境变量辅助函数已移至 pkg/utils/env.go
