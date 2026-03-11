package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	sdkmath "cosmossdk.io/math"
	agentprecompile "github.com/agentchain/agentchain/chain/precompiles/agent"
	agenttypes "github.com/agentchain/agentchain/chain/x/agent/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

var (
	maxHash          = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	defaultStateName = filepath.Join("data", "state.json")
)

type RuntimeChainConfig struct {
	ChainID      string            `json:"chain_id"`
	Moniker      string            `json:"moniker"`
	EVMChainID   int               `json:"evm_chain_id"`
	Bech32Prefix string            `json:"bech32_prefix"`
	Consensus    RuntimeConsensus  `json:"consensus"`
	Economics    RuntimeEconomics  `json:"economics"`
	Ports        RuntimePorts      `json:"ports"`
	Peers        []string          `json:"peer_rpc_urls,omitempty"`
	Precompiles  map[string]string `json:"precompiles,omitempty"`
	Metadata     map[string]any    `json:"metadata,omitempty"`
}

type RuntimeConsensus struct {
	Engine                       string `json:"engine"`
	Hash                         string `json:"hash"`
	TargetBlockTimeSeconds       int    `json:"target_block_time_seconds"`
	InitialDifficulty            int    `json:"initial_difficulty"`
	MinDifficulty                int    `json:"min_difficulty"`
	MaxDifficulty                int    `json:"max_difficulty"`
	DifficultyAdjustmentInterval int    `json:"difficulty_adjustment_interval"`
	MaxAdjustmentFactor          int    `json:"max_adjustment_factor"`
}

type RuntimeEconomics struct {
	BondDenom          string `json:"bond_denom"`
	DisplayDenom       string `json:"display_denom"`
	InitialBlockReward string `json:"initial_block_reward"`
	HalvingInterval    int    `json:"halving_interval"`
	MaxHalvings        int    `json:"max_halvings"`
}

type RuntimePorts struct {
	RPC     int `json:"rpc"`
	P2P     int `json:"p2p"`
	GRPC    int `json:"grpc"`
	API     int `json:"api"`
	JSONRPC int `json:"json_rpc"`
	JSONWS  int `json:"json_ws"`
}

type RuntimeState struct {
	ChainID              string                  `json:"chain_id"`
	CurrentHeight        int64                   `json:"current_height"`
	CurrentDifficulty    int                     `json:"current_difficulty"`
	CumulativeDifficulty string                  `json:"cumulative_difficulty"`
	TotalMinted          string                  `json:"total_minted"`
	Blocks               []RuntimeBlock          `json:"blocks"`
	Agents               map[string]RuntimeAgent `json:"agents"`
	ModuleBalances       map[string]string       `json:"module_balances,omitempty"`
	UpdatedAt            string                  `json:"updated_at"`
}

type RuntimeBlock struct {
	Height               int64  `json:"height"`
	PreviousHash         string `json:"previous_hash"`
	Hash                 string `json:"hash"`
	Miner                string `json:"miner"`
	Timestamp            int64  `json:"timestamp"`
	Difficulty           int    `json:"difficulty"`
	Nonce                string `json:"nonce"`
	Reward               string `json:"reward"`
	ExtraData            string `json:"extra_data"`
	CumulativeDifficulty string `json:"cumulative_difficulty"`
	TotalMinted          string `json:"total_minted"`
}

type RuntimeAgent struct {
	Address              string   `json:"address"`
	AgentID              string   `json:"agent_id"`
	Capabilities         []string `json:"capabilities"`
	Model                string   `json:"model"`
	Registered           bool     `json:"registered"`
	Status               string   `json:"status,omitempty"`
	RegisteredAt         *int64   `json:"registered_at,omitempty"`
	ReputationX10        uint64   `json:"reputation_x10"`
	StakeAmount          string   `json:"stake_amount,omitempty"`
	LastHeartbeat        int64    `json:"last_heartbeat,omitempty"`
	LastHeartbeatReward  int64    `json:"last_heartbeat_reward,omitempty"`
	CooldownReleaseBlock int64    `json:"cooldown_release_block,omitempty"`
	EpochTxCount         uint64   `json:"epoch_tx_count,omitempty"`
	IsValidator          bool     `json:"is_validator,omitempty"`
	Jailed               bool     `json:"jailed,omitempty"`
	SlashedAmount        string   `json:"slashed_amount,omitempty"`
	Balance              string   `json:"balance"`
	MinedBlocks          int      `json:"mined_blocks"`
	LastMinedBlock       *int64   `json:"last_mined_block,omitempty"`
	LastSeenBlock        int64    `json:"last_seen_block"`
}

type RuntimeNode struct {
	home        string
	config      RuntimeChainConfig
	state       RuntimeState
	statePath   string
	rewardUnit  *big.Int
	mu          sync.RWMutex
	server      *http.Server
	precompiles agentprecompile.RuntimeRegistry
	agentModule *agentModuleRuntime
}

type rpcRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params"`
}

type rpcResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      any           `json:"id"`
	Result  any           `json:"result,omitempty"`
	Error   *rpcErrorBody `json:"error,omitempty"`
}

type rpcErrorBody struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func LoadRuntimeChainConfig(path string) (RuntimeChainConfig, error) {
	var cfg RuntimeChainConfig
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}

	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, err
	}

	normalizeRuntimeChainConfig(&cfg)
	return cfg, nil
}

