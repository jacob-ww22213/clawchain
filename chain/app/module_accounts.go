package app

type ModuleAccountPermission struct {
	Name        string
	Permissions []string
}

func DefaultModuleAccountPermissions() []ModuleAccountPermission {
	return []ModuleAccountPermission{
		{Name: "fee_collector", Permissions: []string{}},
		{Name: "distribution", Permissions: []string{}},
		{Name: "bonded_tokens_pool", Permissions: []string{"burner", "staking"}},
		{Name: "not_bonded_tokens_pool", Permissions: []string{"burner", "staking"}},
		{Name: "gov", Permissions: []string{"burner"}},
		{Name: "evm", Permissions: []string{"minter", "burner"}},
		{Name: "agent", Permissions: []string{}},
	}
}
