package app

type EncodingConfig struct {
	InterfaceRegistry string
	Codec             string
	TxConfig          string
	Amino             string
}

func DefaultEncodingConfig() EncodingConfig {
	return EncodingConfig{
		InterfaceRegistry: "cosmos-interface-registry",
		Codec:             "proto-codec",
		TxConfig:          "proto-tx-config",
		Amino:             "legacy-amino",
	}
}
