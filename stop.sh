#!/usr/bin/env bash
# AMstock 游戏停止脚本 (Linux/macOS)

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
CYAN='\033[0;36m'
NC='\033[0m'

echo -e "${CYAN}=== AMstock 游戏停止脚本 ===${NC}"
echo ""

echo -e "${YELLOW}停止所有服务...${NC}"
docker-compose down

echo -e "${GREEN}✓ 所有服务已停止${NC}"
echo ""

read -rp "$(echo -e ${RED}是否删除数据卷? 这将删除所有数据库数据! [y/N] ${NC})" delete_volumes
if [[ "$delete_volumes" =~ ^[yY]$ ]]; then
    echo -e "${YELLOW}删除数据卷...${NC}"
    docker-compose down -v
    echo -e "${GREEN}✓ 数据卷已删除${NC}"
fi

echo ""
echo -e "${GREEN}=== 停止完成 ===${NC}"
