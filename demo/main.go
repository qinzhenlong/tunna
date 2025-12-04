package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type Response struct {
	Message   string            `json:"message"`
	Method    string            `json:"method"`
	Path      string            `json:"path"`
	Headers   map[string]string `json:"headers"`
	Body      string            `json:"body,omitempty"`
	Timestamp string            `json:"timestamp"`
	Server    string            `json:"server"`
}

// User 用户模型
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Age       int       `json:"age"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserStore 用户存储（内存模拟数据库）
type UserStore struct {
	mu    sync.RWMutex
	users map[int]*User
	nextID int
}

var userStore = &UserStore{
	users:  make(map[int]*User),
	nextID: 1,
}

// 初始化一些示例数据
func init() {
	userStore.mu.Lock()
	defer userStore.mu.Unlock()
	
	now := time.Now()
	userStore.users[1] = &User{
		ID:        1,
		Name:      "张三",
		Email:     "zhangsan@example.com",
		Age:       25,
		CreatedAt: now,
		UpdatedAt: now,
	}
	userStore.users[2] = &User{
		ID:        2,
		Name:      "李四",
		Email:     "lisi@example.com",
		Age:       30,
		CreatedAt: now,
		UpdatedAt: now,
	}
	userStore.users[3] = &User{
		ID:        3,
		Name:      "王五",
		Email:     "wangwu@example.com",
		Age:       28,
		CreatedAt: now,
		UpdatedAt: now,
	}
	userStore.nextID = 4
}

func main() {
	// 初始化随机数生成器
	rand.Seed(time.Now().UnixNano())

	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "demo-server"
	}

	mux := http.NewServeMux()

	// 健康检查
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"server": hostname,
		})
	})

	// CRUD API 路由
	mux.HandleFunc("/api/users", handleUsers)
	mux.HandleFunc("/api/users/", handleUserByID)

	// 慢接口 - 用于测试超时和慢响应
	mux.HandleFunc("/api/slow", handleSlow)

	// 通用处理函数
	handler := func(w http.ResponseWriter, r *http.Request) {
		// 读取请求体
		var body string
		if r.Body != nil {
			buf := make([]byte, 1024)
			n, _ := r.Body.Read(buf)
			body = string(buf[:n])
		}

		// 收集请求头
		headers := make(map[string]string)
		for key, values := range r.Header {
			if len(values) > 0 {
				headers[key] = values[0]
			}
		}

		// 构建响应
		resp := Response{
			Message:   fmt.Sprintf("Hello from %s! Request received successfully.", hostname),
			Method:    r.Method,
			Path:      r.URL.Path,
			Headers:   headers,
			Body:      body,
			Timestamp: time.Now().Format(time.RFC3339),
			Server:    hostname,
		}

		// 返回 JSON 响应
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)

		log.Printf("[%s] %s %s - 200 OK", r.Method, r.URL.Path, r.RemoteAddr)
	}

	// 处理所有其他路径
	mux.HandleFunc("/", handler)

	addr := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Demo server starting on %s (hostname: %s)", addr, hostname)
	log.Printf("Health check: http://localhost:%s/health", port)
	log.Printf("Test endpoint: http://localhost:%s/test", port)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// handleUsers 处理用户列表和创建用户
func handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		// GET /api/users - 获取所有用户
		userStore.mu.RLock()
		users := make([]*User, 0, len(userStore.users))
		for _, user := range userStore.users {
			users = append(users, user)
		}
		userStore.mu.RUnlock()

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data":  users,
			"count": len(users),
		})
		log.Printf("[GET] /api/users - 返回 %d 个用户", len(users))

	case http.MethodPost:
		// POST /api/users - 创建用户
		var user User
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid request body: " + err.Error(),
			})
			return
		}

		// 验证必填字段
		if user.Name == "" || user.Email == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Name and email are required",
			})
			return
		}

		userStore.mu.Lock()
		user.ID = userStore.nextID
		userStore.nextID++
		now := time.Now()
		user.CreatedAt = now
		user.UpdatedAt = now
		userStore.users[user.ID] = &user
		userStore.mu.Unlock()

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": user,
		})
		log.Printf("[POST] /api/users - 创建用户 ID: %d", user.ID)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Method not allowed",
		})
	}
}

// handleUserByID 处理单个用户的操作
func handleUserByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 从路径中提取 ID
	idStr := r.URL.Path[len("/api/users/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid user ID",
		})
		return
	}

	switch r.Method {
	case http.MethodGet:
		// GET /api/users/:id - 获取单个用户
		userStore.mu.RLock()
		user, exists := userStore.users[id]
		userStore.mu.RUnlock()

		if !exists {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "User not found",
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": user,
		})
		log.Printf("[GET] /api/users/%d - 返回用户", id)

	case http.MethodPut:
		// PUT /api/users/:id - 更新用户
		var updatedUser User
		if err := json.NewDecoder(r.Body).Decode(&updatedUser); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid request body: " + err.Error(),
			})
			return
		}

		userStore.mu.Lock()
		user, exists := userStore.users[id]
		if !exists {
			userStore.mu.Unlock()
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "User not found",
			})
			return
		}

		// 更新字段
		if updatedUser.Name != "" {
			user.Name = updatedUser.Name
		}
		if updatedUser.Email != "" {
			user.Email = updatedUser.Email
		}
		if updatedUser.Age > 0 {
			user.Age = updatedUser.Age
		}
		user.UpdatedAt = time.Now()
		userStore.mu.Unlock()

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": user,
		})
		log.Printf("[PUT] /api/users/%d - 更新用户", id)

	case http.MethodDelete:
		// DELETE /api/users/:id - 删除用户
		userStore.mu.Lock()
		user, exists := userStore.users[id]
		if !exists {
			userStore.mu.Unlock()
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "User not found",
			})
			return
		}

		delete(userStore.users, id)
		userStore.mu.Unlock()

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "User deleted successfully",
			"data":    user,
		})
		log.Printf("[DELETE] /api/users/%d - 删除用户", id)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Method not allowed",
		})
	}
}

// handleSlow 处理慢接口请求
// 支持查询参数: delay (秒数，如果不指定则随机 0-5 秒)
// 示例: /api/slow?delay=5 或 /api/slow (随机延迟)
func handleSlow(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 从查询参数获取延迟时间（秒）
	delayStr := r.URL.Query().Get("delay")
	var delay int

	if delayStr != "" {
		// 如果指定了 delay 参数，使用指定值
		if d, err := strconv.Atoi(delayStr); err == nil && d > 0 {
			delay = d
			// 限制最大延迟时间为 60 秒
			if delay > 60 {
				delay = 60
			}
		} else {
			// 参数无效，使用随机延迟
			delay = rand.Intn(6) // 0-5 秒随机
		}
	} else {
		// 如果没有指定 delay 参数，使用 0-5 秒随机延迟
		delay = rand.Intn(6) // 0-5 秒随机
	}

	startTime := time.Now()
	log.Printf("[SLOW] %s %s - 开始处理，延迟 %d 秒", r.Method, r.URL.Path, delay)

	// 模拟慢处理
	time.Sleep(time.Duration(delay) * time.Second)

	elapsed := time.Since(startTime)

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "demo-server"
	}

	response := map[string]interface{}{
		"message":     fmt.Sprintf("Slow response completed after %d seconds", delay),
		"method":      r.Method,
		"path":        r.URL.Path,
		"delay":       delay,
		"elapsed_sec": elapsed.Seconds(),
		"timestamp":   time.Now().Format(time.RFC3339),
		"server":      hostname,
	}

	// 如果有请求体，也包含在响应中
	if r.Body != nil {
		buf := make([]byte, 1024)
		if n, err := r.Body.Read(buf); err == nil && n > 0 {
			response["request_body"] = string(buf[:n])
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

	log.Printf("[SLOW] %s %s - 完成，实际耗时: %.2f 秒", r.Method, r.URL.Path, elapsed.Seconds())
}
