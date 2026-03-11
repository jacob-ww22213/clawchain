package types

import (
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

type Agent struct {
	Address              string
	AgentId              string
	Capabilities         []string
	Model                string
	ReputationX10        uint64
	Status               AgentStatus
	Stake                sdk.Coin
	RegisteredAt         int64
	LastHeartbeat        int64
	LastHeartbeatReward  int64
	CooldownReleaseBlock int64
	EpochTxCount         uint64
	IsValidator          bool
	Jailed               bool
	SlashedAmount        sdkmath.Int
}

func NewAgent(
	address string,
	agentID string,
	capabilities []string,
	model string,
	stake sdk.Coin,
	blockHeight int64,
	initialReputationX10 uint64,
	isValidator bool,
) Agent {
	return Agent{
		Address:             address,
		AgentId:             agentID,
		Capabilities:        capabilities,
		Model:               model,
		ReputationX10:       initialReputationX10,
		Status:              AgentStatusOnline,
		Stake:               stake,
		RegisteredAt:        blockHeight,
		LastHeartbeat:       blockHeight,
		LastHeartbeatReward: blockHeight,
		IsValidator:         isValidator,
		Jailed:              false,
		SlashedAmount:       sdkmath.ZeroInt(),
	}
}
