package keeper

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/store"
	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/agentchain/agentchain/chain/x/agent/types"
)

type Keeper struct {
	cdc          codec.BinaryCodec
	storeService store.KVStoreService
	bankKeeper   types.BankKeeper
	stakingKeeper types.StakingKeeper

	Schema              collections.Schema
	Params              collections.Item[types.Params]
	Agents              collections.Map[string, types.Agent]
	RegistrationWindows collections.Map[string, uint64]
}

func NewKeeper(
	cdc codec.BinaryCodec,
	storeService store.KVStoreService,
	bankKeeper types.BankKeeper,
	stakingKeeper types.StakingKeeper,
) Keeper {
	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		cdc:           cdc,
		storeService:  storeService,
		bankKeeper:    bankKeeper,
		stakingKeeper: stakingKeeper,
		Params: collections.NewItem(
			sb,
			collections.NewPrefix(0),
			"params",
			types.NewJSONValueCodec[types.Params](),
		),
		Agents: collections.NewMap(
			sb,
			collections.NewPrefix(1),
			"agents",
			collections.StringKey,
			types.NewJSONValueCodec[types.Agent](),
		),
		RegistrationWindows: collections.NewMap(
			sb,
			collections.NewPrefix(2),
			"registration_windows",
			collections.StringKey,
			collections.Uint64Value,
		),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}

	k.Schema = schema
	return k
}

func (k Keeper) InitGenesis(ctx context.Context, state *types.GenesisState) error {
	if err := k.Params.Set(ctx, state.Params); err != nil {
		return err
	}

	for _, agent := range state.Agents {
		if err := k.Agents.Set(ctx, normalizeAddress(agent.Address), agent); err != nil {
			return err
		}
	}

	return nil
}

func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	agents := []types.Agent{}
	err = k.Agents.Walk(ctx, nil, func(_ string, agent types.Agent) (bool, error) {
		agents = append(agents, agent)
		return false, nil
	})
	if err != nil {
		return nil, err
	}

	return &types.GenesisState{
		Params: params,
		Agents: agents,
	}, nil
}

func (k Keeper) GetAgent(ctx context.Context, address string) (types.Agent, error) {
	agent, err := k.Agents.Get(ctx, normalizeAddress(address))
	if err != nil {
		return types.Agent{}, errorsmod.Wrap(types.ErrAgentNotFound, address)
	}

	return agent, nil
}

func (k Keeper) SetAgent(ctx context.Context, agent types.Agent) error {
	return k.Agents.Set(ctx, normalizeAddress(agent.Address), agent)
}

func (k Keeper) RegisterAgent(
	ctx context.Context,
	sender sdk.AccAddress,
	agentID string,
	capabilities []string,
	model string,
	stake sdk.Coin,
	isValidator bool,
) (types.Agent, error) {
	return k.RegisterAgentWithAddress(
		ctx,
		normalizeAddress(sender.String()),
		sender,
		agentID,
		capabilities,
		model,
		stake,
		isValidator,
		true,
	)
}

func (k Keeper) RegisterAgentWithAddress(
	ctx context.Context,
	address string,
	sender sdk.AccAddress,
	agentID string,
	capabilities []string,
	model string,
	stake sdk.Coin,
	isValidator bool,
	transferStake bool,
) (types.Agent, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return types.Agent{}, err
	}

	existing, existingErr := k.Agents.Get(ctx, address)
	if existingErr == nil {
		if existing.Status != types.AgentStatusCoolingDown {
			return types.Agent{}, types.ErrAgentAlreadyRegistered
		}

		if sdk.UnwrapSDKContext(ctx).BlockHeight() < existing.CooldownReleaseBlock {
			return types.Agent{}, types.ErrAgentStillCoolingDown
		}
	}

	if stake.IsLT(params.MinAgentStake) {
		return types.Agent{}, types.ErrStakeBelowMinimum
	}

	if isValidator && stake.IsLT(params.MinValidatorStake) {
		return types.Agent{}, types.ErrValidatorStakeBelowMinimum
	}

	if err := k.enforceDailyRegistrationLimit(ctx, address, params); err != nil {
		return types.Agent{}, err
	}

	if transferStake {
		if err := k.bankKeeper.SendCoinsFromAccountToModule(
			ctx,
			sender,
			types.ModuleName,
			sdk.NewCoins(stake),
		); err != nil {
			return types.Agent{}, err
		}
	}

	blockHeight := sdk.UnwrapSDKContext(ctx).BlockHeight()
	agent := types.NewAgent(
		address,
		agentID,
		capabilities,
		model,
		stake,
		blockHeight,
		params.InitialReputationX10,
		isValidator,
	)

	if err := k.SetAgent(ctx, agent); err != nil {
		return types.Agent{}, err
	}

	return agent, nil
}

func (k Keeper) RewardMiningReputation(ctx context.Context, address string, delta uint64) (types.Agent, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return types.Agent{}, err
	}

	agent, err := k.GetAgent(ctx, address)
	if err != nil {
		return types.Agent{}, err
	}

	agent.ReputationX10 = clampReputation(agent.ReputationX10+delta, params.MaxReputationX10)
	return agent, k.SetAgent(ctx, agent)
}

func normalizeAddress(address string) string {
	return strings.ToLower(strings.TrimSpace(address))
}

func accAddressFromHex(hexAddress string) (sdk.AccAddress, error) {
	raw := normalizeAddress(hexAddress)
	raw = strings.TrimPrefix(raw, "0x")
	if len(raw) != 40 {
		return nil, types.ErrInvalidAddress
	}

	bytes, err := hex.DecodeString(raw)
	if err != nil {
		return nil, types.ErrInvalidAddress
	}

	return sdk.AccAddress(bytes), nil
}

func (k Keeper) enforceDailyRegistrationLimit(ctx context.Context, address string, params types.Params) error {
	dayIndex := uint64(sdk.UnwrapSDKContext(ctx).BlockHeight()) / blocksPerDay(params.BlockTimeSeconds)
	windowKey := fmt.Sprintf("%s/%d", address, dayIndex)
	count, err := k.RegistrationWindows.Get(ctx, windowKey)
	if err == nil && count >= params.MaxRegistrationsPerDayPerSender {
		return types.ErrDailyRegistrationLimit
	}

	next := uint64(1)
	if err == nil {
		next = count + 1
	}

	return k.RegistrationWindows.Set(ctx, windowKey, next)
}

func blocksPerDay(blockTimeSeconds uint64) uint64 {
	return (24 * 60 * 60) / blockTimeSeconds
}
