#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
APP_DIR="${REPO_DIR}/apps/tts-qimo"
DIST_DIR="${REPO_DIR}/dist/tts-qimo"

mkdir -p "${DIST_DIR}"

cd "${APP_DIR}"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "${DIST_DIR}/tts-qimo-linux-amd64" .

cp "${REPO_DIR}/deploy/systemd/tts-qimo.service" "${DIST_DIR}/tts-qimo.service"
