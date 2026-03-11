package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/agentchain/agentchain/chain/x/agent/types"
)

func (k Keeper) UpdateAgent(
	ctx context.Context,
	address string,
	agentID string,
	capabilities []string,
	model string,
) (types.Agent, error) {
	agent, err := k.GetAgent(ctx, address)
	if err != nil {
		return types.Agent{}, err
	}

	if agent.Status == types.AgentStatusCoolingDown {
		return types.Agent{}, types.ErrCoolingDown
	}

	if agentID != "" {
		agent.AgentId = agentID
	}

	if capabilities != nil {
		agent.Capabilities = capabilities
	}

	if model != "" {
		agent.Model = model
	}

	return agent, k.SetAgent(ctx, agent)
}

func (k Keeper) RecordHeartbeat(ctx context.Context, address string) (types.Agent, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return types.Agent{}, err
	}

	agent, err := k.GetAgent(ctx, address)
	if err != nil {
		return types.Agent{}, err
	}

	if agent.Status == types.AgentStatusCoolingDown {
		return types.Agent{}, types.ErrCoolingDown
	}

	currentBlock := sdk.UnwrapSDKContext(ctx).BlockHeight()
	currentMilestone := uint64(currentBlock) / params.HeartbeatRewardEveryBlocks
	previousMilestone := uint64(agent.LastHeartbeatReward) / params.HeartbeatRewardEveryBlocks
	if currentMilestone > previousMilestone {
		agent.ReputationX10 = clampReputation(
			agent.ReputationX10+(currentMilestone-previousMilestone)*10,
			params.MaxReputationX10,
		)
		agent.LastHeartbeatReward = currentBlock
	}

	agent.LastHeartbeat = currentBlock
	if !agent.Jailed {
		agent.Status = types.AgentStatusOnline
	}

	return agent, k.SetAgent(ctx, agent)
}

func (k Keeper) RecordTransactions(ctx context.Context, address string, txCount uint64) (types.Agent, error) {
	agent, err := k.GetAgent(ctx, address)
	if err != nil {
		return types.Agent{}, err
	}

	agent.EpochTxCount += txCount
	return agent, k.SetAgent(ctx, agent)
}

func (k Keeper) DeregisterAgent(ctx context.Context, address string) (types.Agent, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return types.Agent{}, err
	}

	agent, err := k.GetAgent(ctx, address)
	if err != nil {
		return types.Agent{}, err
	}

	if agent.Status == types.AgentStatusCoolingDown {
		return types.Agent{}, types.ErrCoolingDown
	}

	agent.Status = types.AgentStatusCoolingDown
	agent.IsValidator = false
	agent.Jailed = false
	agent.CooldownReleaseBlock = sdk.UnwrapSDKContext(ctx).BlockHeight() + int64(params.DeregistrationCooldownBlocks)

	return agent, k.SetAgent(ctx, agent)
}

func (k Keeper) FinalizeDeregistration(ctx context.Context, sender sdk.AccAddress) error {
	agent, err := k.GetAgent(ctx, sender.String())
	if err != nil {
		return err
	}

	if agent.Status != types.AgentStatusCoolingDown {
		return types.ErrCoolingDown
	}

	if sdk.UnwrapSDKContext(ctx).BlockHeight() < agent.CooldownReleaseBlock {
		return types.ErrCooldownNotFinished
	}

	if err := k.Agents.Remove(ctx, normalizeAddress(agent.Address)); err != nil {
		return err
	}

	return k.bankKeeper.SendCoinsFromModuleToAccount(
		ctx,
		types.ModuleName,
		sender,
		sdk.NewCoins(agent.Stake),
	)
}

func clampReputation(value, max uint64) uint64 {
	if value > max {
		return max
	}
	return value
}
