package types

type AgentStatus int32

const (
	AgentStatusUnspecified AgentStatus = 0
	AgentStatusOnline      AgentStatus = 1
	AgentStatusOffline     AgentStatus = 2
	AgentStatusSuspended   AgentStatus = 3
	AgentStatusCoolingDown AgentStatus = 4
)
