#!/bin/bash

# Tunna Docker Compose 部署脚本

set -e

echo "=========================================="
echo "Tunna Docker Compose 部署脚本"
echo "=========================================="

# 检查 Docker 是否运行
if ! docker info > /dev/null 2>&1; then
    echo "错误: Docker 未运行，请先启动 Docker"
    exit 1
fi

# 检查 Docker Compose 是否可用
if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
    echo "错误: Docker Compose 未安装"
    exit 1
fi

# 使用 docker compose 或 docker-compose
if docker compose version &> /dev/null; then
    COMPOSE_CMD="docker compose"
else
    COMPOSE_CMD="docker-compose"
fi

echo ""
echo "1. 停止现有容器（如果存在）..."
$COMPOSE_CMD down

echo ""
echo "2. 构建 Docker 镜像..."
$COMPOSE_CMD build

echo ""
echo "3. 启动所有服务..."
$COMPOSE_CMD up -d

echo ""
echo "4. 等待服务启动..."
sleep 10

echo ""
echo "5. 检查服务状态..."
$COMPOSE_CMD ps

echo ""
echo "=========================================="
echo "部署完成！"
echo "=========================================="
echo ""
echo "服务访问地址："
echo "  - Proxy Client:  http://localhost:8080"
echo "  - Web UI:        http://localhost:8081"
echo "  - MySQL:         localhost:3306"
echo ""
echo "查看日志："
echo "  $COMPOSE_CMD logs -f"
echo ""
echo "停止服务："
echo "  $COMPOSE_CMD down"
echo ""
echo "重启服务："
echo "  $COMPOSE_CMD restart"
echo ""

