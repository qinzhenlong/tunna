#!/bin/bash

# Demo 服务测试脚本 - 项目A代理转发功能测试
# 说明：此脚本仅测试 HTTP 请求的代理转发功能，不测试配置接口
# 前提：
#   1. 项目A已创建并配置了 Agent 和 Client 配置
#   2. 全局配置已设置（服务级别配置：client_listen_address、client_max_concurrent_requests、
#      client_poll_interval_ms、agent_batch_size、agent_poll_interval_ms 等）

# 不使用 set -e，以便在失败时也能显示所有测试结果

echo "=========================================="
echo "Demo 服务代理转发功能测试 - 项目A"
echo "=========================================="

DEMO_URL="http://localhost:9002"
CLIENT_URL="http://localhost:8080"
PROJECT_NAME="项目A"

# 颜色输出
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo ""
echo -e "${BLUE}步骤 1: 检查 Demo 服务${NC}"
echo "----------------------------------------"

if curl -s ${DEMO_URL}/health | grep -q "ok"; then
    echo -e "${GREEN}✓ Demo 服务运行正常${NC}"
else
    echo -e "${RED}✗ Demo 服务未运行，请先启动${NC}"
    echo "运行: docker-compose -f docker-compose.demo.yml up -d"
    exit 1
fi

echo ""
echo -e "${BLUE}步骤 2: 直接访问 Demo 服务（验证服务正常）${NC}"
echo "----------------------------------------"

RESPONSE=$(curl -s ${DEMO_URL}/test)
if echo "$RESPONSE" | grep -q "Hello from"; then
    echo -e "${GREEN}✓ 直接访问成功${NC}"
    echo "响应: $(echo "$RESPONSE" | head -c 100)..."
else
    echo -e "${RED}✗ 直接访问失败${NC}"
    exit 1
fi

echo ""
echo -e "${BLUE}步骤 3: 检查全局配置（服务级别配置）${NC}"
echo "----------------------------------------"

# 检查全局配置是否存在
GLOBAL_CONFIG_EXISTS=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
    --default-character-set=utf8mb4 \
    -e "SELECT COUNT(*) FROM config_global WHERE id = 1;" 2>/dev/null | tail -1 | tr -d '[:space:]')

if [ "$GLOBAL_CONFIG_EXISTS" = "1" ]; then
    # 获取全局配置的服务级别配置
    CLIENT_LISTEN=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
        --default-character-set=utf8mb4 \
        -e "SELECT client_listen_address FROM config_global WHERE id = 1;" 2>/dev/null | tail -n +2 | tr -d '[:space:]')
    
    CLIENT_MAX_CONCURRENT=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
        --default-character-set=utf8mb4 \
        -e "SELECT client_max_concurrent_requests FROM config_global WHERE id = 1;" 2>/dev/null | tail -n +2 | tr -d '[:space:]')
    
    CLIENT_POLL_INTERVAL=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
        --default-character-set=utf8mb4 \
        -e "SELECT client_poll_interval_ms FROM config_global WHERE id = 1;" 2>/dev/null | tail -n +2 | tr -d '[:space:]')
    
    AGENT_BATCH_SIZE=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
        --default-character-set=utf8mb4 \
        -e "SELECT agent_batch_size FROM config_global WHERE id = 1;" 2>/dev/null | tail -n +2 | tr -d '[:space:]')
    
    AGENT_POLL_INTERVAL=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
        --default-character-set=utf8mb4 \
        -e "SELECT agent_poll_interval_ms FROM config_global WHERE id = 1;" 2>/dev/null | tail -n +2 | tr -d '[:space:]')
    
    echo -e "${GREEN}✓ 全局配置信息（服务级别配置）${NC}"
    echo "  Client 监听地址: ${CLIENT_LISTEN:-未设置}"
    echo "  Client 最大并发请求数: ${CLIENT_MAX_CONCURRENT:-未设置}"
    echo "  Client 轮询间隔: ${CLIENT_POLL_INTERVAL:-未设置}ms"
    echo "  Agent 批量拉取数量: ${AGENT_BATCH_SIZE:-未设置}"
    echo "  Agent 轮询间隔: ${AGENT_POLL_INTERVAL:-未设置}ms"
    echo ""
    echo "  说明: 这些配置是服务级别的，在全局配置中统一管理"
