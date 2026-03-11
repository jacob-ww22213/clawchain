package types

type GenesisState struct {
	Params Params
	Agents []Agent
}

func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params: DefaultParams(),
		Agents: []Agent{},
	}
}
