#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
PACKAGE_DIR="${ROOT_DIR}/build/public-testnet"
TARGET_ROOT="${1:-/opt/agentchain/public-testnet}"

mkdir -p "${TARGET_ROOT}"
cp -R "${PACKAGE_DIR}/." "${TARGET_ROOT}/"

echo "installed public testnet assets into ${TARGET_ROOT}"
echo "next:"
echo "  1. copy ${TARGET_ROOT}/env/public-testnet.env.example to /etc/agentchaind/public-testnet.env"
echo "  2. install ${TARGET_ROOT}/systemd/*.service and *.timer into /etc/systemd/system/"
echo "  3. install ${TARGET_ROOT}/nginx/agentchain-testnet.conf into /etc/nginx/conf.d/"
echo "  4. install ${TARGET_ROOT}/monitoring/*.yml into Prometheus config"