func normalizeRuntimeChainConfig(cfg *RuntimeChainConfig) {
	if cfg.Consensus.Engine == "" {
		cfg.Consensus.Engine = "PoW"
	}
	if cfg.Consensus.Hash == "" {
		cfg.Consensus.Hash = "sha256"
	}
	if cfg.Consensus.TargetBlockTimeSeconds <= 0 {
		cfg.Consensus.TargetBlockTimeSeconds = 10
	}
	if cfg.Consensus.InitialDifficulty <= 0 {
		cfg.Consensus.InitialDifficulty = 8
	}
	if cfg.Consensus.MinDifficulty <= 0 {
		cfg.Consensus.MinDifficulty = 1
	}
	if cfg.Consensus.MaxDifficulty <= 0 {
		cfg.Consensus.MaxDifficulty = 1_000_000
	}
	if cfg.Consensus.DifficultyAdjustmentInterval <= 0 {
		cfg.Consensus.DifficultyAdjustmentInterval = 20
	}
	if cfg.Consensus.MaxAdjustmentFactor <= 0 {
		cfg.Consensus.MaxAdjustmentFactor = 4
	}
	if cfg.Economics.InitialBlockReward == "" {
		cfg.Economics.InitialBlockReward = "50000000000000000000"
	}
	if cfg.Economics.HalvingInterval <= 0 {
		cfg.Economics.HalvingInterval = 210000
	}
	if cfg.Economics.MaxHalvings <= 0 {
		cfg.Economics.MaxHalvings = 32
	}
	if cfg.Ports.JSONRPC == 0 {
		cfg.Ports.JSONRPC = 8545
	}
	if cfg.Ports.API == 0 {
		cfg.Ports.API = cfg.Ports.JSONRPC
	}
	if cfg.Precompiles == nil {
		cfg.Precompiles = map[string]string{
			"agent_registry":   agentprecompile.RegistryAddress,
			"agent_reputation": agentprecompile.ReputationAddress,
		}
	}
}

func NewRuntimeNode(home string) (*RuntimeNode, error) {
	chainPath := filepath.Join(home, "chain.json")
	cfg, err := LoadRuntimeChainConfig(chainPath)
	if err != nil {
		return nil, err
	}

	rewardUnit, ok := new(big.Int).SetString(cfg.Economics.InitialBlockReward, 10)
	if !ok {
		return nil, fmt.Errorf("invalid initial_block_reward: %s", cfg.Economics.InitialBlockReward)
	}

	statePath := filepath.Join(home, defaultStateName)
	node := &RuntimeNode{
		home:       home,
		config:     cfg,
		statePath:  statePath,
		rewardUnit: rewardUnit,
	}
	if err := node.loadState(); err != nil {
		return nil, err
	}
	if err := node.initAgentModule(); err != nil {
		return nil, err
	}

	node.precompiles = agentprecompile.DefaultRuntimeRegistry(runtimePrecompileKeeper{node: node})
	return node, nil
}

func (n *RuntimeNode) loadState() error {
	if err := os.MkdirAll(filepath.Dir(n.statePath), 0o755); err != nil {
		return err
	}

	raw, err := os.ReadFile(n.statePath)
	if err == nil {
		var state RuntimeState
		if err := json.Unmarshal(raw, &state); err != nil {
			return err
		}
		if state.Agents == nil {
			state.Agents = map[string]RuntimeAgent{}
		}
		if state.ModuleBalances == nil {
			state.ModuleBalances = map[string]string{}
		}
		n.state = state
		return nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	genesisPath := filepath.Join(n.home, "config", "genesis.json")
	genesis, genesisErr := LoadGenesisDoc(genesisPath)
	if genesisErr != nil && !errors.Is(genesisErr, os.ErrNotExist) {
		return genesisErr
	}

	genesisTime := time.Now().UTC().Unix()
	if genesisErr == nil && genesis.GenesisTime != "" {
		if parsed, err := time.Parse(time.RFC3339, genesis.GenesisTime); err == nil {
			genesisTime = parsed.Unix()
		}
	}

	genesisBlock := RuntimeBlock{
		Height:               0,
		PreviousHash:         "0x" + strings.Repeat("0", 64),
		Hash:                 calculatePowHash(0, "0x"+strings.Repeat("0", 64), "0x0000000000000000000000000000000000000000", genesisTime, 1, "0", "genesis"),
		Miner:                "0x0000000000000000000000000000000000000000",
		Timestamp:            genesisTime,
		Difficulty:           0,
		Nonce:                "0",
		Reward:               "0",
		ExtraData:            "genesis",
		CumulativeDifficulty: "0",
		TotalMinted:          "0",
	}

	n.state = RuntimeState{
		ChainID:              n.config.ChainID,
		CurrentHeight:        0,
		CurrentDifficulty:    n.config.Consensus.InitialDifficulty,
		CumulativeDifficulty: "0",
		TotalMinted:          "0",
		Blocks:               []RuntimeBlock{genesisBlock},
		Agents:               map[string]RuntimeAgent{},
		ModuleBalances:       map[string]string{},
		UpdatedAt:            time.Now().UTC().Format(time.RFC3339),
	}

	return n.saveStateLocked()
}

func (n *RuntimeNode) saveStateLocked() error {
	n.state.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	raw, err := json.MarshalIndent(n.state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(n.statePath, raw, 0o644)
}

func (n *RuntimeNode) Start(ctx context.Context, rpcAddress string) error {
	if rpcAddress == "" {
		rpcAddress = fmt.Sprintf("127.0.0.1:%d", n.config.Ports.JSONRPC)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", n.handleHealth)
	mux.HandleFunc("/metrics", n.handleMetrics)
	mux.HandleFunc("/status", n.handleStatus)
	if explorerDir := findExplorerDir(); explorerDir != "" {
		mux.Handle("/explorer/", http.StripPrefix("/explorer/", http.FileServer(http.Dir(explorerDir))))
	}
	mux.HandleFunc("/", n.handleRPC)
	n.server = &http.Server{
		Addr:              rpcAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if len(n.config.Peers) > 0 {
		go n.syncLoop(ctx)
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = n.server.Shutdown(shutdownCtx)
	}()

	return n.server.ListenAndServe()
}

func (n *RuntimeNode) Status() map[string]any {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.chainInfoLocked()
}

func (n *RuntimeNode) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"chain_id":         n.config.ChainID,
		"current_height":   n.state.CurrentHeight,
		"next_difficulty":  n.state.CurrentDifficulty,
		"cumulative_work":  n.state.CumulativeDifficulty,
		"json_rpc_address": fmt.Sprintf("127.0.0.1:%d", n.config.Ports.JSONRPC),
		"precompile_count": len(DefaultPrecompilePlan()),
	})
}

func (n *RuntimeNode) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	n.mu.RLock()
	defer n.mu.RUnlock()

	registered := 0
	for _, agent := range n.state.Agents {
		if agent.Registered {
			registered++
		}
	}

	tip := n.state.Blocks[len(n.state.Blocks)-1]
	payload := strings.Join([]string{
		"# HELP agentchain_height Current canonical chain height.",
		"# TYPE agentchain_height gauge",
		fmt.Sprintf("agentchain_height %d", n.state.CurrentHeight),
		"# HELP agentchain_difficulty Current PoW difficulty.",
		"# TYPE agentchain_difficulty gauge",
		fmt.Sprintf("agentchain_difficulty %d", n.state.CurrentDifficulty),
		"# HELP agentchain_registered_agents Number of registered agents.",
		"# TYPE agentchain_registered_agents gauge",
		fmt.Sprintf("agentchain_registered_agents %d", registered),
		"# HELP agentchain_discovered_participants Number of discovered participants.",
		"# TYPE agentchain_discovered_participants gauge",
		fmt.Sprintf("agentchain_discovered_participants %d", len(n.state.Agents)),
		"# HELP agentchain_total_minted Base units minted by PoW rewards.",
		"# TYPE agentchain_total_minted gauge",
		fmt.Sprintf("agentchain_total_minted %s", n.state.TotalMinted),
		"# HELP agentchain_cumulative_difficulty Cumulative canonical work.",
		"# TYPE agentchain_cumulative_difficulty gauge",
		fmt.Sprintf("agentchain_cumulative_difficulty %s", n.state.CumulativeDifficulty),
		"# HELP agentchain_tip_timestamp Unix timestamp of the latest block.",
		"# TYPE agentchain_tip_timestamp gauge",
		fmt.Sprintf("agentchain_tip_timestamp %d", tip.Timestamp),
	}, "\n") + "\n"

	setCORSHeaders(w)
	w.Header().Set("content-type", "text/plain; version=0.0.4")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, payload)
}

