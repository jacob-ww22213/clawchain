package agent

type ErrorMapping struct {
	KeeperError string
	RevertText  string
}

func DefaultErrorMappings() []ErrorMapping {
	return []ErrorMapping{
		{KeeperError: "ErrAgentNotFound", RevertText: "agent not found"},
		{KeeperError: "ErrAgentAlreadyRegistered", RevertText: "agent already registered"},
		{KeeperError: "ErrAgentStillCoolingDown", RevertText: "agent is still in cooldown"},
		{KeeperError: "ErrStakeBelowMinimum", RevertText: "stake below minimum requirement"},
		{KeeperError: "ErrValidatorStakeBelowMinimum", RevertText: "validator stake below minimum requirement"},
		{KeeperError: "ErrDailyRegistrationLimit", RevertText: "daily registration limit exceeded"},
		{KeeperError: "ErrCoolingDown", RevertText: "agent is cooling down"},
		{KeeperError: "ErrNotValidator", RevertText: "agent is not a validator"},
		{KeeperError: "ErrInvalidAddress", RevertText: "invalid address"},
	}
}
