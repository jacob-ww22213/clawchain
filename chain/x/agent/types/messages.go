package types

import sdk "github.com/cosmos/cosmos-sdk/types"

type MsgRegisterAgent struct {
	Sender       string
	AgentId      string
	Capabilities []string
	Model        string
	StakeAmount  sdk.Coin
	IsValidator  bool
}

type MsgUpdateAgent struct {
	Sender       string
	AgentId      string
	Capabilities []string
	Model        string
}

type MsgHeartbeat struct {
	Sender string
}

type MsgDeregisterAgent struct {
	Sender string
}

type MsgRegisterAgentResponse struct {
	Agent Agent
}

type MsgUpdateAgentResponse struct {
	Agent Agent
}

type MsgHeartbeatResponse struct {
	Agent Agent
}

type MsgDeregisterAgentResponse struct {
	CooldownReleaseBlock int64
}

func (msg MsgRegisterAgent) GetSigners() []sdk.AccAddress {
	addr, err := sdk.AccAddressFromBech32(msg.Sender)
	if err != nil {
		return nil
	}

	return []sdk.AccAddress{addr}
}
