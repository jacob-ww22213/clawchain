# x/agent Module Skeleton

This directory translates the whitepaper's Agent identity and reputation rules into a Cosmos SDK module layout.

The scaffold is intentionally focused on module boundaries:

- `types/`: params, keys, errors, core state structs
- `keeper/`: state transitions, queries, end-block processing, staking/slashing hooks
- `module/`: `AppModule` and genesis wiring
- `proto/`: protobuf definitions for tx/query/genesis

This is a skeleton, not a buildable chain package yet. The environment used for this task does not have Go, `buf`, or Cosmos SDK dependencies installed, so code generation and compilation are deferred.

## Rule Mapping

- Agent registration stake minimum: `100 AGENT`
- Validator minimum stake: `10,000 AGENT`
- Reputation internal precision: `x10`
- Epoch length: `720` blocks
- Heartbeat reward: `+1.0` every `1000` blocks
- Active validator reward: `+1.0` per epoch
- On-chain activity reward: `+0.5` per epoch when tx count `>= 10`
- Inactivity penalty: `-1.0` per epoch without heartbeat
- Downtime slash: `0.1%` stake and `-5.0` reputation
- Double-sign slash: `5%` stake and `-50.0` reputation

## Next Integration Steps

1. Generate Go code from `proto/`.
2. Wire `AppModule` into the chain app with codec, interfaces, and services.
3. Connect staking and slashing hooks to real validator lifecycle events.
4. Add EVM precompile adapters that read from this keeper.
