#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BUILD_DIR="${ROOT_DIR}/build"

mkdir -p "${BUILD_DIR}"

if ! command -v go >/dev/null 2>&1; then
  echo "Go is not installed."
  echo "Install Go 1.22+ and Cosmos/EVM dependencies before building agentchaind."
  exit 1
fi

cd "${ROOT_DIR}"
go build -o "${BUILD_DIR}/agentchaind" ./cmd/agentchaind
echo "Built ${BUILD_DIR}/agentchaind"
