const crypto = require("node:crypto");

const REPUTATION_SCALE = 10;
const ONE_AGENT = 10n ** 18n;
const MAX_HASH = (1n << 256n) - 1n;
const ZERO_HASH = `0x${"0".repeat(64)}`;

const STATUS = Object.freeze({
  REGISTERED: "registered",
  DISCOVERED: "discovered",
});

const PRECOMPILES = Object.freeze({
  AGENT_REGISTRY: "0x0000000000000000000000000000000000000801",
  AGENT_REPUTATION: "0x0000000000000000000000000000000000000802",
});

const DEFAULT_CONFIG = Object.freeze({
  chainId: 31337,
  targetBlockTimeSeconds: 30,
  initialDifficulty: 64,
  minDifficulty: 1,
  maxDifficulty: 1_000_000,
  difficultyAdjustmentInterval: 20,
  maxDifficultyAdjustmentFactor: 4,
  initialBlockReward: 50n * ONE_AGENT,
  halvingInterval: 210000,
  maxHalvings: 32,
  initialReputation: 10 * REPUTATION_SCALE,
  miningReputationReward: 5,
  maxReputation: 100 * REPUTATION_SCALE,
  maxRegistrationsPerDayPerAddress: 3,
  genesisTimestamp: 1_735_689_600,
  defaultExtraData: "agentchain-pow",
});

function cloneConfig(config = {}) {
  return {
    ...DEFAULT_CONFIG,
    ...config,
    initialBlockReward: toBigIntAmount(
      config.initialBlockReward ?? DEFAULT_CONFIG.initialBlockReward,
      "initialBlockReward"
    ),
  };
}

function normalizeAddress(address) {
  if (typeof address !== "string" || address.length === 0) {
    throw new Error("address is required");
  }

  return address.toLowerCase();
}

function normalizeHash(value, fieldName = "hash") {
  if (typeof value !== "string") {
    throw new Error(`${fieldName} must be a hex string`);
  }

  const normalized = value.startsWith("0x") ? value.toLowerCase() : `0x${value.toLowerCase()}`;
  if (!/^0x[0-9a-f]{64}$/.test(normalized)) {
    throw new Error(`${fieldName} must be a 32-byte hex string`);
  }

  return normalized;
}

function toBigIntAmount(value, fieldName) {
  if (typeof value === "bigint") {
    return value;
  }

  if (typeof value === "number" && Number.isInteger(value)) {
    return BigInt(value);
  }

  if (typeof value === "string" && value.length > 0) {
    return BigInt(value);
  }

  throw new Error(`${fieldName} must be a bigint-compatible value`);
}

function toInteger(value, fieldName) {
  if (!Number.isInteger(value)) {
    throw new Error(`${fieldName} must be an integer`);
  }

  return value;
}

function clamp(value, min, max) {
  return Math.max(min, Math.min(max, value));
}

function hashHexToBigInt(hash) {
  return BigInt(normalizeHash(hash));
}

function getTargetForDifficulty(difficulty) {
  const normalizedDifficulty = toInteger(difficulty, "difficulty");
  if (normalizedDifficulty <= 0) {
    throw new Error("difficulty must be > 0");
  }

  return MAX_HASH / BigInt(normalizedDifficulty);
}

function calculatePowHash({
  height,
  previousHash,
  miner,
  timestamp,
  difficulty,
  nonce,
  extraData = "",
}) {
  const payload = [
    toInteger(height, "height"),
    normalizeHash(previousHash, "previousHash"),
    normalizeAddress(miner),
    String(timestamp),
    String(toInteger(difficulty, "difficulty")),
    String(toBigIntAmount(nonce, "nonce")),
    extraData,
  ].join("|");

  return `0x${crypto.createHash("sha256").update(payload).digest("hex")}`;
}

function isHashValidForDifficulty(hash, difficulty) {
  return hashHexToBigInt(hash) <= getTargetForDifficulty(difficulty);
}

function findNonceForWork(work, options = {}) {
  const timestamp = options.timestamp ?? work.suggestedTimestamp ?? work.timestamp;
  if (!Number.isInteger(timestamp)) {
    throw new Error("timestamp is required");
  }

  const startNonce = toBigIntAmount(options.startNonce ?? 0n, "startNonce");
  const maxAttempts = toInteger(options.maxAttempts ?? Math.max(1_000, work.difficulty * 128), "maxAttempts");
  const extraData = options.extraData ?? work.extraData ?? "";

  for (let attempt = 0; attempt < maxAttempts; attempt += 1) {
    const nonce = startNonce + BigInt(attempt);
    const hash = calculatePowHash({
      height: work.height,
      previousHash: work.previousHash,
      miner: work.miner,
      timestamp,
      difficulty: work.difficulty,
      nonce,
      extraData,
    });

    if (isHashValidForDifficulty(hash, work.difficulty)) {
      return {
        nonce: nonce.toString(),
        hash,
        attempts: attempt + 1,
        timestamp,
        extraData,
      };
    }
  }

  return null;
}

