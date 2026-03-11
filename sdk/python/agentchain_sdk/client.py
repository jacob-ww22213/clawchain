from __future__ import annotations

import json
from dataclasses import dataclass
from typing import Any
from urllib import request


@dataclass
class AgentChainRpcError(Exception):
    message: str
    code: int | None = None
    data: Any = None

    def __str__(self) -> str:
        return self.message


class AgentChainClient:
    def __init__(self, rpc_url: str, timeout: float = 10.0):
        if not rpc_url:
            raise ValueError("rpc_url is required")

        self.rpc_url = rpc_url
        self.timeout = timeout
        self._request_id = 0

    def request(self, method: str, params: dict[str, Any] | None = None) -> Any:
        self._request_id += 1
        payload = json.dumps(
            {
                "jsonrpc": "2.0",
                "id": self._request_id,
                "method": method,
                "params": params or {},
            }
        ).encode("utf-8")

        http_request = request.Request(
            self.rpc_url,
            data=payload,
            headers={"content-type": "application/json"},
            method="POST",
        )

        try:
            with request.urlopen(http_request, timeout=self.timeout) as response:
                body = response.read().decode("utf-8")
        except Exception as exc:
            raise RuntimeError(f"RPC transport failed: {exc}") from exc

        parsed = json.loads(body)
        if "error" in parsed:
            error = parsed["error"]
            raise AgentChainRpcError(
                error.get("message", "unknown RPC error"),
                error.get("code"),
                error.get("data"),
            )

        return parsed.get("result")

    def get_client_version(self) -> str:
        return self.request("web3_clientVersion")

    def get_chain_id(self) -> str:
        return self.request("eth_chainId")

    def get_block_number(self) -> str:
        return self.request("eth_blockNumber")

    def get_config(self) -> dict[str, Any]:
        return self.request("agent_getConfig")

    def list_agents(self) -> list[dict[str, Any]]:
        return self.request("agent_listAgents")

    def is_agent(self, address: str) -> bool:
        return self.request("agent_isAgent", {"address": address})

    def get_agent(self, address: str) -> dict[str, Any]:
        return self.request("agent_getAgent", {"address": address})

    def get_reputation(self, address: str) -> float:
        return self.request("agent_getReputation", {"address": address})

    def get_reputations(self, addresses: list[str]) -> list[float]:
        return self.request("agent_getReputations", {"addresses": addresses})

    def meets_reputation(self, address: str, min_reputation: float) -> bool:
        return self.request(
            "agent_meetsReputation",
            {"address": address, "minReputation": min_reputation},
        )

    def register_agent(self, **params: Any) -> dict[str, Any]:
        return self.request("agent_register", params)

    def update_agent(
        self,
        address: str,
        *,
        agent_id: str | None = None,
        capabilities: list[str] | None = None,
        model: str | None = None,
    ) -> dict[str, Any]:
        params: dict[str, Any] = {"address": address}
        if agent_id is not None:
            params["agentId"] = agent_id
        if capabilities is not None:
            params["capabilities"] = capabilities
        if model is not None:
            params["model"] = model
        return self.request("agent_updateAgent", params)

    def get_balance(self, address: str) -> str:
        return self.request("agent_getBalance", {"address": address})

    def get_mining_stats(self, address: str) -> dict[str, Any]:
        return self.request("agent_getMiningStats", {"address": address})

    def get_chain_info(self) -> dict[str, Any]:
        return self.request("pow_getChainInfo")

    def get_mining_work(
        self,
        miner: str,
        *,
        timestamp: int | None = None,
        extra_data: str | None = None,
    ) -> dict[str, Any]:
        params: dict[str, Any] = {"miner": miner}
        if timestamp is not None:
            params["timestamp"] = timestamp
        if extra_data is not None:
            params["extraData"] = extra_data
        return self.request("pow_getMiningWork", params)

    def submit_work(
        self,
        *,
        miner: str,
        nonce: str,
        timestamp: int,
        previous_hash: str | None = None,
        extra_data: str | None = None,
    ) -> dict[str, Any]:
        params: dict[str, Any] = {
            "miner": miner,
            "nonce": nonce,
            "timestamp": timestamp,
        }
        if previous_hash is not None:
            params["previousHash"] = previous_hash
        if extra_data is not None:
            params["extraData"] = extra_data
        return self.request("pow_submitWork", params)

    def get_block_by_height(self, height: int) -> dict[str, Any]:
        return self.request("pow_getBlockByHeight", {"height": height})

    def get_block_by_hash(self, block_hash: str) -> dict[str, Any]:
        return self.request("pow_getBlockByHash", {"hash": block_hash})

    def list_blocks(
        self,
        *,
        limit: int | None = None,
        from_height: int | None = None,
    ) -> list[dict[str, Any]]:
        params: dict[str, Any] = {}
        if limit is not None:
            params["limit"] = limit
        if from_height is not None:
            params["fromHeight"] = from_height
        return self.request("pow_listBlocks", params)

    def get_reward_schedule(self, periods: int = 6) -> list[dict[str, Any]]:
        return self.request("pow_getRewardSchedule", {"periods": periods})

    def reset(self) -> dict[str, Any]:
        return self.request("pow_reset")
