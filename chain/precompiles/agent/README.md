# Agent Precompile Runtime

This directory now contains the runtime-facing precompile registration layer for wiring EVM precompiles to the `x/agent` keeper.

## Layout

- `addresses.go`: fixed precompile addresses
- `interfaces.go`: keeper-facing interfaces
- `registry.go`: registry precompile method mapping
- `reputation.go`: reputation precompile method mapping
- `runtime_registry.go`: runtime registration and dispatch contracts

## Execution model

The runtime flow is now:

1. register contracts into an EVM-compatible runtime registrar
2. dispatch by fixed address at runtime
3. decode and normalize the invocation
4. call keeper methods
5. translate errors to EVM reverts

The current local Go runtime already uses this registration model. The remaining step for the final chain app is binding `RegisterWithRuntime(...)` to the exact Ethermint precompile registrar used in the production EVM module.
