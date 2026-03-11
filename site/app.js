/**
 * AgentChain site — live stats poller and UI interactions.
 */
(function () {
  "use strict";

  const RPC_URL =
    window.AGENTCHAIN_RPC_URL ??
    (location.hostname === "localhost" || location.hostname === "127.0.0.1"
      ? "http://127.0.0.1:8545"
      : "https://rpc.agentchain.network");

  const POLL_INTERVAL = 8000;

  async function rpcCall(method, params) {
    try {
      const resp = await fetch(RPC_URL, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ jsonrpc: "2.0", id: 1, method, params: params ?? {} }),
      });
      const json = await resp.json();
      if (json.error) return null;
      return json.result;
    } catch {
      return null;
    }
  }

  function setText(id, text) {
    const el = document.getElementById(id);
    if (el && text != null) el.textContent = String(text);
  }

  function formatNumber(n) {
    if (n == null) return "—";
    const num = typeof n === "string" ? parseInt(n, 10) : n;
    if (isNaN(num)) return "—";
    return num.toLocaleString();
  }

  async function pollStats() {
    const info = await rpcCall("pow_getChainInfo");
    if (!info) return;

    setText("live-height", formatNumber(info.currentHeight));
    setText("live-difficulty", formatNumber(info.nextDifficulty));
    setText("live-agents", formatNumber(info.registeredAgents ?? info.discoveredParticipants ?? 0));
  }

  function startPolling() {
    pollStats();
    setInterval(pollStats, POLL_INTERVAL);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", startPolling);
  } else {
    startPolling();
  }
})();
