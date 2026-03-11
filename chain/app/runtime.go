package app

type RuntimePlan struct {
	InterfaceRegistry string
	TxDecoder         string
	TxEncoder         string
	AddressCodec      string
	ValidatorCodec    string
}

func DefaultRuntimePlan() RuntimePlan {
	return RuntimePlan{
		InterfaceRegistry: "proto interface registry",
		TxDecoder:         "proto tx decoder",
		TxEncoder:         "proto tx encoder",
		AddressCodec:      "bech32 agent prefix with eth hex interop",
		ValidatorCodec:    "operator bech32 validator codec",
	}
}
