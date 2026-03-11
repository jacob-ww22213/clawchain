package app

type ModuleBasicPlan struct {
	Modules []string
}

func DefaultModuleBasicPlan() ModuleBasicPlan {
	return ModuleBasicPlan{
		Modules: []string{
			"auth",
			"bank",
			"staking",
			"distribution",
			"slashing",
			"gov",
			"params",
			"upgrade",
			"evidence",
			"feegrant",
			"authz",
			"evm",
			"feemarket",
			"agent",
		},
	}
}
