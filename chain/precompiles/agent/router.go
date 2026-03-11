package agent

import "context"

func routeRegistry(ctx context.Context, p RegistryPrecompile, call Invocation) (Result, error) {
	switch call.Method {
	case "isAgent":
		value, err := p.IsAgent(ctx, call.Args["account"].(string))
		return Result{Return: value}, err
	case "getAgent":
		value, err := p.GetAgent(ctx, call.Args["account"].(string))
		return Result{Return: value}, err
	case "register":
		value, err := p.Register(
			ctx,
			call.Caller,
			call.Args["capabilities"].([]string),
			call.Args["model"].(string),
			call.Value,
		)
		return Result{Return: value}, err
	case "updateAgent":
		value, err := p.UpdateAgent(
			ctx,
			call.Caller,
			call.Args["capabilities"].([]string),
			call.Args["model"].(string),
		)
		return Result{Return: value}, err
	case "heartbeat":
		value, err := p.Heartbeat(ctx, call.Caller)
		return Result{Return: value}, err
	case "deregister":
		err := p.Deregister(ctx, call.Caller)
		return Result{Return: true}, err
	default:
		return Result{Revert: "unknown registry method"}, nil
	}
}

func routeReputation(ctx context.Context, p ReputationPrecompile, call Invocation) (Result, error) {
	switch call.Method {
	case "getReputation":
		value, err := p.GetReputation(ctx, call.Args["account"].(string))
		return Result{Return: value}, err
	case "getReputations":
		value, err := p.GetReputations(ctx, call.Args["accounts"].([]string))
		return Result{Return: value}, err
	case "meetsReputation":
		value, err := p.MeetsReputation(ctx, call.Args["account"].(string), call.Args["minReputation"].(uint64))
		return Result{Return: value}, err
	default:
		return Result{Revert: "unknown reputation method"}, nil
	}
}
