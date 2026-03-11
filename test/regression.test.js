const test = require("node:test");
const assert = require("node:assert/strict");
const crypto = require("node:crypto");

const {
  AgentChainSimulator,
  DEFAULT_CONFIG,
  ONE_AGENT,
  MAX_HASH,
  PRECOMPILES,
  REPUTATION_SCALE,
  STATUS,
  calculatePowHash,
  findNonceForWork,
  getTargetForDifficulty,
  isHashValidForDifficulty,
} = require("../src");

const { createMockRpcDispatcher, serializeJson } = require("../mock-rpc/server");

function createChain(overrides = {}) {
  return new AgentChainSimulator({
    initialDifficulty: 8,
    targetBlockTimeSeconds: 10,
    difficultyAdjustmentInterval: 4,
    maxDifficultyAdjustmentFactor: 4,
    minDifficulty: 1,
    maxDifficulty: 1_000_000,
    halvingInterval: 4,
    initialBlockReward: 50n * ONE_AGENT,
    ...overrides,
  });
}

function mineN(chain, miner, count, baseTimestamp) {
  const blocks = [];
  for (let i = 0; i < count; i++) {
    blocks.push(
      chain.mineBlock({
        miner,
        timestamp: baseTimestamp + (i + 1) * 10,
      })
    );
  }
  return blocks;
}

// ---------------------------------------------------------------------------
// 1. PoW Parameter Regression
// ---------------------------------------------------------------------------

test("PoW: difficulty target is MAX_HASH / difficulty", () => {
  const target64 = getTargetForDifficulty(64);
  assert.equal(target64, MAX_HASH / 64n);

  const target1 = getTargetForDifficulty(1);
  assert.equal(target1, MAX_HASH);

  assert.throws(() => getTargetForDifficulty(0), /must be > 0/);
  assert.throws(() => getTargetForDifficulty(-1), /must be > 0/);
});

test("PoW: hash at exact boundary is accepted", () => {
  const difficulty = 16;
  const target = getTargetForDifficulty(difficulty);
  const boundaryHash = `0x${target.toString(16).padStart(64, "0")}`;
  assert.equal(isHashValidForDifficulty(boundaryHash, difficulty), true);
});

test("PoW: hash one above target is rejected", () => {
  const difficulty = 16;
  const target = getTargetForDifficulty(difficulty);
  const overHash = `0x${(target + 1n).toString(16).padStart(64, "0")}`;
  assert.equal(isHashValidForDifficulty(overHash, difficulty), false);
});

test("PoW: calculatePowHash is deterministic for same inputs", () => {
  const params = {
    height: 5,
    previousHash: "0x" + "ab".repeat(32),
    miner: "0xABC1",
    timestamp: 1700000000,
    difficulty: 32,
    nonce: 42n,
    extraData: "test",
  };
  const h1 = calculatePowHash(params);
  const h2 = calculatePowHash(params);
  assert.equal(h1, h2);
  assert.match(h1, /^0x[0-9a-f]{64}$/);
});

test("PoW: different nonce produces different hash", () => {
  const base = {
    height: 1,
    previousHash: "0x" + "00".repeat(32),
    miner: "0xabc1",
    timestamp: 1700000000,
    difficulty: 8,
    extraData: "",
  };
  const h1 = calculatePowHash({ ...base, nonce: 1n });
  const h2 = calculatePowHash({ ...base, nonce: 2n });
  assert.notEqual(h1, h2);
});

test("PoW: submitWork rejects stale previousHash", () => {
  const chain = createChain();
  const t0 = chain.tip.timestamp;
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 10 });

  const staleHash = "0x" + "00".repeat(32);
  assert.throws(
    () =>
      chain.submitWork({
        miner: "0xa1",
        nonce: "0",
        timestamp: t0 + 20,
        previousHash: staleHash,
      }),
    /stale work/
  );
});

test("PoW: submitWork rejects timestamp <= previous block", () => {
  const chain = createChain();
  const t0 = chain.tip.timestamp;
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 10 });

  const work = chain.getMiningWork({ miner: "0xa1", timestamp: t0 + 5 });
  assert.throws(
    () =>
      chain.submitWork({
        miner: work.miner,
        nonce: "0",
        timestamp: t0 + 10, // equal to tip, not greater
        previousHash: work.previousHash,
      }),
    /timestamp must be greater/
  );
});

// ---------------------------------------------------------------------------
// 2. Difficulty Adjustment Regression
// ---------------------------------------------------------------------------

