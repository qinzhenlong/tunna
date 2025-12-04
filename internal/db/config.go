package db

import (
	"database/sql"
	"fmt"
)

// GetAgentConfig 和 UpdateAgentConfig 已移除 - 请使用项目特定配置代替
// GetClientConfig 和 UpdateClientConfig 已移除 - 请使用项目特定配置代替
// GetDatabaseConfig 和 UpdateDatabaseConfig 已移除 - 数据库配置现在通过环境变量管理

// GetGlobalConfig 获取全局配置
func (db *DB) GetGlobalConfig() (*ConfigGlobal, error) {
	cfg := &ConfigGlobal{}
	var configEncryptionKey sql.NullString
	query := `SELECT id, cleanup_success_hours, log_level, 
		client_listen_address, client_max_concurrent_requests, client_poll_interval_ms,
		agent_batch_size, agent_poll_interval_ms, agent_config_check_interval_ms,
		config_encryption_key, updated_at
		FROM config_global ORDER BY id DESC LIMIT 1`

	err := db.conn.QueryRow(query).Scan(
		&cfg.ID,
		&cfg.CleanupSuccessHours,
		&cfg.LogLevel,
		&cfg.ClientListenAddress,
		&cfg.ClientMaxConcurrentRequests,
		&cfg.ClientPollIntervalMS,
		&cfg.AgentBatchSize,
		&cfg.AgentPollIntervalMS,
		&cfg.AgentConfigCheckIntervalMS,
		&configEncryptionKey,
		&cfg.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("global config not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get global config: %w", err)
	}

	if configEncryptionKey.Valid {
		cfg.ConfigEncryptionKey = configEncryptionKey.String
	}

	return cfg, nil
}

// UpdateGlobalConfig 更新全局配置
func (db *DB) UpdateGlobalConfig(cfg *ConfigGlobal) error {
	query := `UPDATE config_global SET
		cleanup_success_hours = ?,
		log_level = ?,
		client_listen_address = ?,
		client_max_concurrent_requests = ?,
		client_poll_interval_ms = ?,
		agent_batch_size = ?,
		agent_poll_interval_ms = ?,
		agent_config_check_interval_ms = ?,
		config_encryption_key = ?,
		updated_at = NOW()
		WHERE id = ?`

	_, err := db.conn.Exec(query,
		cfg.CleanupSuccessHours,
		cfg.LogLevel,
		cfg.ClientListenAddress,
		cfg.ClientMaxConcurrentRequests,
		cfg.ClientPollIntervalMS,
		cfg.AgentBatchSize,
		cfg.AgentPollIntervalMS,
		cfg.AgentConfigCheckIntervalMS,
		cfg.ConfigEncryptionKey,
		cfg.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update global config: %w", err)
	}

	return nil
}

