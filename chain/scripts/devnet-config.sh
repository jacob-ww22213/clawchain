#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
DEVNET_DIR="${ROOT_DIR}/.localnet/node0"
CONFIG_DIR="${DEVNET_DIR}/config"

mkdir -p "${CONFIG_DIR}"

cp "${ROOT_DIR}/networks/localnet/templates/config.toml" "${CONFIG_DIR}/config.toml"
cp "${ROOT_DIR}/networks/localnet/templates/app.toml" "${CONFIG_DIR}/app.toml"
cp "${ROOT_DIR}/networks/localnet/templates/client.toml" "${CONFIG_DIR}/client.toml"

echo "Wrote config templates to ${CONFIG_DIR}"