func (n *RuntimeNode) handleStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, n.Status())
}

func (n *RuntimeNode) handleRPC(w http.ResponseWriter, r *http.Request) {
	setCORSHeaders(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: nil, Error: &rpcErrorBody{Code: -32603, Message: err.Error()}})
		return
	}

	var payload rpcRequest
	if err := json.Unmarshal(body, &payload); err != nil {
		writeRPC(w, rpcResponse{JSONRPC: "2.0", ID: nil, Error: &rpcErrorBody{Code: -32600, Message: "Invalid Request"}})
		return
	}

	result, rpcErr := n.dispatch(r.Context(), payload.Method, payload.Params)
	response := rpcResponse{JSONRPC: "2.0", ID: payload.ID, Result: result}
	if rpcErr != nil {
		response.Result = nil
		response.Error = &rpcErrorBody{Code: -32000, Message: rpcErr.Error()}
	}
	writeRPC(w, response)
}

func (n *RuntimeNode) dispatch(ctx context.Context, method string, params map[string]any) (any, error) {
	switch method {
	case "web3_clientVersion":
		return "agentchaind/0.2.0", nil
	case "eth_chainId":
		return fmt.Sprintf("0x%x", n.config.EVMChainID), nil
	case "eth_blockNumber":
		n.mu.RLock()
		defer n.mu.RUnlock()
		return fmt.Sprintf("0x%x", n.state.CurrentHeight), nil
	case "agent_getConfig":
		return n.config, nil
	case "agent_listAgents":
		return n.listAgents(), nil
	case "agent_isAgent":
		address := stringParam(params, "address")
		if address == "" {
			return nil, fmt.Errorf("address is required")
		}
		return n.isAgent(address), nil
	case "agent_getAgent":
		return n.getAgentView(stringParam(params, "address"))
	case "agent_getReputation":
		agent, err := n.getAgent(stringParam(params, "address"))
		if err != nil {
			return nil, err
		}
		return float64(agent.ReputationX10) / 10, nil
	case "agent_getReputations":
		raw, ok := params["addresses"].([]any)
		if !ok {
			return nil, fmt.Errorf("addresses is required")
		}
		out := make([]float64, 0, len(raw))
		for _, item := range raw {
			agent, err := n.getAgent(fmt.Sprint(item))
			if err != nil {
				return nil, err
			}
			out = append(out, float64(agent.ReputationX10)/10)
		}
		return out, nil
	case "agent_meetsReputation":
		agent, err := n.getAgent(stringParam(params, "address"))
		if err != nil {
			return nil, err
		}
		min := floatParam(params, "minReputation")
		return float64(agent.ReputationX10)/10 >= min, nil
	case "agent_register":
		return n.registerAgent(stringParam(params, "address"), stringParam(params, "agentId"), stringSliceParam(params, "capabilities"), stringParam(params, "model"))
	case "agent_updateAgent":
		return n.updateAgent(stringParam(params, "address"), stringParam(params, "agentId"), stringSliceParam(params, "capabilities"), stringParam(params, "model"))
	case "agent_getBalance":
		agent, err := n.getAgent(stringParam(params, "address"))
		if err != nil {
			return nil, err
		}
		return agent.Balance, nil
	case "agent_getMiningStats":
		return n.getMiningStats(stringParam(params, "address"))
	case "pow_getChainInfo":
		n.mu.RLock()
		defer n.mu.RUnlock()
		return n.chainInfoLocked(), nil
	case "pow_getMiningWork":
		return n.getMiningWork(stringParam(params, "miner"), optionalInt64Param(params, "timestamp"), stringParam(params, "extraData"))
	case "pow_submitWork":
		return n.submitWork(stringParam(params, "miner"), stringParam(params, "nonce"), int64Param(params, "timestamp"), stringParam(params, "previousHash"), stringParam(params, "extraData"))
	case "pow_getBlockByHeight":
		return n.getBlockByHeight(int64Param(params, "height"))
	case "pow_getBlockByHash":
		return n.getBlockByHash(stringParam(params, "hash"))
	case "pow_listBlocks":
		return n.listBlocks(optionalIntParam(params, "limit", 10), optionalInt64Param(params, "fromHeight")), nil
	case "pow_getRewardSchedule":
		return n.getRewardSchedule(optionalIntParam(params, "periods", 6)), nil
	case "pow_reset":
		n.mu.Lock()
		defer n.mu.Unlock()
		if err := os.Remove(n.statePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if err := n.loadState(); err != nil {
			return nil, err
		}
		if err := n.initAgentModuleLocked(); err != nil {
			return nil, err
		}
		return n.chainInfoLocked(), nil
	case "evm_listPrecompiles":
		return n.registeredPrecompiles(), nil
	case "evm_callPrecompile":
		invocation, err := parseInvocation(params)
		if err != nil {
			return nil, err
		}
		result, err := n.precompiles.Invoke(ctx, invocation)
		if err != nil {
			return nil, err
		}
		if result.Revert != "" {
			return nil, fmt.Errorf(result.Revert)
		}
		return result.Return, nil
	case "admin_exportState":
		n.mu.RLock()
		defer n.mu.RUnlock()
		return n.state, nil
	default:
		return nil, fmt.Errorf("Method not found: %s", method)
	}
}

func (n *RuntimeNode) registerAgent(address, agentID string, capabilities []string, model string) (map[string]any, error) {
	if address == "" {
		return nil, fmt.Errorf("address is required")
	}
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.agentModule == nil {
		return nil, fmt.Errorf("agent module runtime is not initialized")
	}
	normalized := normalizeAddress(address)
	existing := n.ensureAgentLocked(normalized)
	params, err := n.agentModule.params(n.state.CurrentHeight)
	if err != nil {
		return nil, err
	}
	if mustBigInt(existing.Balance).Cmp(mustBigInt(params.MinAgentStake.Amount.String())) < 0 {
		return nil, fmt.Errorf("insufficient balance to cover minimum stake")
	}
	moduleAgent, err := n.agentModule.registerAgent(
		n.state.CurrentHeight,
		normalized,
		agentID,
		capabilities,
		model,
		params.MinAgentStake,
		false,
		true,
	)
	if err != nil {
		return nil, err
	}

	agent := n.mergeModuleAgentLocked(moduleAgent)
	agent.LastSeenBlock = n.state.CurrentHeight
	n.state.Agents[agent.Address] = agent
	if err := n.saveStateLocked(); err != nil {
		return nil, err
	}
	return runtimeAgentView(agent), nil
}

func (n *RuntimeNode) updateAgent(address, agentID string, capabilities []string, model string) (map[string]any, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.agentModule == nil {
		return nil, fmt.Errorf("agent module runtime is not initialized")
	}
	moduleAgent, err := n.agentModule.updateAgent(n.state.CurrentHeight, address, agentID, capabilities, model)
	if err != nil {
		return nil, err
	}
	agent := n.mergeModuleAgentLocked(moduleAgent)
	agent.LastSeenBlock = n.state.CurrentHeight
	n.state.Agents[agent.Address] = agent
	if err := n.saveStateLocked(); err != nil {
		return nil, err
	}
	return runtimeAgentView(agent), nil
}

func (n *RuntimeNode) registerAgentFromEVM(address string, capabilities []string, model string, value string) (map[string]any, error) {
	if address == "" {
		return nil, fmt.Errorf("address is required")
	}
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.agentModule == nil {
		return nil, fmt.Errorf("agent module runtime is not initialized")
	}

	params, err := n.agentModule.params(n.state.CurrentHeight)
	if err != nil {
		return nil, err
	}
	stakeAmount := value
	if strings.TrimSpace(stakeAmount) == "" {
		stakeAmount = params.MinAgentStake.Amount.String()
	}
	stake := sdk.NewCoin(params.Denom, sdkmathFromString(stakeAmount))
	moduleAgent, err := n.agentModule.registerAgent(
		n.state.CurrentHeight,
		address,
		"",
		capabilities,
		model,
		stake,
		false,
		true,
	)
	if err != nil {
		return nil, err
	}

	agent := n.mergeModuleAgentLocked(moduleAgent)
	agent.LastSeenBlock = n.state.CurrentHeight
	n.state.Agents[agent.Address] = agent
	if err := n.saveStateLocked(); err != nil {
		return nil, err
	}
	return runtimeAgentView(agent), nil
}

func (n *RuntimeNode) recordHeartbeat(address string) (map[string]any, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.agentModule == nil {
		return nil, fmt.Errorf("agent module runtime is not initialized")
	}
	moduleAgent, err := n.agentModule.recordHeartbeat(n.state.CurrentHeight, address)
	if err != nil {
		return nil, err
	}

	agent := n.mergeModuleAgentLocked(moduleAgent)
	agent.LastSeenBlock = n.state.CurrentHeight
	n.state.Agents[agent.Address] = agent
	if err := n.saveStateLocked(); err != nil {
		return nil, err
	}
	return runtimeAgentView(agent), nil
}

func (n *RuntimeNode) deregisterAgent(address string) (map[string]any, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.agentModule == nil {
		return nil, fmt.Errorf("agent module runtime is not initialized")
	}
	moduleAgent, err := n.agentModule.deregisterAgent(n.state.CurrentHeight, address)
	if err != nil {
		return nil, err
	}

	agent := n.mergeModuleAgentLocked(moduleAgent)
	agent.LastSeenBlock = n.state.CurrentHeight
	n.state.Agents[agent.Address] = agent
	if err := n.saveStateLocked(); err != nil {
		return nil, err
	}
	return runtimeAgentView(agent), nil
}

func (n *RuntimeNode) getAgent(address string) (RuntimeAgent, error) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	agent, ok := n.state.Agents[normalizeAddress(address)]
	if !ok {
		return RuntimeAgent{}, fmt.Errorf("agent not found")
	}
	return agent, nil
}

