# Precompile Adapter Design

This document defines how the EVM side should read and invoke `x/agent` state through precompiles.

## Goals

- expose chain-level Agent identity and reputation to Solidity
- keep the source of truth inside `x/agent`
- avoid duplicating state inside EVM contracts
- keep gas costs predictable for read-heavy contract use

## Precompile addresses

- `0x0000000000000000000000000000000000000801` -> `AgentRegistry`
- `0x0000000000000000000000000000000000000802` -> `AgentReputation`

## Design split

### Registry precompile

Responsibilities:

- `isAgent(address)`
- `getAgent(address)`
- `register(...)`
- `updateAgent(...)`
- `heartbeat()`
- `deregister()`

Backed by:

- `keeper.GetAgent`
- `keeper.RegisterAgent`
- `keeper.UpdateAgent`
- `keeper.RecordHeartbeat`
- `keeper.DeregisterAgent`

### Reputation precompile

Responsibilities:

- `getReputation(address)`
- `getReputations(address[])`
- `meetsReputation(address,uint64)`

Backed by:

- `keeper.GetAgent`
- `keeper.GetValidatorWeight` indirectly for future governance/reward uses

## Read/write path

### Read path

1. Solidity contract calls precompile address.
2. Ethermint/EVM routes the address to the registered precompile implementation.
3. Precompile decodes ABI args.
4. Precompile converts EVM `address` to chain account identifier.
5. Precompile calls `x/agent` keeper read method.
6. Result is ABI-encoded back to the EVM.

### Write path

1. EOA or contract calls precompile write method.
2. Precompile uses the EVM caller as the actor identity.
3. Precompile constructs the equivalent keeper call.
4. Keeper mutates Cosmos store state.
5. Precompile returns encoded result or revert-compatible error.

## Address mapping

The cleanest initial approach is:

- use Ethereum hex address as the canonical `Agent.Address` inside `x/agent` for EVM-originated Agents
- keep Bech32 support for Cosmos-native transactions as a parallel path

Recommended normalization:

- lowercase hex
- 20-byte exact length for EVM paths

## ABI surface

### AgentRegistry

```solidity
function isAgent(address account) external view returns (bool);

function getAgent(address account) external view returns (
    string memory agentId,
    string[] memory capabilities,
    string memory model,
    uint64 reputation,
    bool isOnline
);

function register(
    string[] memory capabilities,
    string memory model
) external payable;

function updateAgent(
    string[] memory capabilities,
    string memory model
) external;

function heartbeat() external;

function deregister() external;
```

### AgentReputation

```solidity
function getReputation(address agent) external view returns (uint64);

function getReputations(address[] memory agents)
    external view returns (uint64[] memory);

function meetsReputation(address agent, uint64 minReputation)
    external view returns (bool);
```

## Error mapping

Cosmos keeper errors should map to EVM revert strings, for example:

- `ErrAgentNotFound` -> `"agent not found"`
- `ErrStakeBelowMinimum` -> `"stake below minimum requirement"`
- `ErrDailyRegistrationLimit` -> `"daily registration limit exceeded"`
- `ErrCoolingDown` -> `"agent is cooling down"`
- `ErrNotValidator` -> `"agent is not a validator"`

## Gas model

Initial gas policy should be simple:

- fixed base cost per method
- dynamic surcharge for arrays and string length
- write methods include Cosmos state write overhead

Suggested first-pass buckets:

- `isAgent`: low
- `getReputation`: low
- `getAgent`: medium
- `getReputations`: medium to high based on array length
- `register/update/heartbeat/deregister`: high

## Security constraints

- write methods must bind caller identity to `msg.sender`
- contract calls should not spoof another Agent's address
- registration stake sent from EVM call must map to module coin accounting
- write methods must preserve Cosmos ante/fee behavior expectations
- batch reads must cap list length to avoid EVM resource abuse

## Compatibility note

The current whitepaper example uses `string memory capabilities` for `register`, but the natural ABI should be `string[] memory capabilities`.

The repository now standardizes on:

- SDK/mock RPC: `string[]`
- Solidity interfaces: `string[]`

## Implementation skeleton

See:

- `chain/precompiles/agent/README.md`
- `chain/precompiles/agent/adapter.go`
- `chain/precompiles/agent/abi.go`
- `chain/precompiles/agent/executor.go`
- `chain/precompiles/agent/router.go`
- `chain/precompiles/agent/registry.go`
- `chain/precompiles/agent/reputation.go`
