package db

import "time"

// TunnelRequest 表示数据库中的隧道请求
type TunnelRequest struct {
	ID         string    `db:"id"`
	TargetHint string    `db:"target_hint"`
	Project    string    `db:"project"`
	Method     string    `db:"method"`
	Path       string    `db:"path"`
	Headers    []byte    `db:"headers"`
	Body       []byte    `db:"body"`
	Encrypted  bool      `db:"encrypted"`
	Status     string    `db:"status"`
	AgentID    string    `db:"agent_id"`
	CreatedAt  time.Time `db:"created_at"`
}

// TunnelResponse 表示数据库中的隧道响应
type TunnelResponse struct {
	RequestID    string    `db:"request_id"`
	StatusCode   int       `db:"status_code"`
	Headers      []byte    `db:"headers"`
	Body         []byte    `db:"body"`
	ErrorMessage string    `db:"error_message"`
	CreatedAt    time.Time `db:"created_at"`
}

// ConfigAgent 是 ProjectAgentConfig 的类型别名（用于向后兼容）
// 全局配置已移除，仅存在项目级配置
type ConfigAgent = ProjectAgentConfig

// ConfigClient 是 ProjectClientConfig 的类型别名（用于向后兼容）
// 全局配置已移除，仅存在项目级配置
type ConfigClient = ProjectClientConfig

// ConfigDatabase 已移除 - 数据库配置现在通过环境变量管理

// ConfigGlobal 表示全局配置
type ConfigGlobal struct {
	ID                          int       `db:"id" json:"id"`
	CleanupSuccessHours         int       `db:"cleanup_success_hours" json:"cleanup_success_hours"`
	LogLevel                    string    `db:"log_level" json:"log_level"`
	ClientListenAddress         string    `db:"client_listen_address" json:"client_listen_address"`
	ClientMaxConcurrentRequests int       `db:"client_max_concurrent_requests" json:"client_max_concurrent_requests"`
	ClientPollIntervalMS        int       `db:"client_poll_interval_ms" json:"client_poll_interval_ms"`
	AgentBatchSize              int       `db:"agent_batch_size" json:"agent_batch_size"`
	AgentPollIntervalMS         int       `db:"agent_poll_interval_ms" json:"agent_poll_interval_ms"`
	AgentConfigCheckIntervalMS  int       `db:"agent_config_check_interval_ms" json:"agent_config_check_interval_ms"`
	ConfigEncryptionKey         string    `db:"config_encryption_key" json:"config_encryption_key,omitempty"`
	UpdatedAt                   time.Time `db:"updated_at" json:"updated_at"`
}

// Project 表示一个项目
type Project struct {
	ID          int       `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description string    `db:"description" json:"description"`
	Enabled     bool      `db:"enabled" json:"enabled"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

// ProjectAgentConfig 表示项目特定的代理配置
type ProjectAgentConfig struct {
	ID                int       `db:"id" json:"id"`
	ProjectID         int       `db:"project_id" json:"project_id"`
	AllowedTargets    string    `db:"allowed_targets" json:"allowed_targets"`
	RequestTimeout    int       `db:"request_timeout" json:"request_timeout"`
	MaxBodySizeMB     int       `db:"max_body_size_mb" json:"max_body_size_mb"`
	EncryptionEnabled bool      `db:"encryption_enabled" json:"encryption_enabled"`
	EncryptionKey     string    `db:"encryption_key" json:"encryption_key,omitempty"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

// ProjectClientConfig 表示项目特定的客户端配置
type ProjectClientConfig struct {
	ID              int       `db:"id" json:"id"`
	ProjectID       int       `db:"project_id" json:"project_id"`
	ResponseTimeout int       `db:"response_timeout" json:"response_timeout"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}
