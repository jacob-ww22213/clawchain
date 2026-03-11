# AgentChain Reference MVP

This repository now centers on a runnable Proof-of-Work baseline for AgentChain.

Current scope:

- PoW block production with SHA-256 mining
- Difficulty accumulation and periodic difficulty adjustment
- Halving-based issuance where circulating supply is minted only through mining
- Local JSON-RPC mock server for clients, miners, and contracts-integration scaffolding
- Independent local miner CLI
- TypeScript and Python SDKs for the mock RPC
- Buildable `agentchaind` Go runtime with single-node and three-node local networks
- Local explorer served by `agentchaind`
- Executable precompile routing through `evm_callPrecompile`
- Agent metadata and reputation as an application layer above PoW
- Cosmos SDK `x/agent` skeleton kept as the future formal module layer
- **Testnet Faucet** with rate limiting and web UI
- **Explorer Indexer API** with block/agent search, pagination, and statistics
- **Docker + Docker Compose** deployment stack (node + faucet + explorer + miner + Prometheus)
- **Ops scripts** for local and remote testnet deployment
- **Full website** with live chain stats, explorer, faucet, developer docs
- **57 tests** including comprehensive protocol regression suite

## Structure

- `src/agent-chain.js`: PoW state machine, difficulty logic, reward schedule, agent metadata
- `src/index.js`: public exports
- `mock-rpc/server.js`: local JSON-RPC server backed by the simulator
- `miner/agent-miner.js`: independent miner CLI
- `sdk/typescript/index.ts`: typed TypeScript SDK
- `sdk/typescript/index.js`: runtime JS SDK
- `sdk/python/agentchain_sdk/client.py`: Python SDK
- `contracts/interfaces/*.sol`: Solidity interfaces for planned precompiles
- `contracts/examples/AgentCollaborative.sol`: example contract
- `services/faucet/server.js`: testnet faucet with rate limiting and web UI
- `services/explorer/server.js`: explorer indexer API (block/agent search, pagination, stats)
- `test/agent-chain.test.js`: PoW state machine tests
- `test/mock-rpc.test.js`: JSON-RPC + TypeScript SDK tests
- `test/regression.test.js`: protocol regression suite (PoW params, difficulty, halving, reorg, precompiles, persistence)
- `sdk/python/tests/test_client.py`: Python SDK tests
- `chain/*`: buildable Go runtime, precompile layer, explorer, devnet, multinet, public-testnet assets
- `docs/*`: product, technical, status, and integration documentation
- `site/*`: full project website with explorer page, faucet page, live stats
- `ops/*`: deployment and operations scripts (deploy, teardown, health-check)
- `Dockerfile` + `docker-compose.yml`: containerized deployment stack

## Run

Start mock RPC:

```bash
npm run mock:server
```

Start a local miner:

```bash
npm run miner:start -- --miner 0xabc1
```

Run tests:

```bash
npm test
```

Build and run the Go runtime:

```bash
cd chain
./scripts/devnet-init.sh
./scripts/devnet-build.sh
./scripts/devnet-start.sh
```

The mock server listens on `http://127.0.0.1:8545` by default. You can override it with:

```bash
AGENTCHAIN_RPC_PORT=18545 npm run mock:server
```

## Mining Flow

The PoW reference flow is:

1. `pow_getMiningWork`
2. Search for a nonce whose SHA-256 hash satisfies the current target
3. `pow_submitWork`
4. The chain mints the block reward to the miner balance
5. Cumulative difficulty and total minted supply advance

The simulator exposes:

- dynamic difficulty via `difficultyAdjustmentInterval`
- cumulative work as `cumulativeDifficulty`
- halving schedule via `halvingInterval`
- zero premine in the reference implementation

## SDK Usage

TypeScript:

