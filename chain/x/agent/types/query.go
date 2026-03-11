package types

type QueryAgentRequest struct {
	Address string
}

type QueryAgentResponse struct {
	Agent Agent
}

type QueryReputationRequest struct {
	Address string
}

type QueryReputationResponse struct {
	ReputationX10 uint64
}

type QueryParamsRequest struct{}

type QueryParamsResponse struct {
	Params Params
}
