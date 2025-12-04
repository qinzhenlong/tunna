package config

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/tunna/tunna/internal/crypto"
	"github.com/tunna/tunna/internal/db"
)

// ProjectConfigCache 项目配置缓存
type ProjectConfigCache struct {
	AgentConfig  *db.ProjectAgentConfig
	ClientConfig *db.ProjectClientConfig
	LastUpdate   time.Time
}

// Manager 管理配置，支持缓存和热重载
type Manager struct {
	db              *db.DB
	crypto          *crypto.Crypto
	log             *logrus.Logger
	mu              sync.RWMutex
	refreshInterval time.Duration

	// 缓存的配置
	globalConfig   *db.ConfigGlobal

	// 最后更新时间
	globalLastUpdate   time.Time

	// 项目配置缓存
	projectConfigs      map[string]*ProjectConfigCache
	projectConfigsMutex sync.RWMutex

	// 双缓冲 target_hint -> project 映射
	targetMap1  map[string]string // 映射1
	targetMap2  map[string]string // 映射2
	currentMap  int32             // 原子指针，0=使用map1, 1=使用map2
	targetMapMu sync.RWMutex      // 读写锁：读锁用于读取，写锁用于更新
}

// NewManager 创建一个新的配置管理器
func NewManager(database *db.DB, logger *logrus.Logger, refreshInterval time.Duration) (*Manager, error) {
	m := &Manager{
		db:              database,
		crypto:          nil, // 稍后初始化
		log:             logger,
		refreshInterval: refreshInterval,
		projectConfigs:  make(map[string]*ProjectConfigCache),
		targetMap1:      make(map[string]string),
		targetMap2:      make(map[string]string),
		currentMap:      0, // 初始使用 map1
	}

	// 先加载全局配置以获取加密密钥
	if err := m.loadGlobalConfig(); err != nil {
		logger.Warnf("Failed to load global config for encryption key: %v", err)
	}

	// 创建加密实例，优先使用全局配置中的密钥，否则使用环境变量
	// 生产环境必须设置 CONFIG_ENCRYPTION_KEY 环境变量或通过全局配置设置
	encryptionKey := ""
	if m.globalConfig != nil && m.globalConfig.ConfigEncryptionKey != "" {
		encryptionKey = m.globalConfig.ConfigEncryptionKey
	} else if envKey := os.Getenv("CONFIG_ENCRYPTION_KEY"); envKey != "" {
		encryptionKey = envKey
	}

	// 如果未设置加密密钥，使用默认值（仅用于开发环境）
	// 生产环境应该通过环境变量或全局配置设置
	if encryptionKey == "" {
		encryptionKey = "default-encryption-key-change-in-production"
		logger.Warnf("CONFIG_ENCRYPTION_KEY not set, using default key (not suitable for production)")
	}

	cryptoInstance, err := crypto.New(encryptionKey)
	if err != nil {
		return nil, err
	}
	m.crypto = cryptoInstance

	// 初始化项目配置缓存和 target 映射
	if err := m.loadProjectConfigs(); err != nil {
		logger.Warnf("Failed to load project configs: %v", err)
	}

	// 启动后台刷新
	go m.startBackgroundRefresh()

	return m, nil
}

// LoadAll 从数据库加载所有配置
func (m *Manager) LoadAll() error {
	if err := m.loadGlobalConfig(); err != nil {
		m.log.Warnf("Failed to load global config: %v", err)
	}
	return nil
}

// loadGlobalConfig 加载全局配置
func (m *Manager) loadGlobalConfig() error {
	cfg, err := m.db.GetGlobalConfig()
	if err != nil {
		return err
	}

	m.mu.Lock()
	m.globalConfig = cfg
	m.globalLastUpdate = time.Now()
	m.mu.Unlock()

	return nil
}

// startBackgroundRefresh 启动后台 goroutine 以刷新配置
func (m *Manager) startBackgroundRefresh() {
	ticker := time.NewTicker(m.refreshInterval)
	defer ticker.Stop()

	for range ticker.C {
		m.checkAndRefresh()
	}
}

