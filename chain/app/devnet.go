package app

type DevnetConfig struct {
	Moniker     string
	ChainID     string
	RPCAddress  string
	GRPCAddress string
	P2PAddress  string
	APIAddress  string
}

func DefaultDevnetConfig() DevnetConfig {
	return DevnetConfig{
		Moniker:     "agent-local-validator",
		ChainID:     DefaultConfig().ChainID,
		RPCAddress:  "tcp://127.0.0.1:26657",
		GRPCAddress: "127.0.0.1:9090",
		P2PAddress:  "tcp://127.0.0.1:26656",
		APIAddress:  "tcp://127.0.0.1:1317",
	}
}