class AgentChainSimulator {
  constructor(config = {}) {
    this.config = cloneConfig(config);
    this.currentBlock = 0;
    this.currentDifficulty = this.config.initialDifficulty;
    this.totalMinted = 0n;
    this.cumulativeDifficulty = 0n;
    this.registrationWindows = new Map();
    this.agents = new Map();
    this.blocks = [];
    this.blocksByHash = new Map();

    const genesisBlock = this._createGenesisBlock();
    this.blocks.push(genesisBlock);
    this.blocksByHash.set(genesisBlock.hash, genesisBlock);
  }

  get blocksPerDay() {
    return Math.max(1, Math.floor((24 * 60 * 60) / this.config.targetBlockTimeSeconds));
  }

  registerAgent({ address, agentId = "", capabilities = [], model = "" }) {
    const account = normalizeAddress(address);
    const agent = this._ensureAgent(account);
    if (agent.registered) {
      throw new Error("agent already registered");
    }

    this._enforceDailyRegistrationLimit(account);
    agent.registered = true;
    agent.agentId = agentId;
    agent.capabilities = [...capabilities];
    agent.model = model;
    agent.registeredAt = this.currentBlock;
    agent.lastSeenBlock = this.currentBlock;
    return this.getAgent(account);
  }

  updateAgent(address, { agentId, capabilities, model }) {
    const agent = this._requireAgent(address);
    if (!agent.registered) {
      throw new Error("agent is not registered");
    }

    if (agentId !== undefined) {
      agent.agentId = agentId;
    }

    if (capabilities !== undefined) {
      agent.capabilities = [...capabilities];
    }

    if (model !== undefined) {
      agent.model = model;
    }

    agent.lastSeenBlock = this.currentBlock;
    return this.getAgent(agent.address);
  }

  isAgent(address) {
    const agent = this.agents.get(normalizeAddress(address));
    return agent?.registered ?? false;
  }

  listAgents() {
    return [...this.agents.values()]
      .sort((left, right) => left.address.localeCompare(right.address))
      .map((agent) => this._formatAgent(agent));
  }

  getAgent(address) {
    return this._formatAgent(this._requireAgent(address));
  }

  getReputation(address) {
    return this._requireAgent(address).reputationX10 / REPUTATION_SCALE;
  }

  getReputations(addresses) {
    return addresses.map((address) => this.getReputation(address));
  }

  meetsReputation(address, minReputation) {
    if (typeof minReputation !== "number") {
      throw new Error("minReputation must be a number");
    }

    return this.getReputation(address) >= minReputation;
  }

  getBalance(address) {
    return this._requireAgent(address).balance;
  }

  getMiningStats(address) {
    const agent = this._requireAgent(address);
    return {
      address: agent.address,
      minedBlocks: agent.minedBlocks,
      balance: agent.balance.toString(),
      reputation: agent.reputationX10 / REPUTATION_SCALE,
      lastMinedBlock: agent.lastMinedBlock,
    };
  }

  getChainInfo() {
    return {
      chainId: this.config.chainId,
      currentHeight: this.currentBlock,
      currentHash: this.tip.hash,
      nextDifficulty: this.currentDifficulty,
      cumulativeDifficulty: this.cumulativeDifficulty.toString(),
      totalMinted: this.totalMinted.toString(),
      circulatingSupply: this.totalMinted.toString(),
      currentReward: this.getBlockReward(this.currentBlock + 1).toString(),
      nextHalvingHeight: this._getNextHalvingHeight(),
      targetBlockTimeSeconds: this.config.targetBlockTimeSeconds,
      difficultyAdjustmentInterval: this.config.difficultyAdjustmentInterval,
      registeredAgents: [...this.agents.values()].filter((agent) => agent.registered).length,
      discoveredParticipants: this.agents.size,
    };
  }

  getMiningWork({ miner, timestamp, extraData } = {}) {
    const minerAddress = normalizeAddress(miner);
    const nextTimestamp =
      timestamp ?? Math.max(this.tip.timestamp + 1, this.tip.timestamp + this.config.targetBlockTimeSeconds);

    return {
      chainId: this.config.chainId,
      height: this.currentBlock + 1,
      previousHash: this.tip.hash,
      miner: minerAddress,
      difficulty: this.currentDifficulty,
      target: `0x${getTargetForDifficulty(this.currentDifficulty).toString(16).padStart(64, "0")}`,
      reward: this.getBlockReward(this.currentBlock + 1).toString(),
      suggestedTimestamp: nextTimestamp,
      extraData: extraData ?? this.config.defaultExtraData,
    };
  }

