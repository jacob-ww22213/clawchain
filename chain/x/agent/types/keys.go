package types

const (
	ModuleName = "agent"
	StoreKey   = ModuleName
	RouterKey  = ModuleName

	QuerierRoute = ModuleName

	AgentKeyPrefix              = "Agent/value/"
	RegistrationWindowKeyPrefix = "RegistrationWindow/value/"
)

func AgentKey(address string) []byte {
	return []byte(AgentKeyPrefix + address)
}

func RegistrationWindowKey(address string, dayIndex uint64) []byte {
	return []byte(RegistrationWindowKeyPrefix + address + "/" + Uint64ToString(dayIndex))
}