else
    echo -e "${YELLOW}⚠ 全局配置不存在，将使用默认值${NC}"
fi

echo ""
echo -e "${BLUE}步骤 4: 获取项目A的配置信息${NC}"
echo "----------------------------------------"

# 获取项目A的 ID（使用 UTF-8 编码）
PROJECT_ID=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
    --default-character-set=utf8mb4 \
    -e "SELECT id FROM projects WHERE name = '${PROJECT_NAME}';" 2>/dev/null | tail -n +2 | tr -d '[:space:]')

if [ -z "$PROJECT_ID" ] || [ "$PROJECT_ID" = "" ]; then
    echo -e "${RED}✗ 项目A不存在，请先在 Web UI 中创建项目A${NC}"
    exit 1
fi

# 固定使用 X-Tunnel-Target header
HEADER_NAME="X-Tunnel-Target"

# 获取项目A的 Agent 配置，查看 allowed_targets
AGENT_CONFIG=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
    --default-character-set=utf8mb4 \
    -e "SELECT allowed_targets FROM project_agent_config WHERE project_id = ${PROJECT_ID};" 2>/dev/null | tail -n +2)

if [ -z "$AGENT_CONFIG" ] || [ "$AGENT_CONFIG" = "NULL" ]; then
    echo -e "${RED}✗ 项目A的 Agent 配置不存在，请先在 Web UI 中配置项目A的 Agent 配置${NC}"
    exit 1
fi

# 从 allowed_targets 中提取第一个目标服务地址（不包含 path）
# allowed_targets 格式: ["http://localhost:9002"] 或 ["http://demo-server:9000"]
TARGET_URL=$(echo "$AGENT_CONFIG" | python3 -c "import sys, json; data=sys.stdin.read().strip(); targets=json.loads(data) if data else []; print(targets[0] if targets else '')" 2>/dev/null)

if [ -z "$TARGET_URL" ]; then
    echo -e "${RED}✗ 无法从项目A的配置中提取目标服务地址${NC}"
    exit 1
fi

# 获取项目A的 Client 配置
CLIENT_CONFIG_EXISTS=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
    --default-character-set=utf8mb4 \
    -e "SELECT COUNT(*) FROM project_client_config WHERE project_id = ${PROJECT_ID};" 2>/dev/null | tail -1 | tr -d '[:space:]')

if [ "$CLIENT_CONFIG_EXISTS" = "1" ]; then
    RESPONSE_TIMEOUT=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
        --default-character-set=utf8mb4 \
        -e "SELECT response_timeout FROM project_client_config WHERE project_id = ${PROJECT_ID};" 2>/dev/null | tail -n +2 | tr -d '[:space:]')
else
    RESPONSE_TIMEOUT="未设置（使用默认值）"
fi

echo -e "${GREEN}✓ 项目A配置信息（项目级别配置）${NC}"
echo "  项目ID: $PROJECT_ID"
echo "  项目名称: ${PROJECT_NAME}"
echo "  使用的 Header: ${HEADER_NAME}"
echo "  目标服务地址: ${TARGET_URL}"
echo "  目标服务白名单: ${AGENT_CONFIG}"
echo "  响应超时: ${RESPONSE_TIMEOUT}"
echo ""
echo "  说明: 项目配置只包含项目特定的设置，服务级别配置在全局配置中管理"

echo ""
echo -e "${BLUE}步骤 5: 通过 Tunna 代理发送 GET 请求（项目A）${NC}"
echo "----------------------------------------"
echo "使用 Header: ${HEADER_NAME}: ${TARGET_URL}"
echo "说明: header 的值是目标服务地址（不包含 path），用于指定目标服务"

RESPONSE=$(curl -s -w "\n%{http_code}" \
    -H "${HEADER_NAME}: ${TARGET_URL}" \
    "${CLIENT_URL}/test")

HTTP_CODE=$(echo "$RESPONSE" | tail -1)
BODY=$(echo "$RESPONSE" | sed '$d')

echo "HTTP 状态码: $HTTP_CODE"

if [ "$HTTP_CODE" = "200" ]; then
    echo -e "${GREEN}✓ GET 请求成功${NC}"
    echo "响应内容:"
    echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
else
    echo -e "${RED}✗ GET 请求失败，状态码: $HTTP_CODE${NC}"
    echo "响应: $BODY"
    echo -e "${YELLOW}提示: 请确保项目A已创建并配置了 Agent 和 Client 配置${NC}"
