package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tunna/tunna/internal/db"
	"github.com/tunna/tunna/pkg/tunnel"
)

// GetRequests 获取隧道请求（带分页）
func (h *Handler) GetRequests(c *gin.Context) {
	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")   // 可选的状态过滤器
	project := c.Query("project") // 可选的项目过滤器

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	// 构建查询
	query := `SELECT id, target_hint, project, method, path, status, agent_id, created_at
		FROM tunnel_requests`
	args := []interface{}{}
	whereClauses := []string{}

	if status != "" {
		whereClauses = append(whereClauses, "status = ?")
		args = append(args, status)
	}

	if project != "" {
		whereClauses = append(whereClauses, "project = ?")
		args = append(args, project)
	}

	if len(whereClauses) > 0 {
		query += " WHERE " + strings.Join(whereClauses, " AND ")
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)

	rows, err := h.db.GetConnection().Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var requests []map[string]interface{}
	for rows.Next() {
		var req db.TunnelRequest
		var agentID *string
		err := rows.Scan(
			&req.ID,
			&req.TargetHint,
			&req.Project,
			&req.Method,
			&req.Path,
			&req.Status,
			&agentID,
			&req.CreatedAt,
		)
		if err != nil {
			h.log.Errorf("Failed to scan request: %v", err)
			continue
		}

		reqMap := map[string]interface{}{
			"id":          req.ID,
			"target_hint": req.TargetHint,
			"project":     req.Project,
			"method":      req.Method,
			"path":        req.Path,
			"encrypted":   false, // 加密功能已移除
			"status":      req.Status,
			"created_at":  req.CreatedAt,
		}

		if agentID != nil {
			reqMap["agent_id"] = *agentID
		}

		requests = append(requests, reqMap)
	}

	// 获取总数
	countQuery := "SELECT COUNT(*) FROM tunnel_requests"
	countArgs := []interface{}{}
	countWhereClauses := []string{}
	if status != "" {
		countWhereClauses = append(countWhereClauses, "status = ?")
		countArgs = append(countArgs, status)
	}
	if project != "" {
		countWhereClauses = append(countWhereClauses, "project = ?")
		countArgs = append(countArgs, project)
	}
	if len(countWhereClauses) > 0 {
		countQuery += " WHERE " + strings.Join(countWhereClauses, " AND ")
	}

	var total int
	err = h.db.GetConnection().QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		h.log.Errorf("Failed to get total count: %v", err)
		total = len(requests)
	}

	c.JSON(http.StatusOK, gin.H{
		"requests": requests,
		"pagination": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (total + pageSize - 1) / pageSize,
		},
	})
}

// GetRequestDetail 获取特定请求的详细信息
func (h *Handler) GetRequestDetail(c *gin.Context) {
	requestID := c.Param("id")
	if requestID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Request ID is required"})
		return
	}

	// 获取请求
	dbReq, err := h.db.GetRequest(requestID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Request not found"})
		return
	}

	// 反序列化请求 headers 和 body
	reqData := dbReq.Headers
	if len(dbReq.Body) > 0 {
		reqData = append(reqData, dbReq.Body...)
	}

	// 加密功能已移除，直接使用原始数据

	// 反序列化请求
	var reqHeaders map[string]string
	var reqBody []byte
	tunnelReq, err := tunnel.DeserializeRequest(reqData)
	if err == nil {
		reqHeaders = tunnelReq.Headers
		reqBody = tunnelReq.Body
	} else {
		h.log.Warnf("Failed to deserialize request: %v", err)
		reqHeaders = make(map[string]string)
		reqBody = []byte{}
	}

	// 构建结果
	result := map[string]interface{}{
		"id":          dbReq.ID,
		"target_hint": dbReq.TargetHint,
		"method":      dbReq.Method,
		"path":        dbReq.Path,
		"encrypted":   false, // 加密功能已移除
		"status":      dbReq.Status,
		"created_at":  dbReq.CreatedAt,
		"headers":     reqHeaders,
		"body":        string(reqBody),
		"body_size":   len(reqBody),
	}

	if dbReq.AgentID != "" {
		result["agent_id"] = dbReq.AgentID
	}

	// 如果存在则获取响应
	dbResp, err := h.db.GetResponse(requestID)
	if err == nil {
		// 反序列化响应
		respData := dbResp.Headers
		if len(dbResp.Body) > 0 {
			respData = append(respData, dbResp.Body...)
		}

		// 加密功能已移除，直接使用原始数据

		// 反序列化响应
		var respHeaders map[string]string
		var respBody []byte
		tunnelResp, err := tunnel.DeserializeResponse(respData)
		if err == nil {
			respHeaders = tunnelResp.Headers
			respBody = tunnelResp.Body
		} else {
			h.log.Warnf("Failed to deserialize response: %v", err)
			respHeaders = make(map[string]string)
			respBody = []byte{}
		}

		result["response"] = map[string]interface{}{
			"status_code":   dbResp.StatusCode,
			"headers":       respHeaders,
			"body":          string(respBody),
			"body_size":     len(respBody),
			"error_message": dbResp.ErrorMessage,
			"created_at":    dbResp.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, result)
}

// GetRequestStats 获取请求统计信息
func (h *Handler) GetRequestStats(c *gin.Context) {
	// 按状态获取计数
	stats := make(map[string]int)

	statuses := []string{"pending", "processing", "completed", "failed"}
	for _, status := range statuses {
		var count int
		err := h.db.GetConnection().QueryRow(
			"SELECT COUNT(*) FROM tunnel_requests WHERE status = ?",
			status,
		).Scan(&count)
		if err == nil {
			stats[status] = count
		}
	}

	// 获取总数
	var total int
	h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM tunnel_requests").Scan(&total)
	stats["total"] = total

	c.JSON(http.StatusOK, stats)
}
