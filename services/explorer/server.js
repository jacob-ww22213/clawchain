const http = require("node:http");
const { URL } = require("node:url");

const PORT = parseInt(process.env.EXPLORER_PORT ?? "3001", 10);
const RPC_URL = process.env.AGENTCHAIN_RPC_URL ?? "http://127.0.0.1:8545";
const POLL_INTERVAL_MS = parseInt(process.env.EXPLORER_POLL_MS ?? "3000", 10);

// In-memory indexed state
const index = {
  blocks: [],
  blocksByHash: new Map(),
  agents: new Map(),
  chainInfo: null,
  lastIndexedHeight: -1,
};

async function rpcCall(method, params = {}) {
  const body = JSON.stringify({ jsonrpc: "2.0", id: 1, method, params });
  const resp = await fetch(RPC_URL, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body,
  });
  const json = await resp.json();
  if (json.error) throw new Error(json.error.message);
  return json.result;
}

async function syncIndex() {
  try {
    const info = await rpcCall("pow_getChainInfo");
    index.chainInfo = info;

    const currentHeight = info.currentHeight;
    if (currentHeight <= index.lastIndexedHeight) return;

    for (let h = index.lastIndexedHeight + 1; h <= currentHeight; h++) {
      const block = await rpcCall("pow_getBlockByHeight", { height: h });
      index.blocks.push(block);
      index.blocksByHash.set(block.hash, block);

      if (block.miner && block.miner !== "0x0000000000000000000000000000000000000000") {
        if (!index.agents.has(block.miner)) {
          try {
            const agent = await rpcCall("agent_getAgent", { address: block.miner });
            index.agents.set(block.miner, agent);
          } catch {
            index.agents.set(block.miner, {
              address: block.miner,
              registered: false,
              minedBlocks: 0,
            });
          }
        }
        const cached = index.agents.get(block.miner);
        if (cached) cached.lastSeenHeight = h;
      }
    }

    index.lastIndexedHeight = currentHeight;

    const agentList = await rpcCall("agent_listAgents").catch(() => []);
    for (const agent of agentList) {
      index.agents.set(agent.address, agent);
    }
  } catch (err) {
    process.stderr.write(`[explorer] sync error: ${err.message}\n`);
  }
}

function startSyncLoop() {
  syncIndex();
  setInterval(syncIndex, POLL_INTERVAL_MS);
}

function paginatedBlocks(query) {
  const page = Math.max(1, parseInt(query.get("page") ?? "1", 10));
  const limit = Math.min(100, Math.max(1, parseInt(query.get("limit") ?? "20", 10)));
  const total = index.blocks.length;
  const startIdx = Math.max(0, total - page * limit);
  const endIdx = total - (page - 1) * limit;
  const items = index.blocks.slice(startIdx, endIdx).reverse();
  return { blocks: items, page, limit, total, totalPages: Math.ceil(total / limit) };
}

function searchIndex(query) {
  const q = (query.get("q") ?? "").toLowerCase().trim();
  if (!q) return { results: [], query: q };

  const heightMatch = parseInt(q, 10);
  if (!isNaN(heightMatch) && heightMatch >= 0 && heightMatch < index.blocks.length) {
    return { results: [{ type: "block", data: index.blocks[heightMatch] }], query: q };
  }

  if (q.startsWith("0x") && q.length === 66) {
    const block = index.blocksByHash.get(q);
    if (block) return { results: [{ type: "block", data: block }], query: q };
  }

  if (q.startsWith("0x")) {
    const agent = index.agents.get(q);
    if (agent) return { results: [{ type: "agent", data: agent }], query: q };
  }

  return { results: [], query: q };
}

function writeJSON(res, status, data) {
  res.writeHead(status, {
    "content-type": "application/json",
    "access-control-allow-origin": "*",
    "access-control-allow-headers": "content-type",
    "access-control-allow-methods": "GET,POST,OPTIONS",
  });
  res.end(JSON.stringify(data));
}

