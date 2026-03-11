package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/agentchain/agentchain/chain/x/agent/types"
)

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(k Keeper) msgServer {
	return msgServer{Keeper: k}
}

func (m msgServer) RegisterAgent(ctx context.Context, msg *types.MsgRegisterAgent) (*types.MsgRegisterAgentResponse, error) {
	sender, err := sdk.AccAddressFromBech32(msg.Sender)
	if err != nil {
		return nil, err
	}

	agent, err := m.Keeper.RegisterAgent(
		ctx,
		sender,
		msg.AgentId,
		msg.Capabilities,
		msg.Model,
		msg.StakeAmount,
		msg.IsValidator,
	)
	if err != nil {
		return nil, err
	}

	return &types.MsgRegisterAgentResponse{Agent: agent}, nil
}

func (m msgServer) UpdateAgent(ctx context.Context, msg *types.MsgUpdateAgent) (*types.MsgUpdateAgentResponse, error) {
	agent, err := m.Keeper.UpdateAgent(ctx, msg.Sender, msg.AgentId, msg.Capabilities, msg.Model)
	if err != nil {
		return nil, err
	}

	return &types.MsgUpdateAgentResponse{Agent: agent}, nil
}

func (m msgServer) Heartbeat(ctx context.Context, msg *types.MsgHeartbeat) (*types.MsgHeartbeatResponse, error) {
	agent, err := m.Keeper.RecordHeartbeat(ctx, msg.Sender)
	if err != nil {
		return nil, err
	}

	return &types.MsgHeartbeatResponse{Agent: agent}, nil
}

func (m msgServer) DeregisterAgent(ctx context.Context, msg *types.MsgDeregisterAgent) (*types.MsgDeregisterAgentResponse, error) {
	agent, err := m.Keeper.DeregisterAgent(ctx, msg.Sender)
	if err != nil {
		return nil, err
	}

	return &types.MsgDeregisterAgentResponse{CooldownReleaseBlock: agent.CooldownReleaseBlock}, nil
}
