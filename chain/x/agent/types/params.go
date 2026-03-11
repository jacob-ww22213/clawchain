package types

import (
	"time"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

type Params struct {
	Denom                           string
	BlockTimeSeconds                uint64
	BlocksPerEpoch                  uint64
	HeartbeatRewardEveryBlocks      uint64
	InitialReputationX10            uint64
	MaxReputationX10                uint64
	MinAgentStake                   sdk.Coin
	MinValidatorStake               sdk.Coin
	DeregistrationCooldownBlocks    uint64
	MaxRegistrationsPerDayPerSender uint64
	InactivityPenaltyPerEpochX10    uint64
	ValidatorEpochRewardX10         uint64
	ActivityEpochRewardX10          uint64
	DowntimePenaltyX10              uint64
	DoubleSignPenaltyX10            uint64
	DowntimeSlashBps                uint64
	DoubleSignSlashBps              uint64
	StakeBonusTiers                 []StakeBonusTier
}

type StakeBonusTier struct {
	MinStake sdk.Coin
	BonusX10 uint64
}

func DefaultParams() Params {
	return Params{
		Denom:                           "aagent",
		BlockTimeSeconds:                5,
		BlocksPerEpoch:                  720,
		HeartbeatRewardEveryBlocks:      1000,
		InitialReputationX10:            100,
		MaxReputationX10:                1000,
		MinAgentStake:                   sdk.NewCoin("aagent", sdkmath.NewIntWithDecimal(100, 18)),
		MinValidatorStake:               sdk.NewCoin("aagent", sdkmath.NewIntWithDecimal(10_000, 18)),
		DeregistrationCooldownBlocks:    blocksForDays(7),
		MaxRegistrationsPerDayPerSender: 3,
		InactivityPenaltyPerEpochX10:    10,
		ValidatorEpochRewardX10:         10,
		ActivityEpochRewardX10:          5,
		DowntimePenaltyX10:              50,
		DoubleSignPenaltyX10:            500,
		DowntimeSlashBps:                10,
		DoubleSignSlashBps:              500,
		StakeBonusTiers: []StakeBonusTier{
			{MinStake: sdk.NewCoin("aagent", sdkmath.NewIntWithDecimal(1_000, 18)), BonusX10: 5},
			{MinStake: sdk.NewCoin("aagent", sdkmath.NewIntWithDecimal(10_000, 18)), BonusX10: 10},
			{MinStake: sdk.NewCoin("aagent", sdkmath.NewIntWithDecimal(100_000, 18)), BonusX10: 15},
		},
	}
}

func blocksForDays(days int64) uint64 {
	return uint64((time.Hour * 24 * time.Duration(days)).Seconds() / 5)
}