fi

echo ""
echo -e "${BLUE}步骤 6: 通过 Tunna 代理发送 POST 请求（项目A）${NC}"
echo "----------------------------------------"
echo "使用 Header: ${HEADER_NAME}: ${TARGET_URL}"
echo "说明: header 的值是目标服务地址（不包含 path），用于指定目标服务"

RESPONSE=$(curl -s -w "\n%{http_code}" \
    -X POST \
    -H "${HEADER_NAME}: ${TARGET_URL}" \
    -H "Content-Type: application/json" \
    -d '{"test": "data", "message": "Hello from Tunna Project A!"}' \
    "${CLIENT_URL}/api/data")

HTTP_CODE=$(echo "$RESPONSE" | tail -1)
BODY=$(echo "$RESPONSE" | sed '$d')

echo "HTTP 状态码: $HTTP_CODE"

if [ "$HTTP_CODE" = "200" ]; then
    echo -e "${GREEN}✓ POST 请求成功${NC}"
    echo "响应内容:"
    echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
else
    echo -e "${RED}✗ POST 请求失败，状态码: $HTTP_CODE${NC}"
    echo "响应: $BODY"
    echo -e "${YELLOW}提示: 请确保项目A已创建并配置了 Agent 和 Client 配置${NC}"
fi

echo ""
echo -e "${BLUE}步骤 7: 测试 CRUD 接口 - 获取用户列表${NC}"
echo "----------------------------------------"
echo "使用 Header: ${HEADER_NAME}: ${TARGET_URL}"

RESPONSE=$(curl -s -w "\n%{http_code}" \
    -H "${HEADER_NAME}: ${TARGET_URL}" \
    "${CLIENT_URL}/api/users")

HTTP_CODE=$(echo "$RESPONSE" | tail -1)
BODY=$(echo "$RESPONSE" | sed '$d')

echo "HTTP 状态码: $HTTP_CODE"

if [ "$HTTP_CODE" = "200" ]; then
    echo -e "${GREEN}✓ 获取用户列表成功${NC}"
    USER_COUNT=$(echo "$BODY" | python3 -c "import sys, json; data=json.load(sys.stdin); print(data.get('count', 0))" 2>/dev/null)
    echo "用户数量: $USER_COUNT"
    echo "响应内容（前200字符）:"
    echo "$BODY" | head -c 200
    echo "..."
else
    echo -e "${RED}✗ 获取用户列表失败，状态码: $HTTP_CODE${NC}"
    echo "响应: $BODY"
fi

echo ""
echo -e "${BLUE}步骤 8: 测试 CRUD 接口 - 创建用户${NC}"
echo "----------------------------------------"
echo "使用 Header: ${HEADER_NAME}: ${TARGET_URL}"

RESPONSE=$(curl -s -w "\n%{http_code}" \
    -X POST \
    -H "${HEADER_NAME}: ${TARGET_URL}" \
    -H "Content-Type: application/json" \
    -d '{"name": "测试用户", "email": "test@example.com", "age": 25}' \
    "${CLIENT_URL}/api/users")

HTTP_CODE=$(echo "$RESPONSE" | tail -1)
BODY=$(echo "$RESPONSE" | sed '$d')

echo "HTTP 状态码: $HTTP_CODE"

if [ "$HTTP_CODE" = "201" ]; then
    echo -e "${GREEN}✓ 创建用户成功${NC}"
    USER_ID=$(echo "$BODY" | python3 -c "import sys, json; data=json.load(sys.stdin); print(data.get('data', {}).get('id', ''))" 2>/dev/null)
    echo "创建的用户ID: $USER_ID"
    echo "响应内容:"
    echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
    # 保存用户ID供后续测试使用
    CREATED_USER_ID=$USER_ID
else
    echo -e "${RED}✗ 创建用户失败，状态码: $HTTP_CODE${NC}"
    echo "响应: $BODY"
    CREATED_USER_ID=""
fi

