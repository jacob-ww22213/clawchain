#!/usr/bin/env bash
set -euo pipefail

: "${CHAIN_HOME:?CHAIN_HOME must be set}"
: "${CHAIN_BACKUP_DIR:?CHAIN_BACKUP_DIR must be set}"
: "${CHAIN_RETENTION_DAYS:=14}"

timestamp="$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "${CHAIN_BACKUP_DIR}"

archive="${CHAIN_BACKUP_DIR}/agentchaind-${timestamp}.tar.gz"
tar -C "$(dirname "${CHAIN_HOME}")" -czf "${archive}" "$(basename "${CHAIN_HOME}")"

find "${CHAIN_BACKUP_DIR}" -type f -name 'agentchaind-*.tar.gz' -mtime +"${CHAIN_RETENTION_DAYS}" -delete

echo "created backup ${archive}"
