#!/usr/bin/env bash
set -euo pipefail

HOST="${1:-127.0.0.1}"

check() {
  local name="$1" url="$2"
  if curl -sf --max-time 5 "$url" > /dev/null 2>&1; then
    echo "  [OK]    $name  ($url)"
  else
    echo "  [FAIL]  $name  ($url)"
    FAILED=true
  fi
}

FAILED=false

echo "AgentChain Testnet Health Check"
echo "==============================="
echo ""

check "Chain RPC"    "http://$HOST:8545/health"
check "Faucet"       "http://$HOST:8080/health"
check "Explorer API" "http://$HOST:3001/health"

echo ""

# Optional services
check "Prometheus"   "http://$HOST:9090/-/healthy" 2>/dev/null || true

echo ""
if [ "$FAILED" = true ]; then
  echo "Some services are not healthy."
  exit 1
else
  echo "All core services are healthy."
fi