if [ -n "$CREATED_USER_ID" ]; then
    echo ""
    echo -e "${BLUE}步骤 9: 测试 CRUD 接口 - 获取单个用户${NC}"
    echo "----------------------------------------"
    echo "使用 Header: ${HEADER_NAME}: ${TARGET_URL}"
    echo "用户ID: $CREATED_USER_ID"

    RESPONSE=$(curl -s -w "\n%{http_code}" \
        -H "${HEADER_NAME}: ${TARGET_URL}" \
        "${CLIENT_URL}/api/users/${CREATED_USER_ID}")

    HTTP_CODE=$(echo "$RESPONSE" | tail -1)
    BODY=$(echo "$RESPONSE" | sed '$d')

    echo "HTTP 状态码: $HTTP_CODE"

    if [ "$HTTP_CODE" = "200" ]; then
        echo -e "${GREEN}✓ 获取单个用户成功${NC}"
        echo "响应内容:"
        echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
    else
        echo -e "${RED}✗ 获取单个用户失败，状态码: $HTTP_CODE${NC}"
        echo "响应: $BODY"
    fi

    echo ""
    echo -e "${BLUE}步骤 10: 测试 CRUD 接口 - 更新用户${NC}"
    echo "----------------------------------------"
    echo "使用 Header: ${HEADER_NAME}: ${TARGET_URL}"
    echo "用户ID: $CREATED_USER_ID"

    RESPONSE=$(curl -s -w "\n%{http_code}" \
        -X PUT \
        -H "${HEADER_NAME}: ${TARGET_URL}" \
        -H "Content-Type: application/json" \
        -d '{"name": "更新后的用户", "age": 30}' \
        "${CLIENT_URL}/api/users/${CREATED_USER_ID}")

    HTTP_CODE=$(echo "$RESPONSE" | tail -1)
    BODY=$(echo "$RESPONSE" | sed '$d')

    echo "HTTP 状态码: $HTTP_CODE"

    if [ "$HTTP_CODE" = "200" ]; then
        echo -e "${GREEN}✓ 更新用户成功${NC}"
        echo "响应内容:"
        echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
    else
        echo -e "${RED}✗ 更新用户失败，状态码: $HTTP_CODE${NC}"
        echo "响应: $BODY"
    fi

    echo ""
    echo -e "${BLUE}步骤 11: 测试 CRUD 接口 - 删除用户${NC}"
    echo "----------------------------------------"
    echo "使用 Header: ${HEADER_NAME}: ${TARGET_URL}"
    echo "用户ID: $CREATED_USER_ID"

    RESPONSE=$(curl -s -w "\n%{http_code}" \
        -X DELETE \
        -H "${HEADER_NAME}: ${TARGET_URL}" \
        "${CLIENT_URL}/api/users/${CREATED_USER_ID}")

    HTTP_CODE=$(echo "$RESPONSE" | tail -1)
    BODY=$(echo "$RESPONSE" | sed '$d')

    echo "HTTP 状态码: $HTTP_CODE"

    if [ "$HTTP_CODE" = "200" ]; then
        echo -e "${GREEN}✓ 删除用户成功${NC}"
        echo "响应内容:"
        echo "$BODY" | python3 -m json.tool 2>/dev/null || echo "$BODY"
    else
        echo -e "${RED}✗ 删除用户失败，状态码: $HTTP_CODE${NC}"
        echo "响应: $BODY"
    fi
fi

echo ""
echo -e "${BLUE}步骤 12: 检查数据库记录（项目A）${NC}"
echo "----------------------------------------"

REQUEST_COUNT=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
    --default-character-set=utf8mb4 \
    -e "SELECT COUNT(*) FROM tunnel_requests WHERE status='completed' AND project='${PROJECT_NAME}';" 2>/dev/null | tail -1 | tr -d '[:space:]')

RESPONSE_COUNT=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
    -e "SELECT COUNT(*) FROM tunnel_responses;" 2>/dev/null | tail -1 | tr -d '[:space:]')

echo "项目A已完成的请求数: $REQUEST_COUNT"
echo "响应记录数: $RESPONSE_COUNT"

# 验证 target_hint 是否正确存储
LATEST_TARGET_HINT=$(docker-compose exec -T mysql mysql -u tunna -ptunnapassword tunna \
    --default-character-set=utf8mb4 \
    -e "SELECT target_hint FROM tunnel_requests WHERE project='${PROJECT_NAME}' ORDER BY created_at DESC LIMIT 1;" 2>/dev/null | tail -n +2 | tr -d '[:space:]')

