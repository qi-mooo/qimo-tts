#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
BINARY_PATH="${REPO_DIR}/dist/tts-qimo/tts-qimo-linux-amd64"
UNIT_PATH="${REPO_DIR}/deploy/systemd/tts-qimo.service"
TARGET_DIR="/opt/tts-qimo"
REMOTE_BINARY="/usr/local/bin/tts-qimo"
REMOTE_UNIT="/etc/systemd/system/tts-qimo.service"

if [[ ! -x "${BINARY_PATH}" ]]; then
  echo "missing binary: ${BINARY_PATH}" >&2
  exit 1
fi

if [[ ! -f "${UNIT_PATH}" ]]; then
  echo "missing unit file: ${UNIT_PATH}" >&2
  exit 1
fi

hosts=("$@")
if [[ ${#hosts[@]} -eq 0 ]]; then
  hosts=(
    "64.118.140.14"
    "64.118.152.23"
    "64.118.144.118"
    "64.118.128.75"
  )
fi

for host in "${hosts[@]}"; do
  echo "deploying to ${host}"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "mkdir -p '${TARGET_DIR}'"
  scp -o BatchMode=yes -o StrictHostKeyChecking=accept-new "${BINARY_PATH}" "root@${host}:${REMOTE_BINARY}"
  scp -o BatchMode=yes -o StrictHostKeyChecking=accept-new "${UNIT_PATH}" "root@${host}:${REMOTE_UNIT}"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "chmod 755 '${REMOTE_BINARY}'"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "systemctl daemon-reload"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "systemctl enable --now tts-qimo.service"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "systemctl is-active tts-qimo.service"
done