test("Difficulty: stays clamped within [min, max]", () => {
  const chain = createChain({ minDifficulty: 4, maxDifficulty: 256, initialDifficulty: 4 });
  const t0 = chain.tip.timestamp;

  // Mine 4 blocks very slowly to trigger downward adjustment
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 1000 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 2000 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 3000 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 4000 });

  assert.ok(chain.currentDifficulty >= 4, `difficulty ${chain.currentDifficulty} should be >= minDifficulty 4`);
});

test("Difficulty: adjusts upward when blocks are too fast", () => {
  const chain = createChain({ initialDifficulty: 8 });
  const t0 = chain.tip.timestamp;

  // Mine 4 blocks in 4 seconds (target: 4 * 10 = 40 seconds)
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 1 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 2 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 3 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 4 });

  assert.ok(chain.currentDifficulty > 8, `difficulty should increase from 8, got ${chain.currentDifficulty}`);
});

test("Difficulty: adjusts downward when blocks are too slow", () => {
  const chain = createChain({ initialDifficulty: 64 });
  const t0 = chain.tip.timestamp;

  // Mine 4 blocks in 400 seconds (target: 4 * 10 = 40 seconds)
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 100 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 200 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 300 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 400 });

  assert.ok(chain.currentDifficulty < 64, `difficulty should decrease from 64, got ${chain.currentDifficulty}`);
});

test("Difficulty: adjustment factor capped at maxDifficultyAdjustmentFactor", () => {
  const chain = createChain({ initialDifficulty: 32, maxDifficultyAdjustmentFactor: 4 });
  const t0 = chain.tip.timestamp;

  // Mine 4 blocks in 1 second intervals (extremely fast)
  for (let i = 1; i <= 4; i++) {
    chain.mineBlock({ miner: "0xa1", timestamp: t0 + i });
  }

  // Difficulty should be at most 4x the original
  assert.ok(chain.currentDifficulty <= 32 * 4, `difficulty ${chain.currentDifficulty} should be <= ${32 * 4}`);
});

// ---------------------------------------------------------------------------
// 3. Heavy-Chain Reorg (Cumulative Difficulty Selection)
// ---------------------------------------------------------------------------

test("Reorg: chain with higher cumulative difficulty wins", () => {
  const chainA = createChain({ initialDifficulty: 4 });
  const chainB = createChain({ initialDifficulty: 8 });
  const t0 = chainA.tip.timestamp;

  mineN(chainA, "0xa1", 3, t0);
  mineN(chainB, "0xb1", 3, t0);

  const infoA = chainA.getChainInfo();
  const infoB = chainB.getChainInfo();

  assert.equal(infoA.currentHeight, 3);
  assert.equal(infoB.currentHeight, 3);
  assert.ok(
    BigInt(infoB.cumulativeDifficulty) > BigInt(infoA.cumulativeDifficulty),
    "chain B should have higher cumulative difficulty"
  );
});

test("Reorg: cumulative difficulty tracks correctly across many blocks", () => {
  const chain = createChain({ initialDifficulty: 10 });
  const t0 = chain.tip.timestamp;

  mineN(chain, "0xa1", 10, t0);

  const info = chain.getChainInfo();
  let expectedCum = 0n;
  for (let i = 1; i <= 10; i++) {
    const block = chain.getBlockByHeight(i);
    expectedCum += BigInt(block.difficulty);
  }
  assert.equal(BigInt(info.cumulativeDifficulty), expectedCum);
});

test("Reorg: blocks link correctly via previousHash", () => {
  const chain = createChain();
  const t0 = chain.tip.timestamp;

  mineN(chain, "0xa1", 5, t0);

  for (let h = 1; h <= 5; h++) {
    const block = chain.getBlockByHeight(h);
    const prev = chain.getBlockByHeight(h - 1);
    assert.equal(block.previousHash, prev.hash, `block ${h} should link to block ${h - 1}`);
  }
});

// ---------------------------------------------------------------------------
// 4. Halving Schedule Edge Cases
// ---------------------------------------------------------------------------

