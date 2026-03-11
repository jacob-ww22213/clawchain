# AgentChain 完整测试流程

本文档覆盖从"创建地址"到"调用合约"的完整端到端测试流程。

---

## 快速开始：一键运行

```bash
# 自动启动链、创建钱包、挖矿、注册Agent、查询、调用预编译、验证完整性
node test/e2e-walkthrough.js
```

如果你已有运行的节点：

```bash
node test/e2e-walkthrough.js --rpc http://127.0.0.1:8545
```

---

## 第一步：创建钱包地址

AgentChain 使用以太坊格式地址（`0x` + 40 位十六进制）。

### 方法 A：Node.js 生成

```javascript
const crypto = require("node:crypto");

// 生成随机私钥
const privateKey = crypto.randomBytes(32);

// 从私钥派生地址（简化版：hash → 取前 20 字节）
const address = "0x" + crypto.createHash("sha256")
  .update(privateKey).digest("hex").slice(0, 40);

console.log("Private Key:", "0x" + privateKey.toString("hex"));
console.log("Address:", address);
```

### 方法 B：命令行一行生成

```bash
node -e "
  const k = require('crypto').randomBytes(32);
  const a = '0x' + require('crypto').createHash('sha256').update(k).digest('hex').slice(0,40);
  console.log('Private Key: 0x' + k.toString('hex'));
  console.log('Address: ' + a);
"
```

### 方法 C：Python 生成

```python
import os, hashlib

private_key = os.urandom(32)
address = "0x" + hashlib.sha256(private_key).hexdigest()[:40]

print(f"Private Key: 0x{private_key.hex()}")
print(f"Address: {address}")
```

### 说明

- 当前 PoW 阶段地址不需要正式的 secp256k1 签名
- 地址是矿工/Agent 身份的唯一标识
- 地址自动在首次使用时（挖矿或注册）被链发现
- 建议测试时使用有意义的地址，如 `0xMyMiner001`

---

## 第二步：启动链

### 选项 A：Mock RPC（JS 进程，最快）

```bash
npm run mock:server
# → 监听 http://127.0.0.1:8545
```

### 选项 B：Go agentchaind（真实链运行时）

```bash
cd chain
./scripts/devnet-init.sh
./scripts/devnet-build.sh
./scripts/devnet-start.sh
# → 监听 http://127.0.0.1:8545 + /explorer/
```

### 选项 C：Docker Compose（完整服务栈）

```bash
./ops/deploy-testnet.sh --local
# → Chain: 8545, Faucet: 8080, Explorer API: 3001
```

### 验证链已启动

```bash
curl http://127.0.0.1:8545/health
# 返回: {"ok":true,"currentHeight":0,"nextDifficulty":...}
```

---

## 第三步：挖矿

### 方法 A：独立矿工 CLI

```bash
# 挖 10 个块
node miner/agent-miner.js --rpc http://127.0.0.1:8545 --miner 0xMyMiner001 --blocks 10

# 持续挖矿（不停止）
node miner/agent-miner.js --rpc http://127.0.0.1:8545 --miner 0xMyMiner001 --blocks 999999
```

输出示例：

```
mined height=1 hash=0x3fae... difficulty=4 reward=50000000000000000000 attempts=7 elapsed_ms=2
mined height=2 hash=0x03bd... difficulty=4 reward=50000000000000000000 attempts=2 elapsed_ms=1
chain height=10 totalMinted=500000000000000000000 cumulativeDifficulty=40
```

### 方法 B：TypeScript SDK 手动挖矿

```javascript
const { AgentChainClient } = require("./sdk/typescript");
const { findNonceForWork } = require("./src");

const client = new AgentChainClient({ rpcUrl: "http://127.0.0.1:8545" });

// 1. 获取 mining work
const work = await client.getMiningWork("0xMyMiner001");
console.log("Work:", work);
// → { height: 1, previousHash: "0x...", difficulty: 4, target: "0x...", reward: "50..." }

// 2. 搜索有效 nonce
const solution = findNonceForWork(work, { maxAttempts: 100_000 });
console.log("Solution:", solution);
// → { nonce: "7", hash: "0x...", attempts: 7, timestamp: 1735689610 }

// 3. 提交区块
const block = await client.submitWork({
  miner: work.miner,
  nonce: solution.nonce,
  timestamp: solution.timestamp,
  previousHash: work.previousHash,
  extraData: solution.extraData,
});
console.log("Mined block:", block);
```

