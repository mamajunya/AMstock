#!/usr/bin/env bash
# AMstock 游戏启动脚本 (Linux/macOS)

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
CYAN='\033[0;36m'
NC='\033[0m'

echo -e "${CYAN}=== AMstock 游戏启动脚本 ===${NC}"
echo ""

# 检查 Docker
echo -e "${YELLOW}检查 Docker...${NC}"
if ! docker info >/dev/null 2>&1; then
    echo -e "${RED}错误: Docker 未运行。请先启动 Docker。${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Docker 正在运行${NC}"
echo ""

# 启动数据库
echo -e "${YELLOW}启动数据库服务...${NC}"
docker-compose up -d
echo -e "${GREEN}✓ 数据库服务已启动${NC}"
echo ""

# 等待数据库就绪
echo -e "${YELLOW}等待数据库就绪...${NC}"
sleep 5

# 检查 Redis
echo -ne "${YELLOW}检查 Redis...${NC} "
if docker-compose exec -T redis redis-cli ping 2>/dev/null | grep -q "PONG"; then
    echo -e "${GREEN}✓ 就绪${NC}"
else
    echo -e "${YELLOW}⚠ 可能未就绪${NC}"
fi

# 检查 ClickHouse
echo -ne "${YELLOW}检查 ClickHouse...${NC} "
if curl -sf http://localhost:8123/ping >/dev/null 2>&1; then
    echo -e "${GREEN}✓ 就绪${NC}"
else
    echo -e "${YELLOW}⚠ 可能未就绪${NC}"
fi

# 检查 Qdrant
echo -ne "${YELLOW}检查 Qdrant...${NC} "
if curl -sf http://localhost:6333/health >/dev/null 2>&1; then
    echo -e "${GREEN}✓ 就绪${NC}"
else
    echo -e "${YELLOW}⚠ 可能未就绪${NC}"
fi

echo ""
echo -e "${CYAN}=== 数据库服务状态 ===${NC}"
docker-compose ps
echo ""

echo -e "${CYAN}=== 服务访问地址 ===${NC}"
echo "Redis:       localhost:6379"
echo "ClickHouse:  http://localhost:8123"
echo "Qdrant:      http://localhost:6333"
echo ""

# 询问是否启动 Rust 服务
read -rp "$(echo -e ${YELLOW}是否启动 Rust gRPC 服务器? [y/N] ${NC})" start_rust
if [[ "$start_rust" =~ ^[yY]$ ]]; then
    echo -e "${YELLOW}启动 Rust 服务器...${NC}"
    echo -e "${YELLOW}注意: 需要先安装 protoc 编译器${NC}"
    echo ""
    cargo run --bin server
fi

echo ""
echo -e "${GREEN}=== 启动完成 ===${NC}"
echo "使用 'docker-compose logs -f' 查看日志"
echo "使用 './stop.sh' 停止服务"
echo ""
