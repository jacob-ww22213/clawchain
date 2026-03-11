#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
"${ROOT_DIR}/networks/public-testnet/scripts/validate-node.sh" "${1:-http://127.0.0.1:8545}"
