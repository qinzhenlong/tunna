package api

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/tunna/tunna/internal/config"
	"github.com/tunna/tunna/internal/db"
)

// SetupRouter 设置 API 路由
func SetupRouter(database *db.DB, cfg *config.Manager, logger *logrus.Logger) *gin.Engine {
	// 在生产环境中将 Gin 设置为发布模式
	// gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// CORS 中间件
	router.Use(corsMiddleware())

	// 创建处理器
	handler := NewHandler(database, cfg, logger)

	// 公开路由
	api := router.Group("/api/v1")
	{
		// 认证路由（公开）
		api.POST("/auth/login", handler.Login)
	}

	// 受保护的路由（需要认证）
	protected := api.Group("")
	protected.Use(AuthMiddleware())
	{
		// Agent 和 Client 配置现在是项目特定的 - 请参阅项目路由
		// 数据库配置已移除，现在通过环境变量管理

		// 全局配置
		protected.GET("/config/global", handler.GetGlobalConfig)
		protected.PUT("/config/global", handler.UpdateGlobalConfig)

		// 请求记录
		protected.GET("/requests", handler.GetRequests)
		protected.GET("/requests/:id", handler.GetRequestDetail)
		protected.GET("/requests/stats", handler.GetRequestStats)

		// 项目
		protected.GET("/projects", handler.ListProjects)
		protected.POST("/projects", handler.CreateProject)
		protected.GET("/projects/:id", handler.GetProject)
		protected.PUT("/projects/:id", handler.UpdateProject)
		protected.DELETE("/projects/:id", handler.DeleteProject)

		// 项目配置
		protected.GET("/projects/:id/config/agent", handler.GetProjectAgentConfig)
		protected.PUT("/projects/:id/config/agent", handler.UpdateProjectAgentConfig)
		protected.GET("/projects/:id/config/client", handler.GetProjectClientConfig)
		protected.PUT("/projects/:id/config/client", handler.UpdateProjectClientConfig)

		// 当前用户
		protected.GET("/auth/me", handler.GetCurrentUser)
	}

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return router
}

// corsMiddleware 添加 CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
