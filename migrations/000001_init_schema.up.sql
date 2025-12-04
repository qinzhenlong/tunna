-- ============================================
-- Tunna 数据库初始化脚本
-- 版本: 2.0
-- 创建时间: 2025-12-03
-- ============================================

-- 创建 tunnel_requests 表（隧道请求表）
-- 注意：encrypted 字段已移除（加密功能已移除）
CREATE TABLE IF NOT EXISTS tunnel_requests (
    id VARCHAR(36) PRIMARY KEY COMMENT '请求 ID（UUID）',
    target_hint VARCHAR(255) NOT NULL COMMENT '目标服务地址（不含路径）',
    project VARCHAR(255) NOT NULL COMMENT '项目名称',
    method VARCHAR(10) NOT NULL COMMENT 'HTTP 方法',
    path VARCHAR(2048) NOT NULL COMMENT '请求路径',
    headers BLOB NOT NULL COMMENT '请求头（序列化）',
    body BLOB COMMENT '请求体',
    status ENUM('pending', 'processing', 'completed', 'failed') DEFAULT 'pending' COMMENT '请求状态',
    agent_id VARCHAR(36) COMMENT '处理该请求的 Agent ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_status_created (status, created_at),
    INDEX idx_target_hint (target_hint),
    INDEX idx_project (project)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='隧道请求表';

-- 创建 tunnel_responses 表（隧道响应表）
CREATE TABLE IF NOT EXISTS tunnel_responses (
    request_id VARCHAR(36) PRIMARY KEY COMMENT '请求 ID（外键）',
    status_code INT NOT NULL COMMENT 'HTTP 状态码',
    headers BLOB NOT NULL COMMENT '响应头（序列化）',
    body BLOB COMMENT '响应体',
    error_message TEXT COMMENT '错误信息',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    FOREIGN KEY (request_id) REFERENCES tunnel_requests(id) ON DELETE CASCADE,
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='隧道响应表';

-- 创建 users 表（用户表）
CREATE TABLE IF NOT EXISTS users (
    id INT PRIMARY KEY AUTO_INCREMENT COMMENT '用户 ID',
    username VARCHAR(255) NOT NULL UNIQUE COMMENT '用户名',
    password_hash VARCHAR(255) NOT NULL COMMENT '密码哈希（bcrypt）',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- 创建 projects 表（项目表）
CREATE TABLE IF NOT EXISTS projects (
    id INT PRIMARY KEY AUTO_INCREMENT COMMENT '项目 ID',
    name VARCHAR(255) NOT NULL UNIQUE COMMENT '项目名称',
    description TEXT COMMENT '项目描述',
    enabled BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='项目表';

-- 创建 config_global 表（全局配置表）
CREATE TABLE IF NOT EXISTS config_global (
    id INT PRIMARY KEY AUTO_INCREMENT COMMENT '配置 ID',
    cleanup_success_hours INT DEFAULT 1 COMMENT '自动清理成功请求（小时）',
    log_level VARCHAR(20) DEFAULT 'info' COMMENT '日志级别',
    client_listen_address VARCHAR(255) DEFAULT '0.0.0.0:8080' COMMENT 'Client 监听地址',
    client_max_concurrent_requests INT DEFAULT 100 COMMENT 'Client 最大并发请求数',
    client_poll_interval_ms INT DEFAULT 50 COMMENT 'Client 轮询响应间隔（毫秒）',
    agent_batch_size INT DEFAULT 20 COMMENT 'Agent 批量拉取数量',
    agent_poll_interval_ms INT DEFAULT 50 COMMENT 'Agent 轮询间隔（毫秒）',
    agent_config_check_interval_ms INT DEFAULT 1000 COMMENT 'Agent 配置检查间隔（毫秒）',
    config_encryption_key VARCHAR(255) NULL COMMENT '配置加密密钥（可选）',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='全局配置表';

-- 插入默认全局配置
INSERT INTO config_global (
    id,
    cleanup_success_hours,
    log_level,
    client_listen_address,
    client_max_concurrent_requests,
    client_poll_interval_ms,
    agent_batch_size,
    agent_poll_interval_ms,
    agent_config_check_interval_ms
) VALUES (
    1,
    1,
    'info',
    '0.0.0.0:8080',
    100,
    50,
    20,
    50,
    1000
) ON DUPLICATE KEY UPDATE id=id;

-- 创建 project_agent_config 表（项目 Agent 配置表）
-- 注意：encryption_enabled 和 encryption_key 字段已移除（加密功能已移除）
CREATE TABLE IF NOT EXISTS project_agent_config (
    id INT PRIMARY KEY AUTO_INCREMENT COMMENT '配置 ID',
    project_id INT NOT NULL UNIQUE COMMENT '项目 ID（外键）',
    allowed_targets JSON NOT NULL COMMENT '目标服务白名单（JSON 数组）',
    request_timeout INT DEFAULT 30 COMMENT '请求超时（秒）',
    max_body_size_mb INT DEFAULT 1 COMMENT '最大 Body 大小（MB）',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    INDEX idx_project_id (project_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='项目 Agent 配置表';

-- 创建 project_client_config 表（项目 Client 配置表）
CREATE TABLE IF NOT EXISTS project_client_config (
    id INT PRIMARY KEY AUTO_INCREMENT COMMENT '配置 ID',
    project_id INT NOT NULL UNIQUE COMMENT '项目 ID（外键）',
    response_timeout INT DEFAULT 60 COMMENT '响应超时（秒）',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    INDEX idx_project_id (project_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='项目 Client 配置表';

