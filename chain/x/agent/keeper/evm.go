package keeper

import (
	"context"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/agentchain/agentchain/chain/x/agent/types"
)

func (k Keeper) RegisterAgentFromEVM(
	ctx context.Context,
	caller string,
	capabilities []string,
	model string,
	value string,
) (types.Agent, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return types.Agent{}, err
	}

	sender, err := accAddressFromHex(caller)
	if err != nil {
		return types.Agent{}, err
	}

	amount, ok := sdkmath.NewIntFromString(value)
	if !ok {
		return types.Agent{}, types.ErrInvalidParams
	}

	return k.RegisterAgentWithAddress(
		ctx,
		normalizeAddress(caller),
		sender,
		"",
		capabilities,
		model,
		sdk.NewCoin(params.Denom, amount),
		false,
		true,
	)
}

func (k Keeper) UpdateAgentFromEVM(
	ctx context.Context,
	caller string,
	capabilities []string,
	model string,
) (types.Agent, error) {
	return k.UpdateAgent(ctx, normalizeAddress(caller), "", capabilities, model)
}

func (k Keeper) RecordHeartbeatFromEVM(ctx context.Context, caller string) (types.Agent, error) {
	return k.RecordHeartbeat(ctx, normalizeAddress(caller))
}

func (k Keeper) DeregisterAgentFromEVM(ctx context.Context, caller string) error {
	_, err := k.DeregisterAgent(ctx, normalizeAddress(caller))
	return err
}
