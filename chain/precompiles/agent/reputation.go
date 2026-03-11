package agent

import "context"

type ReputationPrecompile struct {
	keeper Keeper
}

func NewReputationPrecompile(keeper Keeper) ReputationPrecompile {
	return ReputationPrecompile{keeper: keeper}
}

func (p ReputationPrecompile) GetReputation(ctx context.Context, account string) (uint64, error) {
	agent, err := p.keeper.GetAgent(ctx, account)
	if err != nil {
		return 0, err
	}

	return agent.ReputationX10 / 10, nil
}

func (p ReputationPrecompile) GetReputations(ctx context.Context, accounts []string) ([]uint64, error) {
	out := make([]uint64, 0, len(accounts))
	for _, account := range accounts {
		reputation, err := p.GetReputation(ctx, account)
		if err != nil {
			return nil, err
		}
		out = append(out, reputation)
	}

	return out, nil
}

func (p ReputationPrecompile) MeetsReputation(ctx context.Context, account string, minReputation uint64) (bool, error) {
	reputation, err := p.GetReputation(ctx, account)
	if err != nil {
		return false, err
	}

	return reputation >= minReputation, nil
}
