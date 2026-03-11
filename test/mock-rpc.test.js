const test = require("node:test");
const assert = require("node:assert/strict");

const { createMockRpcDispatcher } = require("../mock-rpc/server");
const { AgentChainClient } = require("../sdk/typescript");
const { findNonceForWork } = require("../src");

function createFetchStub(dispatch) {
  return async function fetchStub(_url, options = {}) {
    const requestPayload = JSON.parse(options.body ?? "{}");
    const responsePayload = await dispatch(requestPayload);
    return {
      ok: true,
      status: 200,
      async json() {
        return responsePayload;
      },
    };
  };
}

test("mock RPC exposes web3 metadata through the dispatcher", async () => {
  const dispatch = createMockRpcDispatcher();
  const client = new AgentChainClient({
    rpcUrl: "http://agentchain.local",
    fetchImpl: createFetchStub(dispatch),
  });

  assert.equal(await client.getClientVersion(), "agentchain/mock-rpc/0.1.0");
  assert.equal(await client.getChainId(), "0x7a69");
  assert.equal(await client.getBlockNumber(), "0x0");
});

test("TypeScript SDK drives PoW mining lifecycle through JSON-RPC", async () => {
  const dispatch = createMockRpcDispatcher({
    simulatorConfig: {
      initialDifficulty: 4,
      targetBlockTimeSeconds: 10,
      difficultyAdjustmentInterval: 2,
      halvingInterval: 2,
    },
  });
  const client = new AgentChainClient({
    rpcUrl: "http://agentchain.local",
    fetchImpl: createFetchStub(dispatch),
  });

  const agent = await client.registerAgent({
    address: "0xT1",
    agentId: "ts-miner",
    capabilities: ["pow-mining"],
    model: "claude-4",
  });
  assert.equal(agent.agentId, "ts-miner");

  const work = await client.getMiningWork("0xT1");
  const solution = findNonceForWork(work, { maxAttempts: 10_000 });
  assert.ok(solution);

  const block = await client.submitWork({
    miner: work.miner,
    nonce: solution.nonce,
    timestamp: solution.timestamp,
    previousHash: work.previousHash,
    extraData: solution.extraData,
  });

  const stats = await client.getMiningStats("0xT1");
  const info = await client.getChainInfo();
  const sameBlock = await client.getBlockByHeight(1);
  const rewardSchedule = await client.getRewardSchedule(3);

  assert.equal(block.height, 1);
  assert.equal(stats.minedBlocks, 1);
  assert.equal(stats.balance, "50000000000000000000");
  assert.equal(info.totalMinted, "50000000000000000000");
  assert.equal(sameBlock.hash, block.hash);
  assert.equal(rewardSchedule[1].reward, "25000000000000000000");
});
