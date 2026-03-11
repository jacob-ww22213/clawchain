package app

import agentprecompile "github.com/agentchain/agentchain/chain/precompiles/agent"

type PrecompilePlan struct {
	Address string
	Name    string
}

func DefaultPrecompilePlan() []PrecompilePlan {
	return []PrecompilePlan{
		{
			Address: agentprecompile.RegistryAddress,
			Name:    "AgentRegistry",
		},
		{
			Address: agentprecompile.ReputationAddress,
			Name:    "AgentReputation",
		},
	}
}