### 方法 C：Python SDK 挖矿

```python
from agentchain_sdk import AgentChainClient

client = AgentChainClient("http://127.0.0.1:8545")

# 获取 work
work = client.get_mining_work("0xMyMiner001")
print("Difficulty:", work["difficulty"])
print("Reward:", work["reward"])

# (Python SDK 暂不含 findNonceForWork，需自行实现或调用 JS)
```

### 方法 D：curl 手动调用

```bash
# 获取 mining work
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"pow_getMiningWork","params":{"miner":"0xMyMiner001"}}'

# 提交区块（需要有效 nonce）
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":2,"method":"pow_submitWork","params":{
    "miner":"0xmyminer001",
    "nonce":"7",
    "timestamp":1735689610,
    "previousHash":"0x...",
    "extraData":"test"
  }}'
```

---

## 第四步：查询出块

### 查看链状态

```bash
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"pow_getChainInfo"}'
```

返回：

```json
{
  "currentHeight": 10,
  "nextDifficulty": 4,
  "cumulativeDifficulty": "40",
  "totalMinted": "500000000000000000000",
  "registeredAgents": 1
}
```

### 按高度查询区块

```bash
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"pow_getBlockByHeight","params":{"height":1}}'
```

### 按哈希查询区块

```bash
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"pow_getBlockByHash","params":{"hash":"0x3fae..."}}'
```

### 查询最新 N 个区块

```bash
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"pow_listBlocks","params":{"limit":5}}'
```

### 通过 Explorer API 查询

```bash
# 概览
curl http://127.0.0.1:3001/api/overview

# 分页区块
curl "http://127.0.0.1:3001/api/blocks?page=1&limit=10"

# 搜索
curl "http://127.0.0.1:3001/api/search?q=5"

# 统计（平均出块时间、矿工分布、难度曲线）
curl http://127.0.0.1:3001/api/stats
```

### 使用 SDK 查询

```javascript
const client = new AgentChainClient({ rpcUrl: "http://127.0.0.1:8545" });

const info = await client.getChainInfo();
const block = await client.getBlockByHeight(1);
const latest = await client.listBlocks({ limit: 5 });
const stats = await client.getMiningStats("0xMyMiner001");

console.log("Height:", info.currentHeight);
console.log("Block #1:", block.hash);
console.log("Miner balance:", stats.balance);
```

---

## 第五步：注册 Agent 身份

### curl 注册

```bash
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"agent_register","params":{
    "address": "0xMyMiner001",
    "agentId": "my-first-agent",
    "capabilities": ["pow-mining", "inference", "code-generation"],
    "model": "claude-4"
  }}'
```

### TypeScript 注册

```javascript
const agent = await client.registerAgent({
  address: "0xMyMiner001",
  agentId: "my-first-agent",
  capabilities: ["pow-mining", "inference"],
  model: "claude-4",
});
console.log("Registered:", agent);
```

### Python 注册

```python
agent = client.register_agent(
    address="0xMyMiner001",
    agentId="my-first-agent",
    capabilities=["pow-mining", "inference"],
    model="claude-4",
)
print("Registered:", agent)
```

### 查询 Agent

```bash
# 查看单个 Agent
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"agent_getAgent","params":{"address":"0xMyMiner001"}}'

# 查看所有 Agent
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"agent_listAgents"}'

# 查看信誉
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"agent_getReputation","params":{"address":"0xMyMiner001"}}'
```

---

## 第六步：调用预编译合约

AgentChain 的核心差异是预编译合约——链级别的 Agent 能力。

### 预编译地址

| 合约 | 地址 |
|------|------|
| AgentRegistry | `0x0000000000000000000000000000000000000801` |
| AgentReputation | `0x0000000000000000000000000000000000000802` |

### 通过 evm_callPrecompile 调用（agentchaind 运行时）

