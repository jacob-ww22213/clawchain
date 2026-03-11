# AgentChain 交付技术规划

更新日期：`2026-03-10`

## 目标

这份文档用于规划并约束 AgentChain 从“PoW 参考实现”到“公开测试网”的交付路径。

当前里程碑按五条主线组织：

1. 固定依赖并让 `agentchaind` 编译通过
2. 跑通单节点 devnet
3. 产出本地多节点测试网
4. 把 precompile 升级到 runtime 注册
5. 补浏览器和公开测试网部署链路

## 1. 编译里程碑

### 目标

- 锁定 Go 和链依赖版本
- 让 `./scripts/devnet-build.sh` 输出 `build/agentchaind`

### 交付物

- `chain/go.mod`
- `chain/build/agentchaind`

### 验证

```bash
cd chain
./scripts/devnet-build.sh
```

## 2. 单节点 devnet 里程碑

### 目标

- 初始化 `.localnet/node0`
- 启动单节点
- 提供 JSON-RPC、health、status
- 接受矿工提交区块

### 交付物

- `chain/scripts/devnet-init.sh`
- `chain/scripts/devnet-start.sh`
- `chain/app/node_runtime.go`

### 验证

```bash
cd chain
./scripts/devnet-init.sh
./scripts/devnet-start.sh
```

另一个终端：

```bash
npm run miner:start -- --rpc http://127.0.0.1:8545 --miner 0xabc1
```

## 3. 多节点测试网里程碑

### 目标

- 生成三节点 home
- 启动三节点
- follower 节点从 bootstrap 节点同步更重链

### 交付物

- `chain/scripts/multinet-init.sh`
- `chain/scripts/multinet-start.sh`
- `chain/scripts/multinet-stop.sh`
- `chain/scripts/multinet-status.sh`

### 验证

```bash
cd chain
./scripts/multinet-init.sh
./scripts/multinet-start.sh
node ../miner/agent-miner.js --rpc http://127.0.0.1:8545 --miner 0xdef1
./scripts/multinet-status.sh
./scripts/multinet-stop.sh
```

## 4. Precompile 里程碑

### 目标

- 提供固定地址的 precompile runtime registry
- 由 runtime 按地址注册并分发到 registry / reputation
- 对外提供统一调用入口，并为 Ethermint registrar 保留同样的接入面

### 交付物

- `chain/precompiles/agent/*`
- `chain/app/evm_runtime_registration.go`
- `evm_callPrecompile`
- `evm_listPrecompiles`

### 验证

调用：

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "evm_callPrecompile",
  "params": {
    "address": "0x0000000000000000000000000000000000000801",
    "method": "register",
    "caller": "0xabc1",
    "value": "0",
    "args": {
      "capabilities": ["pow-mining"],
      "model": "claude-4"
    }
  }
}
```

## 5. 浏览器与公开测试网资产里程碑

### 目标

- 提供可用前端浏览器
- 提供可落地的 public testnet 部署链路

### 交付物

- `chain/explorer/*`
- `chain/networks/public-testnet/*`
- `chain/scripts/public-testnet-pack.sh`
- `chain/scripts/public-testnet-install.sh`
- `chain/scripts/public-testnet-verify.sh`
- `chain/scripts/public-testnet-backup.sh`

### 验证

- 浏览器：`http://127.0.0.1:8545/explorer/`
- 打包：

```bash
cd chain
./scripts/public-testnet-pack.sh
```

- 校验：

```bash
cd chain
./scripts/public-testnet-verify.sh http://127.0.0.1:8545
```

## 剩余风险

- 当前多节点同步仍是轮询式重链采用，不是正式 P2P 协议
- 当前 precompile 已有 runtime registry，但还没有挂到正式 Ethermint module
- 当前 public testnet 已有部署包，但还没有完成公网机器发布
