package app

type BaseAppPlan struct {
	AppName             string
	HomePath            string
	MinGasPrices        string
	AnteHandlerPlan     AnteHandlerPlan
	PreBlockerModules   []string
	BeginBlockerModules []string
	EndBlockerModules   []string
}

func DefaultBaseAppPlan() BaseAppPlan {
	manager := DefaultModuleManagerPlan()
	return BaseAppPlan{
		AppName:             DefaultConfig().AppName,
		HomePath:            DefaultConfig().DefaultNodeHome,
		MinGasPrices:        DefaultConfig().MinGasPrices,
		AnteHandlerPlan:     DefaultAnteHandlerPlan(),
		PreBlockerModules:   []string{"upgrade"},
		BeginBlockerModules: manager.BeginBlockers,
		EndBlockerModules:   manager.EndBlockers,
	}
}
