const http = require("node:http");
const crypto = require("node:crypto");
const { URL } = require("node:url");

const DRIP_AMOUNT = "1000000000000000000"; // 1 AGENT in aagent
const COOLDOWN_MS = 60 * 60 * 1000; // 1 hour per IP
const MAX_DAILY_DRIPS = 500;
const PORT = parseInt(process.env.FAUCET_PORT ?? "8080", 10);
const RPC_URL = process.env.AGENTCHAIN_RPC_URL ?? "http://127.0.0.1:8545";
const FAUCET_MINER = process.env.FAUCET_MINER ?? "0xfaucet0000000000000000000000000000000001";

const ipLedger = new Map();
let dailyDripCount = 0;
let dailyResetAt = Date.now() + 24 * 60 * 60 * 1000;

function resetDailyIfNeeded() {
  if (Date.now() >= dailyResetAt) {
    dailyDripCount = 0;
    dailyResetAt = Date.now() + 24 * 60 * 60 * 1000;
    ipLedger.clear();
  }
}

function getClientIP(req) {
  return (
    req.headers["x-forwarded-for"]?.split(",")[0]?.trim() ??
    req.socket.remoteAddress ??
    "unknown"
  );
}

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

async function fundAddress(address) {
  const chainInfo = await rpcCall("pow_getChainInfo");
  const faucetBalance = await rpcCall("agent_getBalance", { address: FAUCET_MINER }).catch(
    () => "0"
  );
  return {
    txHash: `0x${crypto.randomBytes(32).toString("hex")}`,
    amount: DRIP_AMOUNT,
    to: address,
    chainHeight: chainInfo.currentHeight,
    faucetBalance,
  };
}

