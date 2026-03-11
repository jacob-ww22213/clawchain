#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

echo "AgentChain local devnet plan"
echo "root: ${ROOT_DIR}"
echo
echo "Files:"
echo "- ${ROOT_DIR}/networks/localnet/chain.json"
echo "- ${ROOT_DIR}/networks/localnet/genesis.base.json"
echo "- ${ROOT_DIR}/networks/localnet/genesis.agent.json"
echo "- ${ROOT_DIR}/networks/localnet/accounts.json"
echo "- ${ROOT_DIR}/networks/localnet/templates/config.toml"
echo "- ${ROOT_DIR}/networks/localnet/templates/app.toml"
echo "- ${ROOT_DIR}/networks/localnet/templates/client.toml"
echo
echo "Commands:"
echo "1. ./scripts/devnet-init.sh"
echo "2. ./scripts/devnet-build.sh"
echo "3. ./scripts/devnet-start.sh"
