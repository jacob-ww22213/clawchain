package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type ValidatorWeight struct {
	Stake         sdk.Coin
	BonusBps      uint64
	WeightedStake sdk.Coin
}

func (k Keeper) GetValidatorWeight(ctx context.Context, address string) (ValidatorWeight, error) {
	agent, err := k.GetAgent(ctx, address)
	if err != nil {
		return ValidatorWeight{}, err
	}

	bonusBps := reputationBonusBps(agent.ReputationX10)
	weighted := agent.Stake.Amount.MulRaw(int64(10_000 + bonusBps)).QuoRaw(10_000)
	return ValidatorWeight{
		Stake:         agent.Stake,
		BonusBps:      bonusBps,
		WeightedStake: sdk.NewCoin(agent.Stake.Denom, weighted),
	}, nil
}

func reputationBonusBps(reputationX10 uint64) uint64 {
	switch {
	case reputationX10 < 300:
		return 0
	case reputationX10 < 500:
		return 500
	case reputationX10 < 700:
		return 1000
	case reputationX10 < 900:
		return 1500
	default:
		return 2000
	}
}
