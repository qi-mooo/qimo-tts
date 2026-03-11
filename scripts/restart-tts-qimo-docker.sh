#!/usr/bin/env bash
set -euo pipefail

echo "=========================================="
echo "TTS-QIMO Docker 重启脚本"
echo "=========================================="
echo ""

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${SCRIPT_DIR}"

echo "当前目录: ${SCRIPT_DIR}"
echo ""

echo "停止现有容器..."
docker compose down
echo ""

echo "删除旧镜像..."
docker rmi tts-qimo:latest 2>/dev/null || echo "旧镜像不存在，跳过"
echo ""

echo "构建新镜像..."
docker build -t tts-qimo:latest -f apps/tts-qimo/Dockerfile apps/tts-qimo/
echo ""

echo "启动服务..."
docker compose up -d
echo ""

echo "等待服务启动（5秒）..."
sleep 5
echo ""

docker compose ps
echo ""

docker logs --tail 20 tts-qimo
echo ""

echo "服务重启完成"
echo "访问地址: http://localhost:5111"
