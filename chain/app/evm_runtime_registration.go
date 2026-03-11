package app

import agentprecompile "github.com/agentchain/agentchain/chain/precompiles/agent"

type EVMRuntimeRegistrationPlan struct {
	RuntimeKind string
	Contracts   []agentprecompile.RegistrationPlan
}

func DefaultEVMRuntimeRegistrationPlan() EVMRuntimeRegistrationPlan {
	return EVMRuntimeRegistrationPlan{
		RuntimeKind: "ethermint-compatible",
		Contracts:   agentprecompile.DefaultRegistrationPlans(),
	}
}

type EVMRuntimeRegistrar interface {
	RegisterPrecompile(contract agentprecompile.RuntimeContract) error
}

func RegisterAgentPrecompiles(runtime EVMRuntimeRegistrar, keeper agentprecompile.Keeper) error {
	return agentprecompile.RegisterWithRuntime(runtime, keeper)
}
