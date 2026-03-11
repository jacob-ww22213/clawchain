package keeper

import (
	"context"

	"github.com/agentchain/agentchain/chain/x/agent/types"
)

type queryServer struct {
	Keeper
}

func NewQueryServerImpl(k Keeper) queryServer {
	return queryServer{Keeper: k}
}

func (q queryServer) Agent(ctx context.Context, req *types.QueryAgentRequest) (*types.QueryAgentResponse, error) {
	agent, err := q.Keeper.GetAgent(ctx, req.Address)
	if err != nil {
		return nil, err
	}

	return &types.QueryAgentResponse{Agent: agent}, nil
}

func (q queryServer) Reputation(ctx context.Context, req *types.QueryReputationRequest) (*types.QueryReputationResponse, error) {
	agent, err := q.Keeper.GetAgent(ctx, req.Address)
	if err != nil {
		return nil, err
	}

	return &types.QueryReputationResponse{ReputationX10: agent.ReputationX10}, nil
}

func (q queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	params, err := q.Keeper.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	return &types.QueryParamsResponse{Params: params}, nil
}