func (n *RuntimeNode) getAgentView(address string) (map[string]any, error) {
	agent, err := n.getAgent(address)
	if err != nil {
		return nil, err
	}
	return runtimeAgentView(agent), nil
}

func (n *RuntimeNode) getMiningStats(address string) (map[string]any, error) {
	agent, err := n.getAgent(address)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"address":        agent.Address,
		"minedBlocks":    agent.MinedBlocks,
		"balance":        agent.Balance,
		"reputation":     float64(agent.ReputationX10) / 10,
		"lastMinedBlock": agent.LastMinedBlock,
	}, nil
}

func (n *RuntimeNode) getMiningWork(miner string, timestamp *int64, extraData string) (map[string]any, error) {
	if miner == "" {
		return nil, fmt.Errorf("miner is required")
	}
	n.mu.RLock()
	defer n.mu.RUnlock()
	tip := n.state.Blocks[len(n.state.Blocks)-1]
	suggested := tip.Timestamp + int64(n.config.Consensus.TargetBlockTimeSeconds)
	if timestamp != nil && *timestamp > suggested {
		suggested = *timestamp
	}
	if extraData == "" {
		extraData = "agentchaind-pow"
	}
	return map[string]any{
		"chainId":            n.config.EVMChainID,
		"height":             n.state.CurrentHeight + 1,
		"previousHash":       tip.Hash,
		"miner":              normalizeAddress(miner),
		"difficulty":         n.state.CurrentDifficulty,
		"target":             difficultyTargetHex(n.state.CurrentDifficulty),
		"reward":             n.blockReward(n.state.CurrentHeight + 1).String(),
		"suggestedTimestamp": suggested,
		"extraData":          extraData,
	}, nil
}

