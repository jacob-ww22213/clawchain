package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/agentchain/agentchain/chain/x/agent/types"
)

func (k Keeper) SlashForDowntime(ctx context.Context, address string) (types.Agent, sdk.Coin, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return types.Agent{}, sdk.Coin{}, err
	}

	agent, err := k.GetAgent(ctx, address)
	if err != nil {
		return types.Agent{}, sdk.Coin{}, err
	}

	if !agent.IsValidator {
		return types.Agent{}, sdk.Coin{}, types.ErrNotValidator
	}

	penalty := slashCoin(agent.Stake, params.DowntimeSlashBps)
	agent.Stake = agent.Stake.Sub(penalty)
	agent.SlashedAmount = agent.SlashedAmount.Add(penalty.Amount)
	agent.Jailed = true
	agent.Status = types.AgentStatusSuspended
	agent.ReputationX10 = subtractReputation(agent.ReputationX10, params.DowntimePenaltyX10)

	return agent, penalty, k.SetAgent(ctx, agent)
}

func (k Keeper) SlashForDoubleSign(ctx context.Context, address string) (types.Agent, sdk.Coin, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return types.Agent{}, sdk.Coin{}, err
	}

	agent, err := k.GetAgent(ctx, address)
	if err != nil {
		return types.Agent{}, sdk.Coin{}, err
	}

	if !agent.IsValidator {
		return types.Agent{}, sdk.Coin{}, types.ErrNotValidator
	}

	penalty := slashCoin(agent.Stake, params.DoubleSignSlashBps)
	agent.Stake = agent.Stake.Sub(penalty)
	agent.SlashedAmount = agent.SlashedAmount.Add(penalty.Amount)
	agent.Jailed = true
	agent.Status = types.AgentStatusSuspended
	agent.ReputationX10 = subtractReputation(agent.ReputationX10, params.DoubleSignPenaltyX10)

	return agent, penalty, k.SetAgent(ctx, agent)
}

func slashCoin(stake sdk.Coin, bps uint64) sdk.Coin {
	amount := stake.Amount.MulRaw(int64(bps)).QuoRaw(10_000)
	return sdk.NewCoin(stake.Denom, amount)
}

func subtractReputation(current uint64, penalty uint64) uint64 {
	if penalty >= current {
		return 0
	}
	return current - penalty
}
