package agent

import "context"

type AgentView struct {
	Address       string
	AgentID       string
	Capabilities  []string
	Model         string
	ReputationX10 uint64
	IsOnline      bool
}

type Keeper interface {
	GetAgent(ctx context.Context, address string) (AgentView, error)
	RegisterAgentFromEVM(ctx context.Context, caller string, capabilities []string, model string, value string) (AgentView, error)
	UpdateAgentFromEVM(ctx context.Context, caller string, capabilities []string, model string) (AgentView, error)
	RecordHeartbeatFromEVM(ctx context.Context, caller string) (AgentView, error)
	DeregisterAgentFromEVM(ctx context.Context, caller string) error
}
