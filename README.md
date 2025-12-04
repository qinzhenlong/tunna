# Tunna - 基于 MySQL 的跨隔离网络 HTTP 请求代理系统

> **版本**：2.0  
> **最后更新**：2025年12月3日  
> **目标读者**：架构师、后端开发、DevOps、安全团队、产品经理

### 命名说明

**Tunna** = **Tunnel** + **MySQL**

- **Tun** 来自 **Tunnel**（隧道），体现"打通网络"的核心功能
- **na** 暗指 **MySQL**，体现基于 MySQL 作为通信通道的设计

---

## 1. 背景与目标

### 1.1 问题场景

- 网络 A（如企业内网、安全区）与网络 B（如私有云、隔离业务区）之间**禁止直接 HTTP/TCP 通信**
- 唯一双方均可访问的资源：**一个共享的 MySQL 数据库**（部署于 DMZ、云环境或中立区）
- 现有业务需要从 A 网络调用 B 网络中的内部 HTTP 服务（如管理 API、数据接口）

### 1.2 产品目标

- 利用 MySQL 作为**唯一通信通道**，实现 A ⇄ B 的 **HTTP 请求-响应代理**
- 支持**多项目隔离**，每个项目独立配置和管理
- 支持**配置灵活、性能可接受（≤500ms P95 延迟）、安全可靠、可观测**
- 提供**可视化配置界面**，降低运维与使用门槛

---

## 2. 系统架构

### 2.1 核心组件

| 组件                   | 部署位置                  | 职责                                               |
| ---------------------- | ------------------------- | -------------------------------------------------- |
| **Proxy Client**       | 网络 A                    | 接收用户 HTTP 请求，写入 MySQL；轮询响应并返回     |
| **Proxy Agent**        | 网络 B                    | 从 MySQL 拉取请求，在 B 内部发起真实调用，写回响应 |
| **Shared MySQL DB**    | 双方可达                  | 存储请求与响应（作为消息中继）                     |
| **Web 配置中心（UI）** | 可部署于 A 或 B（建议 A） | 提供图形化界面管理项目和配置                       |

### 2.2 数据流（A → B）

```mermaid
sequenceDiagram
    participant User in A
    participant ProxyClient in A
    participant MySQL
    participant ProxyAgent in B
    participant TargetService in B

    User->>ProxyClient: HTTP Request (X-Tunnel-Target: target-url)
    ProxyClient->>ProxyClient: 识别项目（根据 target-url 匹配 allowed_targets）
    ProxyClient->>MySQL: INSERT tunnel_requests
    ProxyAgent->>MySQL: SELECT pending (SKIP LOCKED, batch)
    ProxyAgent->>ProxyAgent: 验证目标在白名单内
    ProxyAgent->>TargetService: Real HTTP Call (within B)
    ProxyAgent->>MySQL: INSERT tunnel_responses
    ProxyClient->>MySQL: SELECT response by ID (polling)
    ProxyClient->>User: HTTP Response
```

> ✅ **双向通信**：对称部署 Client/Agent 即可支持 B → A  
> ✅ **多项目支持**：通过项目配置实现不同业务场景的隔离

### 2.3 多项目架构

系统支持**多项目**模式，每个项目具有：

- **独立的 Agent 配置**：目标服务白名单、请求超时、最大 Body 大小
- **独立的 Client 配置**：响应超时
- **项目隔离**：不同项目的请求互不干扰，配置独立管理

项目识别机制：
- 请求通过 `X-Tunnel-Target` header 携带目标服务地址（不含路径）
- Client 根据目标地址匹配项目的 `allowed_targets` 白名单来识别项目
- Agent 验证目标地址是否在项目的白名单内

---

## 3. 功能需求

### 3.1 基础代理能力

- 支持标准 HTTP 方法：GET、POST、PUT、DELETE、PATCH
- 完整传递：请求路径（Path）、Headers、Body（可配置大小限制）
- 完整返回：状态码、响应 Headers、Body、错误信息
- 请求 ID 全局唯一（UUIDv4），用于追踪与匹配

### 3.2 性能要求

- **P95 端到端延迟 ≤ 500ms**（理想 ≤300ms）
- 单 MySQL 实例支持 **≥300 QPS**
- 支持 **多 Proxy Agent 实例并行消费**（无锁竞争，使用 `SKIP LOCKED`）
- 支持 **批量拉取与写入**（可配置批量大小，默认 20 条）
- 配置热更新，无需重启服务

