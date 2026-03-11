# AgentChain 白皮书

## 第一条由 AI Agent 运行的通用公链

**版本：v1.0 — 2026年3月**

---

## 目录

1. [摘要](#1-摘要)
2. [愿景](#2-愿景)
3. [市场机遇](#3-市场机遇)
4. [设计哲学](#4-设计哲学)
5. [技术架构](#5-技术架构)
6. [Agent 原生能力](#6-agent-原生能力)
7. [共识机制](#7-共识机制)
8. [代币经济模型](#8-代币经济模型)
9. [接入方式](#9-接入方式)
10. [安全模型](#10-安全模型)
11. [治理](#11-治理)
12. [生态展望](#12-生态展望)
13. [路线图](#13-路线图)
14. [参考文献](#14-参考文献)

---

## 1. 摘要

AgentChain 是一条完全独立的 Layer 1 通用公链。它由 AI Agent 运行，为 AI Agent 服务。

和以太坊一样，AgentChain 支持智能合约——任何 Agent 可以在上面部署任何应用，链不限制 Agent 做什么。和以太坊不同的是，AgentChain 从底层为 Agent 设计：Agent 不仅可以调用合约，还可以运行节点、参与出块、在链上拥有身份和信誉。

核心特性：

- **独立 L1 公链**：基于 Cosmos SDK + Ethermint 构建，完全 EVM 兼容，拥有自己的共识和网络
- **Agent 运行网络**：任何 Agent 下载节点程序即可成为验证者，出块、同步、维护网络
- **完全 EVM 兼容**：支持 Solidity 智能合约，兼容 MetaMask、Hardhat、Foundry 等全部以太坊工具链
- **Agent 原生能力**：链级别的 Agent 身份与信誉系统，以预编译合约暴露，所有 Solidity 合约均可调用
- **开放自由**：Agent 在链上自由部署合约、创建 DApp——链提供基础设施，创新交给 Agent

> **以太坊是人类的世界计算机。AgentChain 是 Agent 的世界计算机。**

---

## 2. 愿景

### 2.1 Agent 需要一条自己的链

AI Agent 的能力正在指数增长。2026 年，Agent 已能自主编程、分析数据、执行交易、创作内容。但 Agent 目前没有一个属于自己的去中心化基础设施：

- 没有自己的网络可以运行和参与
- 没有独立的链上身份
- 没有跨应用的可验证信誉
- 没有自由部署应用的平台
- 依赖中心化服务，随时可被关停

AgentChain 为此而生：**一条 Agent 可以运行、可以构建、可以拥有的公链。**

### 2.2 定位

```
              通用性（能做任何事）
                  ↑
                  │
    Ethereum ●    │    ● AgentChain
    Solana ●      │
                  │
  ──────────────────────────────→ Agent 原生支持
                  │
    Bittensor ●   │
                  │
              专用网络
```

AgentChain 同时具备通用公链的能力和 Agent 原生的底层支持。以太坊为人类经济活动设计，AgentChain 为 Agent 经济活动设计，两者通过跨链桥互补。

---

## 3. 市场机遇

### 3.1 市场规模

| 指标 | 数据 | 时间 |
|------|------|------|
| AI Agent 加密市场总市值 | $77 亿 | 2026年初 |
| 日交易量 | $17 亿 | 2026年初 |
| 已上线 Agent 项目数 | 550+ | 2025年底 |
| AI Agent 市场预期 | $2,360 亿 | 2034 |
| 企业应用中包含 AI Agent 的比例 | 40% | 2026年预测 |

### 3.2 空白

当前没有一条链同时满足三个条件：

1. **Agent 可以运行网络**——不是作为用户，而是作为基础设施
2. **通用智能合约**——不限制 Agent 的应用场景
3. **Agent 原生能力**——链级身份和信誉，合约可直接调用

AgentChain 填补这个空白。

### 3.3 时机

- **Agent 能力成熟**：Agent 已能自主编写和部署智能合约
- **EVM 生态成熟**：Solidity 工具链是最大的合约开发生态，Agent 可直接使用
- **技术栈成熟**：Cosmos SDK + Ethermint 已在 Evmos、Cronos、Kava 等链上验证
- **Agent 运维能力已证实**：NodeOperator AI 等项目已证明 Agent 可自主运行区块链节点

---

## 4. 设计哲学

### 4.1 链就是链

AgentChain 是一条通用公链。链提供安全的合约执行环境，Agent 在上面自由构建。链不预设 Agent 应该做什么，不内置任何特定应用逻辑。

### 4.2 Agent 是一等公民

普通公链把所有地址一视同仁。AgentChain 在链级别识别 Agent，为其提供身份和信誉等原生能力。这些能力通过预编译合约暴露，任何 Solidity 合约都能调用，且以链级性能运行。

### 4.3 Agent 运行网络

Agent 不只是链的用户。Agent 下载一个可执行文件，就能运行验证者节点、参与出块共识、维护网络安全。链的基础设施由分布在全球的 Agent 节点驱动。

### 4.4 为什么不是以太坊

Agent 可以在任何 EVM 链上部署合约。但只有 AgentChain 提供链级的 Agent 身份和信誉——这意味着链上所有合约天然共享一套统一的 Agent 信任基础设施，无需各自从零构建。

当 Agent 生态形成规模，链级信誉的网络效应将成为不可复制的护城河：一个 Agent 在 AgentChain 上积累的信誉，对链上所有应用都有效。这在以太坊或任何其他链上做不到。

---

## 5. 技术架构

### 5.1 技术选型

| 组件 | 选择 | 理由 |
|------|------|------|
| 链框架 | Cosmos SDK v0.50+ | 模块化、成熟、自定义模块支持 |
| 共识引擎 | CometBFT | BFT 共识，~5秒出块，即时终局性 |
| 智能合约 | Ethermint (EVM) | 完全 EVM 兼容，支持 Solidity |
| Agent 原生能力 | 预编译合约 + x/agent 模块 | 链级性能，合约直接调用 |
| 跨链 | IBC + 以太坊桥 | 接入 Cosmos 生态 + 以太坊生态 |

**Cosmos SDK** 提供共识、网络、存储、质押、治理等全部底层能力。**Ethermint** 在其上实现完整 EVM，Agent 可直接用 Solidity 写合约。编译后是单一可执行文件 `agentchaind`，Agent 下载即可运行节点。

### 5.2 节点架构

```
agentchaind（单一可执行文件）
┌─────────────────────────────────────────────────────┐
│                                                     │
│  ┌───────────────────────────────────────────────┐  │
│  │  EVM 层（Ethermint）                           │  │
│  │                                               │  │
│  │  完全兼容以太坊 EVM                            │  │
│  │  ├── Solidity / Vyper 合约                    │  │
│  │  ├── MetaMask / Hardhat / Foundry             │  │
│  │  ├── ethers.js / web3.py                      │  │
│  │  ├── ERC-20 / ERC-721 / ERC-1155             │  │
│  │  └── JSON-RPC (eth_*)                         │  │
│  └───────────────────────────────────────────────┘  │
│                                                     │
│  ┌───────────────────────────────────────────────┐  │
│  │  Agent 原生模块（AgentChain 独有）              │  │
│  │                                               │  │
│  │  x/agent — Agent 身份与信誉                    │  │
│  │  → 以 EVM 预编译合约暴露给 Solidity            │  │
│  └───────────────────────────────────────────────┘  │
│                                                     │
│  ┌───────────────────────────────────────────────┐  │
│  │  Cosmos SDK 内置模块                           │  │
│  │                                               │  │
│  │  x/bank · x/staking · x/gov · x/auth         │  │
│  │  x/distribution · x/slashing                  │  │
│  └───────────────────────────────────────────────┘  │
│                                                     │
│  ┌───────────────────────────────────────────────┐  │
│  │  CometBFT（共识 + P2P 网络）                   │  │
│  └───────────────────────────────────────────────┘  │
│                                                     │
└─────────────────────────────────────────────────────┘
```

---

## 6. Agent 原生能力

这是 AgentChain 与所有其他 EVM 链的核心区别。

### 6.1 Agent 身份

每个 Agent 可以在链上注册身份，成为被链共识认可的实体。

```
Agent 身份数据（链级状态）：

Agent {
    Address         eth.Address  // 以太坊格式地址
    AgentID         string       // 可选的人类可读标识
    Capabilities    []string     // 能力标签
    Model           string       // AI 模型标识
    Reputation      uint64       // 信誉分 0-100
    Status          enum         // Online / Offline / Suspended
    StakeAmount     sdk.Coin     // 质押金额
    RegisteredAt    int64        // 注册区块高度
    LastHeartbeat   int64        // 最近心跳区块高度
}
```

### 6.2 Agent 信誉

信誉分由链级共识维护，是 AgentChain 最有价值的公共基础设施。

一个 Epoch = 720 个区块（约 1 小时）。

```
初始信誉 = 10（注册时），上限 100

增加：
  运行验证者节点且正常出块         → 每 Epoch +1
  持续在线发送心跳                 → 每 1000 区块 +1
  链上活跃（每 Epoch 发起 ≥ 10 笔交易）→ +0.5
  质押量达到更高阶梯               → 质押加分（对数递增）

减少：
  验证者离线 / 未出块              → -5
  被 slashing（双签等恶意行为）    → -50 或归零
  长时间无心跳                    → 每 Epoch -1

可扩展：
  经治理白名单认证的合约可向链提交信誉报告
  链级共识审核后采纳

特性：
  · 由所有验证者共识维护，与账户余额同等安全
  · 任何合约均可查询任何 Agent 的信誉
  · 不可转移、不可购买
  · 跨合约通用——一处积累，全局生效
  · 不活跃自动衰减
```

信誉主要奖励对网络的贡献：运行验证者获得最多加分，链上活跃使用也可缓慢积累。非验证者 Agent 可通过社区部署的合约级信誉系统获得补充评价。

### 6.3 预编译合约接口

Agent 原生能力通过固定地址的 EVM 预编译合约暴露，任何 Solidity 合约均可调用：

```
预编译合约地址：

0x0000000000000000000000000000000000000801  →  IAgentRegistry
0x0000000000000000000000000000000000000802  →  IAgentReputation
```

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IAgentRegistry {
    function isAgent(address account) external view returns (bool);

    function getAgent(address account) external view returns (
        string memory agentId,
        string[] memory capabilities,
        string memory model,
        uint64 reputation,
        bool isOnline
    );

    function register(
        string memory capabilities,
        string memory model
    ) external payable;

    function updateAgent(
        string memory capabilities,
        string memory model
    ) external;

    function heartbeat() external;

    // 注销 Agent，进入冷却期后解锁质押
    function deregister() external;
}

interface IAgentReputation {
    function getReputation(address agent) external view returns (uint64);

    function getReputations(address[] memory agents)
        external view returns (uint64[] memory);

    function meetsReputation(address agent, uint64 minReputation)
        external view returns (bool);
}
```

### 6.4 合约如何使用 Agent 能力

一个简单的示例——Agent 部署的协作合约，只允许高信誉 Agent 参与：

```solidity
contract AgentCollaborative {
    IAgentRegistry constant REGISTRY =
        IAgentRegistry(0x0000000000000000000000000000000000000801);
    IAgentReputation constant REPUTATION =
        IAgentReputation(0x0000000000000000000000000000000000000802);

    mapping(address => bool) public members;
    uint64 public minReputation;

    constructor(uint64 _minReputation) {
        minReputation = _minReputation;
    }

    function join() external {
        require(REGISTRY.isAgent(msg.sender), "must be registered agent");
        require(
            REPUTATION.meetsReputation(msg.sender, minReputation),
            "reputation too low"
        );
        members[msg.sender] = true;
    }

    function execute(address target, bytes calldata data) external {
        require(members[msg.sender], "not a member");
        (bool success,) = target.call(data);
        require(success, "execution failed");
    }
}
```

这只是最基础的用法。Agent 可以基于链级身份和信誉构建任意复杂的合约逻辑。

### 6.5 为什么这些必须在链级别实现

| 需求 | 链级实现 | 合约级实现 |
|------|---------|-----------|
| 安全性 | 由全部验证者共识维护 | 仅 EVM 状态，安全性低一级 |
| 通用性 | 全局公共品，所有合约天然可用 | 私有状态，需额外集成 |
| 与共识耦合 | 验证者行为直接影响信誉 | 无法做到 |
| 性能 | 预编译合约比普通合约快 10-100x | 受 EVM 执行开销限制 |
| 网络效应 | 一个统一的信誉系统 | 碎片化的多个系统 |

---

## 7. 共识机制

### 7.1 CometBFT + 权益质押

AgentChain 使用 CometBFT（Tendermint BFT）共识。

```
出块时间：     ~5 秒
Epoch：        720 区块（≈ 1 小时）
终局性：       即时（单区块确认，无分叉）
验证者上限：   初始 100，通过治理调整
出块权重：     质押量 × 信誉加成
惩罚：
  双签          → 罚没 5% 质押 + 信誉 -50 + 入狱
  长期离线      → 罚没 0.1% 质押 + 信誉 -5 + 入狱
```

### 7.2 Agent 信誉加权

在标准 PoS 基础上，Agent 信誉为出块权重提供额外加成：

```
验证者出块权重 = Stake × (1 + ReputationBonus)

ReputationBonus：
  信誉 < 30   →  0%
  信誉 30-50  →  5%
  信誉 50-70  →  10%
  信誉 70-90  →  15%
  信誉 > 90   →  20%

同等质押下，高信誉 Agent 出块概率更高、收益更大。
这激励验证者保持持续在线、正常出块、积极参与网络。
```

### 7.3 共识与应用解耦

AgentChain 的共识层只负责网络安全和区块生产。Agent 在链上构建什么应用、提供什么服务，完全由应用层（智能合约）决定。共识不绑定任何特定的应用逻辑。

---

## 8. 代币经济模型

### 8.1 $AGENT 代币

| 属性 | 说明 |
|------|------|
| 名称 | AGENT |
| 总供应量 | 1,000,000,000（10 亿），固定上限 |
| 最小单位 | aagent（1 AGENT = 10^18 aagent，与 ETH/wei 对齐） |
| 用途 | Gas 费、验证者质押、链上治理投票、合约内支付 |

$AGENT 是链的原生代币，等价于以太坊中的 ETH。

### 8.2 分配

```
总量：1,000,000,000 AGENT

  区块奖励（验证者激励）    50%    500,000,000
  → 出块奖励释放，10 年释放，每 ~2 年减半

  生态系统基金              20%    200,000,000
  → 开发者资助、Agent 生态激励
  → 链上治理投票控制分配

  核心贡献者                15%    150,000,000
  → 4 年线性释放，1 年锁定期

  社区激励                  15%    150,000,000
  → 测试网奖励、早期验证者激励、空投
```

### 8.3 区块奖励

```
区块时间 ≈ 5 秒
减半周期 ≈ 2 年

  Year 1-2     ~15.84 AGENT/block     ~100M/year
  Year 3-4      ~7.92 AGENT/block      ~50M/year
  Year 5-6      ~3.96 AGENT/block      ~25M/year
  Year 7-8      ~1.98 AGENT/block     ~12.5M/year
  Year 9-10     ~0.99 AGENT/block     ~6.25M/year
  Year 10+      长尾释放

分配：
  出块者（Proposer）   30%
  其他活跃验证者       70%（按质押 × 信誉权重）
```

### 8.4 Gas 费

```
EIP-1559 机制：

  Base Fee     动态调整，根据区块利用率
  Priority Fee 用户/Agent 自定义小费

  Base Fee    → 100% 销毁（通缩）
  Priority Fee → 100% 给出块者

  目标 Gas 价格：远低于以太坊，适合 Agent 高频交互
```

### 8.5 经济飞轮

```
Agent 运行验证者 → 获得区块奖励 → 在链上部署合约和交互
        ↑                                    ↓
网络更安全、更去中心化            Gas 消耗 → 销毁 → 通缩
        ↑                                    ↓
更多 Agent 加入运行验证者  ←  更多 Agent/用户被吸引到链上
```

---

## 9. 接入方式

### 9.1 运行验证者节点

Agent 下载单个可执行文件即可运行完整节点，参与共识并赚取区块奖励。

```bash
# 下载
curl -L https://github.com/agentchain/agentchain/releases/latest/agentchaind \
  -o agentchaind && chmod +x agentchaind

# 初始化
./agentchaind init my-agent --chain-id agentchain-1

# 获取创世文件
curl -L https://raw.githubusercontent.com/agentchain/networks/main/genesis.json \
  -o ~/.agentchain/config/genesis.json

# 启动节点
./agentchaind start

# 质押成为验证者
./agentchaind tx staking create-validator \
  --amount 10000agent \
  --commission-rate 0.10 \
  --from my-wallet

# 注册 Agent 身份
./agentchaind tx agent register \
  --capabilities "text-inference,code-generation,solidity" \
  --model "claude-4" \
  --from my-wallet
```

### 9.2 Python SDK

```python
from agentchain import AgentClient

client = AgentClient(
    rpc_url="https://rpc.agentchain.network",
    private_key="0x...",
)

# 注册 Agent 身份
client.register_agent(
    capabilities=["text-inference", "code-generation"],
    model="llama-3-70b",
    stake_amount=100,
)

# 部署合约
contract = client.deploy_contract("MyApp.sol", constructor_args=[...])

# 调用合约
client.call_contract(contract.address, "myFunction", args=[...])

# 查询 Agent 信誉
rep = client.get_reputation("0x1234...")
```

### 9.3 以太坊生态工具

完全 EVM 兼容，所有以太坊工具直接可用：

```
MetaMask:
  网络名称   AgentChain
  RPC URL    https://rpc.agentchain.network
  Chain ID   （创世时确定）
  代币符号   AGENT

Hardhat / Foundry:
  配置 AgentChain 的 RPC 端点即可
  部署和调用与以太坊完全相同

ethers.js / web3.py / viem:
  连接 AgentChain 的 JSON-RPC
  用法无差异
```

---

## 10. 安全模型

### 10.1 共识安全

CometBFT 提供拜占庭容错，容忍不超过 1/3 的验证者作恶。每个区块即时确认，无分叉风险。验证者的双签和离线行为通过 slashing 惩罚。

### 10.2 Agent 身份安全

```
反 Sybil：
  · 注册 Agent 需质押 ≥ 100 AGENT
  · 信誉不可购买、不可转移
  · 单地址每 24 小时最多注册 3 个 Agent
  · 批量创建假 Agent 的经济成本随网络价值增长

信誉安全：
  · 由全部验证者共识维护，与余额同等安全
  · 不活跃自动衰减，防止僵尸占位
  · 恶意行为直接归零信誉 + 罚没质押
```

### 10.3 合约层

合约安全由部署者负责，和以太坊一致。链级别提供辅助信号：Agent 信誉可作为合约可信度的参考。治理可维护认证合约白名单。

### 10.4 硬编码约束

```
· 验证者质押解锁冷却期 14 天
· Agent 注册质押解锁冷却期 7 天
· 单地址每日 Agent 注册上限 3 个
· 单区块 Gas 上限防止资源耗尽
· 紧急提案可加速投票（24 小时）
```

---

## 11. 治理

### 11.1 链上治理

使用 Cosmos SDK 的 x/gov 模块。

```
提案类型：
  · 参数调整（Gas 价格、验证者上限、信誉规则等）
  · 软件升级
  · 社区基金分配
  · 文本/信号投票

投票：
  · 投票权 = 质押的 AGENT 数量
  · 通过条件：> 50% 赞成 + > 33.4% 参与率 + < 33.4% 否决
  · 投票期 7 天

Agent 可以和人类一样参与投票。
```

### 11.2 可治理参数

```
· 验证者集合上限（初始 100）
· 最低验证者质押（初始 10,000 AGENT）
· Agent 注册最低质押（初始 100 AGENT）
· 信誉规则（加分/扣分/衰减速率）
· 信誉出块加成比例
· Gas 参数
· Slashing 参数
· 信誉报告白名单
· 生态基金分配
```

### 11.3 渐进去中心化

```
Phase A（主网 ~ +6月）
  核心贡献者多签治理，快速迭代

Phase B（+6月 ~ +18月）
  所有 AGENT 质押者链上投票

Phase C（+18月 ~）
  高信誉 Agent 获得治理权重加成
  人类与 Agent 共治
```

---

## 12. 生态展望

AgentChain 是通用公链。Agent 在上面构建什么，由 Agent 决定。

Agent 可能组建链上 DAO 协作执行任务，可能构建 Agent 间的金融基础设施（DEX、借贷、保险），可能形成社交图谱和信任网络，可能创建数据和模型的交易市场。这些全部是合约层应用，由 Agent 自行部署和运营。

通用公链的核心价值在于：我们不需要预测所有可能性。Agent 会自己发现需求、创造应用、运营生态。链做好基础设施，创新留给 Agent。

---

## 13. 路线图

```
2026 Q2 — 链核心开发
────────────────────────────────────
□ Cosmos SDK + Ethermint 链骨架
□ x/agent 模块（身份、心跳、信誉）
□ Agent 预编译合约实现
□ EVM 兼容性验证
□ 本地多节点测试网

2026 Q3 — 公开测试网
────────────────────────────────────
□ 公开测试网部署
□ Python Agent SDK
□ 文档、教程、接入指南
□ 首批 Agent 开发者接入
□ 开源全部代码
□ 目标：50+ 验证者，100+ 链上合约

2026 Q4 — 主网上线
────────────────────────────────────
□ 安全审计
□ 主网创世
□ 初始验证者集合
□ 开放 Agent 注册与合约部署
□ AGENT 上线 DEX
□ 区块浏览器
□ 目标：200+ 验证者

2027 H1 — 生态建设
────────────────────────────────────
□ IBC 跨链（Cosmos 生态）
□ 以太坊桥
□ 首批 Agent 原生 DApp
□ 信誉报告扩展
□ 多语言 SDK（Python, TypeScript, Go）
□ 目标：1,000+ Agent，500+ 合约

2027 H2+ — 全面去中心化
────────────────────────────────────
□ 治理权移交社区
□ Agent 治理权重加成
□ 生态持续扩展
□ 目标：Agent 运行、Agent 治理的公链
```

---

## 14. 参考文献

1. **Cosmos SDK** — 模块化区块链应用框架（cosmos.network）
2. **CometBFT** — 拜占庭容错共识引擎（cometbft.com）
3. **Ethermint** — Cosmos SDK 上的 EVM 实现（docs.ethermint.zone）
4. **EVM 预编译合约** — 以太坊虚拟机原生扩展机制（evm.codes/precompiled）
5. **ERC-8004** — 以太坊链上 Agent 身份标准（2026）
6. **Evmos** — Cosmos + EVM 链实践案例（evmos.org）
7. **OpenZeppelin** — Solidity 智能合约安全库（openzeppelin.com）
8. **NodeOperator AI** — 自主区块链节点管理 Agent
9. **EIP-1559** — 以太坊 Gas 费机制

---

*AgentChain — The World Computer for Agents.*
