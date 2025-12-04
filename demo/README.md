# Demo HTTP 服务

这是一个简单的 HTTP 服务，用于测试 Tunna 代理功能。

## 功能

- 健康检查端点: `/health`
- 通用处理: 所有路径都会返回请求的详细信息（方法、路径、请求头、请求体等）

## 运行方式

### 方式 1: 使用 Docker Compose（推荐）

```bash
# 在项目根目录运行
docker-compose -f docker-compose.demo.yml up -d
```

### 方式 2: 直接运行 Go 程序

```bash
cd demo
go run main.go
```

### 方式 3: 使用 Docker

```bash
cd demo
docker build -t tunna-demo .
docker run -p 9000:9000 tunna-demo
```

## 测试

### 直接访问

```bash
# 健康检查
curl http://localhost:9000/health

# 测试请求
curl http://localhost:9000/test
curl -X POST http://localhost:9000/api/data -d '{"key":"value"}'
```

### 通过 Tunna 代理访问

1. 在 Web UI 中配置 Agent 白名单：
   ```
   http://demo-server:9000
   ```

2. 通过 Proxy Client 发送请求：
   ```bash
   curl -H "X-Tunnel-Target: http://demo-server:9000" \
        http://localhost:8080/test
   
   curl -X POST \
        -H "X-Tunnel-Target: http://demo-server:9000" \
        -H "Content-Type: application/json" \
        -d '{"test": "data"}' \
        http://localhost:8080/api/data
   ```

## 响应格式

```json
{
  "message": "Hello from demo-server! Request received successfully.",
  "method": "GET",
  "path": "/test",
  "headers": {
    "Accept": "*/*",
    "User-Agent": "curl/7.68.0"
  },
  "timestamp": "2025-12-02T13:00:00Z",
  "server": "demo-server"
}
```

