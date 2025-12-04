#!/bin/bash

# Tunna 环境变量初始化脚本

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

echo "=========================================="
echo "Tunna 环境变量初始化"
echo "=========================================="
echo ""

# 检查 .env 文件是否已存在
if [ -f ".env" ]; then
    echo "⚠️  警告: .env 文件已存在"
    read -p "是否要覆盖现有文件? (y/N): " -n 1 -r
    echo ""
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "已取消操作"
        exit 0
    fi
    echo ""
fi

# 从 .env.example 创建 .env
if [ -f ".env.example" ]; then
    cp .env.example .env
    echo "✅ 已从 .env.example 创建 .env 文件"
else
    echo "⚠️  警告: .env.example 文件不存在，正在创建..."
    cat > .env.example << 'ENVEXAMPLE'
# ============================================
# Tunna 服务环境变量配置模板
# ============================================
# 复制此文件为 .env 并根据实际情况修改配置值
# cp .env.example .env

# ============================================
# 数据库配置（所有服务共用）
# ============================================
DB_HOST=localhost
DB_PORT=3306
DB_DATABASE=tunna
DB_USERNAME=root
DB_PASSWORD=
DB_TLS_ENABLED=false
DB_POOL_SIZE=10

# ============================================
# Proxy Client 服务配置
# ============================================
# Client 监听地址（服务级别配置，可通过全局配置覆盖）
CLIENT_LISTEN_ADDRESS=0.0.0.0:8080

# Client 最大并发请求数（服务级别配置，可通过全局配置覆盖）
CLIENT_MAX_CONCURRENT_REQUESTS=100

# ============================================
# Proxy Agent 服务配置
# ============================================
# Agent 配置通过全局配置管理，无需在此设置

# ============================================
# Web UI 服务配置
# ============================================
PORT=8081

# ============================================
# 日志配置（所有服务共用）
# ============================================
# 日志级别：debug/info/warn/error
LOG_LEVEL=info

# ============================================
# 安全配置（生产环境必须设置）
# ============================================
# JWT 密钥（用于生成和验证认证令牌）
# 生产环境必须设置，建议使用至少 32 字符的随机字符串
JWT_SECRET=

# 配置加密密钥（用于加密配置敏感字段）
# 生产环境必须设置，建议使用至少 32 字符的随机字符串
CONFIG_ENCRYPTION_KEY=
ENVEXAMPLE
    cp .env.example .env
    echo "✅ 已创建 .env.example 和 .env 文件"
fi

echo ""
echo "=========================================="
echo "下一步操作："
echo "=========================================="
echo "1. 编辑 .env 文件，根据实际情况修改配置："
echo "   vim .env"
echo "   或"
echo "   nano .env"
echo ""
echo "2. 启动服务："
echo "   docker-compose up -d"
echo ""
echo "3. 查看服务状态："
echo "   docker-compose ps"
echo ""
echo "=========================================="
echo "配置说明请参考: ENV-CONFIG.md"
echo "=========================================="

