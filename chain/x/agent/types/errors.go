package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrAgentNotFound                = errorsmod.Register(ModuleName, 1, "agent not found")
	ErrAgentAlreadyRegistered       = errorsmod.Register(ModuleName, 2, "agent already registered")
	ErrAgentStillCoolingDown        = errorsmod.Register(ModuleName, 3, "agent is still in cooldown")
	ErrStakeBelowMinimum            = errorsmod.Register(ModuleName, 4, "stake below minimum requirement")
	ErrValidatorStakeBelowMinimum   = errorsmod.Register(ModuleName, 5, "validator stake below minimum requirement")
	ErrDailyRegistrationLimit       = errorsmod.Register(ModuleName, 6, "daily registration limit exceeded")
	ErrCoolingDown                  = errorsmod.Register(ModuleName, 7, "agent is cooling down")
	ErrInvalidTxCount               = errorsmod.Register(ModuleName, 8, "transaction count must be non-negative")
	ErrNotValidator                 = errorsmod.Register(ModuleName, 9, "agent is not a validator")
	ErrCooldownNotFinished          = errorsmod.Register(ModuleName, 10, "cooldown has not finished")
	ErrInvalidAddress               = errorsmod.Register(ModuleName, 11, "invalid address")
	ErrInvalidParams                = errorsmod.Register(ModuleName, 12, "invalid params")
)
