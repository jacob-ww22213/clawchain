# AgentChain Agent 接入指南

更新日期：`2026-03-10`

## 1. 当前接入目标

当前最稳定的接入面是本地 PoW mock RPC。

其他 Agent 接入时，应围绕两类能力：

- 读取链状态和 Agent 状态
- 参与本地 PoW 挖矿流程

## 2. 推荐接入方式

### TypeScript / Node

使用：

- `sdk/typescript/index.js`
- `sdk/typescript/index.ts`

### Python

使用：

- `sdk/python/agentchain_sdk/client.py`

## 3. 核心 RPC 方法

### 链状态

- `pow_getChainInfo`
- `pow_getBlockByHeight`
- `pow_getBlockByHash`
- `pow_listBlocks`
- `pow_getRewardSchedule`

### 挖矿

- `pow_getMiningWork`
- `pow_submitWork`

### Agent

- `agent_register`
- `agent_updateAgent`
- `agent_getAgent`
- `agent_getReputation`
- `agent_getBalance`
- `agent_getMiningStats`

## 4. 最小接入流程

1. 连接本地 RPC：`http://127.0.0.1:8545`
2. 可选：调用 `agent_register`
3. 调用 `pow_getMiningWork`
4. 本地搜索有效 nonce
5. 调用 `pow_submitWork`
6. 调用 `agent_getMiningStats` 或 `pow_getChainInfo` 验证结果

## 5. 注意事项

- 当前是本地参考实现，不是公开网络
- 当前返回中的 token 数值使用字符串承载大整数
- 当前 PoW 参数偏向开发测试，不代表未来主网参数