### 3.3 可靠性

- 请求超时（可配置，默认 30s）未处理 → 自动重新入队
- 响应超时（可配置，默认 60s）未返回 → 返回 504 Gateway Timeout
- 数据库连接断开 → 自动重连
- 所有操作具备**幂等性**，避免重复执行
- 支持优雅关闭，确保请求不丢失

### 3.4 安全控制

- **禁止传递完整 URL**，仅允许相对路径（如 `/api/v1/users`）
- Proxy Agent **强制配置目标服务白名单**（URL 前缀匹配）
- 通过 `X-Tunnel-Target` header 指定目标服务地址（不含路径）
- 项目隔离：每个项目只能访问其配置的白名单内的目标服务
- MySQL 连接支持 TLS（可通过环境变量配置）

---

## 4. 数据生命周期

- **自动清理**：成功请求在指定时间后自动删除（默认 1 小时，可配置）
- **失败请求**：保留指定时间供排查（默认 24 小时）
- 清理任务在 Agent 启动时立即执行一次，之后按配置的间隔定期执行

---

## 5. 配置管理

> 所有配置通过 **Web UI** 管理，支持实时生效（热更新）、审计日志。

### 5.1 配置层级

系统采用**两级配置**架构：

1. **全局配置**：服务级别的配置，影响所有项目
2. **项目配置**：每个项目独立的 Agent 和 Client 配置

### 5.2 全局配置（服务级别）

| 参数                         | 类型   | 默认值            | 说明                                           |
| ---------------------------- | ------ | ----------------- | ---------------------------------------------- |
| Client 监听地址              | 字符串 | `0.0.0.0:8080`    | Proxy Client 服务监听地址                       |
| Client 最大并发请求数        | 整数   | `100`             | Proxy Client 同时处理的最大请求数               |
| Client 轮询响应间隔（毫秒）  | 整数   | `50`              | Client 轮询响应的间隔时间                       |
| Agent 批量拉取数量           | 整数   | `20`              | Agent 每次从数据库拉取的请求数量                |
| Agent 轮询间隔（毫秒）       | 整数   | `50`              | Agent 拉取请求的间隔时间                       |
| Agent 配置检查间隔（毫秒）   | 整数   | `1000`            | Agent 检查配置更新的间隔时间（支持热更新）      |
| 配置加密密钥（可选）         | 字符串 | —                 | 用于加密配置敏感字段的密钥                     |
| 自动清理成功请求（小时）     | 整数   | `1`               | 成功请求的保留时间                             |
| 日志级别                     | 枚举   | `info`            | 日志输出级别（debug/info/warn/error）          |

### 5.3 项目配置 - Agent（B 网络）

| 参数                 | 类型       | 默认值                      | 说明                                   |
| -------------------- | ---------- | --------------------------- | -------------------------------------- |
| 目标服务白名单       | 字符串列表 | —                           | ✅ 必须，每行一个目标服务地址（不含路径） |
| 请求超时（秒）       | 整数       | `30`                        | Agent 发起请求的超时时间                |
| 最大 Body 大小（MB） | 整数       | `1`                         | 请求和响应的最大 Body 大小             |

**示例白名单配置**：
```
http://service-a:8080
http://service-b:9000
https://api.example.com
```

### 5.4 项目配置 - Client（A 网络）

| 参数            | 类型   | 默认值 | 说明                     |
| --------------- | ------ | ------ | ------------------------ |
| 响应超时（秒）  | 整数   | `60`   | Client 等待响应的超时时间 |

### 5.5 数据库连接配置（环境变量）

> ⚠️ **重要**：数据库配置通过**环境变量**管理，不再通过 Web UI 配置。

| 环境变量          | 说明                 | 默认值     |
| ----------------- | -------------------- | ---------- |
| `DB_HOST`         | 数据库主机地址       | `mysql`    |
| `DB_PORT`         | 数据库端口           | `3306`     |
| `DB_DATABASE`     | 数据库名称           | `tunna`    |
| `DB_USERNAME`     | 数据库用户名         | `tunna`    |
| `DB_PASSWORD`     | 数据库密码           | —          |
| `DB_TLS_ENABLED`  | 是否启用 TLS         | `false`    |
| `DB_POOL_SIZE`    | 数据库连接池大小     | `10`       |

