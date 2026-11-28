#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
BINARY_PATH="${REPO_DIR}/dist/tts-proxy/tts-proxy-linux-amd64"
CONFIG_PATH="${REPO_DIR}/dist/tts-proxy/config.json"
UNIT_PATH="${REPO_DIR}/deploy/systemd/tts-proxy.service"
TARGET_DIR="/opt/tts-proxy"
REMOTE_BINARY="/usr/local/bin/tts-proxy"
REMOTE_STAGING="${REMOTE_BINARY}.new"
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

BINARY_SHA256="$(sha256sum "${BINARY_PATH}" | cut -d' ' -f1)"

hosts=("$@")
if [[ ${#hosts[@]} -eq 0 ]]; then
  echo "usage: $0 <host> [host ...]" >&2
  exit 1
fi

for host in "${hosts[@]}"; do
  echo "deploying proxy to ${host}"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "mkdir -p '${TARGET_DIR}'"
  scp -o BatchMode=yes -o StrictHostKeyChecking=accept-new "${BINARY_PATH}" "root@${host}:${REMOTE_STAGING}"
  # Existing hosts can have local backends, cache credentials, or a non-default
  # listen port. Keep those settings; initialize only a missing config file.
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "test -f '${REMOTE_CONFIG}'" || scp -o BatchMode=yes -o StrictHostKeyChecking=accept-new "${CONFIG_PATH}" "root@${host}:${REMOTE_CONFIG}"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" "test -f '${REMOTE_UNIT}'" || scp -o BatchMode=yes -o StrictHostKeyChecking=accept-new "${UNIT_PATH}" "root@${host}:${REMOTE_UNIT}"
  ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new "root@${host}" \
    bash -s -- "${REMOTE_STAGING}" "${REMOTE_BINARY}" "${BINARY_SHA256}" <<'REMOTE'
set -euo pipefail
staging="$1"
binary="$2"
backup=""
printf '%s  %s\n' "$3" "$staging" | sha256sum -c -
chmod 755 "$staging"
"$staging" --help >/dev/null 2>&1
if [[ -f "$binary" ]]; then
  backup="${binary}.previous-$(date -u +%Y%m%dT%H%M%SZ)"
  cp -p "$binary" "$backup"
fi
# Both files are in the same directory: rename replaces the running inode safely.
mv -f "$staging" "$binary"
chmod 755 "$binary"
systemctl daemon-reload
systemctl enable tts-proxy.service
service_started() {
  systemctl restart tts-proxy.service || return 1
  # A Type=simple unit can briefly be active before startup validation fails.
  sleep 2
  systemctl is-active --quiet tts-proxy.service &&
    [[ "$(systemctl show -p NRestarts --value tts-proxy.service)" == "0" ]]
}
if service_started; then
  systemctl is-active tts-proxy.service
else
  if [[ -n "$backup" ]]; then
    cp -p "$backup" "${binary}.rollback"
    mv -f "${binary}.rollback" "$binary"
    chmod 755 "$binary"
    systemctl restart tts-proxy.service
    echo "New service failed; previous binary restored." >&2
  fi
  exit 1
fi
REMOTE
done
