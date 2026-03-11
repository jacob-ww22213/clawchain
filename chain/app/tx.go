package app

type TxConfigPlan struct {
	SignModes        []string
	DefaultBroadcast string
	SequenceMode     string
}

func DefaultTxConfigPlan() TxConfigPlan {
	return TxConfigPlan{
		SignModes: []string{
			"SIGN_MODE_DIRECT",
			"SIGN_MODE_LEGACY_AMINO_JSON",
			"SIGN_MODE_EIP_191",
		},
		DefaultBroadcast: "sync",
		SequenceMode:     "increment-on-checktx-and-delivertx",
	}
}
