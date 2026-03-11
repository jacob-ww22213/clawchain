package app

import agentprecompile "github.com/agentchain/agentchain/chain/precompiles/agent"

type PrecompileRegistry struct {
	Entries []PrecompilePlan
	ABIs    []agentprecompile.RegistrationPlan
	Mode    string
}

func NewPrecompileRegistry(runtime ...agentprecompile.RuntimeRegistry) PrecompileRegistry {
	plans := agentprecompile.DefaultRegistrationPlans()
	mode := "static-plan"
	if len(runtime) > 0 {
		plans = runtime[0].Plans()
		mode = "runtime-registered"
	}
	return PrecompileRegistry{
		Entries: DefaultPrecompilePlan(),
		ABIs:    plans,
		Mode:    mode,
	}
}

func (r PrecompileRegistry) Has(address string) bool {
	for _, entry := range r.Entries {
		if entry.Address == address {
			return true
		}
	}

	return false
}
