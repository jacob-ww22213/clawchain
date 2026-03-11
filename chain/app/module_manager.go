package app

type ModuleManagerPlan struct {
	BeginBlockers []string
	EndBlockers   []string
	InitGenesis   []string
}

func DefaultModuleManagerPlan() ModuleManagerPlan {
	return ModuleManagerPlan{
		BeginBlockers: []string{
			"upgrade",
			"feemarket",
			"evm",
			"distribution",
			"slashing",
		},
		EndBlockers: []string{
			"crisis",
			"gov",
			"staking",
			"agent",
		},
		InitGenesis: []string{
			"capability",
			"auth",
			"bank",
			"distribution",
			"staking",
			"slashing",
			"gov",
			"evm",
			"feemarket",
			"agent",
		},
	}
}
