# Public Testnet Profile

This directory contains the publishable deployment profile for the next public AgentChain PoW testnet.

Included assets:

- `chain.json`: network identity and PoW parameters
- `env/public-testnet.env.example`: node and domain environment variables
- `systemd/*`: process management for the node and nightly backups
- `nginx/agentchain-testnet.conf`: domain routing for RPC, explorer, and metrics
- `monitoring/*`: Prometheus scrape config and alert rules
- `logrotate/agentchaind`: log retention policy
- `scripts/backup-state.sh`: archive and retention-based backup
- `scripts/restore-state.sh`: restore workflow
- `scripts/validate-node.sh`: release verification against health, status, metrics, and precompiles

Deployment model:

- bootstrap miners and public RPC operators replace validators
- `agentchaind` serves JSON-RPC, explorer, health, status, and metrics on one listener
- nginx exposes public domains and can be terminated behind TLS
- Prometheus scrapes `/metrics`
- backups are taken by `systemd` timer

This is still a deployment kit, not a live public testnet.