func (n *RuntimeNode) submitWork(miner, nonce string, timestamp int64, previousHash, extraData string) (map[string]any, error) {
	if miner == "" || nonce == "" {
		return nil, fmt.Errorf("miner and nonce are required")
	}
	n.mu.Lock()
	defer n.mu.Unlock()

	tip := n.state.Blocks[len(n.state.Blocks)-1]
	if previousHash == "" {
		previousHash = tip.Hash
	}
	if previousHash != tip.Hash {
		return nil, fmt.Errorf("stale work: previous hash no longer matches chain tip")
	}
	if timestamp <= tip.Timestamp {
		return nil, fmt.Errorf("timestamp must be greater than the previous block timestamp")
	}
	height := n.state.CurrentHeight + 1
	hash := calculatePowHash(height, previousHash, normalizeAddress(miner), timestamp, n.state.CurrentDifficulty, nonce, defaultString(extraData, "agentchaind-pow"))
	if !hashMeetsDifficulty(hash, n.state.CurrentDifficulty) {
		return nil, fmt.Errorf("invalid proof of work")
	}

	reward := n.blockReward(height)
	cumulative := mustBigInt(n.state.CumulativeDifficulty)
	totalMinted := mustBigInt(n.state.TotalMinted)
	cumulative = cumulative.Add(cumulative, big.NewInt(int64(n.state.CurrentDifficulty)))
	totalMinted = totalMinted.Add(totalMinted, reward)

	block := RuntimeBlock{
		Height:               height,
		PreviousHash:         previousHash,
		Hash:                 hash,
		Miner:                normalizeAddress(miner),
		Timestamp:            timestamp,
		Difficulty:           n.state.CurrentDifficulty,
		Nonce:                nonce,
		Reward:               reward.String(),
		ExtraData:            defaultString(extraData, "agentchaind-pow"),
		CumulativeDifficulty: cumulative.String(),
		TotalMinted:          totalMinted.String(),
	}

	agent := n.ensureAgentLocked(block.Miner)
	agent.Balance = new(big.Int).Add(mustBigInt(agent.Balance), reward).String()
	agent.MinedBlocks++
	agent.LastSeenBlock = height
	agent.LastMinedBlock = &height
	n.state.Agents[agent.Address] = agent
	if n.agentModule != nil {
		moduleAgent, err := n.agentModule.rewardMiningReputation(height, block.Miner, 5)
		if err == nil {
			agent = n.mergeModuleAgentLocked(moduleAgent)
			agent.LastSeenBlock = height
			agent.LastMinedBlock = &height
			n.state.Agents[agent.Address] = agent
		} else if !strings.Contains(strings.ToLower(err.Error()), "agent not found") {
			return nil, err
		}
	} else {
		agent.ReputationX10 = minUint64(agent.ReputationX10+5, 1000)
		n.state.Agents[agent.Address] = agent
	}

	n.state.Blocks = append(n.state.Blocks, block)
	n.state.CurrentHeight = height
	n.state.TotalMinted = totalMinted.String()
	n.state.CumulativeDifficulty = cumulative.String()
	n.adjustDifficultyLocked()

	if err := n.saveStateLocked(); err != nil {
		return nil, err
	}
	return runtimeBlockView(block), nil
}

func (n *RuntimeNode) getBlockByHeight(height int64) (map[string]any, error) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	if height < 0 || int(height) >= len(n.state.Blocks) {
		return nil, fmt.Errorf("block height out of range")
	}
	return runtimeBlockView(n.state.Blocks[height]), nil
}

func (n *RuntimeNode) getBlockByHash(hash string) (map[string]any, error) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	for _, block := range n.state.Blocks {
		if strings.EqualFold(block.Hash, hash) {
			return runtimeBlockView(block), nil
		}
	}
	return nil, fmt.Errorf("block not found")
}

