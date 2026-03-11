#!/usr/bin/env node

const { AgentChainClient } = require("../sdk/typescript");
const { findNonceForWork } = require("../src");

function parseArgs(argv) {
  const args = {
    rpc: process.env.AGENTCHAIN_RPC_URL ?? "http://127.0.0.1:8545",
    miner: process.env.AGENTCHAIN_MINER_ADDRESS ?? "",
    blocks: 1,
    maxAttempts: 250_000,
    extraData: "agentchain-local-miner",
  };

  for (let index = 2; index < argv.length; index += 1) {
    const current = argv[index];
    const next = argv[index + 1];

    if (current === "--rpc" && next) {
      args.rpc = next;
      index += 1;
      continue;
    }

    if (current === "--miner" && next) {
      args.miner = next;
      index += 1;
      continue;
    }

    if (current === "--blocks" && next) {
      args.blocks = Number.parseInt(next, 10);
      index += 1;
      continue;
    }

    if (current === "--max-attempts" && next) {
      args.maxAttempts = Number.parseInt(next, 10);
      index += 1;
      continue;
    }

    if (current === "--extra-data" && next) {
      args.extraData = next;
      index += 1;
      continue;
    }
  }

  if (!args.miner) {
    throw new Error("miner address is required via --miner or AGENTCHAIN_MINER_ADDRESS");
  }

  if (!Number.isInteger(args.blocks) || args.blocks <= 0) {
    throw new Error("--blocks must be a positive integer");
  }

  if (!Number.isInteger(args.maxAttempts) || args.maxAttempts <= 0) {
    throw new Error("--max-attempts must be a positive integer");
  }

  return args;
}

async function mineOnce(client, miner, maxAttempts, extraData) {
  const work = await client.getMiningWork(miner, { extraData });
  const startedAt = Date.now();
  const solution = findNonceForWork(work, {
    maxAttempts,
    extraData: work.extraData,
  });

  if (!solution) {
    throw new Error(`unable to solve block ${work.height} within ${maxAttempts} attempts`);
  }

  const block = await client.submitWork({
    miner: work.miner,
    nonce: solution.nonce,
    timestamp: solution.timestamp,
    previousHash: work.previousHash,
    extraData: solution.extraData,
  });

  const durationMs = Date.now() - startedAt;
  process.stdout.write(
    [
      `mined height=${block.height}`,
      `hash=${block.hash}`,
      `difficulty=${block.difficulty}`,
      `reward=${block.reward}`,
      `attempts=${solution.attempts}`,
      `elapsed_ms=${durationMs}`,
    ].join(" ") + "\n"
  );

  return block;
}

async function main() {
  const args = parseArgs(process.argv);
  const client = new AgentChainClient({ rpcUrl: args.rpc });

  for (let mined = 0; mined < args.blocks; mined += 1) {
    await mineOnce(client, args.miner, args.maxAttempts, args.extraData);
  }

  const info = await client.getChainInfo();
  process.stdout.write(
    `chain height=${info.currentHeight} totalMinted=${info.totalMinted} cumulativeDifficulty=${info.cumulativeDifficulty}\n`
  );
}

main().catch((error) => {
  process.stderr.write(`${error.stack ?? error.message}\n`);
  process.exitCode = 1;
});