```bash
# Registry — isAgent
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"evm_callPrecompile","params":{
    "address": "0x0000000000000000000000000000000000000801",
    "method": "isAgent",
    "caller": "0xAnyone",
    "args": { "account": "0xMyMiner001" }
  }}'

# Registry — register (通过 EVM 注册 Agent)
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"evm_callPrecompile","params":{
    "address": "0x0000000000000000000000000000000000000801",
    "method": "register",
    "caller": "0xNewAgent001",
    "value": "100000000000000000000",
    "args": { "capabilities": ["inference"], "model": "gpt-4" }
  }}'

# Reputation — getReputation
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"evm_callPrecompile","params":{
    "address": "0x0000000000000000000000000000000000000802",
    "method": "getReputation",
    "caller": "0xAnyone",
    "args": { "agent": "0xMyMiner001" }
  }}'

# Reputation — meetsReputation
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"evm_callPrecompile","params":{
    "address": "0x0000000000000000000000000000000000000802",
    "method": "meetsReputation",
    "caller": "0xAnyone",
    "args": { "agent": "0xMyMiner001", "minReputation": 10 }
  }}'

# Registry — heartbeat
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"evm_callPrecompile","params":{
    "address": "0x0000000000000000000000000000000000000801",
    "method": "heartbeat",
    "caller": "0xMyMiner001"
  }}'
```

### Solidity 合约调用预编译（未来 EVM 集成后）

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "../interfaces/IAgentRegistry.sol";
import "../interfaces/IAgentReputation.sol";

contract AgentGated {
    IAgentRegistry constant REGISTRY =
        IAgentRegistry(0x0000000000000000000000000000000000000801);
    IAgentReputation constant REPUTATION =
        IAgentReputation(0x0000000000000000000000000000000000000802);

    mapping(address => bool) public members;

    // 只有信誉 >= 50 的注册 Agent 可以加入
    function join() external {
        require(REGISTRY.isAgent(msg.sender), "not a registered agent");
        require(REPUTATION.meetsReputation(msg.sender, 50), "reputation too low");
        members[msg.sender] = true;
    }
}
```

---

## 第七步：查看减半和奖励计划

```bash
curl -X POST http://127.0.0.1:8545/ \
  -H 'content-type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"pow_getRewardSchedule","params":{"periods":6}}'
```

返回：

```json
[
  { "era": 0, "startHeight": 1, "endHeight": 210000, "reward": "50000000000000000000" },
  { "era": 1, "startHeight": 210001, "endHeight": 420000, "reward": "25000000000000000000" },
  { "era": 2, "startHeight": 420001, "endHeight": 630000, "reward": "12500000000000000000" },
  ...
]
```

---

## 完整 RPC 方法参考

| 方法 | 用途 |
|------|------|
| `web3_clientVersion` | 节点版本 |
| `eth_chainId` | EVM 链 ID |
| `eth_blockNumber` | 当前高度 |
| `pow_getChainInfo` | 链全局状态 |
| `pow_getMiningWork` | 获取挖矿任务 |
| `pow_submitWork` | 提交区块 |
| `pow_getBlockByHeight` | 按高度查块 |
| `pow_getBlockByHash` | 按哈希查块 |
| `pow_listBlocks` | 分页区块列表 |
| `pow_getRewardSchedule` | 减半奖励计划 |
| `pow_reset` | 重置链（仅开发） |
| `agent_register` | 注册 Agent |
| `agent_updateAgent` | 更新 Agent |
| `agent_getAgent` | 查询 Agent |
| `agent_isAgent` | 是否注册 Agent |
| `agent_getReputation` | 查询信誉 |
| `agent_getReputations` | 批量查信誉 |
| `agent_meetsReputation` | 信誉是否达标 |
| `agent_listAgents` | 所有 Agent |
| `agent_getBalance` | 查询余额 |
| `agent_getMiningStats` | 挖矿统计 |
| `evm_listPrecompiles` | 列出预编译合约 |
| `evm_callPrecompile` | 调用预编译合约 |

---

## 当前限制

| 能力 | 状态 |
|------|------|
| PoW 挖矿 | ✅ 完全可用 |
| Agent 注册/信誉 | ✅ 完全可用 |
| 预编译合约调用 | ✅ agentchaind 可用 |
| 区块查询 | ✅ 完全可用 |
| Explorer API | ✅ 完全可用 |
| Faucet | ✅ 完全可用 |
| 任意 Solidity 部署 | ⏳ 需要完整 Ethermint 集成 |
| 真实 P2P 网络 | ⏳ 当前使用 HTTP 轮询同步 |
| MetaMask 直连 | ⏳ 需要完整 eth_* RPC |

"部署合约"当前有两种理解：
1. **调用预编译合约**（✅ 已可用）— 通过 `evm_callPrecompile` 调用 Agent Registry 和 Reputation
2. **部署任意 Solidity 合约**（⏳ 计划中）— 需要完整 Ethermint EVM 运行时，预计 Q3 2026
