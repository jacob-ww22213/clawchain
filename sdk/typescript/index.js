class AgentChainRpcError extends Error {
  constructor(message, code, data) {
    super(message);
    this.name = "AgentChainRpcError";
    this.code = code;
    this.data = data;
  }
}

class AgentChainClient {
  constructor(options) {
    if (!options || !options.rpcUrl) {
      throw new Error("rpcUrl is required");
    }

    this.rpcUrl = options.rpcUrl;
    this.fetch = options.fetchImpl ?? fetch;
    this.requestId = 0;
  }

  async request(method, params = {}) {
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

    return payload.result;
  }

  getClientVersion() {
    return this.request("web3_clientVersion");
  }

  getChainId() {
    return this.request("eth_chainId");
  }

  getBlockNumber() {
    return this.request("eth_blockNumber");
  }

  getConfig() {
    return this.request("agent_getConfig");
  }

  listAgents() {
    return this.request("agent_listAgents");
  }

  isAgent(address) {
    return this.request("agent_isAgent", { address });
  }

  getAgent(address) {
    return this.request("agent_getAgent", { address });
  }

  getReputation(address) {
    return this.request("agent_getReputation", { address });
  }

  getReputations(addresses) {
    return this.request("agent_getReputations", { addresses });
  }

  meetsReputation(address, minReputation) {
    return this.request("agent_meetsReputation", { address, minReputation });
  }

  registerAgent(params) {
    return this.request("agent_register", params);
  }

  updateAgent(address, changes) {
    return this.request("agent_updateAgent", { address, ...changes });
  }

  getBalance(address) {
    return this.request("agent_getBalance", { address });
  }

  getMiningStats(address) {
    return this.request("agent_getMiningStats", { address });
  }

  getChainInfo() {
    return this.request("pow_getChainInfo");
  }

  getMiningWork(miner, params = {}) {
    return this.request("pow_getMiningWork", { miner, ...params });
  }

  submitWork(params) {
    return this.request("pow_submitWork", params);
  }

  getBlockByHeight(height) {
    return this.request("pow_getBlockByHeight", { height });
  }

  getBlockByHash(hash) {
    return this.request("pow_getBlockByHash", { hash });
  }

  listBlocks(params = {}) {
    return this.request("pow_listBlocks", params);
  }

  getRewardSchedule(periods = 6) {
    return this.request("pow_getRewardSchedule", { periods });
  }

  reset() {
    return this.request("pow_reset");
  }
}

module.exports = {
  AgentChainClient,
  AgentChainRpcError,
};
