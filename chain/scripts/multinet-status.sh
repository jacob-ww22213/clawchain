#!/usr/bin/env bash
set -euo pipefail

for i in 0 1 2; do
  PORT=$((8545 + (i * 10)))
  echo "node${i}:"
  curl -s "http://127.0.0.1:${PORT}/status" || true
  echo
done
