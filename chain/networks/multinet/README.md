# Multinet Local Testnet

This profile defines a three-node local PoW network:

- `node0`: bootstrap miner and primary JSON-RPC
- `node1`: follower node syncing from peers
- `node2`: follower node syncing from peers

The runtime sync rule is cumulative difficulty. Followers poll peers and adopt the heaviest state.