配置方式：
- 使用 `.env` 文件（推荐）
- 通过 `docker-compose.yml` 环境变量
- 直接设置环境变量

---

## 6. 使用示例

### 6.1 创建项目

1. 登录 Web UI
2. 进入"项目管理"
3. 创建新项目（如"项目A"）
4. 配置项目的 Agent 和 Client 配置

### 6.2 发送请求

```bash
# 在 A 网络中发送请求
curl -H "X-Tunnel-Target: http://demo-server:9000" \
     -H "Content-Type: application/json" \
     -d '{"id": 123}' \
     http://proxy-client:8080/api/users

# Proxy Agent 在 B 网络中实际调用
# POST http://demo-server:9000/api/users
```

**请求流程说明**：
1. Client 接收请求，提取 `X-Tunnel-Target` header 的值（`http://demo-server:9000`）
2. Client 根据目标地址匹配项目的 `allowed_targets` 白名单，识别项目
3. Client 将请求写入数据库
4. Agent 从数据库拉取请求，验证目标地址在白名单内
5. Agent 发起真实 HTTP 调用（使用目标地址 + 请求路径）
6. Agent 将响应写入数据库
7. Client 轮询获取响应并返回给用户

### 6.3 多项目示例

假设有两个项目：

**项目A**：
- 白名单：`["http://service-a:8080", "http://service-b:9000"]`
- 响应超时：60秒

**项目B**：
- 白名单：`["http://service-c:8080"]`
- 响应超时：30秒

```bash
# 项目A的请求
curl -H "X-Tunnel-Target: http://service-a:8080" \
     http://proxy-client:8080/api/data

# 项目B的请求
curl -H "X-Tunnel-Target: http://service-c:8080" \
     http://proxy-client:8080/api/data
```

---

## 7. 非功能需求

| 类别         | 要求                                              |
| ------------ | ------------------------------------------------- |
| **性能**     | P95 延迟 ≤500ms，吞吐 ≥300 QPS                    |
| **可用性**   | 99.5%（依赖 MySQL 可用性）                        |
| **安全性**   | 无 SSRF 风险、项目隔离、最小权限原则              |
| **可观测性** | 支持日志、指标（QPS、延迟、错误率）、请求 ID 追踪 |
| **部署**     | 提供 Docker 镜像，支持 Docker Compose 和 Kubernetes |
| **运维**     | 配置热更新、审计日志、多项目管理                  |

---

## 8. 限制与不支持场景

- ❌ 不支持 WebSocket、gRPC、SSE、HTTP/2 等非请求-响应协议
- ❌ 不适合 >1000 QPS 或 <50ms 延迟场景
- ❌ 不支持大文件传输（>10MB，取决于配置的 Body 大小限制）
- ❌ 不提供用户认证/授权（由上游服务处理）
- ❌ 不支持请求/响应加密（已移除该功能）

---

## 9. 部署与运维

