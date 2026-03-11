#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
DEVNET_DIR="${ROOT_DIR}/.localnet/node0"
CONFIG_DIR="${DEVNET_DIR}/config"

mkdir -p "${CONFIG_DIR}"

cp "${ROOT_DIR}/networks/localnet/chain.json" "${DEVNET_DIR}/chain.json"
cp "${ROOT_DIR}/networks/localnet/accounts.json" "${DEVNET_DIR}/accounts.json"
"${ROOT_DIR}/scripts/devnet-config.sh"
"${ROOT_DIR}/scripts/devnet-genesis.sh"

echo "Initialized AgentChain localnet scaffold at ${DEVNET_DIR}"
echo "Next:"
echo "1. Build agentchaind with ./scripts/devnet-build.sh"
echo "2. Run ./scripts/devnet-start.sh"