  submitWork({ miner, nonce, timestamp, previousHash, extraData } = {}) {
    const minerAddress = normalizeAddress(miner);
    const nonceValue = toBigIntAmount(nonce, "nonce");
    const candidateTimestamp = toInteger(timestamp, "timestamp");
    const expectedPreviousHash = previousHash === undefined ? this.tip.hash : normalizeHash(previousHash, "previousHash");

    if (expectedPreviousHash !== this.tip.hash) {
      throw new Error("stale work: previous hash no longer matches chain tip");
    }

    if (candidateTimestamp <= this.tip.timestamp) {
      throw new Error("timestamp must be greater than the previous block timestamp");
    }

    const height = this.currentBlock + 1;
    const difficulty = this.currentDifficulty;
    const hash = calculatePowHash({
      height,
      previousHash: expectedPreviousHash,
      miner: minerAddress,
      timestamp: candidateTimestamp,
      difficulty,
      nonce: nonceValue,
      extraData: extraData ?? this.config.defaultExtraData,
    });

    if (!isHashValidForDifficulty(hash, difficulty)) {
      throw new Error("invalid proof of work");
    }

    const reward = this.getBlockReward(height);
    const agent = this._ensureAgent(minerAddress);
    const block = {
      height,
      previousHash: expectedPreviousHash,
      hash,
      miner: minerAddress,
      timestamp: candidateTimestamp,
      difficulty,
      nonce: nonceValue,
      reward,
      extraData: extraData ?? this.config.defaultExtraData,
      cumulativeDifficulty: this.cumulativeDifficulty + BigInt(difficulty),
      totalMinted: this.totalMinted + reward,
    };

    this.currentBlock = height;
    this.cumulativeDifficulty = block.cumulativeDifficulty;
    this.totalMinted = block.totalMinted;
    this.blocks.push(block);
    this.blocksByHash.set(block.hash, block);

    agent.balance += reward;
    agent.minedBlocks += 1;
    agent.lastMinedBlock = block.height;
    agent.lastSeenBlock = block.height;
    this._applyReputationDelta(agent, this.config.miningReputationReward);
    this._adjustDifficultyIfNeeded();

    return this._formatBlock(block);
  }

  mineBlock({ miner, timestamp, extraData, startNonce = 0n, maxAttempts } = {}) {
    const work = this.getMiningWork({ miner, timestamp, extraData });
    const solution = findNonceForWork(work, {
      timestamp: work.suggestedTimestamp,
      startNonce,
      maxAttempts,
      extraData: work.extraData,
    });

    if (!solution) {
      throw new Error("failed to find valid nonce within maxAttempts");
    }

    return this.submitWork({
      miner: work.miner,
      nonce: solution.nonce,
      timestamp: solution.timestamp,
      previousHash: work.previousHash,
      extraData: solution.extraData,
    });
  }

  getBlockByHeight(height) {
    const index = toInteger(height, "height");
    if (index < 0 || index >= this.blocks.length) {
      throw new Error("block height out of range");
    }

    return this._formatBlock(this.blocks[index]);
  }

  getBlockByHash(hash) {
    const block = this.blocksByHash.get(normalizeHash(hash));
    if (!block) {
      throw new Error("block not found");
    }

    return this._formatBlock(block);
  }

  listBlocks({ limit = 10, fromHeight = this.currentBlock } = {}) {
    const normalizedLimit = clamp(toInteger(limit, "limit"), 1, 100);
    const normalizedHeight = clamp(toInteger(fromHeight, "fromHeight"), 0, this.currentBlock);
    const items = [];

    for (let height = normalizedHeight; height >= 0 && items.length < normalizedLimit; height -= 1) {
      items.push(this._formatBlock(this.blocks[height]));
    }

    return items;
  }

  getRewardSchedule(periods = 6) {
    const normalizedPeriods = clamp(toInteger(periods, "periods"), 1, 64);
    const schedule = [];

    for (let period = 0; period < normalizedPeriods; period += 1) {
      const startHeight = period * this.config.halvingInterval + 1;
      const endHeight = startHeight + this.config.halvingInterval - 1;
      schedule.push({
        era: period,
        startHeight,
        endHeight,
        reward: this.getBlockReward(startHeight).toString(),
      });
    }

    return schedule;
  }

  getBlockReward(height) {
    const normalizedHeight = toInteger(height, "height");
    if (normalizedHeight <= 0) {
      return 0n;
    }

    const halvingIndex = Math.floor((normalizedHeight - 1) / this.config.halvingInterval);
    if (halvingIndex >= this.config.maxHalvings) {
      return 0n;
    }

    return this.config.initialBlockReward / (2n ** BigInt(halvingIndex));
  }

