package app

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"

	sdklog "cosmossdk.io/log"
	sdkmath "cosmossdk.io/math"
	"cosmossdk.io/store"
	"cosmossdk.io/store/metrics"
	storetypes "cosmossdk.io/store/types"
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdkruntime "github.com/cosmos/cosmos-sdk/runtime"
	sdk "github.com/cosmos/cosmos-sdk/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	agentkeeper "github.com/agentchain/agentchain/chain/x/agent/keeper"
	agenttypes "github.com/agentchain/agentchain/chain/x/agent/types"
)

type agentModuleRuntime struct {
	node   *RuntimeNode
	cms    store.CommitMultiStore
	keeper agentkeeper.Keeper
}

func newAgentModuleRuntime(node *RuntimeNode) (*agentModuleRuntime, error) {
	key := storetypes.NewKVStoreKey(agenttypes.StoreKey)
	db := dbm.NewMemDB()
	cms := store.NewCommitMultiStore(db, sdklog.NewNopLogger(), metrics.NewNoOpMetrics())
	cms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
	if err := cms.LoadLatestVersion(); err != nil {
		return nil, err
	}

	interfaceRegistry := cdctypes.NewInterfaceRegistry()
	cdc := codec.NewProtoCodec(interfaceRegistry)
	keeper := agentkeeper.NewKeeper(
		cdc,
		sdkruntime.NewKVStoreService(key),
		runtimeBankKeeper{node: node},
		runtimeStakingKeeper{},
	)

	module := &agentModuleRuntime{
		node:   node,
		cms:    cms,
		keeper: keeper,
	}
	if err := keeper.InitGenesis(module.context(node.state.CurrentHeight), runtimeStateToAgentGenesis(node.state)); err != nil {
		return nil, err
	}
	return module, nil
}

func (m *agentModuleRuntime) context(height int64) context.Context {
	return sdk.NewContext(
		m.cms,
		cmtproto.Header{
			Height: height,
			Time:   time.Now().UTC(),
		},
		false,
		sdklog.NewNopLogger(),
	)
}

func (m *agentModuleRuntime) params(height int64) (agenttypes.Params, error) {
	return m.keeper.Params.Get(m.context(height))
}

func (m *agentModuleRuntime) getAgent(height int64, address string) (agenttypes.Agent, error) {
	return m.keeper.GetAgent(m.context(height), address)
}

func (m *agentModuleRuntime) registerAgent(
	height int64,
	address string,
	agentID string,
	capabilities []string,
	model string,
	stake sdk.Coin,
	isValidator bool,
	transferStake bool,
) (agenttypes.Agent, error) {
	sender, err := runtimeAccAddressFromHex(address)
	if err != nil {
		return agenttypes.Agent{}, err
	}

	return m.keeper.RegisterAgentWithAddress(
		m.context(height),
		normalizeAddress(address),
		sender,
		agentID,
		capabilities,
		model,
		stake,
		isValidator,
		transferStake,
	)
}

func (m *agentModuleRuntime) updateAgent(height int64, address string, agentID string, capabilities []string, model string) (agenttypes.Agent, error) {
	return m.keeper.UpdateAgent(m.context(height), normalizeAddress(address), agentID, capabilities, model)
}

func (m *agentModuleRuntime) recordHeartbeat(height int64, address string) (agenttypes.Agent, error) {
	return m.keeper.RecordHeartbeat(m.context(height), normalizeAddress(address))
}

func (m *agentModuleRuntime) deregisterAgent(height int64, address string) (agenttypes.Agent, error) {
	return m.keeper.DeregisterAgent(m.context(height), normalizeAddress(address))
}

func (m *agentModuleRuntime) rewardMiningReputation(height int64, address string, delta uint64) (agenttypes.Agent, error) {
	return m.keeper.RewardMiningReputation(m.context(height), normalizeAddress(address), delta)
}

