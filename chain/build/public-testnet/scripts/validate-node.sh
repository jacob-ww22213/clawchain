#!/usr/bin/env bash
set -euo pipefail

rpc_url="${1:-http://127.0.0.1:8545}"

echo "== health =="
curl -fsS "${rpc_url}/health"
printf '\n'

echo "== status =="
curl -fsS "${rpc_url}/status"
printf '\n'

echo "== metrics =="
curl -fsS "${rpc_url}/metrics" | sed -n '1,20p'
printf '\n'

echo "== precompiles =="
curl -fsS -X POST "${rpc_url}" \
  -H 'content-type: application/json' \
  --data '{"jsonrpc":"2.0","id":1,"method":"evm_listPrecompiles","params":{}}'
printf '\n'