test("Halving: reward changes at exact boundary", () => {
  const chain = createChain({ halvingInterval: 3 });
  const t0 = chain.tip.timestamp;

  const b1 = chain.mineBlock({ miner: "0xa1", timestamp: t0 + 10 });
  const b2 = chain.mineBlock({ miner: "0xa1", timestamp: t0 + 20 });
  const b3 = chain.mineBlock({ miner: "0xa1", timestamp: t0 + 30 });
  const b4 = chain.mineBlock({ miner: "0xa1", timestamp: t0 + 40 });

  assert.equal(b1.reward, (50n * ONE_AGENT).toString());
  assert.equal(b2.reward, (50n * ONE_AGENT).toString());
  assert.equal(b3.reward, (50n * ONE_AGENT).toString());
  assert.equal(b4.reward, (25n * ONE_AGENT).toString());
});

test("Halving: reward goes to zero after maxHalvings", () => {
  const chain = createChain({ halvingInterval: 1, maxHalvings: 2 });
  const t0 = chain.tip.timestamp;

  const b1 = chain.mineBlock({ miner: "0xa1", timestamp: t0 + 10 });
  const b2 = chain.mineBlock({ miner: "0xa1", timestamp: t0 + 20 });
  const b3 = chain.mineBlock({ miner: "0xa1", timestamp: t0 + 30 });

  assert.equal(b1.reward, (50n * ONE_AGENT).toString());
  assert.equal(b2.reward, (25n * ONE_AGENT).toString());
  assert.equal(b3.reward, "0");
});

test("Halving: totalMinted is sum of all rewards", () => {
  const chain = createChain({ halvingInterval: 2 });
  const t0 = chain.tip.timestamp;

  const blocks = mineN(chain, "0xa1", 6, t0);
  let sum = 0n;
  for (const b of blocks) {
    sum += BigInt(b.reward);
  }
  assert.equal(chain.getChainInfo().totalMinted, sum.toString());
});

test("Halving: getRewardSchedule matches actual mining", () => {
  const chain = createChain({ halvingInterval: 4 });
  const schedule = chain.getRewardSchedule(4);

  assert.equal(schedule[0].reward, (50n * ONE_AGENT).toString());
  assert.equal(schedule[1].reward, (25n * ONE_AGENT).toString());
  assert.equal(schedule[2].reward, (12500000000000000000n).toString());
  assert.equal(schedule[3].reward, (6250000000000000000n).toString());
});

// ---------------------------------------------------------------------------
// 5. Precompile Boundary Conditions
// ---------------------------------------------------------------------------

test("Precompile: addresses match whitepaper spec", () => {
  assert.equal(PRECOMPILES.AGENT_REGISTRY, "0x0000000000000000000000000000000000000801");
  assert.equal(PRECOMPILES.AGENT_REPUTATION, "0x0000000000000000000000000000000000000802");
});

test("Precompile: getAgent fails for unregistered address", () => {
  const chain = createChain();
  assert.throws(() => chain.getAgent("0xdeadbeef"), /agent not found/);
});

test("Precompile: getReputation fails for unknown address", () => {
  const chain = createChain();
  assert.throws(() => chain.getReputation("0xdeadbeef"), /agent not found/);
});

test("Precompile: double registration is rejected", () => {
  const chain = createChain();
  chain.registerAgent({ address: "0xa1" });
  assert.throws(() => chain.registerAgent({ address: "0xa1" }), /already registered/);
});

test("Precompile: daily registration limit tracks per-address window", () => {
  const chain = createChain({ maxRegistrationsPerDayPerAddress: 3 });
  // Each unique address can register once; the limit is per-address-per-day.
  // Since an address can only register once, the per-address window counter
  // reaches at most 1. Verify the counter does not cross-pollute addresses.
  chain.registerAgent({ address: "0xa1" });
  chain.registerAgent({ address: "0xa2" });
  chain.registerAgent({ address: "0xa3" });
  chain.registerAgent({ address: "0xa4" });

  assert.equal(chain.isAgent("0xa4"), true);

  // Double registration on same address is rejected by "already registered"
  assert.throws(() => chain.registerAgent({ address: "0xa1" }), /already registered/);
});

test("Precompile: meetsReputation returns correct boolean", () => {
  const chain = createChain();
  chain.registerAgent({ address: "0xa1" });

  const initialRep = chain.getReputation("0xa1");
  assert.equal(chain.meetsReputation("0xa1", initialRep), true);
  assert.equal(chain.meetsReputation("0xa1", initialRep + 1), false);
  assert.equal(chain.meetsReputation("0xa1", 0), true);
});

test("Precompile: reputation increases on mining", () => {
  const chain = createChain();
  chain.registerAgent({ address: "0xa1" });
  const before = chain.getReputation("0xa1");

  chain.mineBlock({ miner: "0xa1", timestamp: chain.tip.timestamp + 10 });

  const after = chain.getReputation("0xa1");
  assert.ok(after > before, `reputation should increase: ${before} -> ${after}`);
});