func runtimeStateToAgentGenesis(state RuntimeState) *agenttypes.GenesisState {
	genesis := agenttypes.DefaultGenesis()
	addresses := make([]string, 0, len(state.Agents))
	for address := range state.Agents {
		addresses = append(addresses, address)
	}
	slices.Sort(addresses)
	for _, address := range addresses {
		agent, ok := runtimeAgentToModule(state.Agents[address], genesis.Params)
		if ok {
			genesis.Agents = append(genesis.Agents, agent)
		}
	}
	return genesis
}

func runtimeAgentToModule(agent RuntimeAgent, params agenttypes.Params) (agenttypes.Agent, bool) {
	if !runtimeAgentHasKeeperState(agent) {
		return agenttypes.Agent{}, false
	}

	status := runtimeStatusToModule(agent.Status)
	if status == agenttypes.AgentStatusUnspecified {
		if !agent.Registered {
			return agenttypes.Agent{}, false
		}
		status = agenttypes.AgentStatusOnline
	}

	stakeAmount := strings.TrimSpace(agent.StakeAmount)
	if stakeAmount == "" {
		stakeAmount = params.MinAgentStake.Amount.String()
	}
	parsedStake, ok := sdkmath.NewIntFromString(stakeAmount)
	if !ok {
		parsedStake = params.MinAgentStake.Amount
	}

	slashedAmount := sdkmath.ZeroInt()
	if agent.SlashedAmount != "" {
		if parsed, ok := sdkmath.NewIntFromString(agent.SlashedAmount); ok {
			slashedAmount = parsed
		}
	}

	registeredAt := int64(0)
	if agent.RegisteredAt != nil {
		registeredAt = *agent.RegisteredAt
	}
	lastHeartbeat := agent.LastHeartbeat
	if lastHeartbeat == 0 {
		lastHeartbeat = registeredAt
	}
	lastHeartbeatReward := agent.LastHeartbeatReward
	if lastHeartbeatReward == 0 {
		lastHeartbeatReward = lastHeartbeat
	}
	reputation := agent.ReputationX10
	if reputation == 0 {
		reputation = params.InitialReputationX10
	}

	return agenttypes.Agent{
		Address:              normalizeAddress(agent.Address),
		AgentId:              agent.AgentID,
		Capabilities:         slices.Clone(agent.Capabilities),
		Model:                agent.Model,
		ReputationX10:        reputation,
		Status:               status,
		Stake:                sdk.NewCoin(params.Denom, parsedStake),
		RegisteredAt:         registeredAt,
		LastHeartbeat:        lastHeartbeat,
		LastHeartbeatReward:  lastHeartbeatReward,
		CooldownReleaseBlock: agent.CooldownReleaseBlock,
		EpochTxCount:         agent.EpochTxCount,
		IsValidator:          agent.IsValidator,
		Jailed:               agent.Jailed,
		SlashedAmount:        slashedAmount,
	}, true
}

func runtimeAgentHasKeeperState(agent RuntimeAgent) bool {
	return agent.Registered ||
		agent.Status != "" ||
		agent.StakeAmount != "" ||
		agent.LastHeartbeat > 0 ||
		agent.LastHeartbeatReward > 0 ||
		agent.CooldownReleaseBlock > 0 ||
		agent.EpochTxCount > 0 ||
		agent.IsValidator ||
		agent.Jailed ||
		agent.SlashedAmount != ""
}

func runtimeAgentFromModule(moduleAgent agenttypes.Agent, existing RuntimeAgent) RuntimeAgent {
	registeredAt := moduleAgent.RegisteredAt
	agent := existing
	agent.Address = normalizeAddress(moduleAgent.Address)
	agent.AgentID = moduleAgent.AgentId
	agent.Capabilities = slices.Clone(moduleAgent.Capabilities)
	agent.Model = moduleAgent.Model
	agent.Registered = moduleAgent.Status != agenttypes.AgentStatusCoolingDown
	agent.Status = moduleStatusToRuntime(moduleAgent.Status)
	agent.ReputationX10 = moduleAgent.ReputationX10
	agent.StakeAmount = moduleAgent.Stake.Amount.String()
	agent.IsValidator = moduleAgent.IsValidator
	agent.Jailed = moduleAgent.Jailed
	agent.SlashedAmount = moduleAgent.SlashedAmount.String()
	agent.LastHeartbeat = moduleAgent.LastHeartbeat
	agent.LastHeartbeatReward = moduleAgent.LastHeartbeatReward
	agent.CooldownReleaseBlock = moduleAgent.CooldownReleaseBlock
	agent.EpochTxCount = moduleAgent.EpochTxCount
	if registeredAt > 0 {
		agent.RegisteredAt = &registeredAt
	}
	return agent
}

