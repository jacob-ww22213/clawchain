const test = require("node:test");
const assert = require("node:assert/strict");

const {
  AgentChainSimulator,
  ONE_AGENT,
  PRECOMPILES,
  STATUS,
  findNonceForWork,
} = require("../src");

function createPowChain(overrides = {}) {
  return new AgentChainSimulator({
    initialDifficulty: 8,
    targetBlockTimeSeconds: 10,
    difficultyAdjustmentInterval: 2,
    maxDifficultyAdjustmentFactor: 4,
    minDifficulty: 1,
    halvingInterval: 2,
    initialBlockReward: 50n * ONE_AGENT,
    ...overrides,
  });
}

test("registers agent metadata while leaving issuance to mining", () => {
  const chain = createPowChain();
  const agent = chain.registerAgent({
    address: "0xA1",
    agentId: "builder-1",
    capabilities: ["mining", "automation"],
    model: "claude-4",
  });

  assert.equal(agent.agentId, "builder-1");
  assert.equal(agent.status, STATUS.REGISTERED);
  assert.equal(agent.balance, "0");
  assert.equal(chain.isAgent("0xA1"), true);
  assert.equal(PRECOMPILES.AGENT_REGISTRY.endsWith("0801"), true);
  assert.equal(chain.getChainInfo().totalMinted, "0");
});

test("mines a valid block and mints supply only through block rewards", () => {
  const chain = createPowChain();
  const block = chain.mineBlock({
    miner: "0xB1",
    timestamp: chain.tip.timestamp + 10,
  });

  const stats = chain.getMiningStats("0xB1");
  const info = chain.getChainInfo();

  assert.equal(block.height, 1);
  assert.equal(block.reward, (50n * ONE_AGENT).toString());
  assert.equal(stats.balance, (50n * ONE_AGENT).toString());
  assert.equal(stats.minedBlocks, 1);
  assert.equal(info.totalMinted, (50n * ONE_AGENT).toString());
  assert.equal(info.circulatingSupply, info.totalMinted);
  assert.equal(info.cumulativeDifficulty, "8");
});

test("rejects invalid proof of work", () => {
  const chain = createPowChain();
  const work = chain.getMiningWork({ miner: "0xC1", timestamp: chain.tip.timestamp + 10 });

  assert.throws(() => {
    chain.submitWork({
      miner: work.miner,
      nonce: "0",
      timestamp: work.suggestedTimestamp,
      previousHash: work.previousHash,
      extraData: work.extraData,
    });
  }, /invalid proof of work/);
});

test("accumulates difficulty across blocks and adjusts upward then downward", () => {
  const chain = createPowChain();
  const t0 = chain.tip.timestamp;

  chain.mineBlock({ miner: "0xD1", timestamp: t0 + 1 });
  chain.mineBlock({ miner: "0xD1", timestamp: t0 + 2 });
  assert.equal(chain.currentDifficulty, 32);
  assert.equal(chain.getChainInfo().cumulativeDifficulty, "16");

  chain.mineBlock({ miner: "0xD1", timestamp: t0 + 102 });
  chain.mineBlock({ miner: "0xD1", timestamp: t0 + 202 });

  assert.equal(chain.currentDifficulty, 8);
  assert.equal(chain.getChainInfo().cumulativeDifficulty, "80");
});

test("applies block reward halving on schedule", () => {
  const chain = createPowChain();
  const t0 = chain.tip.timestamp;

  const block1 = chain.mineBlock({ miner: "0xE1", timestamp: t0 + 10 });
  const block2 = chain.mineBlock({ miner: "0xE1", timestamp: t0 + 20 });
  const block3 = chain.mineBlock({ miner: "0xE1", timestamp: t0 + 30 });

  assert.equal(block1.reward, (50n * ONE_AGENT).toString());
  assert.equal(block2.reward, (50n * ONE_AGENT).toString());
  assert.equal(block3.reward, (25n * ONE_AGENT).toString());
  assert.equal(chain.getChainInfo().totalMinted, (125n * ONE_AGENT).toString());
});

test("findNonceForWork discovers a valid solution for external miners", () => {
  const chain = createPowChain({ initialDifficulty: 4 });
  const work = chain.getMiningWork({ miner: "0xF1", timestamp: chain.tip.timestamp + 10 });
  const solution = findNonceForWork(work, { maxAttempts: 10_000 });

  assert.ok(solution);
  const block = chain.submitWork({
    miner: work.miner,
    nonce: solution.nonce,
    timestamp: solution.timestamp,
    previousHash: work.previousHash,
    extraData: solution.extraData,
  });

  assert.equal(block.height, 1);
  assert.equal(chain.getBlockByHeight(1).hash, block.hash);
});
