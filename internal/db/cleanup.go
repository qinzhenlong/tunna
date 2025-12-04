package db

import (
	"time"

	"github.com/sirupsen/logrus"
)

// StartCleanupTask 启动后台任务以清理旧的请求和响应
func (db *DB) StartCleanupTask(cleanupInterval time.Duration, successHours, failedHours int, logger *logrus.Logger) {
	if logger != nil {
		logger.Infof("Starting cleanup task: interval=%v, success_hours=%d, failed_hours=%d", cleanupInterval, successHours, failedHours)
	}
	
	go func() {
		// 立即执行一次清理
		if err := db.CleanupOldRequests(successHours, failedHours); err != nil {
			if logger != nil {
				logger.Errorf("Failed to cleanup old requests (initial): %v", err)
			}
		}
		
		ticker := time.NewTicker(cleanupInterval)
		defer ticker.Stop()

		for range ticker.C {
			if err := db.CleanupOldRequests(successHours, failedHours); err != nil {
				if logger != nil {
					logger.Errorf("Failed to cleanup old requests: %v", err)
				}
			}
		}
	}()
}

