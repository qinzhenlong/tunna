package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/tunna/tunna/internal/api"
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

	// 设置路由
	router := api.SetupRouter(database, cfgManager, logger)

	// 提供静态文件（React 应用）
	// Vite 将资源构建到 dist/assets/ 目录
	router.Static("/assets", "./web/dist/assets")
	router.StaticFile("/favicon.ico", "./web/dist/favicon.ico")
	router.StaticFile("/", "./web/dist/index.html")
	
	// 通过提供 index.html 处理所有其他路由（用于 React Router）
	router.NoRoute(func(c *gin.Context) {
		// 不为 API 路由提供 index.html
		path := c.Request.URL.Path
		if len(path) >= 4 && path[:4] == "/api" {
			c.JSON(404, gin.H{"error": "Not found"})
			return
		}
		c.File("./web/dist/index.html")
	})

	// 启动服务器
	port := utils.GetEnv("PORT", "8080")
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// 处理优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		logger.Infof("Web UI server starting on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-sigChan
	logger.Info("Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Errorf("Error during shutdown: %v", err)
	}
}

// 环境变量辅助函数已移至 pkg/utils/env.go