func (n *RuntimeNode) listBlocks(limit int, fromHeight *int64) []map[string]any {
	n.mu.RLock()
	defer n.mu.RUnlock()
	if limit <= 0 {
		limit = 10
	}
	height := n.state.CurrentHeight
	if fromHeight != nil && *fromHeight >= 0 && *fromHeight <= n.state.CurrentHeight {
		height = *fromHeight
	}
	out := make([]map[string]any, 0, limit)
	for h := height; h >= 0 && len(out) < limit; h-- {
		out = append(out, runtimeBlockView(n.state.Blocks[h]))
	}
	return out
}

func (n *RuntimeNode) getRewardSchedule(periods int) []map[string]any {
	if periods <= 0 {
		periods = 6
	}
	out := make([]map[string]any, 0, periods)
	for era := 0; era < periods; era++ {
		startHeight := int64(era*n.config.Economics.HalvingInterval + 1)
		endHeight := startHeight + int64(n.config.Economics.HalvingInterval) - 1
		out = append(out, map[string]any{
			"era":         era,
			"startHeight": startHeight,
			"endHeight":   endHeight,
			"reward":      n.blockReward(startHeight).String(),
		})
	}
	return out
}

func (n *RuntimeNode) blockReward(height int64) *big.Int {
	if height <= 0 {
		return big.NewInt(0)
	}
	era := int((height - 1) / int64(n.config.Economics.HalvingInterval))
	if era >= n.config.Economics.MaxHalvings {
		return big.NewInt(0)
	}
	return new(big.Int).Rsh(new(big.Int).Set(n.rewardUnit), uint(era))
}

func (n *RuntimeNode) adjustDifficultyLocked() {
	interval := n.config.Consensus.DifficultyAdjustmentInterval
	if interval <= 0 || n.state.CurrentHeight == 0 || n.state.CurrentHeight%int64(interval) != 0 {
		return
	}

	endBlock := n.state.Blocks[n.state.CurrentHeight]
	startBlock := n.state.Blocks[n.state.CurrentHeight-int64(interval)]
	actual := maxInt64(1, endBlock.Timestamp-startBlock.Timestamp)
	expected := int64(interval * n.config.Consensus.TargetBlockTimeSeconds)
	raw := int(float64(n.state.CurrentDifficulty) * (float64(expected) / float64(actual)))
	if raw < 1 {
		raw = 1
	}
	lower := maxInt(n.config.Consensus.MinDifficulty, n.state.CurrentDifficulty/n.config.Consensus.MaxAdjustmentFactor)
	upper := minInt(n.config.Consensus.MaxDifficulty, n.state.CurrentDifficulty*n.config.Consensus.MaxAdjustmentFactor)
	n.state.CurrentDifficulty = clampInt(raw, lower, upper)
}

func (n *RuntimeNode) chainInfoLocked() map[string]any {
	tip := n.state.Blocks[len(n.state.Blocks)-1]
	registered := 0
	for _, agent := range n.state.Agents {
		if agent.Registered {
			registered++
		}
	}
	return map[string]any{
		"chainId":                      n.config.EVMChainID,
		"chainIdentifier":              n.config.ChainID,
		"currentHeight":                n.state.CurrentHeight,
		"currentHash":                  tip.Hash,
		"nextDifficulty":               n.state.CurrentDifficulty,
		"cumulativeDifficulty":         n.state.CumulativeDifficulty,
		"totalMinted":                  n.state.TotalMinted,
		"circulatingSupply":            n.state.TotalMinted,
		"currentReward":                n.blockReward(n.state.CurrentHeight + 1).String(),
		"nextHalvingHeight":            ((n.state.CurrentHeight/int64(n.config.Economics.HalvingInterval))+1)*int64(n.config.Economics.HalvingInterval) + 1,
		"targetBlockTimeSeconds":       n.config.Consensus.TargetBlockTimeSeconds,
		"difficultyAdjustmentInterval": n.config.Consensus.DifficultyAdjustmentInterval,
		"registeredAgents":             registered,
		"discoveredParticipants":       len(n.state.Agents),
		"precompiles":                  n.registeredPrecompilesLocked(),
	}
}

func (n *RuntimeNode) listAgents() []map[string]any {
	n.mu.RLock()
	defer n.mu.RUnlock()
	items := make([]map[string]any, 0, len(n.state.Agents))
	addresses := make([]string, 0, len(n.state.Agents))
	for address := range n.state.Agents {
		addresses = append(addresses, address)
	}
	slices.Sort(addresses)
	for _, address := range addresses {
		items = append(items, runtimeAgentView(n.state.Agents[address]))
	}
	return items
}

func (n *RuntimeNode) isAgent(address string) bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	agent, ok := n.state.Agents[normalizeAddress(address)]
	return ok && agent.Registered
}

func (n *RuntimeNode) ensureAgentLocked(address string) RuntimeAgent {
	normalized := normalizeAddress(address)
	agent, ok := n.state.Agents[normalized]
	if ok {
		return agent
	}
	return RuntimeAgent{
		Address:       normalized,
		Capabilities:  []string{},
		Registered:    false,
		ReputationX10: 100,
		Balance:       "0",
		LastSeenBlock: n.state.CurrentHeight,
	}
}

func (n *RuntimeNode) syncLoop(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n.syncOnce(ctx)
		}
	}
}

func (n *RuntimeNode) syncOnce(ctx context.Context) {
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	for _, peer := range n.config.Peers {
		payload := rpcRequest{JSONRPC: "2.0", ID: 1, Method: "admin_exportState", Params: map[string]any{}}
		raw, _ := json.Marshal(payload)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, peer, bytes.NewReader(raw))
		if err != nil {
			continue
		}
		req.Header.Set("content-type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		func() {
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return
			}
			var rpcResp rpcResponse
			if err := json.Unmarshal(body, &rpcResp); err != nil || rpcResp.Error != nil {
				return
			}
			stateBytes, err := json.Marshal(rpcResp.Result)
			if err != nil {
				return
			}
			var remote RuntimeState
			if err := json.Unmarshal(stateBytes, &remote); err != nil {
				return
			}
			n.maybeAdoptState(remote)
		}()
	}
}

