package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/tunna/tunna/internal/config"
	"github.com/tunna/tunna/internal/db"
)

// Handler 处理 API 请求
type Handler struct {
	db     *db.DB
	config *config.Manager
	log    *logrus.Logger
}

// NewHandler 创建一个新的 API 处理器
func NewHandler(database *db.DB, cfg *config.Manager, logger *logrus.Logger) *Handler {
	return &Handler{
		db:     database,
		config: cfg,
		log:    logger,
	}
}

// GetAgentConfig 和 UpdateAgentConfig 已移除 - 请使用项目特定配置代替
// GetClientConfig 和 UpdateClientConfig 已移除 - 请使用项目特定配置代替

// GetDatabaseConfig 和 UpdateDatabaseConfig 已移除 - 数据库配置现在通过环境变量管理

// GetGlobalConfig 返回全局配置
func (h *Handler) GetGlobalConfig(c *gin.Context) {
	cfg := h.config.GetGlobalConfig()
	if cfg == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Global config not found"})
		return
	}

	c.JSON(http.StatusOK, cfg)
}

// UpdateGlobalConfig 更新全局配置
func (h *Handler) UpdateGlobalConfig(c *gin.Context) {
	var cfg db.ConfigGlobal
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取现有配置
	existing := h.config.GetGlobalConfig()
	if existing != nil {
		cfg.ID = existing.ID
	}

	if err := h.db.UpdateGlobalConfig(&cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 刷新配置
	h.config.Refresh()

	c.JSON(http.StatusOK, gin.H{"message": "Global config updated successfully"})
}

// TestDatabaseConnection 已移除 - 数据库配置现在通过环境变量管理

// GetAllowedTargets 已移除 - 目标现在是项目特定的

