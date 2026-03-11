package agent

type RegistrationPlan struct {
	Address      string
	ContractName string
	Methods      []MethodSpec
}

func DefaultRegistrationPlans() []RegistrationPlan {
	return []RegistrationPlan{
		{
			Address:      RegistryAddress,
			ContractName: RegistryABIPlan().ContractName,
			Methods:      RegistryABIPlan().Methods,
		},
		{
			Address:      ReputationAddress,
			ContractName: ReputationABIPlan().ContractName,
			Methods:      ReputationABIPlan().Methods,
		},
	}
}