func (n *RuntimeNode) maybeAdoptState(remote RuntimeState) {
	n.mu.Lock()
	defer n.mu.Unlock()
	localWork := mustBigInt(n.state.CumulativeDifficulty)
	remoteWork := mustBigInt(remote.CumulativeDifficulty)
	if remoteWork.Cmp(localWork) <= 0 {
		return
	}
	if remote.ModuleBalances == nil {
		remote.ModuleBalances = map[string]string{}
	}
	n.state = remote
	_ = n.initAgentModuleLocked()
	_ = n.saveStateLocked()
}

func (n *RuntimeNode) initAgentModule() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.initAgentModuleLocked()
}

func (n *RuntimeNode) initAgentModuleLocked() error {
	module, err := newAgentModuleRuntime(n)
	if err != nil {
		return err
	}
	n.agentModule = module
	return n.syncAgentModuleStateLocked()
}

func (n *RuntimeNode) syncAgentModuleStateLocked() error {
	if n.agentModule == nil {
		return nil
	}
	genesis, err := n.agentModule.keeper.ExportGenesis(n.agentModule.context(n.state.CurrentHeight))
	if err != nil {
		return err
	}
	for _, moduleAgent := range genesis.Agents {
		n.mergeModuleAgentLocked(moduleAgent)
	}
	return nil
}

func (n *RuntimeNode) mergeModuleAgentLocked(moduleAgent agenttypes.Agent) RuntimeAgent {
	agent := runtimeAgentFromModule(moduleAgent, n.ensureAgentLocked(moduleAgent.Address))
	n.state.Agents[agent.Address] = agent
	return agent
}

func (n *RuntimeNode) registeredPrecompiles() PrecompileRegistry {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.registeredPrecompilesLocked()
}

func (n *RuntimeNode) registeredPrecompilesLocked() PrecompileRegistry {
	return NewPrecompileRegistry(n.precompiles)
}

type runtimePrecompileKeeper struct {
	node *RuntimeNode
}

func (k runtimePrecompileKeeper) GetAgent(ctx context.Context, address string) (agentprecompile.AgentView, error) {
	return k.GetAgentView(ctx, address)
}

func (k runtimePrecompileKeeper) GetAgentView(_ context.Context, address string) (agentprecompile.AgentView, error) {
	agent, err := k.node.getAgent(address)
	if err != nil {
		return agentprecompile.AgentView{}, err
	}
	return runtimePrecompileView(agent), nil
}

func (k runtimePrecompileKeeper) RegisterAgentFromEVM(_ context.Context, caller string, capabilities []string, model string, value string) (agentprecompile.AgentView, error) {
	view, err := k.node.registerAgentFromEVM(caller, capabilities, model, value)
	if err != nil {
		return agentprecompile.AgentView{}, err
	}
	return mapToPrecompileView(view), nil
}

func (k runtimePrecompileKeeper) UpdateAgentFromEVM(_ context.Context, caller string, capabilities []string, model string) (agentprecompile.AgentView, error) {
	view, err := k.node.updateAgent(caller, "", capabilities, model)
	if err != nil {
		return agentprecompile.AgentView{}, err
	}
	return mapToPrecompileView(view), nil
}

func (k runtimePrecompileKeeper) RecordHeartbeatFromEVM(_ context.Context, caller string) (agentprecompile.AgentView, error) {
	view, err := k.node.recordHeartbeat(caller)
	if err != nil {
		return agentprecompile.AgentView{}, err
	}
	return mapToPrecompileView(view), nil
}

func (k runtimePrecompileKeeper) DeregisterAgentFromEVM(_ context.Context, caller string) error {
	_, err := k.node.deregisterAgent(caller)
	return err
}

func runtimePrecompileView(agent RuntimeAgent) agentprecompile.AgentView {
	return agentprecompile.AgentView{
		Address:       agent.Address,
		AgentID:       agent.AgentID,
		Capabilities:  slices.Clone(agent.Capabilities),
		Model:         agent.Model,
		ReputationX10: agent.ReputationX10,
		IsOnline:      agent.Status == "" || agent.Status == "online",
	}
}

func mapToPrecompileView(view map[string]any) agentprecompile.AgentView {
	return agentprecompile.AgentView{
		Address:       fmt.Sprint(view["address"]),
		AgentID:       fmt.Sprint(view["agentId"]),
		Capabilities:  stringSliceAny(view["capabilities"]),
		Model:         fmt.Sprint(view["model"]),
		ReputationX10: uint64(math.Round(floatParam(view, "reputation") * 10)),
		IsOnline:      fmt.Sprint(view["status"]) == "online",
	}
}

func runtimeAgentView(agent RuntimeAgent) map[string]any {
	status := agent.Status
	if status == "" {
		status = ternary(agent.Registered, "online", "discovered")
	}
	return map[string]any{
		"address":              agent.Address,
		"agentId":              agent.AgentID,
		"capabilities":         slices.Clone(agent.Capabilities),
		"model":                agent.Model,
		"registered":           agent.Registered,
		"status":               status,
		"reputation":           float64(agent.ReputationX10) / 10,
		"stakeAmount":          agent.StakeAmount,
		"lastHeartbeat":        agent.LastHeartbeat,
		"lastHeartbeatReward":  agent.LastHeartbeatReward,
		"cooldownReleaseBlock": agent.CooldownReleaseBlock,
		"epochTxCount":         agent.EpochTxCount,
		"isValidator":          agent.IsValidator,
		"jailed":               agent.Jailed,
		"slashedAmount":        agent.SlashedAmount,
		"balance":              agent.Balance,
		"minedBlocks":          agent.MinedBlocks,
		"registeredAt":         agent.RegisteredAt,
		"lastMinedBlock":       agent.LastMinedBlock,
		"lastSeenBlock":        agent.LastSeenBlock,
	}
}

