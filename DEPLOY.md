# Docker Compose 部署指南

## 快速部署

### 方式一：使用部署脚本（推荐）

```bash
./deploy.sh
```

### 方式二：手动部署

```bash
# 1. 构建并启动所有服务
docker-compose up -d --build

# 2. 查看服务状态
docker-compose ps

# 3. 查看日志
docker-compose logs -f

# 4. 停止服务
docker-compose down
```

## 服务说明

部署完成后，以下服务将启动：

| 服务 | 端口 | 说明 |
|------|------|------|
| Proxy Client | 8080 | 接收用户 HTTP 请求的代理客户端 |
| Web UI | 8081 | 配置管理界面 |
| MySQL | 3306 | 数据库服务 |

## 访问地址

- **Web 配置中心**: http://localhost:8081
- **Proxy Client API**: http://localhost:8080
- **MySQL**: localhost:3306

## 初始配置

### 1. 配置数据库连接

访问 http://localhost:8081，在"数据库配置"页面设置：

- 主机: `mysql` (容器内使用) 或 `localhost` (外部访问)
- 端口: `3306`
- 数据库: `tunna`
- 用户名: `tunna`
- 密码: `tunnapassword`
- TLS: 关闭（开发环境）

### 2. 配置 Agent

在"Agent 配置"页面设置：

- 目标服务白名单: 每行一个目标服务 URL
  ```
  http://target-service-1:8080
  http://target-service-2:8080
  ```

### 3. 配置 Client

在"Client 配置"页面设置：

- 监听地址: `0.0.0.0:8080`
- 响应超时: `60` 秒
- 最大并发请求数: `100`

## 常用命令

```bash
# 查看所有容器状态
docker-compose ps

# 查看日志
docker-compose logs -f

# 查看特定服务日志
docker-compose logs -f proxy-client
docker-compose logs -f proxy-agent
docker-compose logs -f web-ui
docker-compose logs -f mysql

# 重启服务
docker-compose restart

# 重启特定服务
docker-compose restart proxy-client

# 停止所有服务
docker-compose down

# 停止并删除数据卷（注意：会删除数据库数据）
docker-compose down -v

# 重新构建镜像
docker-compose build --no-cache

# 进入容器
docker-compose exec proxy-client sh
docker-compose exec mysql mysql -u tunna -ptunnapassword tunna
```

## 测试部署

### 1. 测试 Web UI

```bash
curl http://localhost:8081/health
```

应该返回：
```json
{"status":"ok"}
```

### 2. 测试 Proxy Client

```bash
curl -H "X-Tunnel-Target: http://target-service:8080" \
     http://localhost:8080/test
```

### 3. 检查数据库

```bash
docker-compose exec mysql mysql -u tunna -ptunnapassword tunna -e "SHOW TABLES;"
```

## 故障排查

### 问题 1: 容器无法启动

```bash
# 查看详细日志
docker-compose logs [service-name]

# 检查端口占用
lsof -i :8080
lsof -i :8081
lsof -i :3306
```

### 问题 2: 数据库连接失败

1. 确保 MySQL 容器已启动并健康
2. 检查数据库配置是否正确
3. 查看 MySQL 日志: `docker-compose logs mysql`

### 问题 3: 前端无法访问

1. 检查 Web UI 容器是否正常运行
2. 查看 Web UI 日志: `docker-compose logs web-ui`
3. 确保端口 8081 未被占用

### 问题 4: 请求超时

1. 检查 Proxy Agent 是否正常运行
2. 检查目标服务是否在白名单中
3. 查看 Agent 日志: `docker-compose logs proxy-agent`

## 数据持久化

数据库数据存储在 Docker volume `tunna_mysql_data` 中，即使容器删除，数据也会保留。

查看 volumes:
```bash
docker volume ls | grep tunna
```

备份数据:
```bash
docker-compose exec mysql mysqldump -u tunna -ptunnapassword tunna > backup.sql
```

恢复数据:
```bash
docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna < backup.sql
```

## 生产环境建议

1. **修改默认密码**: 更改 MySQL root 密码和用户密码
2. **启用 TLS**: 在生产环境中启用数据库 TLS 连接
3. **配置防火墙**: 限制数据库端口的外部访问
4. **使用环境变量**: 使用 `.env` 文件管理敏感配置
5. **监控和日志**: 配置日志收集和监控系统
6. **资源限制**: 为容器设置 CPU 和内存限制

## 环境变量配置

可以创建 `.env` 文件来覆盖默认配置：

```env
# MySQL 配置
MYSQL_ROOT_PASSWORD=your_secure_password
MYSQL_DATABASE=tunna
MYSQL_USER=tunna
MYSQL_PASSWORD=your_secure_password

# Proxy Client
CLIENT_PORT=8080

# Web UI
WEB_UI_PORT=8081
```

然后在 docker-compose.yml 中使用 `${VARIABLE}` 引用。