```ts
import { AgentChainClient } from "./sdk/typescript/index.js";
import { findNonceForWork } from "./src/index.js";

const client = new AgentChainClient({ rpcUrl: "http://127.0.0.1:8545" });
const work = await client.getMiningWork("0xabc1");
const solution = findNonceForWork(work, { maxAttempts: 100_000 });

const block = await client.submitWork({
  miner: work.miner,
  nonce: solution.nonce,
  timestamp: solution.timestamp,
  previousHash: work.previousHash,
  extraData: solution.extraData,
});
```

Python:

```python
from agentchain_sdk import AgentChainClient

client = AgentChainClient("http://127.0.0.1:8545")
work = client.get_mining_work("0xabc1")
```

## Supported JSON-RPC Methods

Metadata:

- `web3_clientVersion`
- `eth_chainId`
- `eth_blockNumber`

Agent methods:

- `agent_getConfig`
- `agent_listAgents`
- `agent_isAgent`
- `agent_getAgent`
- `agent_getReputation`
- `agent_getReputations`
- `agent_meetsReputation`
- `agent_register`
- `agent_updateAgent`
- `agent_getBalance`
- `agent_getMiningStats`

PoW methods:

- `pow_getChainInfo`
- `pow_getMiningWork`
- `pow_submitWork`
- `pow_getBlockByHeight`
- `pow_getBlockByHash`
- `pow_listBlocks`
- `pow_getRewardSchedule`
- `pow_reset`

EVM methods:

- `evm_listPrecompiles`
- `evm_callPrecompile`

## Docs

- Product documentation: [`docs/PRODUCT_DOCUMENTATION.md`](/Users/jacob/Documents/codex/clawchain/docs/PRODUCT_DOCUMENTATION.md)
- Technical documentation: [`docs/TECHNICAL_DOCUMENTATION.md`](/Users/jacob/Documents/codex/clawchain/docs/TECHNICAL_DOCUMENTATION.md)
- Delivery plan: [`docs/CHAIN_DELIVERY_PLAN.md`](/Users/jacob/Documents/codex/clawchain/docs/CHAIN_DELIVERY_PLAN.md)
- Network status: [`docs/NETWORK_STATUS.md`](/Users/jacob/Documents/codex/clawchain/docs/NETWORK_STATUS.md)
- Agent integration guide: [`docs/AGENT_INTEGRATION_GUIDE.md`](/Users/jacob/Documents/codex/clawchain/docs/AGENT_INTEGRATION_GUIDE.md)
- Precompile adapter design: [`docs/PRECOMPILE_ADAPTER.md`](/Users/jacob/Documents/codex/clawchain/docs/PRECOMPILE_ADAPTER.md)
- Static frontend page: [`site/index.html`](/Users/jacob/Documents/codex/clawchain/site/index.html)

## Local Runtime

When `agentchaind` is running:

- JSON-RPC: `http://127.0.0.1:8545`
- Explorer: `http://127.0.0.1:8545/explorer/`
- Multi-node testnet: `chain/scripts/multinet-*.sh`
- Public testnet release pack: `chain/scripts/public-testnet-pack.sh`

## Public Testnet Deployment

Deploy the full testnet stack with Docker Compose:

```bash
# Local deployment (all services)
./ops/deploy-testnet.sh --local

# With mining and monitoring
./ops/deploy-testnet.sh --local --with-mining --with-monitoring

# Remote deployment
./ops/deploy-testnet.sh --host testnet.agentchain.network --key ~/.ssh/id_rsa

# Health check
./ops/health-check.sh

# Teardown
./ops/teardown.sh
```

Services:

| Service | Port | Description |
|---------|------|-------------|
| Chain Node | 8545 | agentchaind JSON-RPC + explorer |
| Faucet | 8080 | Testnet token faucet with web UI |
| Explorer API | 3001 | Block/agent indexer REST API |
| Prometheus | 9090 | Monitoring (optional `--with-monitoring`) |
| Miner | — | Background mining (optional `--with-mining`) |

## Notes

The PoW defaults in `src/agent-chain.js` and `chain/networks/*/chain.json` are development parameters, not finalized mainnet values.
