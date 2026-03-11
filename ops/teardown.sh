#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$ROOT_DIR"

echo "[teardown] Stopping all services..."
docker compose --profile mining --profile monitoring --profile dev down --remove-orphans

echo "[teardown] Services stopped."
echo ""
echo "To also remove volumes (chain data, prometheus data):"
echo "  docker compose --profile mining --profile monitoring --profile dev down -v"
