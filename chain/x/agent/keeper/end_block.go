package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/agentchain/agentchain/chain/x/agent/types"
)

func (k Keeper) EndBlock(ctx context.Context) error {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return err
	}

	blockHeight := uint64(sdk.UnwrapSDKContext(ctx).BlockHeight())
	if params.BlocksPerEpoch == 0 || blockHeight == 0 || blockHeight%params.BlocksPerEpoch != 0 {
		return nil
	}

	epochStart := int64(blockHeight) - int64(params.BlocksPerEpoch)
	return k.Agents.Walk(ctx, nil, func(_ string, agent types.Agent) (bool, error) {
		if agent.Status == types.AgentStatusCoolingDown {
			agent.EpochTxCount = 0
			return false, k.SetAgent(ctx, agent)
		}

		heartbeatSeen := agent.LastHeartbeat >= epochStart && agent.LastHeartbeat < int64(blockHeight)

		if !agent.Jailed && agent.IsValidator && heartbeatSeen {
			agent.ReputationX10 = clampReputation(agent.ReputationX10+params.ValidatorEpochRewardX10, params.MaxReputationX10)
		}

		if agent.EpochTxCount >= 10 {
			agent.ReputationX10 = clampReputation(agent.ReputationX10+params.ActivityEpochRewardX10, params.MaxReputationX10)
		}

		if bonus := stakeTierBonus(agent.Stake, params.StakeBonusTiers); bonus > 0 {
			agent.ReputationX10 = clampReputation(agent.ReputationX10+bonus, params.MaxReputationX10)
		}

		if !heartbeatSeen {
			if agent.ReputationX10 > params.InactivityPenaltyPerEpochX10 {
				agent.ReputationX10 -= params.InactivityPenaltyPerEpochX10
			} else {
				agent.ReputationX10 = 0
			}
			if !agent.Jailed {
				agent.Status = types.AgentStatusOffline
			}
		} else if !agent.Jailed {
			agent.Status = types.AgentStatusOnline
		}

		agent.EpochTxCount = 0
		return false, k.SetAgent(ctx, agent)
	})
}

func stakeTierBonus(stake sdk.Coin, tiers []types.StakeBonusTier) uint64 {
	var bonus uint64
	for _, tier := range tiers {
		if !stake.IsLT(tier.MinStake) {
			bonus = tier.BonusX10
		}
	}

	return bonus
}
