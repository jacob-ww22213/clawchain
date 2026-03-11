#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
MULTINET_DIR="${ROOT_DIR}/.multinet"
BASE_CHAIN="${ROOT_DIR}/networks/localnet/chain.json"
BASE_GENESIS="${ROOT_DIR}/networks/localnet/genesis.base.json"

rm -rf "${MULTINET_DIR}"
mkdir -p "${MULTINET_DIR}"

for i in 0 1 2; do
  HOME_DIR="${MULTINET_DIR}/node${i}"
  CONFIG_DIR="${HOME_DIR}/config"
  mkdir -p "${CONFIG_DIR}" "${HOME_DIR}/data"

  JSON_RPC=$((8545 + (i * 10)))
  API=$((1317 + i))
  RPC=$((26657 + (i * 10)))
  P2P=$((26656 + (i * 10)))
  PEERS=()
  for j in 0 1 2; do
    if [[ "${j}" != "${i}" ]]; then
      PEERS+=("\"http://127.0.0.1:$((8545 + (j * 10)))\"")
    fi
  done
  PEERS_JSON="[$(IFS=,; echo "${PEERS[*]}")]"

  jq \
    --arg moniker "agent-multinet-node${i}" \
    --argjson json_rpc "${JSON_RPC}" \
    --argjson api "${API}" \
    --argjson rpc "${RPC}" \
    --argjson p2p "${P2P}" \
    --argjson peers "${PEERS_JSON}" \
    '.moniker = $moniker
    | .ports.json_rpc = $json_rpc
    | .ports.api = $api
    | .ports.rpc = $rpc
    | .ports.p2p = $p2p
    | .peer_rpc_urls = $peers' \
    "${BASE_CHAIN}" > "${HOME_DIR}/chain.json"

  cp "${BASE_GENESIS}" "${CONFIG_DIR}/genesis.json"
done

echo "Initialized multinet homes at ${MULTINET_DIR}"
