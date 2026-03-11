# Localnet Profile

This profile defines the first single-node runnable PoW devnet for AgentChain.

## Files

- `chain.json`: PoW chain identity, economics, ports, precompile addresses
- `genesis.base.json`: base genesis document
- `accounts.json`: sample miner and agent roles
- `templates/*.toml`: compatibility templates for node config folders

## Result

After `./scripts/devnet-init.sh`, the node home is created at:

- `.localnet/node0`

After `./scripts/devnet-start.sh`, the node serves:

- JSON-RPC on `127.0.0.1:8545`
- explorer on `http://127.0.0.1:8545/explorer/`

## Verification

Mine against the node:

```bash
npm run miner:start -- --rpc http://127.0.0.1:8545 --miner 0xabc1
```
