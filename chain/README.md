# agentchaind Runtime

This directory now contains a runnable local AgentChain runtime.

## Included

- `app/node_runtime.go`: Go PoW daemon runtime
- `app/agent_module_runtime.go`: embedded Cosmos store + `x/agent` keeper bridge
- `cmd/agentchaind/`: CLI entrypoint
- `precompiles/agent/`: executable precompile routing layer
- `explorer/`: static browser frontend
- `networks/localnet/`: single-node profile
- `networks/multinet/`: three-node local testnet profile
- `networks/public-testnet/`: public testnet deployment profile
- `scripts/`: build, init, start, stop, pack, install, verify helpers
- `x/agent/`: keeper-backed Agent module now wired into the local runtime

## Working flows

Single node:

```bash
cd chain
./scripts/devnet-init.sh
./scripts/devnet-build.sh
./scripts/devnet-start.sh
```

Explorer:

```text
http://127.0.0.1:8545/explorer/
```

Three-node local testnet:

```bash
cd chain
./scripts/multinet-init.sh
./scripts/devnet-build.sh
./scripts/multinet-start.sh
node ../miner/agent-miner.js --rpc http://127.0.0.1:8545 --miner 0xdef1
./scripts/multinet-status.sh
./scripts/multinet-stop.sh
```

Public testnet asset pack:

```bash
cd chain
./scripts/public-testnet-pack.sh
```

Public testnet verification:

```bash
cd chain
./scripts/public-testnet-verify.sh http://127.0.0.1:8545
```

## Important boundary

`agentchaind` is now buildable and runnable locally, `x/agent` mutations already flow through a real keeper in an embedded Cosmos store, and precompiles are runtime-registered instead of being only a local executor convenience. The remaining gap is binding that same registration surface to the final `baseapp + module manager + Ethermint` runtime.