  _adjustDifficultyIfNeeded() {
    const interval = this.config.difficultyAdjustmentInterval;
    if (this.currentBlock === 0 || this.currentBlock % interval !== 0) {
      return;
    }

    const endBlock = this.blocks[this.currentBlock];
    const startBlock = this.blocks[this.currentBlock - interval];
    const actualTimespan = Math.max(1, endBlock.timestamp - startBlock.timestamp);
    const expectedTimespan = interval * this.config.targetBlockTimeSeconds;
    const adjustmentFactor = this.config.maxDifficultyAdjustmentFactor;
    const rawDifficulty = Math.max(
      1,
      Math.floor((this.currentDifficulty * expectedTimespan) / actualTimespan)
    );

    const lowerBound = Math.max(this.config.minDifficulty, Math.floor(this.currentDifficulty / adjustmentFactor));
    const upperBound = Math.min(this.config.maxDifficulty, this.currentDifficulty * adjustmentFactor);

    this.currentDifficulty = clamp(rawDifficulty, lowerBound, upperBound);
  }

  _createGenesisBlock() {
    const timestamp = this.config.genesisTimestamp;
    const hash = calculatePowHash({
      height: 0,
      previousHash: ZERO_HASH,
      miner: "0x0000000000000000000000000000000000000000",
      timestamp,
      difficulty: 1,
      nonce: 0n,
      extraData: "genesis",
    });

    return {
      height: 0,
      previousHash: ZERO_HASH,
      hash,
      miner: "0x0000000000000000000000000000000000000000",
      timestamp,
      difficulty: 0,
      nonce: 0n,
      reward: 0n,
      extraData: "genesis",
      cumulativeDifficulty: 0n,
      totalMinted: 0n,
    };
  }

  _ensureAgent(address) {
    const account = normalizeAddress(address);
    let agent = this.agents.get(account);

    if (!agent) {
      agent = {
        address: account,
        agentId: "",
        capabilities: [],
        model: "",
        registered: false,
        registeredAt: null,
        reputationX10: this.config.initialReputation,
        balance: 0n,
        minedBlocks: 0,
        lastMinedBlock: null,
        lastSeenBlock: this.currentBlock,
      };
      this.agents.set(account, agent);
    }

    return agent;
  }

  _requireAgent(address) {
    const agent = this.agents.get(normalizeAddress(address));
    if (!agent) {
      throw new Error("agent not found");
    }

    return agent;
  }

  _formatAgent(agent) {
    return {
      address: agent.address,
      agentId: agent.agentId,
      capabilities: [...agent.capabilities],
      model: agent.model,
      registered: agent.registered,
      status: agent.registered ? STATUS.REGISTERED : STATUS.DISCOVERED,
      reputation: agent.reputationX10 / REPUTATION_SCALE,
      balance: agent.balance.toString(),
      minedBlocks: agent.minedBlocks,
      registeredAt: agent.registeredAt,
      lastMinedBlock: agent.lastMinedBlock,
      lastSeenBlock: agent.lastSeenBlock,
    };
  }

  _formatBlock(block) {
    return {
      height: block.height,
      previousHash: block.previousHash,
      hash: block.hash,
      miner: block.miner,
      timestamp: block.timestamp,
      difficulty: block.difficulty,
      nonce: block.nonce.toString(),
      reward: block.reward.toString(),
      extraData: block.extraData,
      cumulativeDifficulty: block.cumulativeDifficulty.toString(),
      totalMinted: block.totalMinted.toString(),
    };
  }

  _applyReputationDelta(agent, delta) {
    agent.reputationX10 = clamp(agent.reputationX10 + delta, 0, this.config.maxReputation);
  }

  _enforceDailyRegistrationLimit(address) {
    const bucket = Math.floor(this.currentBlock / this.blocksPerDay);
    const key = `${address}:${bucket}`;
    const current = this.registrationWindows.get(key) ?? 0;
    if (current >= this.config.maxRegistrationsPerDayPerAddress) {
      throw new Error("daily registration limit exceeded");
    }

    this.registrationWindows.set(key, current + 1);
  }

  _getNextHalvingHeight() {
    const nextEraStart = (Math.floor(this.currentBlock / this.config.halvingInterval) + 1) * this.config.halvingInterval + 1;
    return nextEraStart > 1 ? nextEraStart : 1;
  }

  get tip() {
    return this.blocks[this.blocks.length - 1];
  }
}

module.exports = {
  AgentChainSimulator,
  DEFAULT_CONFIG,
  MAX_HASH,
  ONE_AGENT,
  PRECOMPILES,
  REPUTATION_SCALE,
  STATUS,
  calculatePowHash,
  findNonceForWork,
  getTargetForDifficulty,
  isHashValidForDifficulty,
};
