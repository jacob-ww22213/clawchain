#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
DEVNET_DIR="${ROOT_DIR}/.localnet"

rm -rf "${DEVNET_DIR}"
echo "Removed ${DEVNET_DIR}"
