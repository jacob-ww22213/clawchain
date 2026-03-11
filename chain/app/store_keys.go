package app

type StoreKeyPlan struct {
	MainKeys      []string
	TransientKeys []string
	MemoryKeys    []string
}

func DefaultStoreKeyPlan() StoreKeyPlan {
	return StoreKeyPlan{
		MainKeys: []string{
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
		TransientKeys: []string{
			"params_t",
			"evm_transient",
			"feemarket_transient",
		},
		MemoryKeys: []string{
			"capability_mem",
		},
	}
}
