#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/build/public-testnet"

rm -rf "${OUT_DIR}"
mkdir -p "${OUT_DIR}"

cp "${ROOT_DIR}/networks/public-testnet/chain.json" "${OUT_DIR}/chain.json"
cp "${ROOT_DIR}/networks/localnet/genesis.base.json" "${OUT_DIR}/genesis.base.json"
cp -R "${ROOT_DIR}/explorer" "${OUT_DIR}/explorer"
cp -R "${ROOT_DIR}/networks/public-testnet/env" "${OUT_DIR}/env"
cp -R "${ROOT_DIR}/networks/public-testnet/logrotate" "${OUT_DIR}/logrotate"
cp -R "${ROOT_DIR}/networks/public-testnet/monitoring" "${OUT_DIR}/monitoring"
cp -R "${ROOT_DIR}/networks/public-testnet/nginx" "${OUT_DIR}/nginx"
cp -R "${ROOT_DIR}/networks/public-testnet/scripts" "${OUT_DIR}/scripts"
cp -R "${ROOT_DIR}/networks/public-testnet/systemd" "${OUT_DIR}/systemd"
cp "${ROOT_DIR}/networks/public-testnet/README.md" "${OUT_DIR}/README.md"

(
  cd "${OUT_DIR}"
  find . -type f | sort | xargs shasum -a 256 > SHA256SUMS
)

echo "Packed public testnet release assets to ${OUT_DIR}"
