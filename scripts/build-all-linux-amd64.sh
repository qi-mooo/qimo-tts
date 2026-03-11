#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

"${SCRIPT_DIR}/build-tts-qimo-linux-amd64.sh"
"${SCRIPT_DIR}/build-tts-proxy-linux-amd64.sh"

echo "build artifacts ready in dist/"
