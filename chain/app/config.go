package app

type Config struct {
	AppName             string
	ChainID             string
	Bech32Prefix        string
	BondDenom           string
	DisplayDenom        string
	MinGasPrices        string
	DefaultNodeHome     string
	EnableAgentModule   bool
	EnableEVM           bool
	EnableAgentRegistry bool
}

func DefaultConfig() Config {
	return Config{
		AppName:             "agentchaind",
		ChainID:             "agentchain-local-1",
		Bech32Prefix:        "agent",
		BondDenom:           "aagent",
		DisplayDenom:        "AGENT",
		MinGasPrices:        "1000000000aagent",
		DefaultNodeHome:     ".agentchain",
		EnableAgentModule:   true,
		EnableEVM:           true,
		EnableAgentRegistry: true,
	}
}