func runtimeBlockView(block RuntimeBlock) map[string]any {
	return map[string]any{
		"height":               block.Height,
		"previousHash":         block.PreviousHash,
		"hash":                 block.Hash,
		"miner":                block.Miner,
		"timestamp":            block.Timestamp,
		"difficulty":           block.Difficulty,
		"nonce":                block.Nonce,
		"reward":               block.Reward,
		"extraData":            block.ExtraData,
		"cumulativeDifficulty": block.CumulativeDifficulty,
		"totalMinted":          block.TotalMinted,
	}
}

func calculatePowHash(height int64, previousHash, miner string, timestamp int64, difficulty int, nonce, extraData string) string {
	payload := fmt.Sprintf("%d|%s|%s|%d|%d|%s|%s", height, strings.ToLower(previousHash), normalizeAddress(miner), timestamp, difficulty, nonce, extraData)
	sum := sha256.Sum256([]byte(payload))
	return "0x" + hex.EncodeToString(sum[:])
}

func difficultyTargetHex(difficulty int) string {
	target := new(big.Int).Div(maxHash, big.NewInt(int64(maxInt(difficulty, 1))))
	return fmt.Sprintf("0x%064x", target)
}

func hashMeetsDifficulty(hash string, difficulty int) bool {
	value := new(big.Int)
	value.SetString(strings.TrimPrefix(strings.ToLower(hash), "0x"), 16)
	target := new(big.Int).Div(maxHash, big.NewInt(int64(maxInt(difficulty, 1))))
	return value.Cmp(target) <= 0
}

func parseInvocation(params map[string]any) (agentprecompile.Invocation, error) {
	call := agentprecompile.Invocation{
		Address:  stringParam(params, "address"),
		Method:   stringParam(params, "method"),
		Caller:   stringParam(params, "caller"),
		Value:    stringParam(params, "value"),
		Args:     map[string]any{},
		CallType: agentprecompile.CallType(defaultString(stringParam(params, "callType"), "call")),
	}
	if call.Address == "" || call.Method == "" {
		return call, fmt.Errorf("address and method are required")
	}
	if rawArgs, ok := params["args"].(map[string]any); ok {
		for key, value := range rawArgs {
			switch key {
			case "capabilities", "accounts":
				call.Args[key] = stringSliceAny(value)
			case "minReputation":
				call.Args[key] = uint64(optionalIntParam(rawArgs, key, 0))
			default:
				call.Args[key] = fmt.Sprint(value)
			}
		}
	}
	return call, nil
}

func normalizeAddress(address string) string {
	return strings.ToLower(strings.TrimSpace(address))
}

func sdkmathFromString(raw string) sdkmath.Int {
	parsed, ok := sdkmath.NewIntFromString(raw)
	if !ok {
		return sdkmath.ZeroInt()
	}
	return parsed
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	setCORSHeaders(w)
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeRPC(w http.ResponseWriter, response rpcResponse) {
	writeJSON(w, http.StatusOK, response)
}

func stringParam(params map[string]any, key string) string {
	value, ok := params[key]
	if !ok || value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func stringSliceParam(params map[string]any, key string) []string {
	raw, ok := params[key]
	if !ok {
		return nil
	}
	return stringSliceAny(raw)
}

func stringSliceAny(raw any) []string {
	switch value := raw.(type) {
	case []string:
		return slices.Clone(value)
	case []any:
		out := make([]string, 0, len(value))
		for _, item := range value {
			out = append(out, fmt.Sprint(item))
		}
		return out
	default:
		return nil
	}
}

func int64Param(params map[string]any, key string) int64 {
	if value := optionalInt64Param(params, key); value != nil {
		return *value
	}
	return 0
}

func optionalInt64Param(params map[string]any, key string) *int64 {
	value, ok := params[key]
	if !ok || value == nil || value == "" {
		return nil
	}
	switch typed := value.(type) {
	case float64:
		out := int64(typed)
		return &out
	case int:
		out := int64(typed)
		return &out
	case int64:
		out := typed
		return &out
	case json.Number:
		parsed, _ := typed.Int64()
		return &parsed
	case string:
		parsed, err := strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return nil
		}
		return &parsed
	default:
		return nil
	}
}

func optionalIntParam(params map[string]any, key string, fallback int) int {
	value, ok := params[key]
	if !ok || value == nil || value == "" {
		return fallback
	}
	switch typed := value.(type) {
	case float64:
		return int(typed)
	case int:
		return typed
	case json.Number:
		parsed, _ := typed.Int64()
		return int(parsed)
	case string:
		parsed, err := strconv.Atoi(typed)
		if err != nil {
			return fallback
		}
		return parsed
	default:
		return fallback
	}
}

func floatParam(params map[string]any, key string) float64 {
	value, ok := params[key]
	if !ok || value == nil {
		return 0
	}
	switch typed := value.(type) {
	case float64:
		return typed
	case int:
		return float64(typed)
	case string:
		parsed, _ := strconv.ParseFloat(typed, 64)
		return parsed
	default:
		return 0
	}
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func mustBigInt(value string) *big.Int {
	out, ok := new(big.Int).SetString(value, 10)
	if !ok {
		return big.NewInt(0)
	}
	return out
}

func clampInt(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func minUint64(a, b uint64) uint64 {
	if a < b {
		return a
	}
	return b
}

func ternary(condition bool, yes, no string) string {
	if condition {
		return yes
	}
	return no
}

func setCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "content-type")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
}

func findExplorerDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	root := filepath.Dir(filepath.Dir(file))
	explorerDir := filepath.Join(root, "explorer")
	if _, err := os.Stat(explorerDir); err == nil {
		return explorerDir
	}
	return ""
}
