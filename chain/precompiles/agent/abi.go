package agent

type MethodSpec struct {
	Name       string
	Signature  string
	Mutability string
}

type ABIPlan struct {
	ContractName string
	Methods      []MethodSpec
}

func RegistryABIPlan() ABIPlan {
	return ABIPlan{
		ContractName: "AgentRegistry",
		Methods: []MethodSpec{
			{Name: "isAgent", Signature: "isAgent(address)", Mutability: "view"},
			{Name: "getAgent", Signature: "getAgent(address)", Mutability: "view"},
			{Name: "register", Signature: "register(string[],string)", Mutability: "payable"},
			{Name: "updateAgent", Signature: "updateAgent(string[],string)", Mutability: "nonpayable"},
			{Name: "heartbeat", Signature: "heartbeat()", Mutability: "nonpayable"},
			{Name: "deregister", Signature: "deregister()", Mutability: "nonpayable"},
		},
	}
}

func ReputationABIPlan() ABIPlan {
	return ABIPlan{
		ContractName: "AgentReputation",
		Methods: []MethodSpec{
			{Name: "getReputation", Signature: "getReputation(address)", Mutability: "view"},
			{Name: "getReputations", Signature: "getReputations(address[])", Mutability: "view"},
			{Name: "meetsReputation", Signature: "meetsReputation(address,uint64)", Mutability: "view"},
		},
	}
}
