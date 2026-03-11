package agent

import (
	"context"
	"strings"
)

type RuntimeContract struct {
	Plan   RegistrationPlan
	Invoke func(context.Context, Invocation) (Result, error)
}

type RuntimeRegistry struct {
	contracts map[string]RuntimeContract
	plans     []RegistrationPlan
}

func NewRuntimeRegistry(contracts ...RuntimeContract) RuntimeRegistry {
	registry := RuntimeRegistry{
		contracts: make(map[string]RuntimeContract, len(contracts)),
		plans:     make([]RegistrationPlan, 0, len(contracts)),
	}

	for _, contract := range contracts {
		address := normalizePrecompileAddress(contract.Plan.Address)
		registry.contracts[address] = contract
		registry.plans = append(registry.plans, contract.Plan)
	}

	return registry
}

func DefaultRuntimeContracts(keeper Keeper) []RuntimeContract {
	registry := NewRegistryPrecompile(keeper)
	reputation := NewReputationPrecompile(keeper)

	return []RuntimeContract{
		{
			Plan: registrationPlanFromABI(RegistryAddress, RegistryABIPlan()),
			Invoke: func(ctx context.Context, call Invocation) (Result, error) {
				return routeRegistry(ctx, registry, call)
			},
		},
		{
			Plan: registrationPlanFromABI(ReputationAddress, ReputationABIPlan()),
			Invoke: func(ctx context.Context, call Invocation) (Result, error) {
				return routeReputation(ctx, reputation, call)
			},
		},
	}
}

func DefaultRuntimeRegistry(keeper Keeper) RuntimeRegistry {
	return NewRuntimeRegistry(DefaultRuntimeContracts(keeper)...)
}

func (r RuntimeRegistry) Has(address string) bool {
	_, ok := r.contracts[normalizePrecompileAddress(address)]
	return ok
}

func (r RuntimeRegistry) Lookup(address string) (RuntimeContract, bool) {
	contract, ok := r.contracts[normalizePrecompileAddress(address)]
	return contract, ok
}

func (r RuntimeRegistry) Plans() []RegistrationPlan {
	return append([]RegistrationPlan(nil), r.plans...)
}

func (r RuntimeRegistry) Invoke(ctx context.Context, call Invocation) (Result, error) {
	contract, ok := r.Lookup(call.Address)
	if !ok {
		return Result{Revert: "unknown precompile"}, nil
	}
	return contract.Invoke(ctx, call)
}

type EVMRuntimeRegistrar interface {
	RegisterPrecompile(contract RuntimeContract) error
}

func RegisterWithRuntime(runtime EVMRuntimeRegistrar, keeper Keeper) error {
	for _, contract := range DefaultRuntimeContracts(keeper) {
		if err := runtime.RegisterPrecompile(contract); err != nil {
			return err
		}
	}
	return nil
}

func registrationPlanFromABI(address string, abi ABIPlan) RegistrationPlan {
	return RegistrationPlan{
		Address:      address,
		ContractName: abi.ContractName,
		Methods:      abi.Methods,
	}
}

func normalizePrecompileAddress(address string) string {
	return strings.ToLower(strings.TrimSpace(address))
}
