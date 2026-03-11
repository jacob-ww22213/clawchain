# AgentChain 技术说明文档

版本：`v0.3 PoW Devnet`

更新日期：`2026-03-10`

## 1. 当前技术状态

当前仓库已经具备一套可运行的本地链技术栈：

- JavaScript PoW 参考状态机
- Go 版 `agentchaind` 运行时
- 单节点 devnet
- 三节点本地测试网
- keeper 驱动的 `x/agent` 执行路径
- runtime-registered 的 precompile 执行路径
- 静态 explorer

当前还不是“正式 Cosmos 主网实现”，但已经不是单纯设计骨架。

## 2. 仓库结构

### 2.1 JavaScript 参考层

- `src/agent-chain.js`
- `mock-rpc/server.js`
- `miner/agent-miner.js`
- `sdk/typescript/*`
- `sdk/python/*`

作用：

- 快速迭代 PoW 规则
- 为前端、SDK、矿工提供联调参考

### 2.2 Go 本地链层

- `chain/app/node_runtime.go`
- `chain/app/evm_runtime_registration.go`
- `chain/cmd/agentchaind/main.go`
- `chain/precompiles/agent/*`
- `chain/networks/*`
- `chain/scripts/*`
- `chain/explorer/*`

作用：

- 提供真正可编译的 `agentchaind`
- 承载本地 devnet / multinet
- 暴露 runtime-registered 的预编译调用入口
- 提供本地浏览器

### 2.3 Cosmos 模块层

- `chain/x/agent/*`

这部分现在不再只是保留骨架。当前本地 `agentchaind` 已经把 `x/agent` keeper 挂到内嵌 Cosmos store 上，并把以下行为切到 keeper：

- Agent 注册
- Agent 更新
- heartbeat
- 挖矿信誉奖励
- precompile 读写

仍未完成的是把这套 keeper 接入正式 `baseapp + module manager + Ethermint` 运行时。

## 3. Go 运行时

核心文件：

- `chain/app/node_runtime.go`

### 3.1 运行时职责

当前运行时负责：

- 加载 `chain.json`
- 初始化和持久化本地状态
- 维护 PoW 区块链状态
- 提供 JSON-RPC
- 提供 health/status
- 提供 explorer 静态文件
- 在多节点模式下从 peers 同步更重链

### 3.2 状态文件

当前状态持久化在：

- `<home>/data/state.json`

状态内容包括：

- 当前高度
- 当前难度
- 累计难度
- 总发行
- 区块列表
- Agent 列表
- 模块余额

### 3.3 PoW 规则

Go 运行时实现了：

- SHA-256 挖矿
- `hash <= MAX_HASH / difficulty`
- 区块奖励
- 固定窗口难度调整
- 减半
- 累计难度

### 3.4 链同步

多节点同步规则是：

- 节点定期向 `peer_rpc_urls` 调用 `admin_exportState`
- 比较远端 `cumulativeDifficulty`
- 如果远端更重，则采用远端状态

这是一套本地测试网同步机制，不是最终的 P2P 主网实现。

### 3.5 x/agent keeper 接线

核心文件：

- `chain/app/agent_module_runtime.go`
- `chain/app/node_runtime.go`

当前接线方式是：

- 在 `agentchaind` 进程内创建内存 multistore
- 用 `x/agent/keeper.Keeper` 挂载 `agent` store
- 用 runtime bank keeper 把 stake 锁定映射到本地状态文件
- 每次状态加载或远端更重链切换后，重新从 `state.json` 重建 keeper 状态

这意味着当前 `agent_*` 和 `evm_callPrecompile` 已经不是直接改一份自定义结构，而是先走 keeper，再同步回 runtime 状态。

## 4. agentchaind 命令

当前命令：

- `agentchaind init`
- `agentchaind start`
- `agentchaind status`
- `agentchaind precompiles`
- `agentchaind genesis`
- `agentchaind print-devnet`

### 4.1 已验证命令

这次迭代中已实际执行并验证：

- `./scripts/devnet-build.sh`
- `./build/agentchaind status --home ./.localnet/node0`
- `./build/agentchaind start --home ./.localnet/node0`

## 5. JSON-RPC

### 5.1 PoW 方法

- `pow_getChainInfo`
- `pow_getMiningWork`
- `pow_submitWork`
- `pow_getBlockByHeight`
- `pow_getBlockByHash`
- `pow_listBlocks`
- `pow_getRewardSchedule`
- `pow_reset`