if [ -n "$LATEST_TARGET_HINT" ]; then
    echo "最新请求的 target_hint: ${LATEST_TARGET_HINT}"
    if [ "$LATEST_TARGET_HINT" = "$TARGET_URL" ]; then
        echo -e "${GREEN}✓ target_hint 存储正确${NC}"
    else
        echo -e "${YELLOW}⚠ target_hint 存储值 (${LATEST_TARGET_HINT}) 与预期 (${TARGET_URL}) 不一致${NC}"
    fi
fi

if [ "$REQUEST_COUNT" -gt 0 ] && [ "$RESPONSE_COUNT" -gt 0 ]; then
    echo -e "${GREEN}✓ 数据库记录正常${NC}"
else
    echo -e "${YELLOW}⚠ 数据库记录可能不完整${NC}"
fi

echo ""
echo -e "${BLUE}步骤 13: 压力测试 - 并发请求${NC}"
echo "----------------------------------------"
echo "使用 Header: ${HEADER_NAME}: ${TARGET_URL}"
echo "测试参数: 并发数=10, 总请求数=50"

CONCURRENT=10
TOTAL_REQUESTS=50
SUCCESS_COUNT=0
FAIL_COUNT=0

# 创建临时文件存储结果
RESULT_FILE=$(mktemp)
TIMING_FILE=$(mktemp)

echo "开始压力测试..."

# 并发发送请求的函数
send_request() {
    local req_num=$1
    START_TIME=$(date +%s.%N 2>/dev/null || date +%s)
    HTTP_CODE=$(curl -s -w "%{http_code}" -o /dev/null \
        -H "${HEADER_NAME}: ${TARGET_URL}" \
        "${CLIENT_URL}/test" 2>/dev/null)
    END_TIME=$(date +%s.%N 2>/dev/null || date +%s)
    
    # 计算耗时（兼容不同系统）
    if command -v bc >/dev/null 2>&1; then
        ELAPSED=$(echo "$END_TIME - $START_TIME" | bc 2>/dev/null || echo "0")
    else
        # 如果没有 bc，使用整数计算
        ELAPSED=$(echo "$END_TIME - $START_TIME" | awk '{printf "%.3f", $1 - $2}')
    fi
    
    echo "$HTTP_CODE $ELAPSED" >> "$RESULT_FILE"
}

# 并发发送请求
PIDS=()
for i in $(seq 1 $TOTAL_REQUESTS); do
    send_request $i &
    PIDS+=($!)
    
    # 控制并发数
    if [ $((i % CONCURRENT)) -eq 0 ]; then
        for pid in "${PIDS[@]}"; do
            wait $pid 2>/dev/null
        done
        PIDS=()
    fi
done

# 等待所有请求完成
for pid in "${PIDS[@]}"; do
    wait $pid 2>/dev/null
done

# 统计结果
TOTAL_TIME=0
MIN_TIME=999
MAX_TIME=0

while read -r line; do
    HTTP_CODE=$(echo "$line" | awk '{print $1}')
    ELAPSED=$(echo "$line" | awk '{print $2}')
    
    if [ "$HTTP_CODE" = "200" ]; then
        SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
        # 计算总时间和最值
        if command -v bc >/dev/null 2>&1; then
            TOTAL_TIME=$(echo "$TOTAL_TIME + $ELAPSED" | bc)
            MIN_TIME=$(echo "if ($ELAPSED < $MIN_TIME) $ELAPSED else $MIN_TIME" | bc)
            MAX_TIME=$(echo "if ($ELAPSED > $MAX_TIME) $ELAPSED else $MAX_TIME" | bc)
        else
            TOTAL_TIME=$(awk "BEGIN {printf \"%.3f\", $TOTAL_TIME + $ELAPSED}")
        fi
    else
        FAIL_COUNT=$((FAIL_COUNT + 1))
    fi
done < "$RESULT_FILE"

# 计算统计信息
if [ $SUCCESS_COUNT -gt 0 ]; then
    if command -v bc >/dev/null 2>&1; then
        AVG_TIME=$(echo "scale=3; $TOTAL_TIME / $SUCCESS_COUNT" | bc)
        if [ "$(echo "$TOTAL_TIME > 0" | bc)" -eq 1 ]; then
            QPS=$(echo "scale=2; $SUCCESS_COUNT / $TOTAL_TIME" | bc)
        else
            QPS=0
        fi
    else
        AVG_TIME=$(awk "BEGIN {printf \"%.3f\", $TOTAL_TIME / $SUCCESS_COUNT}")
        QPS=$(awk "BEGIN {printf \"%.2f\", $SUCCESS_COUNT / $TOTAL_TIME}")
    fi
