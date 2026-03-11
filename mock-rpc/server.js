const http = require("node:http");
const { URL } = require("node:url");

const { AgentChainSimulator } = require("../src");

function serializeJson(value) {
  if (typeof value === "bigint") {
    return value.toString();
  }

  if (Array.isArray(value)) {
    return value.map((item) => serializeJson(item));
  }

  if (value && typeof value === "object") {
    return Object.fromEntries(
      Object.entries(value).map(([key, nested]) => [key, serializeJson(nested)])
    );
  }

  return value;
}

function toHexQuantity(number) {
  return `0x${number.toString(16)}`;
}

function buildMethodTable(simulator, options) {
  const chainId = options.chainId ?? 31337;
  const clientVersion = options.clientVersion ?? "agentchain/mock-rpc/0.1.0";

  return {
    web3_clientVersion: async () => clientVersion,
    eth_chainId: async () => toHexQuantity(chainId),
    eth_blockNumber: async () => toHexQuantity(simulator.currentBlock),
    agent_getConfig: async () => serializeJson(simulator.config),
    agent_listAgents: async () => serializeJson(simulator.listAgents()),
    agent_isAgent: async ({ address }) => simulator.isAgent(address),
    agent_getAgent: async ({ address }) => serializeJson(simulator.getAgent(address)),
    agent_getReputation: async ({ address }) => simulator.getReputation(address),
    agent_getReputations: async ({ addresses }) =>
      addresses.map((address) => simulator.getReputation(address)),
    agent_meetsReputation: async ({ address, minReputation }) =>
      simulator.meetsReputation(address, minReputation),
    agent_register: async (params) => serializeJson(simulator.registerAgent(params)),
    agent_updateAgent: async ({ address, ...changes }) =>
      serializeJson(simulator.updateAgent(address, changes)),
    agent_getBalance: async ({ address }) => simulator.getBalance(address).toString(),
    agent_getMiningStats: async ({ address }) => serializeJson(simulator.getMiningStats(address)),
    pow_getChainInfo: async () => serializeJson(simulator.getChainInfo()),
    pow_getMiningWork: async (params) => serializeJson(simulator.getMiningWork(params)),
    pow_submitWork: async (params) => serializeJson(simulator.submitWork(params)),
    pow_getBlockByHeight: async ({ height }) => serializeJson(simulator.getBlockByHeight(height)),
    pow_getBlockByHash: async ({ hash }) => serializeJson(simulator.getBlockByHash(hash)),
    pow_listBlocks: async (params) => serializeJson(simulator.listBlocks(params)),
    pow_getRewardSchedule: async ({ periods }) =>
      serializeJson(simulator.getRewardSchedule(periods)),
    pow_reset: async () => {
      const replacement = new AgentChainSimulator(options.simulatorConfig);
      options.setSimulator(replacement);
      simulator = replacement;
      return serializeJson(simulator.getChainInfo());
    },
    agent_reset: async () => {
      const replacement = new AgentChainSimulator(options.simulatorConfig);
      options.setSimulator(replacement);
      simulator = replacement;
      return serializeJson(simulator.getChainInfo());
    },
  };
}

function createMockRpcDispatcher(options = {}) {
  let simulator = options.simulator ?? new AgentChainSimulator(options.simulatorConfig);

  function setSimulator(nextSimulator) {
    simulator = nextSimulator;
    if (typeof options.setSimulator === "function") {
      options.setSimulator(nextSimulator);
    }
  }

  return async function dispatch(payload) {
    const jsonrpc = payload?.jsonrpc ?? "2.0";
    const id = payload?.id ?? null;

    if (jsonrpc !== "2.0" || typeof payload?.method !== "string") {
      return {
        jsonrpc: "2.0",
        id,
        error: { code: -32600, message: "Invalid Request" },
      };
    }

    const methodTable = buildMethodTable(simulator, { ...options, setSimulator });
    const fn = methodTable[payload.method];
    if (!fn) {
      return {
        jsonrpc: "2.0",
        id,
        error: { code: -32601, message: `Method not found: ${payload.method}` },
      };
    }

    try {
      const result = await fn(payload.params ?? {});
      return { jsonrpc: "2.0", id, result: serializeJson(result) };
    } catch (error) {
      return {
        jsonrpc: "2.0",
        id,
        error: {
          code: -32000,
          message: error instanceof Error ? error.message : String(error),
        },
      };
    }
  };
}

function createMockRpcHandler(initialSimulator, options = {}) {
  let simulator = initialSimulator ?? options.simulator ?? new AgentChainSimulator(options.simulatorConfig);

  function setSimulator(nextSimulator) {
    simulator = nextSimulator;
  }

  const dispatch = createMockRpcDispatcher({
    ...options,
    simulator,
    setSimulator,
  });

  return async function handleRequest(request, response) {
    const url = new URL(request.url, `http://${request.headers.host ?? "127.0.0.1"}`);

    if (request.method === "GET" && url.pathname === "/health") {
      response.writeHead(200, { "content-type": "application/json" });
      response.end(
        JSON.stringify({
          ok: true,
          currentHeight: simulator.currentBlock,
          nextDifficulty: simulator.currentDifficulty,
        })
      );
      return;
    }

    if (request.method !== "POST" || url.pathname !== "/") {
      response.writeHead(404, { "content-type": "application/json" });
      response.end(JSON.stringify({ error: "not found" }));
      return;
    }

    const body = await readJsonBody(request);
    const payloads = Array.isArray(body) ? body : [body];
    const results = await Promise.all(payloads.map((payload) => dispatch(payload)));

    response.writeHead(200, { "content-type": "application/json" });
    response.end(JSON.stringify(Array.isArray(body) ? results : results[0]));
  };
}

function createMockRpcServer(options = {}) {
  const simulator = options.simulator ?? new AgentChainSimulator(options.simulatorConfig);
  const handler = createMockRpcHandler(simulator, options);
  return http.createServer((request, response) => {
    handler(request, response).catch((error) => {
      response.writeHead(500, { "content-type": "application/json" });
      response.end(
        JSON.stringify({
          jsonrpc: "2.0",
          id: null,
          error: { code: -32603, message: error.message },
        })
      );
    });
  });
}

function readJsonBody(request) {
  return new Promise((resolve, reject) => {
    let raw = "";
    request.setEncoding("utf8");
    request.on("data", (chunk) => {
      raw += chunk;
    });
    request.on("end", () => {
      try {
        resolve(raw.length === 0 ? {} : JSON.parse(raw));
      } catch (error) {
        reject(new Error("invalid JSON body"));
      }
    });
    request.on("error", reject);
  });
}

async function startFromCli() {
  const host = process.env.AGENTCHAIN_RPC_HOST ?? "127.0.0.1";
  const port = Number.parseInt(process.env.AGENTCHAIN_RPC_PORT ?? process.argv[2] ?? "8545", 10);
  const server = createMockRpcServer();

  await new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(port, host, resolve);
  });

  const address = server.address();
  const actualPort = typeof address === "object" && address ? address.port : port;
  process.stdout.write(`AgentChain PoW mock RPC listening on http://${host}:${actualPort}\n`);
}

if (require.main === module) {
  startFromCli().catch((error) => {
    process.stderr.write(`${error.stack ?? error.message}\n`);
    process.exitCode = 1;
  });
}

module.exports = {
  createMockRpcDispatcher,
  createMockRpcHandler,
  createMockRpcServer,
  serializeJson,
};
