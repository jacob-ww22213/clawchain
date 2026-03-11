export interface AgentRecord {
  address: string;
  agentId: string;
  capabilities: string[];
  model: string;
  registered: boolean;
  status: string;
  reputation: number;
  balance: string;
  minedBlocks: number;
  registeredAt: number | null;
  lastMinedBlock: number | null;
  lastSeenBlock: number;
}

export interface RegisterAgentParams {
  address: string;
  agentId?: string;
  capabilities?: string[];
  model?: string;
}

export interface UpdateAgentParams {
  agentId?: string;
  capabilities?: string[];
  model?: string;
}

export interface MiningStats {
  address: string;
  minedBlocks: number;
  balance: string;
  reputation: number;
  lastMinedBlock: number | null;
}

export interface ChainInfo {
  chainId: number;
  currentHeight: number;
  currentHash: string;
  nextDifficulty: number;
  cumulativeDifficulty: string;
  totalMinted: string;
  circulatingSupply: string;
  currentReward: string;
  nextHalvingHeight: number;
  targetBlockTimeSeconds: number;
  difficultyAdjustmentInterval: number;
  registeredAgents: number;
  discoveredParticipants: number;
}

export interface MiningWork {
  chainId: number;
  height: number;
  previousHash: string;
  miner: string;
  difficulty: number;
  target: string;
  reward: string;
  suggestedTimestamp: number;
  extraData: string;
}

export interface SubmitWorkParams {
  miner: string;
  nonce: string;
  timestamp: number;
  previousHash?: string;
  extraData?: string;
}

export interface BlockRecord {
  height: number;
  previousHash: string;
  hash: string;
  miner: string;
  timestamp: number;
  difficulty: number;
  nonce: string;
  reward: string;
  extraData: string;
  cumulativeDifficulty: string;
  totalMinted: string;
}

export interface RewardEra {
  era: number;
  startHeight: number;
  endHeight: number;
  reward: string;
}

export class AgentChainRpcError extends Error {
  code: number;
  data?: unknown;

  constructor(message: string, code: number, data?: unknown) {
    super(message);
    this.name = "AgentChainRpcError";
    this.code = code;
    this.data = data;
  }
}

export interface AgentChainClientOptions {
  rpcUrl: string;
  fetchImpl?: typeof fetch;
}

export class AgentChainClient {
  private rpcUrl: string;
  private fetch: typeof fetch;
  private requestId = 0;

  constructor(options: AgentChainClientOptions) {
    if (!options?.rpcUrl) {
      throw new Error("rpcUrl is required");
    }

    this.rpcUrl = options.rpcUrl;
    this.fetch = options.fetchImpl ?? fetch;
  }

  async request<T>(method: string, params: Record<string, unknown> = {}): Promise<T> {
    this.requestId += 1;

    const response = await this.fetch(this.rpcUrl, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({
        jsonrpc: "2.0",
        id: this.requestId,
        method,
        params,
      }),
    });

    if (!response.ok) {
      throw new Error(`RPC transport failed with status ${response.status}`);
    }

    const payload = await response.json();
    if (payload.error) {
      throw new AgentChainRpcError(payload.error.message, payload.error.code, payload.error.data);
    }

    return payload.result as T;
  }

  getClientVersion() {
    return this.request<string>("web3_clientVersion");
  }

  getChainId() {
    return this.request<string>("eth_chainId");
  }

  getBlockNumber() {
    return this.request<string>("eth_blockNumber");
  }

  getConfig() {
    return this.request<Record<string, unknown>>("agent_getConfig");
  }

  listAgents() {
    return this.request<AgentRecord[]>("agent_listAgents");
  }

  isAgent(address: string) {
    return this.request<boolean>("agent_isAgent", { address });
  }

  getAgent(address: string) {
    return this.request<AgentRecord>("agent_getAgent", { address });
  }

  getReputation(address: string) {
    return this.request<number>("agent_getReputation", { address });
  }

  getReputations(addresses: string[]) {
    return this.request<number[]>("agent_getReputations", { addresses });
  }

  meetsReputation(address: string, minReputation: number) {
    return this.request<boolean>("agent_meetsReputation", { address, minReputation });
  }

  registerAgent(params: RegisterAgentParams) {
    return this.request<AgentRecord>("agent_register", params);
  }

  updateAgent(address: string, changes: UpdateAgentParams) {
    return this.request<AgentRecord>("agent_updateAgent", { address, ...changes });
  }

  getBalance(address: string) {
    return this.request<string>("agent_getBalance", { address });
  }

  getMiningStats(address: string) {
    return this.request<MiningStats>("agent_getMiningStats", { address });
  }

  getChainInfo() {
    return this.request<ChainInfo>("pow_getChainInfo");
  }

  getMiningWork(miner: string, params: { timestamp?: number; extraData?: string } = {}) {
    return this.request<MiningWork>("pow_getMiningWork", { miner, ...params });
  }

  submitWork(params: SubmitWorkParams) {
    return this.request<BlockRecord>("pow_submitWork", params);
  }

  getBlockByHeight(height: number) {
    return this.request<BlockRecord>("pow_getBlockByHeight", { height });
  }

  getBlockByHash(hash: string) {
    return this.request<BlockRecord>("pow_getBlockByHash", { hash });
  }

  listBlocks(params: { limit?: number; fromHeight?: number } = {}) {
    return this.request<BlockRecord[]>("pow_listBlocks", params);
  }

  getRewardSchedule(periods = 6) {
    return this.request<RewardEra[]>("pow_getRewardSchedule", { periods });
  }

  reset() {
    return this.request<ChainInfo>("pow_reset");
  }
}