else
    AVG_TIME=0
    QPS=0
fi

if command -v bc >/dev/null 2>&1; then
    SUCCESS_RATE=$(echo "scale=1; $SUCCESS_COUNT * 100 / $TOTAL_REQUESTS" | bc)
else
    SUCCESS_RATE=$(awk "BEGIN {printf \"%.1f\", $SUCCESS_COUNT * 100 / $TOTAL_REQUESTS}")
fi

echo "压力测试结果:"
echo "  总请求数: $TOTAL_REQUESTS"
echo "  成功请求: $SUCCESS_COUNT"
echo "  失败请求: $FAIL_COUNT"
echo "  成功率: ${SUCCESS_RATE}%"
if [ "$SUCCESS_COUNT" -gt 0 ]; then
    echo "  平均响应时间: ${AVG_TIME}秒"
    if command -v bc >/dev/null 2>&1 && [ "$(echo "$MIN_TIME < 999" | bc)" -eq 1 ]; then
        echo "  最小响应时间: ${MIN_TIME}秒"
        echo "  最大响应时间: ${MAX_TIME}秒"
    fi
    if [ "$(echo "$QPS > 0" 2>/dev/null || echo "0")" != "0" ]; then
        echo "  QPS (每秒请求数): ${QPS}"
    fi
fi

if [ "$SUCCESS_COUNT" -gt 0 ] && [ "$(echo "$SUCCESS_RATE >= 95" | bc 2>/dev/null || awk "BEGIN {exit ($SUCCESS_COUNT * 100 / $TOTAL_REQUESTS >= 95)}")" ]; then
    echo -e "${GREEN}✓ 压力测试通过（成功率 >= 95%）${NC}"
elif [ "$SUCCESS_COUNT" -gt 0 ]; then
    echo -e "${YELLOW}⚠ 压力测试警告（成功率 < 95%）${NC}"
else
    echo -e "${RED}✗ 压力测试失败（所有请求都失败）${NC}"
fi

# 清理临时文件
rm -f "$RESULT_FILE" "$TIMING_FILE"

echo ""
echo -e "${BLUE}步骤 14: 压力测试 - 慢接口（随机延迟 0-5 秒）${NC}"
echo "----------------------------------------"
echo "使用 Header: ${HEADER_NAME}: ${TARGET_URL}"
echo "测试参数: 并发数=10, 总请求数=30, 每个请求随机延迟 0-5 秒"

CONCURRENT=10
TOTAL_REQUESTS=30
SUCCESS_COUNT=0
FAIL_COUNT=0

# 创建临时文件存储结果
RESULT_FILE=$(mktemp)

echo "开始慢接口压力测试（随机延迟 0-5 秒）..."

# 并发发送请求的函数
send_slow_request() {
    local req_num=$1
    START_TIME=$(date +%s.%N 2>/dev/null || date +%s)
    HTTP_CODE=$(curl -s -w "%{http_code}" -o /dev/null --max-time 10 \
        -H "${HEADER_NAME}: ${TARGET_URL}" \
        "${CLIENT_URL}/api/slow" 2>/dev/null)
    END_TIME=$(date +%s.%N 2>/dev/null || date +%s)
    
    # 计算耗时（兼容不同系统）
    if command -v bc >/dev/null 2>&1; then
        ELAPSED=$(echo "$END_TIME - $START_TIME" | bc 2>/dev/null || echo "0")
    else
        # 如果没有 bc，使用整数计算
        ELAPSED=$(echo "$END_TIME - $START_TIME" | awk '{printf "%.3f", $1 - $2}')
    fi
    
    echo "$HTTP_CODE $ELAPSED" >> "$RESULT_FILE"
}

# 并发发送请求
PIDS=()
for i in $(seq 1 $TOTAL_REQUESTS); do
    send_slow_request $i &
    PIDS+=($!)
    
    # 控制并发数
    if [ $((i % CONCURRENT)) -eq 0 ]; then
        for pid in "${PIDS[@]}"; do
            wait $pid 2>/dev/null
        done
        PIDS=()
    fi
