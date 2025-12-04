package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
)

// RetryTimeoutRequest 通过将状态重置为 pending 来重试超时请求
func (db *DB) RetryTimeoutRequest(requestID string) error {
	query := `UPDATE tunnel_requests 
		SET status = 'pending', agent_id = NULL 
		WHERE id = ? AND status = 'processing'`

	result, err := db.conn.Exec(query, requestID)
	if err != nil {
		return fmt.Errorf("failed to retry timeout request: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("request not found or not in processing state: %s", requestID)
	}

	return nil
}

// GetTimeoutRequests 获取处理时间过长的请求
func (db *DB) GetTimeoutRequests(timeoutSeconds int) ([]*TunnelRequest, error) {
	query := `SELECT id, target_hint, method, path, headers, body, status, agent_id, created_at
		FROM tunnel_requests
		WHERE status = 'processing'
		AND created_at < DATE_SUB(NOW(), INTERVAL ? SECOND)`

	rows, err := db.conn.Query(query, timeoutSeconds)
	if err != nil {
		return nil, fmt.Errorf("failed to query timeout requests: %w", err)
	}
	defer rows.Close()

	var requests []*TunnelRequest
	for rows.Next() {
		req := &TunnelRequest{}
		var agentID sql.NullString
		err := rows.Scan(
			&req.ID,
			&req.TargetHint,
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

	return requests, nil
}

// StartTimeoutMonitor 启动后台 goroutine 以监控和重试超时请求
func (db *DB) StartTimeoutMonitor(checkInterval time.Duration, timeoutSeconds int, logger *logrus.Logger) {
	go func() {
		ticker := time.NewTicker(checkInterval)
		defer ticker.Stop()

		for range ticker.C {
			timeoutReqs, err := db.GetTimeoutRequests(timeoutSeconds)
			if err != nil {
				// 如果日志记录器可用则记录错误
				continue
			}

			for _, req := range timeoutReqs {
				if err := db.RetryTimeoutRequest(req.ID); err != nil {
					// 如果日志记录器可用则记录错误
					continue
				}
				// 如果日志记录器可用则记录重试
			}
		}
	}()
}
