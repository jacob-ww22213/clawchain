package app

type AnteHandlerPlan struct {
	Decorators []string
}

func DefaultAnteHandlerPlan() AnteHandlerPlan {
	return AnteHandlerPlan{
		Decorators: []string{
			"set-up-context",
			"reject-extension-options",
			"mempool-fee",
			"validate-basic",
			"tx-timeout-height",
			"validate-memo",
			"consume-gas-for-tx-size",
			"deduct-fee",
			"set-pubkey",
			"validate-sig-count",
			"sig-gas-consume",
			"sig-verification",
			"increment-sequence",
			"evm-ante",
		},
	}
}