done

# 等待所有请求完成
for pid in "${PIDS[@]}"; do
    wait $pid 2>/dev/null
done

# 统计结果
TOTAL_TIME=0
MIN_TIME=999
MAX_TIME=0

while read -r line; do
    HTTP_CODE=$(echo "$line" | awk '{print $1}')
    ELAPSED=$(echo "$line" | awk '{print $2}')
    
    if [ "$HTTP_CODE" = "200" ]; then
        SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
        # 计算总时间和最值
        if command -v bc >/dev/null 2>&1; then
            TOTAL_TIME=$(echo "$TOTAL_TIME + $ELAPSED" | bc)
            MIN_TIME=$(echo "if ($ELAPSED < $MIN_TIME) $ELAPSED else $MIN_TIME" | bc)
            MAX_TIME=$(echo "if ($ELAPSED > $MAX_TIME) $ELAPSED else $MAX_TIME" | bc)
        else
            TOTAL_TIME=$(awk "BEGIN {printf \"%.3f\", $TOTAL_TIME + $ELAPSED}")
        fi
    else
        FAIL_COUNT=$((FAIL_COUNT + 1))
    fi
done < "$RESULT_FILE"

# 计算统计信息
if [ $SUCCESS_COUNT -gt 0 ]; then
    if command -v bc >/dev/null 2>&1; then
        AVG_TIME=$(echo "scale=3; $TOTAL_TIME / $SUCCESS_COUNT" | bc)
        if [ "$(echo "$TOTAL_TIME > 0" | bc)" -eq 1 ]; then
            QPS=$(echo "scale=2; $SUCCESS_COUNT / $TOTAL_TIME" | bc)
        else
            QPS=0
        fi
    else
        AVG_TIME=$(awk "BEGIN {printf \"%.3f\", $TOTAL_TIME / $SUCCESS_COUNT}")
        QPS=$(awk "BEGIN {printf \"%.2f\", $SUCCESS_COUNT / $TOTAL_TIME}")
    fi
else
    AVG_TIME=0
    QPS=0
fi

if command -v bc >/dev/null 2>&1; then
    SUCCESS_RATE=$(echo "scale=1; $SUCCESS_COUNT * 100 / $TOTAL_REQUESTS" | bc)
else
    SUCCESS_RATE=$(awk "BEGIN {printf \"%.1f\", $SUCCESS_COUNT * 100 / $TOTAL_REQUESTS}")
fi

echo "慢接口压力测试结果:"
echo "  总请求数: $TOTAL_REQUESTS"
echo "  成功请求: $SUCCESS_COUNT"
echo "  失败请求: $FAIL_COUNT"
echo "  成功率: ${SUCCESS_RATE}%"
if [ "$SUCCESS_COUNT" -gt 0 ]; then
    echo "  平均响应时间: ${AVG_TIME}秒"
    if command -v bc >/dev/null 2>&1 && [ "$(echo "$MIN_TIME < 999" | bc)" -eq 1 ]; then
        echo "  最小响应时间: ${MIN_TIME}秒"
        echo "  最大响应时间: ${MAX_TIME}秒"
    fi
    if [ "$(echo "$QPS > 0" 2>/dev/null || echo "0")" != "0" ]; then
        echo "  QPS (每秒请求数): ${QPS}"
    fi
    echo "  说明: 每个请求的延迟在 0-5 秒之间随机"
fi

if [ "$SUCCESS_COUNT" -gt 0 ] && [ "$(echo "$SUCCESS_RATE >= 95" | bc 2>/dev/null || awk "BEGIN {exit ($SUCCESS_COUNT * 100 / $TOTAL_REQUESTS >= 95)}")" ]; then
    echo -e "${GREEN}✓ 慢接口压力测试通过（成功率 >= 95%）${NC}"
elif [ "$SUCCESS_COUNT" -gt 0 ]; then
    echo -e "${YELLOW}⚠ 慢接口压力测试警告（成功率 < 95%）${NC}"
else
    echo -e "${RED}✗ 慢接口压力测试失败（所有请求都失败）${NC}"
fi

# 清理临时文件
rm -f "$RESULT_FILE"

echo ""
echo "=========================================="
echo -e "${GREEN}测试完成！${NC}"
echo "=========================================="