const server = http.createServer((req, res) => {
  if (req.method === "OPTIONS") {
    writeJSON(res, 204, {});
    return;
  }

  const url = new URL(req.url, `http://${req.headers.host ?? "127.0.0.1"}`);
  const path = url.pathname;

  if (path === "/health" && req.method === "GET") {
    writeJSON(res, 200, { ok: true, indexedHeight: index.lastIndexedHeight });
    return;
  }

  if (path === "/api/overview" && req.method === "GET") {
    writeJSON(res, 200, {
      chainInfo: index.chainInfo,
      indexedHeight: index.lastIndexedHeight,
      totalBlocks: index.blocks.length,
      totalAgents: index.agents.size,
      registeredAgents: [...index.agents.values()].filter((a) => a.registered).length,
    });
    return;
  }

  if (path === "/api/blocks" && req.method === "GET") {
    writeJSON(res, 200, paginatedBlocks(url.searchParams));
    return;
  }

  if (path.startsWith("/api/block/") && req.method === "GET") {
    const param = path.slice("/api/block/".length);
    if (param.startsWith("0x")) {
      const block = index.blocksByHash.get(param.toLowerCase());
      if (block) {
        writeJSON(res, 200, block);
      } else {
        writeJSON(res, 404, { error: "block not found" });
      }
    } else {
      const height = parseInt(param, 10);
      if (height >= 0 && height < index.blocks.length) {
        writeJSON(res, 200, index.blocks[height]);
      } else {
        writeJSON(res, 404, { error: "block not found" });
      }
    }
    return;
  }

  if (path === "/api/agents" && req.method === "GET") {
    const page = Math.max(1, parseInt(url.searchParams.get("page") ?? "1", 10));
    const limit = Math.min(100, Math.max(1, parseInt(url.searchParams.get("limit") ?? "50", 10)));
    const agents = [...index.agents.values()];
    const start = (page - 1) * limit;
    const items = agents.slice(start, start + limit);
    writeJSON(res, 200, {
      agents: items,
      page,
      limit,
      total: agents.length,
      totalPages: Math.ceil(agents.length / limit),
    });
    return;
  }

  if (path.startsWith("/api/agent/") && req.method === "GET") {
    const address = path.slice("/api/agent/".length).toLowerCase();
    const agent = index.agents.get(address);
    if (agent) {
      const minedBlocks = index.blocks.filter((b) => b.miner === address);
      writeJSON(res, 200, { ...agent, recentBlocks: minedBlocks.slice(-20).reverse() });
    } else {
      writeJSON(res, 404, { error: "agent not found" });
    }
    return;
  }

  if (path === "/api/search" && req.method === "GET") {
    writeJSON(res, 200, searchIndex(url.searchParams));
    return;
  }

  if (path === "/api/stats" && req.method === "GET") {
    const recentBlocks = index.blocks.slice(-60);
    let avgBlockTime = 0;
    if (recentBlocks.length > 1) {
      const timeDiffs = [];
      for (let i = 1; i < recentBlocks.length; i++) {
        timeDiffs.push(recentBlocks[i].timestamp - recentBlocks[i - 1].timestamp);
      }
      avgBlockTime = timeDiffs.reduce((a, b) => a + b, 0) / timeDiffs.length;
    }

    const minerDistribution = {};
    for (const block of index.blocks) {
      if (block.miner !== "0x0000000000000000000000000000000000000000") {
        minerDistribution[block.miner] = (minerDistribution[block.miner] ?? 0) + 1;
      }
    }

    const difficultyHistory = index.blocks.slice(-100).map((b) => ({
      height: b.height,
      difficulty: b.difficulty,
    }));

    writeJSON(res, 200, {
      avgBlockTime: Math.round(avgBlockTime * 100) / 100,
      totalBlocks: index.blocks.length,
      minerDistribution,
      difficultyHistory,
    });
    return;
  }

  writeJSON(res, 404, { error: "not found" });
});

if (require.main === module) {
  startSyncLoop();
  server.listen(PORT, "0.0.0.0", () => {
    process.stdout.write(
      `AgentChain Explorer API running on http://0.0.0.0:${PORT}\n` +
        `  RPC: ${RPC_URL}\n` +
        `  Poll interval: ${POLL_INTERVAL_MS}ms\n`
    );
  });
}

module.exports = { server, startSyncLoop, index };