### 9.1 快速开始

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd Tunna
   ```

2. **配置环境变量**
   ```bash
   cp .env.example .env
   # 编辑 .env 文件，配置数据库连接等信息
   ```

3. **启动服务**
   ```bash
   docker compose up -d
   ```

4. **访问 Web UI**
   ```
   http://localhost:8081
   ```

### 9.2 MySQL 配置建议

  - `innodb_buffer_pool_size` ≥ 70% 内存
- `require_secure_transport = OFF`（Docker 环境，生产环境建议启用）
- 确保支持 `SKIP LOCKED`（MySQL 8.0+）

### 9.3 高可用部署

- **Proxy Agent**：部署 ≥2 实例实现高可用和负载均衡
- **Proxy Client**：根据负载部署多个实例
- **MySQL**：使用主从复制或集群模式

### 9.4 监控告警建议

  - 队列积压（pending 请求 > 100）
  - 响应超时率 > 5%
  - DB 连接失败
- 项目配置缺失或无效

---

## 10. 项目代码结构

### 10.1 目录结构

```
Tunna/
├── cmd/                          # 应用程序入口
│   ├── proxy-client/            # Proxy Client 服务入口
│   │   └── main.go
│   ├── proxy-agent/             # Proxy Agent 服务入口
│   │   └── main.go
│   └── web-ui/                  # Web UI 服务入口
│       └── main.go
│
├── internal/                     # 内部包（不对外暴露）
│   ├── agent/                   # Proxy Agent 核心逻辑
│   │   └── agent.go            # Agent 请求处理、批量拉取、HTTP 调用
│   ├── client/                  # Proxy Client 核心逻辑
│   │   └── client.go           # Client 请求接收、轮询响应
│   ├── api/                     # Web API 处理层
│   │   ├── router.go           # 路由定义
│   │   ├── handlers.go          # 请求处理器（全局配置、请求记录）
│   │   ├── projects.go         # 项目管理 API
│   │   ├── requests.go         # 请求记录查询 API
│   │   └── auth.go             # 认证中间件
│   ├── auth/                    # 认证模块
│   │   └── auth.go             # JWT 认证实现
│   ├── config/                  # 配置管理
│   │   └── manager.go          # 配置管理器（双缓冲缓存、热更新）
│   ├── db/                      # 数据库访问层
│   │   ├── connection.go       # 数据库连接管理
│   │   ├── models.go           # 数据模型定义
│   │   ├── config.go           # 全局配置 CRUD
│   │   ├── project.go          # 项目和项目配置 CRUD
│   │   ├── tunnel.go           # 隧道请求/响应 CRUD
│   │   ├── retry.go            # 超时请求重试逻辑
│   │   ├── cleanup.go          # 数据清理任务
│   │   └── user.go             # 用户管理
│   └── crypto/                  # 加密工具（配置加密，非请求加密）
│       ├── crypto.go
│       └── crypto_test.go
│
├── pkg/                          # 可复用的公共包
│   ├── tunnel/                  # 隧道协议实现
│   │   ├── message.go          # 消息结构定义
│   │   ├── serializer.go       # msgpack 序列化/反序列化
│   │   ├── http.go             # HTTP 与隧道消息转换
│   │   └── serializer_test.go
│   └── utils/                   # 工具函数
│       ├── env.go              # 环境变量读取工具
│       └── logger.go           # 日志工具
│
├── web/                          # 前端应用（React + TypeScript）
│   ├── src/
│   │   ├── api/                # API 客户端
│   │   │   └── client.ts      # API 接口定义和请求封装
│   │   ├── components/        # React 组件
│   │   │   ├── Login.tsx      # 登录页面
│   │   │   ├── Dashboard.tsx # 主面板
│   │   │   ├── GlobalConfig.tsx        # 全局配置管理
│   │   │   ├── ProjectManagement.tsx   # 项目管理
│   │   │   ├── AgentConfig.tsx         # Agent 配置（已废弃独立使用）
│   │   │   ├── ClientConfig.tsx        # Client 配置（已废弃独立使用）
│   │   │   └── RequestRecords.tsx      # 请求记录查询
│   │   ├── styles/            # 样式文件
│   │   │   └── tech-theme.css # 主题样式
│   │   ├── App.tsx            # 应用根组件
│   │   └── main.tsx           # 入口文件
│   ├── package.json
│   └── vite.config.ts         # Vite 构建配置
│
├── migrations/                  # 数据库迁移文件
│   ├── 000001_init_schema.up.sql      # 初始化数据库结构
│   ├── 000002_add_users.up.sql        # 添加用户表
│   ├── 000003_add_project_support.up.sql    # 添加项目支持
│   ├── 000004_add_project_config.up.sql     # 添加项目配置表
│   └── ...                     # 其他迁移文件（每个都有对应的 .down.sql）
│
├── docker/                      # Docker 构建文件
│   ├── Dockerfile.client       # Client 服务镜像
│   ├── Dockerfile.agent        # Agent 服务镜像
│   └── Dockerfile.web          # Web UI 服务镜像
│
├── demo/                        # 演示服务（用于测试）
│   ├── main.go                 # 演示 HTTP 服务
│   └── test-demo.sh            # 测试脚本
│
├── docker-compose.yml           # Docker Compose 配置
├── go.mod                       # Go 模块定义
├── init-env.sh                  # 环境变量初始化脚本
└── README.md                    # 项目文档
```

### 10.2 核心模块说明

#### 10.2.1 Proxy Client (`internal/client/`)
- **职责**：接收用户 HTTP 请求，写入数据库，轮询响应
- **关键功能**：
  - 通过 `X-Tunnel-Target` header 识别项目（匹配 `allowed_targets`）
  - 请求序列化并写入 `tunnel_requests` 表
  - 轮询 `tunnel_responses` 表获取响应
  - 并发控制（信号量机制）

#### 10.2.2 Proxy Agent (`internal/agent/`)
- **职责**：从数据库拉取请求，发起真实 HTTP 调用，写回响应
- **关键功能**：
  - 批量拉取待处理请求（使用 `SKIP LOCKED` 避免锁竞争）
  - 验证目标地址在白名单内
  - 发起 HTTP 请求并处理超时
  - 将响应写入 `tunnel_responses` 表
  - 配置热更新（独立 ticker 检查配置变更）

#### 10.2.3 配置管理 (`internal/config/`)
- **职责**：管理全局配置和项目配置，提供热更新能力
- **关键功能**：
  - 双缓冲配置缓存（零停机更新）
  - `target_hint -> project` 映射缓存
  - 后台定时刷新配置
  - 项目配置按需加载

#### 10.2.4 数据库层 (`internal/db/`)
- **职责**：封装所有数据库操作
- **关键模块**：
  - `connection.go`：数据库连接池管理
  - `models.go`：数据模型定义
  - `config.go`：全局配置 CRUD
  - `project.go`：项目和项目配置 CRUD
  - `tunnel.go`：请求/响应 CRUD（使用 `SKIP LOCKED`）
  - `retry.go`：超时请求重试
  - `cleanup.go`：自动清理任务

#### 10.2.5 API 层 (`internal/api/`)
- **职责**：提供 RESTful API 接口
- **关键模块**：
  - `router.go`：路由定义和中间件
  - `handlers.go`：全局配置、请求记录查询
  - `projects.go`：项目管理 CRUD、项目配置管理
  - `requests.go`：请求记录详情查询
  - `auth.go`：JWT 认证中间件

#### 10.2.6 前端 (`web/src/`)
- **职责**：提供可视化配置界面
- **关键组件**：
  - `Login.tsx`：用户登录
  - `Dashboard.tsx`：主面板（导航）
  - `GlobalConfig.tsx`：全局配置管理
  - `ProjectManagement.tsx`：项目管理（包含 Agent/Client 配置）
  - `RequestRecords.tsx`：请求记录查询和详情

### 10.3 数据流

1. **请求流程**：
   ```
   User → Client (handleRequest) → DB (CreateRequest) 
   → Agent (processBatch) → Agent (processRequest) 
   → Target Service → Agent (CreateResponse) 
   → Client (pollResponse) → User
   ```

2. **配置加载流程**：
   ```
   Manager (NewManager) → DB (LoadAllConfigs) 
   → Cache (Double Buffer) → Hot Reload (Background Ticker)
   ```

3. **项目识别流程**：
   ```
   Request (X-Tunnel-Target) → Client (GetProjectForTarget) 
   → Config Manager (Target Map Cache) → Project Name
   ```

### 10.4 关键设计模式

- **双缓冲模式**：配置缓存使用双缓冲，确保零停机更新
- **生产者-消费者模式**：Client 写入请求，Agent 消费请求
- **轮询模式**：Client 轮询响应，Agent 轮询待处理请求
- **策略模式**：不同项目使用不同的配置策略
- **仓储模式**：`internal/db` 封装所有数据访问逻辑

---

## 11. 技术栈

- **语言**：Go 1.21+
- **数据库**：MySQL 8.0+（需支持 `SKIP LOCKED`）
- **序列化**：msgpack（比 JSON 更小更快）
- **前端**：React + TypeScript + Ant Design
- **部署**：Docker + Docker Compose

---

## 12. 更新日志

### v2.0 (2025-12-03)

- ✨ **多项目支持**：支持创建多个项目，每个项目独立配置
- ✨ **配置热更新**：全局配置和项目配置支持热更新，无需重启服务
- ✨ **配置层级优化**：区分全局配置（服务级别）和项目配置
- 🔧 **数据库配置**：改为环境变量管理，提高安全性
- 🗑️ **移除加密功能**：移除请求/响应加密功能，简化系统架构
- 🚀 **性能优化**：双缓冲配置缓存、批量处理优化

### v1.1 (2025-12-02)

- 初始版本发布

---

## 13. 许可证

[待补充]

---

## 14. 贡献指南

[待补充]