// checkAndRefresh 检查配置是否需要刷新
func (m *Manager) checkAndRefresh() {
	// 检查全局配置
	cfg2, err := m.db.GetGlobalConfig()
	if err == nil && cfg2.UpdatedAt.After(m.globalLastUpdate) {
		m.log.Info("Global config updated, reloading...")
		oldEncryptionKey := ""
		if m.globalConfig != nil {
			oldEncryptionKey = m.globalConfig.ConfigEncryptionKey
		}
		m.loadGlobalConfig()
		// 如果加密密钥更新了，重新创建加密实例
		if m.globalConfig != nil && m.globalConfig.ConfigEncryptionKey != "" && m.globalConfig.ConfigEncryptionKey != oldEncryptionKey {
			newCrypto, err := crypto.New(m.globalConfig.ConfigEncryptionKey)
			if err != nil {
				m.log.Warnf("Failed to update encryption instance: %v", err)
			} else {
				m.crypto = newCrypto
				m.log.Info("Encryption instance updated from global config")
			}
		}
	}

	// 检查项目配置变更
	m.checkProjectConfigs()
}

// GetAgentConfig 已移除 - 请使用 GetAgentConfigForProject 代替
// 此函数保留用于向后兼容，但始终返回 nil
func (m *Manager) GetAgentConfig() *db.ConfigAgent {
	return nil
}

// GetClientConfig 已移除 - 请使用 GetClientConfigForProject 代替
// 此函数保留用于向后兼容，但始终返回 nil
func (m *Manager) GetClientConfig() *db.ConfigClient {
	return nil
}

// GetDatabaseConfig 已移除 - 数据库配置现在通过环境变量管理

// GetGlobalConfig 返回缓存的全局配置
func (m *Manager) GetGlobalConfig() *db.ConfigGlobal {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.globalConfig
}

// GetAllowedTargets 返回空列表（全局 allowed_targets 已移除）
// 此函数保留用于向后兼容，但始终返回空列表
func (m *Manager) GetAllowedTargets() ([]string, error) {
	return []string{}, nil
}

// GetProjectTargets 已移除 - 项目目标现在仅在项目特定配置中
// 此函数始终返回 nil
func (m *Manager) GetProjectTargets() (map[string][]string, error) {
	return nil, nil
}

// GetTargetsForProject 返回特定项目的允许目标
// 如果可用则返回项目特定目标，否则返回空列表（无全局回退）
func (m *Manager) GetTargetsForProject(project string) ([]string, error) {
	// 如果项目为空，返回空列表（无全局回退）
	if project == "" {
		return []string{}, nil
	}

	// 先从缓存获取
	m.projectConfigsMutex.RLock()
	cached, ok := m.projectConfigs[project]
	m.projectConfigsMutex.RUnlock()

	if ok && cached != nil && cached.AgentConfig != nil {
		// 从缓存的配置解析 allowed_targets
		var targets []string
		if cached.AgentConfig.AllowedTargets != "" {
			if err := json.Unmarshal([]byte(cached.AgentConfig.AllowedTargets), &targets); err == nil && len(targets) > 0 {
				return targets, nil
			}
		}
	}

	// 缓存未命中，回退到数据库查询（向后兼容）
	projectObj, err := m.db.GetProjectByName(project)
	if err != nil {
		return []string{}, nil
	}

	projectAgentConfig, err := m.db.GetProjectAgentConfig(projectObj.ID)
	if err == nil && projectAgentConfig != nil {
		var targets []string
		if projectAgentConfig.AllowedTargets != "" {
			if err := json.Unmarshal([]byte(projectAgentConfig.AllowedTargets), &targets); err == nil && len(targets) > 0 {
				return targets, nil
			}
		}
	}

	return []string{}, nil
}

// GetClientConfigForProject 返回特定项目的客户端配置
// 项目是必需的 - 如果项目未找到或配置未设置则返回 nil
func (m *Manager) GetClientConfigForProject(project string) *db.ConfigClient {
	// 项目是必需的
	if project == "" {
		return nil
	}

	// 先从缓存获取
	m.projectConfigsMutex.RLock()
	cached, ok := m.projectConfigs[project]
	m.projectConfigsMutex.RUnlock()

	if ok && cached != nil && cached.ClientConfig != nil {
		return (*db.ConfigClient)(cached.ClientConfig)
	}

	// 缓存未命中，回退到数据库查询（向后兼容）
	projectObj, err := m.db.GetProjectByName(project)
	if err != nil {
		return nil
	}

	projectClientConfig, err := m.db.GetProjectClientConfig(projectObj.ID)
	if err != nil || projectClientConfig == nil {
		return nil
	}

	return (*db.ConfigClient)(projectClientConfig)
}

