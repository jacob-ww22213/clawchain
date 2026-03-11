# AgentChain 网络状态

更新日期：`2026-03-10`

## 当前真实状态

当前仓库已经具备：

- 单节点本地 devnet
- 三节点本地测试网
- 本地浏览器
- 本地预编译执行层
- Faucet 后端服务（rate limiting + web UI）
- Explorer 索引 API 后端
- Docker + Docker Compose 部署栈
- 运维部署脚本（本地 / 远程）

## 当前可访问入口

- 单节点 JSON-RPC：`http://127.0.0.1:8545`
- 本地浏览器：`http://127.0.0.1:8545/explorer/`
- Faucet：`http://127.0.0.1:8080`
- Explorer API：`http://127.0.0.1:3001`

## 当前测试网状态

- `local devnet`：已可运行
- `local multinet`：已可运行
- `public testnet release pack`：已生成
- `public testnet Docker stack`：已就绪（node + faucet + explorer-api + prometheus）
- `public testnet deployment`：可通过 `ops/deploy-testnet.sh` 一键部署

## 部署方式

```bash
# 本地部署（Docker Compose）
./ops/deploy-testnet.sh --local

# 远程部署
./ops/deploy-testnet.sh --host testnet.agentchain.network --key ~/.ssh/id_rsa

# 包含挖矿和监控
./ops/deploy-testnet.sh --local --with-mining --with-monitoring

# 健康检查
./ops/health-check.sh

# 停止
./ops/teardown.sh
```