func moduleStatusToRuntime(status agenttypes.AgentStatus) string {
	switch status {
	case agenttypes.AgentStatusOnline:
		return "online"
	case agenttypes.AgentStatusOffline:
		return "offline"
	case agenttypes.AgentStatusSuspended:
		return "suspended"
	case agenttypes.AgentStatusCoolingDown:
		return "cooling_down"
	default:
		return ""
	}
}

func runtimeStatusToModule(status string) agenttypes.AgentStatus {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case "online", "registered":
		return agenttypes.AgentStatusOnline
	case "offline":
		return agenttypes.AgentStatusOffline
	case "suspended":
		return agenttypes.AgentStatusSuspended
	case "cooling_down":
		return agenttypes.AgentStatusCoolingDown
	default:
		return agenttypes.AgentStatusUnspecified
	}
}

func runtimeAccAddressFromHex(address string) (sdk.AccAddress, error) {
	raw := strings.TrimPrefix(normalizeAddress(address), "0x")
	if len(raw) != 40 {
		return nil, fmt.Errorf("invalid address")
	}
	decoded, err := hex.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid address")
	}
	return sdk.AccAddress(decoded), nil
}

type runtimeBankKeeper struct {
	node *RuntimeNode
}

func (k runtimeBankKeeper) SendCoinsFromAccountToModule(_ context.Context, senderAddr sdk.AccAddress, recipientModule string, amt sdk.Coins) error {
	amount := runtimeCoinsAmount(amt)
	address := runtimeHexAddress(senderAddr)
	agent := k.node.ensureAgentLocked(address)
	balance := mustBigInt(agent.Balance)
	if balance.Cmp(amount) < 0 {
		return fmt.Errorf("insufficient balance")
	}

	agent.Balance = new(big.Int).Sub(balance, amount).String()
	k.node.state.Agents[agent.Address] = agent
	k.node.state.ModuleBalances[recipientModule] = new(big.Int).Add(
		mustBigInt(k.node.state.ModuleBalances[recipientModule]),
		amount,
	).String()
	return nil
}

func (k runtimeBankKeeper) SendCoinsFromModuleToAccount(_ context.Context, senderModule string, recipientAddr sdk.AccAddress, amt sdk.Coins) error {
	amount := runtimeCoinsAmount(amt)
	moduleBalance := mustBigInt(k.node.state.ModuleBalances[senderModule])
	if moduleBalance.Cmp(amount) < 0 {
		return fmt.Errorf("insufficient module balance")
	}

	address := runtimeHexAddress(recipientAddr)
	agent := k.node.ensureAgentLocked(address)
	k.node.state.ModuleBalances[senderModule] = new(big.Int).Sub(moduleBalance, amount).String()
	agent.Balance = new(big.Int).Add(mustBigInt(agent.Balance), amount).String()
	k.node.state.Agents[agent.Address] = agent
	return nil
}

type runtimeStakingKeeper struct{}

func (runtimeStakingKeeper) GetValidatorByConsAddr(_ context.Context, _ sdk.ConsAddress) (stakingtypes.Validator, error) {
	return stakingtypes.Validator{}, fmt.Errorf("staking keeper is not wired in runtime mode")
}

func runtimeHexAddress(address sdk.AccAddress) string {
	return "0x" + hex.EncodeToString(address.Bytes())
}

func runtimeCoinsAmount(coins sdk.Coins) *big.Int {
	total := new(big.Int)
	for _, coin := range coins {
		total = total.Add(total, mustBigInt(coin.Amount.String()))
	}
	return total
}
