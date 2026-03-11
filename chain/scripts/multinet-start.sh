#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BINARY="${ROOT_DIR}/build/agentchaind"
MULTINET_DIR="${ROOT_DIR}/.multinet"

if [[ ! -x "${BINARY}" ]]; then
  echo "Missing binary: ${BINARY}"
  echo "Run ./scripts/devnet-build.sh first."
  exit 1
fi

if [[ ! -d "${MULTINET_DIR}" ]]; then
  echo "Missing multinet dir: ${MULTINET_DIR}"
  echo "Run ./scripts/multinet-init.sh first."
  exit 1
fi

for i in 0 1 2; do
  HOME_DIR="${MULTINET_DIR}/node${i}"
  LOG_FILE="${HOME_DIR}/agentchaind.log"
  PID_FILE="${HOME_DIR}/agentchaind.pid"

  "${BINARY}" start --home "${HOME_DIR}" > "${LOG_FILE}" 2>&1 &
  echo $! > "${PID_FILE}"
  echo "Started node${i} pid=$(cat "${PID_FILE}") log=${LOG_FILE}"
done