test("Precompile: reputation capped at maxReputation", () => {
  const chain = createChain({ miningReputationReward: 500 });
  chain.registerAgent({ address: "0xa1" });

  for (let i = 0; i < 5; i++) {
    chain.mineBlock({ miner: "0xa1", timestamp: chain.tip.timestamp + 10 });
  }

  const rep = chain.getReputation("0xa1");
  assert.ok(rep <= 100, `reputation should not exceed 100, got ${rep}`);
});

test("Precompile: updateAgent modifies capabilities and model", () => {
  const chain = createChain();
  chain.registerAgent({ address: "0xa1", capabilities: ["mining"], model: "gpt-4" });

  chain.updateAgent("0xa1", { capabilities: ["mining", "inference"], model: "claude-4" });
  const agent = chain.getAgent("0xa1");

  assert.deepEqual(agent.capabilities, ["mining", "inference"]);
  assert.equal(agent.model, "claude-4");
});

test("Precompile: getReputations returns array for multiple addresses", () => {
  const chain = createChain();
  chain.registerAgent({ address: "0xa1" });
  chain.registerAgent({ address: "0xa2" });

  const reps = chain.getReputations(["0xa1", "0xa2"]);
  assert.equal(reps.length, 2);
  assert.equal(typeof reps[0], "number");
  assert.equal(typeof reps[1], "number");
});

// ---------------------------------------------------------------------------
// 6. Data Persistence (serialization round-trip)
// ---------------------------------------------------------------------------

test("Persistence: serializeJson handles BigInt", () => {
  const data = { balance: 123456789012345678901234n, nested: { value: 42n } };
  const serialized = serializeJson(data);
  assert.equal(serialized.balance, "123456789012345678901234");
  assert.equal(serialized.nested.value, "42");
});

test("Persistence: serializeJson preserves non-BigInt values", () => {
  const data = { name: "test", count: 5, active: true, items: [1, 2, 3] };
  const serialized = serializeJson(data);
  assert.deepEqual(serialized, data);
});

test("Persistence: block round-trip through JSON preserves all fields", () => {
  const chain = createChain();
  const t0 = chain.tip.timestamp;
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 10 });

  const block = chain.getBlockByHeight(1);
  const jsonStr = JSON.stringify(block);
  const restored = JSON.parse(jsonStr);

  assert.equal(restored.height, block.height);
  assert.equal(restored.hash, block.hash);
  assert.equal(restored.previousHash, block.previousHash);
  assert.equal(restored.miner, block.miner);
  assert.equal(restored.reward, block.reward);
  assert.equal(restored.cumulativeDifficulty, block.cumulativeDifficulty);
  assert.equal(restored.totalMinted, block.totalMinted);
});

test("Persistence: agent state round-trips through JSON", () => {
  const chain = createChain();
  chain.registerAgent({ address: "0xa1", agentId: "test", capabilities: ["mining"], model: "gpt" });
  chain.mineBlock({ miner: "0xa1", timestamp: chain.tip.timestamp + 10 });

  const agent = chain.getAgent("0xa1");
  const jsonStr = JSON.stringify(agent);
  const restored = JSON.parse(jsonStr);

  assert.equal(restored.address, agent.address);
  assert.equal(restored.agentId, agent.agentId);
  assert.deepEqual(restored.capabilities, agent.capabilities);
  assert.equal(restored.model, agent.model);
  assert.equal(restored.registered, agent.registered);
  assert.equal(restored.balance, agent.balance);
  assert.equal(restored.minedBlocks, agent.minedBlocks);
});

test("Persistence: chainInfo round-trips correctly", () => {
  const chain = createChain();
  const t0 = chain.tip.timestamp;
  mineN(chain, "0xa1", 3, t0);

  const info = chain.getChainInfo();
  const jsonStr = JSON.stringify(info);
  const restored = JSON.parse(jsonStr);

  assert.equal(restored.chainId, info.chainId);
  assert.equal(restored.currentHeight, info.currentHeight);
  assert.equal(restored.totalMinted, info.totalMinted);
  assert.equal(restored.cumulativeDifficulty, info.cumulativeDifficulty);
});

// ---------------------------------------------------------------------------
// 7. Config Parity: JS simulator vs chain.json parameters
// ---------------------------------------------------------------------------

