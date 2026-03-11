package agent

import "context"

type RegistryPrecompile struct {
	keeper Keeper
}

func NewRegistryPrecompile(keeper Keeper) RegistryPrecompile {
	return RegistryPrecompile{keeper: keeper}
}

func (p RegistryPrecompile) IsAgent(ctx context.Context, account string) (bool, error) {
	_, err := p.keeper.GetAgent(ctx, account)
	if err != nil {
		return false, nil
	}
	return true, nil
}

func (p RegistryPrecompile) GetAgent(ctx context.Context, account string) (AgentView, error) {
	return p.keeper.GetAgent(ctx, account)
}

func (p RegistryPrecompile) Register(ctx context.Context, caller string, capabilities []string, model string, value string) (AgentView, error) {
	return p.keeper.RegisterAgentFromEVM(ctx, caller, capabilities, model, value)
}

func (p RegistryPrecompile) UpdateAgent(ctx context.Context, caller string, capabilities []string, model string) (AgentView, error) {
	return p.keeper.UpdateAgentFromEVM(ctx, caller, capabilities, model)
}

func (p RegistryPrecompile) Heartbeat(ctx context.Context, caller string) (AgentView, error) {
	return p.keeper.RecordHeartbeatFromEVM(ctx, caller)
}

func (p RegistryPrecompile) Deregister(ctx context.Context, caller string) error {
	return p.keeper.DeregisterAgentFromEVM(ctx, caller)
}
