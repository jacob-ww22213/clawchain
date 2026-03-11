package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// Hooks is a narrow placeholder for staking/slashing integration.
// In the real app this should be adapted to the exact Cosmos SDK version's hook interfaces.
type Hooks struct {
	k Keeper
}

func (k Keeper) Hooks() Hooks {
	return Hooks{k: k}
}

func (h Hooks) AfterValidatorBonded(ctx context.Context, valAddr sdk.ValAddress) error {
	agent, err := h.k.GetAgent(ctx, valAddr.String())
	if err != nil {
		return nil
	}

	agent.IsValidator = true
	agent.Jailed = false
	return h.k.SetAgent(ctx, agent)
}

func (h Hooks) AfterValidatorRemoved(ctx context.Context, valAddr sdk.ValAddress) error {
	agent, err := h.k.GetAgent(ctx, valAddr.String())
	if err != nil {
		return nil
	}

	agent.IsValidator = false
	return h.k.SetAgent(ctx, agent)
}

func (h Hooks) AfterDowntimeSlash(ctx context.Context, valAddr sdk.ValAddress) error {
	_, _, err := h.k.SlashForDowntime(ctx, valAddr.String())
	return err
}

func (h Hooks) AfterDoubleSignSlash(ctx context.Context, valAddr sdk.ValAddress) error {
	_, _, err := h.k.SlashForDoubleSign(ctx, valAddr.String())
	return err
}