// GetAgentConfigForProject 返回特定项目的代理配置
// 项目是必需的 - 如果项目未找到或配置未设置则返回 nil
func (m *Manager) GetAgentConfigForProject(project string) *db.ConfigAgent {
	// 项目是必需的
	if project == "" {
		return nil
	}

	// 先从缓存获取
	m.projectConfigsMutex.RLock()
	cached, ok := m.projectConfigs[project]
	m.projectConfigsMutex.RUnlock()

	if ok && cached != nil && cached.AgentConfig != nil {
		return (*db.ConfigAgent)(cached.AgentConfig)
	}

	// 缓存未命中，回退到数据库查询（向后兼容）
	projectObj, err := m.db.GetProjectByName(project)
	if err != nil {
		return nil
	}

	projectAgentConfig, err := m.db.GetProjectAgentConfig(projectObj.ID)
	if err != nil || projectAgentConfig == nil {
		return nil
	}

	return (*db.ConfigAgent)(projectAgentConfig)
}

// Refresh 强制刷新所有配置
func (m *Manager) Refresh() error {
	if err := m.LoadAll(); err != nil {
		return err
	}
	return m.loadProjectConfigs()
}

// loadProjectConfigs 加载所有项目配置并构建 target 映射
func (m *Manager) loadProjectConfigs() error {
	projects, err := m.db.ListProjects("")
	if err != nil {
		return err
	}

	newConfigs := make(map[string]*ProjectConfigCache)
	newTargetMap := make(map[string]string)

	for _, project := range projects {
		// 只加载启用的项目
		if !project.Enabled {
			continue
		}

		// 获取 Agent 配置
		agentCfg, err := m.db.GetProjectAgentConfig(project.ID)
		if err != nil {
			continue
		}

		// 获取 Client 配置
		clientCfg, err := m.db.GetProjectClientConfig(project.ID)
		if err != nil {
			continue
		}

		if agentCfg == nil || clientCfg == nil {
			continue
		}

		// 确定最后更新时间
		lastUpdate := agentCfg.UpdatedAt
		if clientCfg.UpdatedAt.After(lastUpdate) {
			lastUpdate = clientCfg.UpdatedAt
		}

		// 缓存项目配置
		newConfigs[project.Name] = &ProjectConfigCache{
			AgentConfig:  agentCfg,
			ClientConfig: clientCfg,
			LastUpdate:   lastUpdate,
		}

		// 解析 allowed_targets 并构建 target -> project 映射
		if agentCfg.AllowedTargets != "" {
			var targets []string
			if err := json.Unmarshal([]byte(agentCfg.AllowedTargets), &targets); err == nil {
				for _, target := range targets {
					// 支持完整 URL 和部分匹配
					if target != "" {
						newTargetMap[target] = project.Name
						// 也添加 host:port 格式的映射（如果 target 是完整 URL）
						if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
							// 提取 host:port 部分
							if idx := strings.Index(target[7:], "/"); idx > 0 {
								hostPort := target[:7+idx]
								newTargetMap[hostPort] = project.Name
							}
						}
					}
				}
			}
		}
	}

	// 更新项目配置缓存
	m.projectConfigsMutex.Lock()
	m.projectConfigs = newConfigs
	m.projectConfigsMutex.Unlock()

	// 原子切换 target 映射（使用写锁确保更新时没有读取）
	m.targetMapMu.Lock()
	current := atomic.LoadInt32(&m.currentMap)
	if current == 0 {
		// 更新 map2，然后切换到 map2
		m.targetMap2 = newTargetMap
		atomic.StoreInt32(&m.currentMap, 1)
		m.log.Infof("Target map updated, switched to map2, %d entries", len(newTargetMap))
	} else {
		// 更新 map1，然后切换到 map1
		m.targetMap1 = newTargetMap
		atomic.StoreInt32(&m.currentMap, 0)
		m.log.Infof("Target map updated, switched to map1, %d entries", len(newTargetMap))
	}
	m.targetMapMu.Unlock()

	return nil
}

