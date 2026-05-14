#!/bin/bash

set -euo pipefail

BINARY_NAME="lazyssh"
OUTPUT_DIR="./bin"
DEPLOY_DIR="$HOME/Desktop/MeePwn/tools"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[0;33m'
NC='\033[0m'

GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

echo "🚀 开始部署 ${BINARY_NAME} (${GIT_COMMIT})"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Build
echo -e "\n🔨 ${BLUE}构建发布版本...${NC}"
make build

# Deploy
echo -e "\n📦 ${BLUE}复制二进制文件到工具目录...${NC}"
if [ ! -d "${DEPLOY_DIR}" ]; then
    echo -e "${YELLOW}目标目录 ${DEPLOY_DIR} 不存在，已创建${NC}"
    mkdir -p "${DEPLOY_DIR}"
fi
cp "${OUTPUT_DIR}/${BINARY_NAME}" "${DEPLOY_DIR}/"
chmod +x "${DEPLOY_DIR}/${BINARY_NAME}"

echo -e "\n✨ ${GREEN}部署完成！${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