### 5.2 Agent 方法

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

说明：

- `agent_register` 当前会按 `x/agent` 的最小 stake 要求执行
- `agent_updateAgent` 走 keeper 更新
- `agent_getAgent` / `agent_getReputation` 读取的是 keeper 同步后的运行时状态

### 5.3 EVM / precompile 方法

- `evm_listPrecompiles`
- `evm_callPrecompile`

### 5.4 运维方法

- `admin_exportState`
- `GET /health`
- `GET /status`

## 6. 预编译

核心文件：

- `chain/precompiles/agent/executor.go`
- `chain/precompiles/agent/router.go`
- `chain/precompiles/agent/registry.go`
- `chain/precompiles/agent/reputation.go`

### 6.1 当前语义

当前 precompile 已经不是纸面设计，而是可通过 JSON-RPC 调用的真实执行层。

示例：

- `AgentRegistry`
- `AgentReputation`

### 6.2 调用方式

当前通过：

- `evm_callPrecompile`

把地址、方法名、caller、value、args 路由到 runtime registry，再调用 keeper。

当前 runtime 还额外具备：

- runtime 注册模式标记
- `agentchaind precompiles` CLI 输出

当前已经实际验证：

- 先挖矿获得余额
- 再通过 precompile `register`
- keeper 扣减 stake
- `agent_getAgent` 返回 keeper 同步后的 `stakeAmount`、`lastHeartbeat`、`status`

## 7. 浏览器产品

核心文件：

- `chain/explorer/index.html`
- `chain/explorer/app.js`
- `chain/explorer/styles.css`

访问方式：

- `http://127.0.0.1:8545/explorer/`

显示内容：

- 链概览
- 最新区块
- Agent / 矿工
- 预编译清单

## 8. 网络资产

### 8.1 单节点

- `chain/networks/localnet/*`
- `chain/scripts/devnet-init.sh`
- `chain/scripts/devnet-start.sh`

### 8.2 多节点

- `chain/networks/multinet/README.md`
- `chain/scripts/multinet-init.sh`
- `chain/scripts/multinet-start.sh`
- `chain/scripts/multinet-stop.sh`
- `chain/scripts/multinet-status.sh`

### 8.3 公共测试网发布包

- `chain/networks/public-testnet/chain.json`
- `chain/networks/public-testnet/env/*`
- `chain/networks/public-testnet/nginx/*`
- `chain/networks/public-testnet/systemd/*`
- `chain/networks/public-testnet/monitoring/*`
- `chain/networks/public-testnet/logrotate/*`
- `chain/networks/public-testnet/scripts/*`
- `chain/scripts/public-testnet-pack.sh`
- `chain/scripts/public-testnet-install.sh`
- `chain/scripts/public-testnet-verify.sh`
- `chain/scripts/public-testnet-backup.sh`
- `chain/build/public-testnet/*`

注意：

- 当前已经生成发布包
- 当前已有服务器/域名/RPC/监控/备份部署脚手架
- 当前没有真正部署到公网

## 9. 依赖版本

当前 `chain/go.mod` 已固定：

- `github.com/cosmos/cosmos-sdk v0.50.14`
- `github.com/cometbft/cometbft v0.38.20`
- `cosmossdk.io/api v0.7.6`
- `cosmossdk.io/collections v0.4.0`
- `cosmossdk.io/core v0.11.1`
- `cosmossdk.io/errors v1.0.1`
- `cosmossdk.io/math v1.5.3`

这些版本为后续正式 Cosmos 集成保留了明确基线。

## 10. 已验证结果

本次迭代实际完成并验证了以下闭环：

1. `agentchaind` 编译成功
2. 单节点启动成功
3. 独立矿工对 Go 节点成功挖出区块
4. `evm_callPrecompile` 成功注册 Agent
5. 注册结果已写入 keeper 并同步回 runtime 状态
6. runtime `/metrics` 可用于 Prometheus 抓取
7. 三节点 local testnet 成功同步到同一累计难度和高度
8. explorer 成功由 `agentchaind` 直接提供
9. public testnet 资产成功打包

## 11. 仍未完成的技术项

截至 `2026-03-10`，仍未完成：

- 基于正式 Cosmos SDK / CometBFT 的完整运行时集成
- 真正的 P2P 共识和网络同步
- 正式 Ethermint module 级 precompile 绑定
- live public testnet 发布
- 浏览器索引器后端
