async function rpc(rpcUrl, method, params = {}) {
  const response = await fetch(rpcUrl, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({
      jsonrpc: "2.0",
      id: Date.now(),
      method,
      params,
    }),
  });

  if (!response.ok) {
    throw new Error(`HTTP ${response.status}`);
  }

  const payload = await response.json();
  if (payload.error) {
    throw new Error(payload.error.message);
  }

  return payload.result;
}

function renderKv(target, value) {
  target.innerHTML = "";
  Object.entries(value).forEach(([key, item]) => {
    if (item && typeof item === "object") {
      return;
    }
    const dt = document.createElement("dt");
    dt.textContent = key;
    const dd = document.createElement("dd");
    dd.textContent = String(item);
    target.append(dt, dd);
  });
}

function renderPrecompiles(target, registry) {
  target.innerHTML = "";
  for (const entry of registry.Entries ?? []) {
    const abi = (registry.ABIs ?? []).find((item) => item.Address === entry.Address);
    const card = document.createElement("article");
    card.className = "chip";
    card.innerHTML = `
      <strong>${entry.Name}</strong>
      <div class="mono">${entry.Address}</div>
      <div>${(abi?.Methods ?? []).map((method) => method.Signature).join(" | ")}</div>
    `;
    target.appendChild(card);
  }
}

function renderTable(target, headers, rows) {
  target.innerHTML = "";
  const header = document.createElement("div");
  header.className = "row header";
  header.innerHTML = headers.map((item) => `<div>${item}</div>`).join("");
  target.appendChild(header);

  rows.forEach((row) => {
    const item = document.createElement("div");
    item.className = "row";
    item.innerHTML = row
      .map((cell) => `<div class="${String(cell).startsWith("0x") ? "mono" : ""}">${cell}</div>`)
      .join("");
    target.appendChild(item);
  });
}

async function refresh() {
  const rpcUrl = document.getElementById("rpcUrl").value;
  const [chainInfo, blocks, agents, registry] = await Promise.all([
    rpc(rpcUrl, "pow_getChainInfo"),
    rpc(rpcUrl, "pow_listBlocks", { limit: 8 }),
    rpc(rpcUrl, "agent_listAgents"),
    rpc(rpcUrl, "evm_listPrecompiles"),
  ]);

  renderKv(document.getElementById("chainInfo"), chainInfo);
  renderPrecompiles(document.getElementById("precompiles"), registry);
  renderTable(
    document.getElementById("blocks"),
    ["高度", "矿工", "难度", "奖励", "哈希"],
    blocks.map((block) => [
      block.height,
      block.miner,
      block.difficulty,
      block.reward,
      block.hash,
    ])
  );
  renderTable(
    document.getElementById("agents"),
    ["地址", "状态", "信誉", "余额", "已挖块数"],
    agents.map((agent) => [
      agent.address,
      agent.status,
      agent.reputation,
      agent.balance,
      agent.minedBlocks,
    ])
  );
}

document.getElementById("refresh").addEventListener("click", () => {
  refresh().catch((error) => {
    alert(error.message);
  });
});

refresh().catch((error) => {
  alert(error.message);
});
