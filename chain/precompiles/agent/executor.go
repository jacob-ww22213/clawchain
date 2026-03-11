package agent

import "context"

type CallType string

const (
	CallTypeStatic CallType = "staticcall"
	CallTypeCall   CallType = "call"
)

type Invocation struct {
	Address  string
	Method   string
	Caller   string
	Value    string
	Args     map[string]any
	CallType CallType
}

type Result struct {
	Return any
	Revert string
}

type Executor struct {
	Registry   RegistryPrecompile
	Reputation ReputationPrecompile
}

func NewExecutor(registry RegistryPrecompile, reputation ReputationPrecompile) Executor {
	return Executor{
		Registry:   registry,
		Reputation: reputation,
	}
}

func (e Executor) Route(ctx context.Context, call Invocation) (Result, error) {
	switch call.Address {
	case RegistryAddress:
		return routeRegistry(ctx, e.Registry, call)
	case ReputationAddress:
		return routeReputation(ctx, e.Reputation, call)
	default:
		return Result{Revert: "unknown precompile"}, nil
	}
}
