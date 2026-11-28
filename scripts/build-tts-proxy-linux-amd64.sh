#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
APP_DIR="${REPO_DIR}/apps/tts-proxy"
DIST_DIR="${REPO_DIR}/dist/tts-proxy"

mkdir -p "${DIST_DIR}"

if command -v npm >/dev/null 2>&1; then
  (cd "${APP_DIR}/web" && npm ci && npm run build)
else
  echo "npm 不可用，使用仓库中已构建的 Web 页面。"
fi

cd "${APP_DIR}"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "${DIST_DIR}/tts-proxy-linux-amd64" .

cp "${APP_DIR}/config.json" "${DIST_DIR}/config.json"
cp "${REPO_DIR}/deploy/systemd/tts-proxy.service" "${DIST_DIR}/tts-proxy.service"
