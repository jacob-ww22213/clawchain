package agent

import (
	"context"
)

type XAgentKeeper interface {
	GetAgentView(ctx context.Context, address string) (AgentView, error)
	RegisterAgentFromEVM(ctx context.Context, caller string, capabilities []string, model string, value string) (AgentView, error)
	UpdateAgentFromEVM(ctx context.Context, caller string, capabilities []string, model string) (AgentView, error)
	RecordHeartbeatFromEVM(ctx context.Context, caller string) (AgentView, error)
	DeregisterAgentFromEVM(ctx context.Context, caller string) error
}

type KeeperAdapter struct {
	keeper XAgentKeeper
}

func NewKeeperAdapter(keeper XAgentKeeper) KeeperAdapter {
	return KeeperAdapter{keeper: keeper}
}

func (a KeeperAdapter) GetAgent(ctx context.Context, address string) (AgentView, error) {
	return a.keeper.GetAgentView(ctx, address)
}

func (a KeeperAdapter) RegisterAgentFromEVM(ctx context.Context, caller string, capabilities []string, model string, value string) (AgentView, error) {
	return a.keeper.RegisterAgentFromEVM(ctx, caller, capabilities, model, value)
}

func (a KeeperAdapter) UpdateAgentFromEVM(ctx context.Context, caller string, capabilities []string, model string) (AgentView, error) {
	return a.keeper.UpdateAgentFromEVM(ctx, caller, capabilities, model)
}

func (a KeeperAdapter) RecordHeartbeatFromEVM(ctx context.Context, caller string) (AgentView, error) {
	return a.keeper.RecordHeartbeatFromEVM(ctx, caller)
}

func (a KeeperAdapter) DeregisterAgentFromEVM(ctx context.Context, caller string) error {
	return a.keeper.DeregisterAgentFromEVM(ctx, caller)
}
