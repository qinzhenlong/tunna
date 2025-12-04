package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/tunna/tunna/internal/agent"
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

	// 启动清理任务
	globalCfg := cfgManager.GetGlobalConfig()
	if globalCfg != nil {
		database.StartCleanupTask(1*time.Hour, globalCfg.CleanupSuccessHours, 24, logger)
	}

	// 启动超时监控（由于配置是按项目的，使用默认超时）
	defaultRequestTimeout := 30 // 秒
	database.StartTimeoutMonitor(30*time.Second, defaultRequestTimeout, logger)

	// 创建并启动代理
	proxyAgent, err := agent.NewAgent(database, cfgManager, logger)
	if err != nil {
		logger.Fatalf("Failed to create proxy agent: %v", err)
	}

	// 处理优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := proxyAgent.Start(); err != nil {
			logger.Fatalf("Failed to start proxy agent: %v", err)
		}
	}()

	<-sigChan
	logger.Info("Shutting down...")

	// 优雅关闭，设置超时控制
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	done := make(chan struct{})
	go func() {
	proxyAgent.Stop()
		close(done)
	}()

	select {
	case <-done:
		logger.Info("Agent stopped successfully")
	case <-ctx.Done():
		logger.Warn("Agent shutdown timeout, forcing stop")
		}
	}

// 环境变量辅助函数已移至 pkg/utils/env.go
