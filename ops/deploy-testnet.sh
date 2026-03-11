#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

# ── Configuration ─────────────────────────────────────────────────
DEPLOY_HOST="${DEPLOY_HOST:-}"
DEPLOY_USER="${DEPLOY_USER:-root}"
DEPLOY_DIR="${DEPLOY_DIR:-/opt/agentchain}"
SSH_KEY="${SSH_KEY:-}"
COMPOSE_PROFILES="${COMPOSE_PROFILES:-}"

usage() {
  cat <<EOF
Usage: deploy-testnet.sh [OPTIONS]

Deploy AgentChain public testnet via Docker Compose.

Options:
  --host HOST       Target host (required for remote deploy)
  --user USER       SSH user (default: root)
  --dir DIR         Remote install directory (default: /opt/agentchain)
  --key PATH        SSH key path
  --local           Deploy locally (no SSH)
  --with-mining     Enable mining profile
  --with-monitoring Enable monitoring profile (Prometheus)
  -h, --help        Show this help

Environment:
  DEPLOY_HOST       Same as --host
  DEPLOY_USER       Same as --user
  DEPLOY_DIR        Same as --dir
  SSH_KEY           Same as --key

Examples:
  # Local deployment
  ./ops/deploy-testnet.sh --local

  # Remote deployment
  ./ops/deploy-testnet.sh --host testnet.agentchain.network --key ~/.ssh/id_rsa

  # With mining and monitoring
  ./ops/deploy-testnet.sh --local --with-mining --with-monitoring
EOF
  exit 0
}

LOCAL_MODE=false
WITH_MINING=false
WITH_MONITORING=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --host) DEPLOY_HOST="$2"; shift 2 ;;
    --user) DEPLOY_USER="$2"; shift 2 ;;
    --dir) DEPLOY_DIR="$2"; shift 2 ;;
    --key) SSH_KEY="$2"; shift 2 ;;
    --local) LOCAL_MODE=true; shift ;;
    --with-mining) WITH_MINING=true; shift ;;
    --with-monitoring) WITH_MONITORING=true; shift ;;
    -h|--help) usage ;;
    *) echo "Unknown option: $1"; exit 1 ;;
  esac
done

# Build profiles list
PROFILES=""
if [ "$WITH_MINING" = true ]; then
  PROFILES="$PROFILES --profile mining"
fi
if [ "$WITH_MONITORING" = true ]; then
  PROFILES="$PROFILES --profile monitoring"
fi

log() { echo "[deploy] $*"; }

# ── Local Deploy ──────────────────────────────────────────────────
if [ "$LOCAL_MODE" = true ]; then
  log "Deploying locally with docker compose..."
  cd "$ROOT_DIR"

  log "Building images..."
  docker compose build

  log "Starting services... $PROFILES"
  # shellcheck disable=SC2086
  docker compose $PROFILES up -d

  log "Waiting for services to be healthy..."
  sleep 5

  log "Checking health endpoints..."
  curl -sf http://127.0.0.1:8545/health && log "  Node: OK" || log "  Node: FAILED"
  curl -sf http://127.0.0.1:8080/health && log "  Faucet: OK" || log "  Faucet: FAILED"
  curl -sf http://127.0.0.1:3001/health && log "  Explorer API: OK" || log "  Explorer API: FAILED"

  log "Local deployment complete."
  log "  Chain RPC:     http://127.0.0.1:8545"
  log "  Explorer:      http://127.0.0.1:8545/explorer/"
  log "  Explorer API:  http://127.0.0.1:3001"
  log "  Faucet:        http://127.0.0.1:8080"
  if [ "$WITH_MONITORING" = true ]; then
    log "  Prometheus:    http://127.0.0.1:9090"
  fi
  exit 0
fi

# ── Remote Deploy ─────────────────────────────────────────────────
if [ -z "$DEPLOY_HOST" ]; then
  echo "Error: --host is required for remote deploy (or use --local)"
  exit 1
fi

SSH_OPTS="-o StrictHostKeyChecking=no -o ConnectTimeout=10"
if [ -n "$SSH_KEY" ]; then
  SSH_OPTS="$SSH_OPTS -i $SSH_KEY"
fi

remote() {
  # shellcheck disable=SC2086
  ssh $SSH_OPTS "$DEPLOY_USER@$DEPLOY_HOST" "$@"
}

remote_cp() {
  # shellcheck disable=SC2086
  scp $SSH_OPTS -r "$@"
}

log "Deploying to $DEPLOY_USER@$DEPLOY_HOST:$DEPLOY_DIR ..."

log "Ensuring remote directory..."
remote "mkdir -p $DEPLOY_DIR"

log "Syncing project files..."
cd "$ROOT_DIR"

tar czf /tmp/agentchain-deploy.tar.gz \
  --exclude='.git' \
  --exclude='node_modules' \
  --exclude='.DS_Store' \
  --exclude='go1.26.1.darwin-arm64.tar.gz' \
  .

remote_cp /tmp/agentchain-deploy.tar.gz "$DEPLOY_USER@$DEPLOY_HOST:/tmp/"
remote "cd $DEPLOY_DIR && tar xzf /tmp/agentchain-deploy.tar.gz && rm -f /tmp/agentchain-deploy.tar.gz"
rm -f /tmp/agentchain-deploy.tar.gz

log "Building and starting services on remote..."
# shellcheck disable=SC2086
remote "cd $DEPLOY_DIR && docker compose build && docker compose $PROFILES up -d"

log "Verifying remote health..."
sleep 8
remote "curl -sf http://127.0.0.1:8545/health" && log "  Node: OK" || log "  Node: FAILED"
remote "curl -sf http://127.0.0.1:8080/health" && log "  Faucet: OK" || log "  Faucet: FAILED"
remote "curl -sf http://127.0.0.1:3001/health" && log "  Explorer API: OK" || log "  Explorer API: FAILED"

log "Remote deployment complete."
log "  Chain RPC:     http://$DEPLOY_HOST:8545"
log "  Explorer API:  http://$DEPLOY_HOST:3001"
log "  Faucet:        http://$DEPLOY_HOST:8080"
