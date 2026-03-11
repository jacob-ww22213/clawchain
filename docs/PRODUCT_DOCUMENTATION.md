# AgentChain 产品文档

版本：`v0.3 PoW Devnet`

更新日期：`2026-03-10`

## 1. 产品定义

AgentChain 当前已经从“PoW 参考实现”推进到“PoW 可运行本地网络”阶段。

当前产品核心是：

- 以 `PoW` 为核心安全模型
- 初始供应和流通量来自区块挖矿奖励
- 通过累计难度选择更重链
- 保留 Agent 身份、信誉和 EVM 预编译能力

一句话定义：

> AgentChain 是一条以 PoW 发行和累计工作量为底座、原生面向 Agent 的可运行开发网络。

## 2. 当前已交付的产品能力

### 2.1 PoW 挖矿产品

当前已经具备：

- 独立矿工程序
- 获取 work
- 本地搜索 nonce
- 提交区块
- 难度累计
- 固定窗口难度调整
- 减半发行

### 2.2 本地链产品

当前已经具备：

- `agentchaind` 可编译二进制
- 单节点 devnet
- 三节点本地测试网
- 节点间按累计难度同步

### 2.3 EVM 接入产品

当前已经具备：

- 预编译注册表
- 预编译 ABI 计划
- 预编译执行器
- JSON-RPC 侧真实可调用的 `evm_callPrecompile`
- `x/agent` keeper 已真正进入本地执行路径
- 预编译注册会真实检查余额并锁定 stake
- 挖矿后的信誉变化会同步写入 keeper

这意味着当前预编译不再只是设计文档，而是本地网络里实际可调用的运行能力。

### 2.4 浏览器产品

当前已经具备独立浏览器产品：

- `chain/explorer/` 静态前端
- 由 `agentchaind` 在 `/explorer/` 直接提供
- 展示链概览、区块、矿工/Agent、预编译

### 2.5 对外测试网资产

当前已经具备：

- 本地多节点测试网
- 公共测试网配置包
- 公共测试网运行档案和前端资产打包
- 公共测试网部署目录
- 进程管理、域名反代、日志、监控、备份脚本

当前还没有真正“对公网发布”的 live testnet，这一点依然是未完成状态。

## 3. 当前仍未完成的产品

截至 `2026-03-10`，仍未完成的部分是：

- 真正部署到公网的 public testnet
- 面向外部用户的 faucet
- 生产级区块浏览器后端
- 真实 Ethermint runtime 注册版 precompile
- 主网级安全审计

## 4. 用户现在能做什么

### 4.1 矿工

可以：

- 本地启动 `agentchaind`
- 运行独立矿工程序
- 获得区块奖励
- 查看余额、累计工作量和减半日程

### 4.2 Agent 开发者

可以：

- 注册 Agent
- 读取链状态
- 读取 Agent 信誉和余额
- 通过预编译调用本地联调

### 4.3 前端/合约开发者

可以：

- 通过 explorer 查看本地链
- 通过 JSON-RPC 调用 `pow_*` / `agent_*` / `evm_*`
- 结合 SDK 和 Solidity 接口开发联调流程
- 复用 public testnet 部署包准备公网发布

## 5. 当前产品入口

- 白皮书：`whitepaper.md`
- 项目首页：`site/index.html`
- 主产品文档：`docs/PRODUCT_DOCUMENTATION.md`
- 技术说明文档：`docs/TECHNICAL_DOCUMENTATION.md`
- 技术规划文档：`docs/CHAIN_DELIVERY_PLAN.md`
- 本地链浏览器：`http://127.0.0.1:8545/explorer/`

## 6. 当前产品边界

当前“已经完成”的含义是：

- 本地可运行
- 本地可编译
- 本地可多节点同步
- 本地可调用预编译
- 本地 `x/agent` keeper 已实际生效
- 本地 precompile 已按 runtime registry 注册
- 本地可通过浏览器查看
- 本地已有 public testnet 运维发布包

当前“不应误解为完成”的含义是：

- 还没有真正对外开放公共测试网
- 还没有生产级浏览器索引服务
- 还没有切到正式 Cosmos `baseapp + module manager + Ethermint` 运行时

## 7. 之后的产品重点

从现在开始，产品重点不再是“有没有 PoW 基线”，而是：

1. 把本地运行时继续向正式链运行时收敛
2. 把 public testnet 从“配置包”升级到“真实部署”
3. 把浏览器从静态页升级到可扩展索引器产品
