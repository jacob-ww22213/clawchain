#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BINARY="${ROOT_DIR}/build/agentchaind"
DEVNET_DIR="${ROOT_DIR}/.localnet/node0"

if [[ ! -x "${BINARY}" ]]; then
  echo "Missing binary: ${BINARY}"
  echo "Build agentchaind first after installing Go and chain dependencies."
  exit 1
fi

if [[ ! -d "${DEVNET_DIR}" ]]; then
  echo "Missing devnet directory: ${DEVNET_DIR}"
  echo "Run ./scripts/devnet-init.sh first."
  exit 1
fi

if [[ ! -f "${DEVNET_DIR}/config/genesis.json" ]]; then
  echo "Missing merged genesis."
  echo "Run ./scripts/devnet-init.sh first."
  exit 1
fi

echo "Starting agentchaind local validator from ${DEVNET_DIR}"
"${BINARY}" start --home "${DEVNET_DIR}"
