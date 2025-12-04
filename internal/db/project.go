package db

import (
	"database/sql"
	"fmt"
)

// CreateProject 创建一个新项目
func (db *DB) CreateProject(project *Project) error {
	query := `INSERT INTO projects (name, description, enabled) VALUES (?, ?, ?)`
	result, err := db.conn.Exec(query, project.Name, project.Description, project.Enabled)
	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	project.ID = int(id)
	return nil
}

// GetProject 通过 ID 获取项目
func (db *DB) GetProject(id int) (*Project, error) {
	project := &Project{}
	query := `SELECT id, name, description, enabled, created_at, updated_at FROM projects WHERE id = ?`
	err := db.conn.QueryRow(query, id).Scan(
		&project.ID,
		&project.Name,
		&project.Description,
		&project.Enabled,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("project not found: %d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	return project, nil
}

// GetProjectByName 通过名称获取项目
func (db *DB) GetProjectByName(name string) (*Project, error) {
	project := &Project{}
	query := `SELECT id, name, description, enabled, created_at, updated_at FROM projects WHERE name = ?`
	err := db.conn.QueryRow(query, name).Scan(
		&project.ID,
		&project.Name,
		&project.Description,
		&project.Enabled,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("project not found: %s", name)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project by name: %w", err)
	}
	return project, nil
}

// ListProjects 获取所有项目，支持模糊搜索
func (db *DB) ListProjects(searchKeyword string) ([]*Project, error) {
	query := `SELECT id, name, description, enabled, created_at, updated_at FROM projects`
	args := []interface{}{}

	// 如果提供了搜索关键词，添加 WHERE 条件
	if searchKeyword != "" {
		query += ` WHERE name LIKE ? OR description LIKE ?`
		searchPattern := "%" + searchKeyword + "%"
		args = append(args, searchPattern, searchPattern)
	}

	query += ` ORDER BY created_at DESC`

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}
	defer rows.Close()

	var projects []*Project
	for rows.Next() {
		project := &Project{}
		err := rows.Scan(
			&project.ID,
			&project.Name,
			&project.Description,
			&project.Enabled,
			&project.CreatedAt,
			&project.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project: %w", err)
		}
		projects = append(projects, project)
	}
	return projects, nil
}

// UpdateProject 更新项目
func (db *DB) UpdateProject(project *Project) error {
	query := `UPDATE projects SET name = ?, description = ?, enabled = ?, updated_at = NOW() WHERE id = ?`
	_, err := db.conn.Exec(query, project.Name, project.Description, project.Enabled, project.ID)
	if err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}
	return nil
}

// DeleteProject 删除项目
func (db *DB) DeleteProject(id int) error {
	query := `DELETE FROM projects WHERE id = ?`
	_, err := db.conn.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}
	return nil
}

// GetProjectAgentConfig 获取项目的代理配置
func (db *DB) GetProjectAgentConfig(projectID int) (*ProjectAgentConfig, error) {
	config := &ProjectAgentConfig{}
	query := `SELECT id, project_id, allowed_targets, request_timeout, 
		max_body_size_mb, updated_at
		FROM project_agent_config WHERE project_id = ?`
	err := db.conn.QueryRow(query, projectID).Scan(
		&config.ID,
		&config.ProjectID,
		&config.AllowedTargets,
		&config.RequestTimeout,
		&config.MaxBodySizeMB,
		&config.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil // 如果配置不存在则返回 nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project agent config: %w", err)
	}
	return config, nil
}

// CreateOrUpdateProjectAgentConfig 创建或更新项目的代理配置
func (db *DB) CreateOrUpdateProjectAgentConfig(config *ProjectAgentConfig) error {
	query := `INSERT INTO project_agent_config 
		(project_id, allowed_targets, request_timeout, max_body_size_mb, updated_at)
		VALUES (?, ?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE
		allowed_targets = VALUES(allowed_targets),
		request_timeout = VALUES(request_timeout),
		max_body_size_mb = VALUES(max_body_size_mb),
		updated_at = NOW()`
	_, err := db.conn.Exec(query,
		config.ProjectID,
		config.AllowedTargets,
		config.RequestTimeout,
		config.MaxBodySizeMB,
	)
	if err != nil {
		return fmt.Errorf("failed to create or update project agent config: %w", err)
	}
	return nil
}

// GetProjectClientConfig 获取项目的客户端配置
func (db *DB) GetProjectClientConfig(projectID int) (*ProjectClientConfig, error) {
	config := &ProjectClientConfig{}
	query := `SELECT id, project_id, response_timeout, updated_at
		FROM project_client_config WHERE project_id = ?`
	err := db.conn.QueryRow(query, projectID).Scan(
		&config.ID,
		&config.ProjectID,
		&config.ResponseTimeout,
		&config.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil // 如果配置不存在则返回 nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project client config: %w", err)
	}
	return config, nil
}

// CreateOrUpdateProjectClientConfig 创建或更新项目的客户端配置
func (db *DB) CreateOrUpdateProjectClientConfig(config *ProjectClientConfig) error {
	query := `INSERT INTO project_client_config 
		(project_id, response_timeout, updated_at)
		VALUES (?, ?, NOW())
		ON DUPLICATE KEY UPDATE
		response_timeout = VALUES(response_timeout),
		updated_at = NOW()`
	_, err := db.conn.Exec(query,
		config.ProjectID,
		config.ResponseTimeout,
	)
	if err != nil {
		return fmt.Errorf("failed to create or update project client config: %w", err)
	}
	return nil
}