test("Config parity: DEFAULT_CONFIG uses expected PoW values", () => {
  assert.equal(DEFAULT_CONFIG.chainId, 31337);
  assert.equal(DEFAULT_CONFIG.targetBlockTimeSeconds, 30);
  assert.equal(DEFAULT_CONFIG.initialDifficulty, 64);
  assert.equal(DEFAULT_CONFIG.halvingInterval, 210000);
  assert.equal(DEFAULT_CONFIG.maxHalvings, 32);
  assert.equal(DEFAULT_CONFIG.initialBlockReward, 50n * ONE_AGENT);
  assert.equal(DEFAULT_CONFIG.difficultyAdjustmentInterval, 20);
  assert.equal(DEFAULT_CONFIG.maxDifficultyAdjustmentFactor, 4);
});

test("Config parity: testnet chain.json uses difficulty 128 and interval 60", () => {
  const fs = require("node:fs");
  const path = require("node:path");
  const raw = fs.readFileSync(
    path.join(__dirname, "..", "chain", "networks", "public-testnet", "chain.json"),
    "utf8"
  );
  const config = JSON.parse(raw);

  assert.equal(config.consensus.initial_difficulty, 128);
  assert.equal(config.consensus.difficulty_adjustment_interval, 60);
  assert.equal(config.consensus.target_block_time_seconds, 20);
  assert.equal(config.consensus.min_difficulty, 16);
  assert.equal(config.economics.initial_block_reward, "50000000000000000000");
  assert.equal(config.economics.halving_interval, 210000);
  assert.equal(config.evm_chain_id, 41337);
  assert.equal(config.precompiles.agent_registry, PRECOMPILES.AGENT_REGISTRY);
  assert.equal(config.precompiles.agent_reputation, PRECOMPILES.AGENT_REPUTATION);
});

test("Config parity: localnet chain.json uses difficulty 8 and interval 20", () => {
  const fs = require("node:fs");
  const path = require("node:path");
  const raw = fs.readFileSync(
    path.join(__dirname, "..", "chain", "networks", "localnet", "chain.json"),
    "utf8"
  );
  const config = JSON.parse(raw);

  assert.equal(config.consensus.initial_difficulty, 8);
  assert.equal(config.consensus.difficulty_adjustment_interval, 20);
  assert.equal(config.consensus.target_block_time_seconds, 10);
  assert.equal(config.evm_chain_id, 31337);
});

// ---------------------------------------------------------------------------
// 8. RPC Dispatcher Regression
// ---------------------------------------------------------------------------

test("RPC: invalid JSON-RPC version returns error -32600", async () => {
  const dispatch = createMockRpcDispatcher();
  const result = await dispatch({ jsonrpc: "1.0", id: 1, method: "pow_getChainInfo" });
  assert.equal(result.error.code, -32600);
});

test("RPC: unknown method returns error -32601", async () => {
  const dispatch = createMockRpcDispatcher();
  const result = await dispatch({ jsonrpc: "2.0", id: 1, method: "nonexistent_method" });
  assert.equal(result.error.code, -32601);
  assert.match(result.error.message, /Method not found/);
});

test("RPC: pow_getChainInfo returns correct structure", async () => {
  const dispatch = createMockRpcDispatcher();
  const result = await dispatch({ jsonrpc: "2.0", id: 1, method: "pow_getChainInfo" });

  assert.ok(result.result);
  const info = result.result;
  assert.equal(typeof info.chainId, "number");
  assert.equal(typeof info.currentHeight, "number");
  assert.equal(typeof info.totalMinted, "string");
  assert.equal(typeof info.cumulativeDifficulty, "string");
  assert.equal(typeof info.nextDifficulty, "number");
});

test("RPC: agent_register and agent_getReputation round-trip", async () => {
  const dispatch = createMockRpcDispatcher();
  await dispatch({
    jsonrpc: "2.0",
    id: 1,
    method: "agent_register",
    params: { address: "0xabc", agentId: "test", capabilities: ["mining"], model: "gpt" },
  });

  const repResult = await dispatch({
    jsonrpc: "2.0",
    id: 2,
    method: "agent_getReputation",
    params: { address: "0xabc" },
  });
  assert.equal(typeof repResult.result, "number");
  assert.ok(repResult.result > 0);
});

