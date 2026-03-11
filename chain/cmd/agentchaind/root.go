package main

type CommandPlan struct {
	Use        string
	Short      string
	Subcommands []string
}

func defaultRootCommandPlan() CommandPlan {
	return CommandPlan{
		Use:   "agentchaind",
		Short: "AgentChain node daemon",
		Subcommands: []string{
			"start",
			"init",
			"status",
			"genesis",
			"keys",
			"query",
			"tx",
			"print-devnet",
		},
	}
}
