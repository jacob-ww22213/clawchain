#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
MULTINET_DIR="${ROOT_DIR}/.multinet"

for i in 0 1 2; do
  PID_FILE="${MULTINET_DIR}/node${i}/agentchaind.pid"
  if [[ -f "${PID_FILE}" ]]; then
    PID="$(cat "${PID_FILE}")"
    if kill "${PID}" >/dev/null 2>&1; then
      echo "Stopped node${i} pid=${PID}"
    fi
    rm -f "${PID_FILE}"
  fi
done
