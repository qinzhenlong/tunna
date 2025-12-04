package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CreateRequest 创建一个新的隧道请求
func (db *DB) CreateRequest(req *TunnelRequest) error {
	if req.ID == "" {
		req.ID = uuid.New().String()
	}
	if req.Status == "" {
		req.Status = "pending"
	}

	query := `INSERT INTO tunnel_requests 
		(id, target_hint, project, method, path, headers, body, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.conn.Exec(query,
		req.ID,
		req.TargetHint,
		req.Project,
		req.Method,
		req.Path,
		req.Headers,
		req.Body,
		req.Status,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	return nil
}

// GetRequest 通过 ID 获取请求
func (db *DB) GetRequest(id string) (*TunnelRequest, error) {
	req := &TunnelRequest{}
	var agentID sql.NullString
	query := `SELECT id, target_hint, project, method, path, headers, body, status, agent_id, created_at
		FROM tunnel_requests WHERE id = ?`

	err := db.conn.QueryRow(query, id).Scan(
		&req.ID,
		&req.TargetHint,
		&req.Project,
		&req.Method,
		&req.Path,
		&req.Headers,
		&req.Body,
		&req.Status,
		&agentID,
		&req.CreatedAt,
	)

	if agentID.Valid {
		req.AgentID = agentID.String
	}

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("request not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}

	return req, nil
}

// GetPendingRequests 获取待处理的请求（使用 SKIP LOCKED）
func (db *DB) GetPendingRequests(limit int, agentID string) ([]*TunnelRequest, error) {
	query := `SELECT id, target_hint, project, method, path, headers, body, status, agent_id, created_at
		FROM tunnel_requests
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT ?
		FOR UPDATE SKIP LOCKED`

	rows, err := db.conn.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending requests: %w", err)
	}
	defer rows.Close()

	var requests []*TunnelRequest
	for rows.Next() {
		req := &TunnelRequest{}
		var agentID sql.NullString
		err := rows.Scan(
			&req.ID,
			&req.TargetHint,
			&req.Project,
			&req.Method,
			&req.Path,
			&req.Headers,
			&req.Body,
			&req.Status,
			&agentID,
			&req.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan request: %w", err)
		}
		if agentID.Valid {
			req.AgentID = agentID.String
		}
		requests = append(requests, req)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating requests: %w", err)
	}

	// 更新状态为处理中
	if len(requests) > 0 {
		ids := make([]string, len(requests))
		for i, req := range requests {
			ids[i] = req.ID
		}

		placeholders := ""
		args := []interface{}{agentID}
		for i, id := range ids {
			if i > 0 {
				placeholders += ","
			}
			placeholders += "?"
			args = append(args, id)
		}

		updateQuery := fmt.Sprintf(`UPDATE tunnel_requests 
			SET status = 'processing', agent_id = ? 
			WHERE id IN (%s)`, placeholders)

		_, err = db.conn.Exec(updateQuery, args...)
		if err != nil {
			return nil, fmt.Errorf("failed to update request status: %w", err)
		}
	}

	return requests, nil
}

// UpdateRequestStatus 更新请求的状态
func (db *DB) UpdateRequestStatus(id, status string) error {
	query := `UPDATE tunnel_requests SET status = ? WHERE id = ?`
	_, err := db.conn.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update request status: %w", err)
	}
	return nil
}

// CreateResponse 创建一个新的隧道响应
func (db *DB) CreateResponse(resp *TunnelResponse) error {
	query := `INSERT INTO tunnel_responses 
		(request_id, status_code, headers, body, error_message, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		status_code = VALUES(status_code),
		headers = VALUES(headers),
		body = VALUES(body),
		error_message = VALUES(error_message),
		created_at = VALUES(created_at)`

	_, err := db.conn.Exec(query,
		resp.RequestID,
		resp.StatusCode,
		resp.Headers,
		resp.Body,
		resp.ErrorMessage,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to create response: %w", err)
	}

	// 将请求状态更新为已完成
	err = db.UpdateRequestStatus(resp.RequestID, "completed")
	if err != nil {
		db.log.Warnf("Failed to update request status: %v", err)
	}

	return nil
}

// GetResponse 通过请求 ID 获取响应
func (db *DB) GetResponse(requestID string) (*TunnelResponse, error) {
	resp := &TunnelResponse{}
	query := `SELECT request_id, status_code, headers, body, error_message, created_at
		FROM tunnel_responses WHERE request_id = ?`

	err := db.conn.QueryRow(query, requestID).Scan(
		&resp.RequestID,
		&resp.StatusCode,
		&resp.Headers,
		&resp.Body,
		&resp.ErrorMessage,
		&resp.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("response not found: %s", requestID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get response: %w", err)
	}

	return resp, nil
}

// CleanupOldRequests 删除旧的已完成请求及其响应
func (db *DB) CleanupOldRequests(successHours, failedHours int) error {
	// 先删除对应的响应（通过子查询找到要删除的请求ID）
	// 删除已完成请求的响应
	deleteResponseQuery := `DELETE FROM tunnel_responses 
		WHERE request_id IN (
			SELECT id FROM tunnel_requests 
			WHERE status = 'completed' 
			AND created_at < DATE_SUB(NOW(), INTERVAL ? HOUR)
		)`

	_, err := db.conn.Exec(deleteResponseQuery, successHours)
	if err != nil {
		return fmt.Errorf("failed to cleanup completed responses: %w", err)
	}

	// 删除旧的已完成请求
	query := `DELETE FROM tunnel_requests 
		WHERE status = 'completed' 
		AND created_at < DATE_SUB(NOW(), INTERVAL ? HOUR)`

	result, err := db.conn.Exec(query, successHours)
	if err != nil {
		return fmt.Errorf("failed to cleanup completed requests: %w", err)
	}

	completedRows, _ := result.RowsAffected()

	// 删除失败请求的响应
	deleteFailedResponseQuery := `DELETE FROM tunnel_responses 
		WHERE request_id IN (
			SELECT id FROM tunnel_requests 
			WHERE status = 'failed' 
			AND created_at < DATE_SUB(NOW(), INTERVAL ? HOUR)
		)`

	_, err = db.conn.Exec(deleteFailedResponseQuery, failedHours)
	if err != nil {
		return fmt.Errorf("failed to cleanup failed responses: %w", err)
	}

	// 删除旧的失败请求
	query = `DELETE FROM tunnel_requests 
		WHERE status = 'failed' 
		AND created_at < DATE_SUB(NOW(), INTERVAL ? HOUR)`

	result, err = db.conn.Exec(query, failedHours)
	if err != nil {
		return fmt.Errorf("failed to cleanup failed requests: %w", err)
	}

	failedRows, _ := result.RowsAffected()

	// 记录清理结果
	if completedRows > 0 || failedRows > 0 {
		db.log.Infof("Cleaned up old requests: %d completed, %d failed", completedRows, failedRows)
	}

	return nil
}