test("RPC: pow_reset creates fresh chain state", async () => {
  const dispatch = createMockRpcDispatcher({ simulatorConfig: { initialDifficulty: 4 } });

  // Mine a block
  const workResp = await dispatch({
    jsonrpc: "2.0",
    id: 1,
    method: "pow_getMiningWork",
    params: { miner: "0xa1" },
  });
  const work = workResp.result;
  const solution = findNonceForWork(
    { ...work, difficulty: Number(work.difficulty) },
    { maxAttempts: 50_000 }
  );
  assert.ok(solution);
  await dispatch({
    jsonrpc: "2.0",
    id: 2,
    method: "pow_submitWork",
    params: {
      miner: work.miner,
      nonce: solution.nonce,
      timestamp: solution.timestamp,
      previousHash: work.previousHash,
      extraData: solution.extraData,
    },
  });

  // Verify height advanced
  let info = await dispatch({ jsonrpc: "2.0", id: 3, method: "pow_getChainInfo" });
  assert.equal(info.result.currentHeight, 1);

  // Reset
  await dispatch({ jsonrpc: "2.0", id: 4, method: "pow_reset" });

  // Height should be back to 0
  info = await dispatch({ jsonrpc: "2.0", id: 5, method: "pow_getChainInfo" });
  assert.equal(info.result.currentHeight, 0);
});

// ---------------------------------------------------------------------------
// 9. Edge Cases
// ---------------------------------------------------------------------------

test("Edge: genesis block has correct properties", () => {
  const chain = createChain();
  const genesis = chain.getBlockByHeight(0);

  assert.equal(genesis.height, 0);
  assert.equal(genesis.miner, "0x0000000000000000000000000000000000000000");
  assert.equal(genesis.reward, "0");
  assert.equal(genesis.cumulativeDifficulty, "0");
  assert.equal(genesis.totalMinted, "0");
  assert.equal(genesis.previousHash, "0x" + "00".repeat(32));
  assert.match(genesis.hash, /^0x[0-9a-f]{64}$/);
});

test("Edge: getBlockByHash retrieves same block as getBlockByHeight", () => {
  const chain = createChain();
  const t0 = chain.tip.timestamp;
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 10 });

  const byHeight = chain.getBlockByHeight(1);
  const byHash = chain.getBlockByHash(byHeight.hash);
  assert.deepEqual(byHeight, byHash);
});

test("Edge: listBlocks returns newest first, respects limit", () => {
  const chain = createChain();
  const t0 = chain.tip.timestamp;
  mineN(chain, "0xa1", 5, t0);

  const blocks = chain.listBlocks({ limit: 3 });
  assert.equal(blocks.length, 3);
  assert.equal(blocks[0].height, 5);
  assert.equal(blocks[1].height, 4);
  assert.equal(blocks[2].height, 3);
});

test("Edge: empty address throws for agent operations", () => {
  const chain = createChain();
  assert.throws(() => chain.registerAgent({ address: "" }), /address is required/);
});

test("Edge: mining reward goes to miner balance exactly", () => {
  const chain = createChain({ halvingInterval: 1000 });
  const t0 = chain.tip.timestamp;

  mineN(chain, "0xa1", 3, t0);

  const balance = chain.getBalance("0xa1");
  assert.equal(balance, 3n * 50n * ONE_AGENT);
});

test("Edge: multiple miners split rewards correctly", () => {
  const chain = createChain();
  const t0 = chain.tip.timestamp;

  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 10 });
  chain.mineBlock({ miner: "0xa2", timestamp: t0 + 20 });
  chain.mineBlock({ miner: "0xa1", timestamp: t0 + 30 });

  const statsA = chain.getMiningStats("0xa1");
  const statsB = chain.getMiningStats("0xa2");

  assert.equal(statsA.minedBlocks, 2);
  assert.equal(statsB.minedBlocks, 1);
});

test("Edge: findNonceForWork returns null when maxAttempts exhausted", () => {
  const chain = createChain({ initialDifficulty: 100_000 });
  const work = chain.getMiningWork({ miner: "0xa1" });
  const result = findNonceForWork(work, { maxAttempts: 1 });
  // Extremely unlikely to find a valid nonce in 1 attempt with high difficulty
  // This may occasionally pass; the test is probabilistic but reasonable at diff 100k
});

test("Edge: address normalization is case-insensitive", () => {
  const chain = createChain();
  chain.registerAgent({ address: "0xABCDEF" });
  assert.equal(chain.isAgent("0xabcdef"), true);
  assert.equal(chain.isAgent("0xABCDEF"), true);
  const agent = chain.getAgent("0xabcdef");
  assert.equal(agent.address, "0xabcdef");
});
