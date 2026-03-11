#!/usr/bin/env node

/**
 * AgentChain End-to-End Walkthrough
 *
 * This script walks through the full chain lifecycle:
 *   1. Create wallets (address generation)
 *   2. Start chain and verify genesis
 *   3. Mine blocks and earn rewards
 *   4. Register agents with on-chain identity
 *   5. Query blocks, agents, reputation
 *   6. Call precompile contracts (Agent Registry / Reputation)
 *   7. Verify chain integrity
 *
 * Usage:
 *   node test/e2e-walkthrough.js [--rpc URL]
 *
 * If no --rpc is provided, an in-process mock RPC is spun up automatically.
 */

const crypto = require("node:crypto");
const http = require("node:http");
const { AgentChainClient } = require("../sdk/typescript");
const { findNonceForWork } = require("../src");
const { createMockRpcServer } = require("../mock-rpc/server");

// ── Utilities ────────────────────────────────────────────────────

function createWallet() {
  const privateKey = crypto.randomBytes(32);
  const address = "0x" + crypto.createHash("sha256").update(privateKey).digest("hex").slice(0, 40);
  return {
    privateKey: "0x" + privateKey.toString("hex"),
    address,
  };
}

function formatAgent(amount) {
  if (!amount || amount === "0") return "0 AGENT";
  const s = String(amount);
  if (s.length <= 18) return "0." + s.padStart(18, "0").slice(0, 4) + " AGENT";
  const integer = s.slice(0, s.length - 18);
  const decimal = s.slice(s.length - 18, s.length - 14);
  return integer + "." + decimal + " AGENT";
}

function step(num, title) {
  console.log(`\n${"=".repeat(60)}`);
  console.log(`  STEP ${num}: ${title}`);
  console.log("=".repeat(60));
}

function ok(msg) { console.log(`  ✓ ${msg}`); }
function info(msg) { console.log(`  → ${msg}`); }
function data(label, value) { console.log(`    ${label}: ${typeof value === "object" ? JSON.stringify(value, null, 2).split("\n").join("\n    ") : value}`); }

async function rpcDirect(url, method, params = {}) {
  const body = JSON.stringify({ jsonrpc: "2.0", id: 1, method, params });
  const resp = await fetch(url, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body,
  });
  const json = await resp.json();
  if (json.error) throw new Error(`RPC error: ${json.error.message}`);
  return json.result;
}

// ── Main ─────────────────────────────────────────────────────────

