#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
BINARY_PATH="${REPO_DIR}/dist/tts-proxy/tts-proxy-linux-amd64"
CONFIG_PATH="${REPO_DIR}/dist/tts-proxy/config.json"
UNIT_PATH="${REPO_DIR}/deploy/systemd/tts-proxy.service"
TARGET_DIR="/opt/tts-proxy"
REMOTE_BINARY="/usr/local/bin/tts-proxy"
REMOTE_CONFIG="${TARGET_DIR}/config.json"
REMOTE_UNIT="/etc/systemd/system/tts-proxy.service"

if [[ ! -x "${BINARY_PATH}" ]]; then
  echo "missing binary: ${BINARY_PATH}" >&2
  exit 1
fi

if [[ ! -f "${CONFIG_PATH}" ]]; then
  echo "missing config: ${CONFIG_PATH}" >&2
  exit 1
fi

if [[ ! -f "${UNIT_PATH}" ]]; then
  echo "missing unit file: ${UNIT_PATH}" >&2
  exit 1
fi

hosts=("$@")
if [[ ${#hosts[@]} -eq 0 ]]; then
  echo "usage: $0 <host> [host ...]" >&2
  exit 1
fi

for host in "${hosts[@]}"; do
  echo "deploying proxy to ${host}"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "mkdir -p '${TARGET_DIR}'"
  scp -o BatchMode=yes -o StrictHostKeyChecking=accept-new "${BINARY_PATH}" "root@${host}:${REMOTE_BINARY}"
  scp -o BatchMode=yes -o StrictHostKeyChecking=accept-new "${CONFIG_PATH}" "root@${host}:${REMOTE_CONFIG}"
  scp -o BatchMode=yes -o StrictHostKeyChecking=accept-new "${UNIT_PATH}" "root@${host}:${REMOTE_UNIT}"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "chmod 755 '${REMOTE_BINARY}'"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "systemctl daemon-reload"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "systemctl enable --now tts-proxy.service"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "systemctl is-active tts-proxy.service"
done
