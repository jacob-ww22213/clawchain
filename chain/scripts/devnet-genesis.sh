#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
DEVNET_DIR="${ROOT_DIR}/.localnet/node0"
CONFIG_DIR="${DEVNET_DIR}/config"
BASE_GENESIS="${ROOT_DIR}/networks/localnet/genesis.base.json"
AGENT_FRAGMENT="${ROOT_DIR}/networks/localnet/genesis.agent.json"
TARGET_GENESIS="${CONFIG_DIR}/genesis.json"

mkdir -p "${CONFIG_DIR}"

jq -s '.[0] * {app_state: (.[0].app_state * .[1])}' "${BASE_GENESIS}" "${AGENT_FRAGMENT}" > "${TARGET_GENESIS}"

echo "Wrote merged genesis to ${TARGET_GENESIS}"
