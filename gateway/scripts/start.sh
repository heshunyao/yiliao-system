#!/bin/bash

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}🚀 Starting API Gateway...${NC}"

# 检查依赖
echo -e "${YELLOW}Checking dependencies...${NC}"

# 检查Go
if ! command -v go &> /dev/null; then
    echo -e "${RED}Go is not installed${NC}"
    exit 1
fi

# 检查Consul
if ! command -v consul &> /dev/null; then
    echo -e "${YELLOW}Consul is not installed, but gateway can still run without it${NC}"
fi

# 下载依赖
echo -e "${YELLOW}Downloading dependencies...${NC}"
go mod download

# 运行
echo -e "${GREEN}Running gateway on http://localhost:8080${NC}"
go run cmd/main.go