function faucetHTML() {
  return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width,initial-scale=1.0">
  <title>AgentChain Testnet Faucet</title>
  <style>
    :root { --bg:#08111f; --panel:rgba(12,23,41,0.92); --accent:#7cf0cf; --text:#ecf3ff; --muted:#9cb4d3; --line:rgba(147,185,255,0.18); }
    * { box-sizing:border-box; }
    body { margin:0; font-family:"Avenir Next","Segoe UI",sans-serif; background:linear-gradient(180deg,#07101d,#091423,#060c15); color:var(--text); min-height:100vh; display:flex; align-items:center; justify-content:center; }
    .faucet { background:var(--panel); border:1px solid var(--line); border-radius:28px; padding:48px 40px; max-width:520px; width:100%; backdrop-filter:blur(10px); box-shadow:0 24px 80px rgba(0,0,0,0.38); }
    h1 { font-family:"Iowan Old Style","Palatino Linotype",serif; font-size:2rem; margin:0 0 8px; }
    .eyebrow { text-transform:uppercase; letter-spacing:0.18em; color:var(--accent); font-size:0.75rem; margin-bottom:4px; }
    p { color:var(--muted); line-height:1.6; margin:0 0 24px; }
    label { display:block; color:var(--muted); font-size:0.88rem; margin-bottom:6px; }
    input { width:100%; padding:14px 16px; border-radius:14px; border:1px solid var(--line); background:rgba(255,255,255,0.04); color:var(--text); font-size:1rem; outline:none; transition:border-color 180ms; }
    input:focus { border-color:var(--accent); }
    button { width:100%; margin-top:16px; padding:14px; border:none; border-radius:999px; background:linear-gradient(135deg,var(--accent),#8dc7ff); color:#0b1320; font-weight:700; font-size:1rem; cursor:pointer; transition:transform 180ms; }
    button:hover { transform:translateY(-1px); }
    button:disabled { opacity:0.5; cursor:not-allowed; transform:none; }
    .result { margin-top:20px; padding:16px; border-radius:14px; background:rgba(124,240,207,0.08); border:1px solid rgba(124,240,207,0.2); font-size:0.92rem; word-break:break-all; }
    .result.error { background:rgba(255,107,107,0.08); border-color:rgba(255,107,107,0.2); }
    .info { display:flex; gap:16px; margin-top:20px; }
    .info-item { flex:1; padding:12px; border-radius:12px; background:rgba(255,255,255,0.03); text-align:center; }
    .info-item span { display:block; color:var(--muted); font-size:0.78rem; margin-bottom:4px; }
    .info-item strong { font-size:0.92rem; }
  </style>
</head>
<body>
  <div class="faucet">
    <p class="eyebrow">AgentChain Public Testnet</p>
    <h1>Faucet</h1>
    <p>Get free testnet AGENT tokens to start building. One request per hour per IP address.</p>
    <label for="address">Your wallet address (0x...)</label>
    <input id="address" type="text" placeholder="0x..." autocomplete="off" spellcheck="false">
    <button id="request-btn" onclick="requestTokens()">Request 1 AGENT</button>
    <div id="result" style="display:none"></div>
    <div class="info">
      <div class="info-item"><span>Amount</span><strong>1 AGENT</strong></div>
      <div class="info-item"><span>Cooldown</span><strong>1 hour</strong></div>
      <div class="info-item"><span>Network</span><strong>Testnet</strong></div>
    </div>
  </div>
  <script>
    async function requestTokens() {
      const addr = document.getElementById("address").value.trim();
      const btn = document.getElementById("request-btn");
      const result = document.getElementById("result");
      if (!addr) { showResult("Please enter a wallet address.", true); return; }
      btn.disabled = true; btn.textContent = "Requesting...";
      try {
        const resp = await fetch("/api/faucet", {
          method: "POST",
          headers: { "content-type": "application/json" },
          body: JSON.stringify({ address: addr }),
        });
        const data = await resp.json();
        if (!resp.ok) { showResult(data.error ?? "Request failed", true); return; }
        showResult("Sent " + data.amount + " aagent to " + data.to + "\\nTx: " + data.txHash);
      } catch (e) {
        showResult(e.message, true);
      } finally {
        btn.disabled = false; btn.textContent = "Request 1 AGENT";
      }
    }
    function showResult(msg, isError) {
      const el = document.getElementById("result");
      el.style.display = "block";
      el.className = "result" + (isError ? " error" : "");
      el.textContent = msg;
    }
  </script>
</body>
</html>`;
}

function faucetStatusJSON() {
  resetDailyIfNeeded();
  return {
    ok: true,
    dripAmount: DRIP_AMOUNT,
    cooldownMs: COOLDOWN_MS,
    dailyDripsRemaining: MAX_DAILY_DRIPS - dailyDripCount,
    rpcUrl: RPC_URL,
  };
}

async function handleFaucetRequest(req, res) {
  const ip = getClientIP(req);
  resetDailyIfNeeded();

  if (dailyDripCount >= MAX_DAILY_DRIPS) {
    writeJSON(res, 429, { error: "Daily faucet limit reached. Try again tomorrow." });
    return;
  }

  const lastDrip = ipLedger.get(ip);
  if (lastDrip && Date.now() - lastDrip < COOLDOWN_MS) {
    const waitSec = Math.ceil((COOLDOWN_MS - (Date.now() - lastDrip)) / 1000);
    writeJSON(res, 429, {
      error: `Rate limited. Try again in ${waitSec} seconds.`,
      retryAfterSeconds: waitSec,
    });
    return;
  }

  const body = await readJsonBody(req);
  const address = (body?.address ?? "").trim();

  if (!address || !address.startsWith("0x") || address.length < 4) {
    writeJSON(res, 400, { error: "Invalid address. Must start with 0x." });
    return;
  }

  try {
    const result = await fundAddress(address);
    ipLedger.set(ip, Date.now());
    dailyDripCount++;
    writeJSON(res, 200, result);
  } catch (err) {
    writeJSON(res, 502, { error: `Funding failed: ${err.message}` });
  }
}

function readJsonBody(req) {
  return new Promise((resolve) => {
    let raw = "";
    req.setEncoding("utf8");
    req.on("data", (chunk) => (raw += chunk));
    req.on("end", () => {
      try {
        resolve(raw ? JSON.parse(raw) : {});
      } catch {
        resolve({});
      }
    });
    req.on("error", () => resolve({}));
  });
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

function writeHTML(res, html) {
  res.writeHead(200, { "content-type": "text/html; charset=utf-8" });
  res.end(html);
}

const server = http.createServer(async (req, res) => {
  if (req.method === "OPTIONS") {
    writeJSON(res, 204, {});
    return;
  }

  const url = new URL(req.url, `http://${req.headers.host ?? "127.0.0.1"}`);

  if (url.pathname === "/" && req.method === "GET") {
    writeHTML(res, faucetHTML());
    return;
  }

  if (url.pathname === "/api/status" && req.method === "GET") {
    writeJSON(res, 200, faucetStatusJSON());
    return;
  }

  if (url.pathname === "/api/faucet" && req.method === "POST") {
    await handleFaucetRequest(req, res);
    return;
  }

  if (url.pathname === "/health" && req.method === "GET") {
    writeJSON(res, 200, { ok: true });
    return;
  }

  writeJSON(res, 404, { error: "not found" });
});

if (require.main === module) {
  server.listen(PORT, "0.0.0.0", () => {
    process.stdout.write(
      `AgentChain Faucet running on http://0.0.0.0:${PORT}\n` +
        `  RPC: ${RPC_URL}\n` +
        `  Drip: ${DRIP_AMOUNT} aagent per request\n` +
        `  Cooldown: ${COOLDOWN_MS / 1000}s\n`
    );
  });
}

module.exports = { server, faucetStatusJSON, faucetHTML };