// checkProjectConfigs 检查项目配置是否需要更新
func (m *Manager) checkProjectConfigs() {
	projects, err := m.db.ListProjects("")
	if err != nil {
		return
	}

	needRebuild := false
	m.projectConfigsMutex.RLock()
	configs := make(map[string]*ProjectConfigCache)
	for k, v := range m.projectConfigs {
		configs[k] = v
	}
	m.projectConfigsMutex.RUnlock()

	for _, project := range projects {
		// 检查 Agent 配置
		agentCfg, err := m.db.GetProjectAgentConfig(project.ID)
		if err != nil {
			continue
		}

		// 检查 Client 配置
		clientCfg, err := m.db.GetProjectClientConfig(project.ID)
		if err != nil {
			continue
		}

		cached := configs[project.Name]

		// 检查项目状态变化
		if cached != nil {
			// 如果项目从启用变为禁用，需要重建缓存
			if !project.Enabled {
				needRebuild = true
				m.log.Infof("Project disabled: %s", project.Name)
				break
			}
		} else if project.Enabled {
			// 如果项目从禁用变为启用，需要重建缓存
			needRebuild = true
			m.log.Infof("Project enabled: %s", project.Name)
			break
		}

		// 只检查启用项目的配置更新
		if !project.Enabled {
			continue
		}

		// 检查是否有新项目或配置已更新
		if cached == nil {
			needRebuild = true
			m.log.Infof("New project detected: %s", project.Name)
			break
		}

		// 检查配置是否更新
		if agentCfg != nil && agentCfg.UpdatedAt.After(cached.LastUpdate) {
			needRebuild = true
			m.log.Infof("Project agent config updated: %s", project.Name)
			break
		}

		if clientCfg != nil && clientCfg.UpdatedAt.After(cached.LastUpdate) {
			needRebuild = true
			m.log.Infof("Project client config updated: %s", project.Name)
			break
		}
	}

	// 检查是否有项目被删除
	if !needRebuild {
		for name := range configs {
			found := false
			for _, project := range projects {
				if project.Name == name {
					found = true
					break
				}
			}
			if !found {
				needRebuild = true
				m.log.Infof("Project deleted: %s", name)
				break
			}
		}
	}

	if needRebuild {
		if err := m.loadProjectConfigs(); err != nil {
			m.log.Errorf("Failed to reload project configs: %v", err)
		}
	}
}

// GetProjectForTarget 通过 target_hint 获取项目名称（使用双缓冲映射，读锁允许多个并发读取）
func (m *Manager) GetProjectForTarget(targetHint string) string {
	if targetHint == "" {
		return ""
	}

	// 原子读取当前使用的映射索引
	current := atomic.LoadInt32(&m.currentMap)

	// 使用读锁读取映射（读锁允许多个 goroutine 同时读取，不会阻塞）
	m.targetMapMu.RLock()
	var activeMap map[string]string
	if current == 0 {
		activeMap = m.targetMap1
	} else {
		activeMap = m.targetMap2
	}
	m.targetMapMu.RUnlock()

	// 精确匹配
	if project, ok := activeMap[targetHint]; ok {
		return project
	}

	// 部分匹配（支持 target_hint 包含在 allowed_target 中的情况）
	// 注意：遍历 map 时 map 不应该被修改，但由于我们使用双缓冲，更新时会切换到另一个 map
	m.targetMapMu.RLock()
	for target, project := range activeMap {
		if strings.Contains(target, targetHint) || strings.Contains(targetHint, target) {
			m.targetMapMu.RUnlock()
			return project
		}
	}
	m.targetMapMu.RUnlock()

	return ""
}

// IsProjectEnabled 检查项目是否启用
func (m *Manager) IsProjectEnabled(projectName string) bool {
	if projectName == "" {
		return false
	}

	// 先从缓存检查（缓存中只包含启用的项目）
	m.projectConfigsMutex.RLock()
	_, exists := m.projectConfigs[projectName]
	m.projectConfigsMutex.RUnlock()

	if exists {
		// 如果存在于缓存中，说明项目是启用的（因为 loadProjectConfigs 只加载启用的项目）
		return true
	}

	// 缓存未命中，查询数据库（向后兼容）
	project, err := m.db.GetProjectByName(projectName)
	if err != nil {
		return false
	}

	return project.Enabled
}