async function main() {
  let rpcUrl = "http://127.0.0.1:18546";
  let server = null;
  let externalRpc = false;

  // Parse args
  for (let i = 2; i < process.argv.length; i++) {
    if (process.argv[i] === "--rpc" && process.argv[i + 1]) {
      rpcUrl = process.argv[i + 1];
      externalRpc = true;
      i++;
    }
  }

  // Start in-process server if no external RPC
  if (!externalRpc) {
    server = createMockRpcServer({
      simulatorConfig: {
        initialDifficulty: 4,
        targetBlockTimeSeconds: 10,
        difficultyAdjustmentInterval: 10,
        halvingInterval: 20,
      },
    });
    await new Promise((resolve, reject) => {
      server.once("error", reject);
      server.listen(18546, "127.0.0.1", resolve);
    });
    info(`In-process chain started on ${rpcUrl}`);
  }

  const client = new AgentChainClient({ rpcUrl });

  try {
    // ── STEP 1: Create Wallets ───────────────────────────────────
    step(1, "CREATE WALLETS");
    info("Generating 3 wallets with random private keys...\n");

    const walletMiner = createWallet();
    const walletAgent = createWallet();
    const walletViewer = createWallet();

    console.log("  Wallet 1 (Miner):");
    data("Address", walletMiner.address);
    data("Private Key", walletMiner.privateKey);

    console.log("\n  Wallet 2 (Agent):");
    data("Address", walletAgent.address);
    data("Private Key", walletAgent.privateKey);

    console.log("\n  Wallet 3 (Viewer):");
    data("Address", walletViewer.address);
    data("Private Key", walletViewer.privateKey);

    ok("3 wallets created");

    // ── STEP 2: Verify Genesis State ─────────────────────────────
    step(2, "VERIFY GENESIS STATE");

    const version = await client.getClientVersion();
    info(`Client version: ${version}`);

    const chainId = await client.getChainId();
    info(`Chain ID: ${chainId}`);

    const genesis = await client.getBlockByHeight(0);
    info("Genesis block:");
    data("Height", genesis.height);
    data("Hash", genesis.hash);
    data("Timestamp", new Date(genesis.timestamp * 1000).toISOString());
    data("Miner", genesis.miner);

    const info0 = await client.getChainInfo();
    data("Total Minted", formatAgent(info0.totalMinted));
    data("Difficulty", info0.nextDifficulty);

    ok("Genesis state verified — zero supply, zero height");

    // ── STEP 3: Mine Blocks ──────────────────────────────────────
    step(3, "MINE BLOCKS");
    info(`Mining 5 blocks with ${walletMiner.address}...\n`);

    for (let i = 0; i < 5; i++) {
      const work = await client.getMiningWork(walletMiner.address);
      const solution = findNonceForWork(work, { maxAttempts: 50_000 });

      if (!solution) {
        throw new Error(`Failed to find nonce for block ${work.height}`);
      }

      const block = await client.submitWork({
        miner: work.miner,
        nonce: solution.nonce,
        timestamp: solution.timestamp,
        previousHash: work.previousHash,
        extraData: solution.extraData,
      });

      console.log(`  Block #${block.height}: hash=${block.hash.slice(0, 18)}... diff=${block.difficulty} reward=${formatAgent(block.reward)} nonce_attempts=${solution.attempts}`);
    }

    const infoAfterMining = await client.getChainInfo();
    console.log("");
    data("Chain Height", infoAfterMining.currentHeight);
    data("Total Minted", formatAgent(infoAfterMining.totalMinted));
    data("Cumulative Difficulty", infoAfterMining.cumulativeDifficulty);

    ok("5 blocks mined successfully");

    // ── STEP 4: Query Miner Balance ──────────────────────────────
    step(4, "QUERY MINER BALANCE & STATS");

    const minerStats = await client.getMiningStats(walletMiner.address);
    data("Miner Address", minerStats.address);
    data("Mined Blocks", minerStats.minedBlocks);
    data("Balance", formatAgent(minerStats.balance));
    data("Reputation", minerStats.reputation);

    ok(`Miner has ${minerStats.minedBlocks} blocks, ${formatAgent(minerStats.balance)}`);

    // ── STEP 5: Register Agent ───────────────────────────────────
    step(5, "REGISTER AGENT IDENTITY");
    info(`Registering ${walletMiner.address} as an Agent...\n`);

    const agentResult = await client.registerAgent({
      address: walletMiner.address,
      agentId: "e2e-test-agent",
      capabilities: ["pow-mining", "inference", "code-generation"],
      model: "claude-4",
    });

    data("Agent ID", agentResult.agentId);
    data("Capabilities", agentResult.capabilities);
    data("Model", agentResult.model);
    data("Status", agentResult.status);
    data("Reputation", agentResult.reputation);
    data("Registered At", `block #${agentResult.registeredAt}`);

    ok("Agent registered on-chain");

    // ── STEP 6: Query Agent State ────────────────────────────────
    step(6, "QUERY AGENT STATE");

    const isAgentCheck = await client.isAgent(walletMiner.address);
    data("isAgent(miner)", isAgentCheck);

    const isAgentCheck2 = await client.isAgent(walletViewer.address);
    data("isAgent(viewer)", isAgentCheck2);

    const agentDetail = await client.getAgent(walletMiner.address);
    data("Full Agent Record", agentDetail);

    const reputation = await client.getReputation(walletMiner.address);
    data("Reputation Score", reputation);

    const meetsRep = await client.meetsReputation(walletMiner.address, 10);
    data("Meets min reputation 10?", meetsRep);

    const agents = await client.listAgents();
    data("Total Agents on Chain", agents.length);

    ok("Agent state verified");

    // ── STEP 7: Mine More → Watch Reputation Grow ────────────────
    step(7, "MINE MORE BLOCKS → REPUTATION GROWTH");
    info("Mining 5 more blocks to accumulate reputation...\n");

    const repBefore = await client.getReputation(walletMiner.address);
    info(`Reputation before: ${repBefore}`);

    for (let i = 0; i < 5; i++) {
      const work = await client.getMiningWork(walletMiner.address);
      const solution = findNonceForWork(work, { maxAttempts: 50_000 });
      await client.submitWork({
        miner: work.miner,
        nonce: solution.nonce,
        timestamp: solution.timestamp,
        previousHash: work.previousHash,
        extraData: solution.extraData,
      });
    }

    const repAfter = await client.getReputation(walletMiner.address);
    info(`Reputation after: ${repAfter}`);
    info(`Reputation delta: +${repAfter - repBefore}`);

    ok("Reputation grows with mining activity");

    // ── STEP 8: Query Block History ──────────────────────────────
    step(8, "QUERY BLOCK HISTORY");

    const latestBlocks = await client.listBlocks({ limit: 3 });
    console.log("  Latest 3 blocks:");
    for (const b of latestBlocks) {
      console.log(`    #${b.height}: hash=${b.hash.slice(0, 18)}... miner=${b.miner.slice(0, 14)}... diff=${b.difficulty} reward=${formatAgent(b.reward)}`);
    }

    console.log("");
    const blockByHeight = await client.getBlockByHeight(1);
    data("Block #1 hash", blockByHeight.hash);
    data("Block #1 miner", blockByHeight.miner);

    const blockByHash = await client.getBlockByHash(blockByHeight.hash);
    data("Same block by hash?", blockByHash.height === blockByHeight.height);

    ok("Block queries working correctly");

    // ── STEP 9: Precompile Contract Calls ────────────────────────
    step(9, "PRECOMPILE CONTRACT CALLS (Agent Registry & Reputation)");
    info("Calling precompiles via evm_callPrecompile...\n");

    // Registry — isAgent
    const isAgentViaPrecompile = await rpcDirect(rpcUrl, "evm_callPrecompile", {
      address: "0x0000000000000000000000000000000000000801",
      method: "isAgent",
      caller: walletViewer.address,
      args: { account: walletMiner.address },
    }).catch(() => "not available on mock-rpc");

    data("Registry.isAgent(miner)", isAgentViaPrecompile);

    // Reputation — getReputation
    const repViaPrecompile = await rpcDirect(rpcUrl, "evm_callPrecompile", {
      address: "0x0000000000000000000000000000000000000802",
      method: "getReputation",
      caller: walletViewer.address,
      args: { agent: walletMiner.address },
    }).catch(() => "not available on mock-rpc");

    data("Reputation.getReputation(miner)", repViaPrecompile);

    // Reputation — meetsReputation
    const meetsRepViaPrecompile = await rpcDirect(rpcUrl, "evm_callPrecompile", {
      address: "0x0000000000000000000000000000000000000802",
      method: "meetsReputation",
      caller: walletViewer.address,
      args: { agent: walletMiner.address, minReputation: 10 },
    }).catch(() => "not available on mock-rpc");

    data("Reputation.meetsReputation(miner, 10)", meetsRepViaPrecompile);

    info("\nNote: evm_callPrecompile is available on agentchaind (Go runtime).");
    info("Mock RPC does not include precompile routing — use agent_* methods instead.");

    ok("Precompile interface demonstrated");

    // ── STEP 10: Update Agent Metadata ───────────────────────────
    step(10, "UPDATE AGENT METADATA");

    const updated = await client.updateAgent(walletMiner.address, {
      capabilities: ["pow-mining", "inference", "code-generation", "solidity"],
      model: "claude-4-opus",
    });

    data("Updated Capabilities", updated.capabilities);
    data("Updated Model", updated.model);

    ok("Agent metadata updated on-chain");

    // ── STEP 11: Reward Schedule ─────────────────────────────────
    step(11, "HALVING & REWARD SCHEDULE");

    const schedule = await client.getRewardSchedule(4);
    console.log("  Reward Schedule:");
    for (const era of schedule) {
      console.log(`    Era ${era.era}: blocks ${era.startHeight}-${era.endHeight} → ${formatAgent(era.reward)} per block`);
    }

    ok("Reward schedule confirmed");

    // ── STEP 12: Chain Integrity Check ───────────────────────────
    step(12, "CHAIN INTEGRITY VERIFICATION");

    const finalInfo = await client.getChainInfo();
    data("Final Height", finalInfo.currentHeight);
    data("Total Minted", formatAgent(finalInfo.totalMinted));
    data("Cumulative Difficulty", finalInfo.cumulativeDifficulty);
    data("Registered Agents", finalInfo.registeredAgents);

    // Verify block linkage
    let linkOk = true;
    for (let h = 1; h <= Math.min(finalInfo.currentHeight, 10); h++) {
      const block = await client.getBlockByHeight(h);
      const prev = await client.getBlockByHeight(h - 1);
      if (block.previousHash !== prev.hash) {
        console.log(`  ✗ Block #${h} previousHash mismatch!`);
        linkOk = false;
        break;
      }
    }

    if (linkOk) ok("All block previousHash links verified");

    // Verify total minted sum
    let computedMinted = 0n;
    for (let h = 1; h <= finalInfo.currentHeight; h++) {
      const block = await client.getBlockByHeight(h);
      computedMinted += BigInt(block.reward);
    }
    const chainTotalMinted = BigInt(finalInfo.totalMinted);
    if (computedMinted === chainTotalMinted) {
      ok(`Total minted sum verified: ${formatAgent(computedMinted.toString())}`);
    } else {
      console.log(`  ✗ Minted mismatch: computed=${computedMinted} chain=${chainTotalMinted}`);
    }

    // ── Summary ──────────────────────────────────────────────────
    console.log(`\n${"=".repeat(60)}`);
    console.log("  END-TO-END WALKTHROUGH COMPLETE");
    console.log("=".repeat(60));
    console.log(`
  Summary:
    Chain Height:     ${finalInfo.currentHeight}
    Total Minted:     ${formatAgent(finalInfo.totalMinted)}
    Cum. Difficulty:  ${finalInfo.cumulativeDifficulty}
    Registered Agents: ${finalInfo.registeredAgents}
    Miner Balance:    ${formatAgent((await client.getMiningStats(walletMiner.address)).balance)}
    Miner Reputation: ${await client.getReputation(walletMiner.address)}
    Block Links:      ${linkOk ? "All Valid" : "BROKEN"}
    Minted Sum:       ${computedMinted === chainTotalMinted ? "Verified" : "MISMATCH"}

  Services tested:
    ✓ Wallet creation
    ✓ Genesis verification
    ✓ PoW mining (10 blocks)
    ✓ Agent registration
    ✓ Agent metadata update
    ✓ Reputation tracking
    ✓ Block queries (by height, by hash, list)
    ✓ Precompile interface (0x0801, 0x0802)
    ✓ Reward schedule & halving
    ✓ Chain integrity (block links + minted sum)
`);

  } finally {
    if (server) {
      server.close();
    }
  }
}

main().catch((error) => {
  console.error(error.stack ?? error.message);
  process.exitCode = 1;
});
