package app

type AgentChainApp struct {
	Config                 Config
	Encoding               EncodingConfig
	BaseApp                BaseAppPlan
	Runtime                RuntimePlan
	StoreKeys              StoreKeyPlan
	Keepers                KeeperPlan
	TxConfig               TxConfigPlan
	ModuleBasics           ModuleBasicPlan
	ModuleNames            []string
	ModuleAccounts         []ModuleAccountPermission
	ModuleManagerPlan      ModuleManagerPlan
	PrecompilePlan         []PrecompilePlan
	PrecompileRegistry     PrecompileRegistry
	EVMRuntimeRegistration EVMRuntimeRegistrationPlan
}

func New(config Config) *AgentChainApp {
	return &AgentChainApp{
		Config:                 config,
		Encoding:               DefaultEncodingConfig(),
		BaseApp:                DefaultBaseAppPlan(),
		Runtime:                DefaultRuntimePlan(),
		StoreKeys:              DefaultStoreKeyPlan(),
		Keepers:                DefaultKeeperPlan(),
		TxConfig:               DefaultTxConfigPlan(),
		ModuleBasics:           DefaultModuleBasicPlan(),
		ModuleNames:            DefaultModuleNames(),
		ModuleAccounts:         DefaultModuleAccountPermissions(),
		ModuleManagerPlan:      DefaultModuleManagerPlan(),
		PrecompilePlan:         DefaultPrecompilePlan(),
		PrecompileRegistry:     NewPrecompileRegistry(),
		EVMRuntimeRegistration: DefaultEVMRuntimeRegistrationPlan(),
	}
}
