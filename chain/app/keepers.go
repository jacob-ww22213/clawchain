package app

type KeeperPlan struct {
	AccountKeeper      string
	BankKeeper         string
	StakingKeeper      string
	DistributionKeeper string
	SlashingKeeper     string
	GovKeeper          string
	EvmKeeper          string
	FeeMarketKeeper    string
	AgentKeeper        string
}

func DefaultKeeperPlan() KeeperPlan {
	return KeeperPlan{
		AccountKeeper:      "auth keeper with proto accounts",
		BankKeeper:         "bank keeper with blocked module accounts",
		StakingKeeper:      "staking keeper with bond denom aagent",
		DistributionKeeper: "distribution keeper bound to staking hooks",
		SlashingKeeper:     "slashing keeper using CometBFT signing info",
		GovKeeper:          "gov keeper with weighted voting and expedited proposals",
		EvmKeeper:          "ethermint/evm keeper with custom precompiles",
		FeeMarketKeeper:    "feemarket keeper for EIP-1559 base fee",
		AgentKeeper:        "x/agent keeper for identity, heartbeat, reputation",
	}
}
