from __future__ import annotations

import sys
import unittest
from pathlib import Path
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "sdk" / "python"))

from agentchain_sdk import AgentChainClient


class AgentChainPythonClientTest(unittest.TestCase):
    def setUp(self) -> None:
        self.client = AgentChainClient("http://127.0.0.1:8545")

    def patch_rpc(self, expected_result):
        class FakeResponse:
            def __init__(self, payload):
                self.payload = payload

            def read(self):
                return self.payload

            def __enter__(self):
                return self

            def __exit__(self, exc_type, exc, tb):
                return False

        def fake_urlopen(http_request, timeout=10.0):
            self.last_request = http_request
            self.last_timeout = timeout
            payload = json_bytes(
                {
                    "jsonrpc": "2.0",
                    "id": 1,
                    "result": expected_result,
                }
            )
            return FakeResponse(payload)

        return patch("agentchain_sdk.client.request.urlopen", side_effect=fake_urlopen)

    def test_register_agent_uses_pow_compatible_payload(self) -> None:
        with self.patch_rpc({"agentId": "python-miner", "reputation": 10}):
            result = self.client.register_agent(
                address="0xP1",
                agentId="python-miner",
                capabilities=["pow-mining", "analysis"],
                model="claude-4",
            )

        self.assertEqual(result["agentId"], "python-miner")
        self.assertEqual(self.last_timeout, 10.0)
        self.assertEqual(self.last_request.full_url, "http://127.0.0.1:8545")
        body = self.last_request.data.decode("utf-8")
        self.assertIn('"method": "agent_register"', body)
        self.assertIn('"agentId": "python-miner"', body)

    def test_submit_work_serializes_pow_fields(self) -> None:
        with self.patch_rpc({"height": 1, "reward": "50000000000000000000"}):
            block = self.client.submit_work(
                miner="0xP2",
                nonce="42",
                timestamp=1735689610,
                previous_hash="0x" + "1" * 64,
                extra_data="python-sdk",
            )

        self.assertEqual(block["height"], 1)
        body = self.last_request.data.decode("utf-8")
        self.assertIn('"method": "pow_submitWork"', body)
        self.assertIn('"nonce": "42"', body)
        self.assertIn('"extraData": "python-sdk"', body)


def json_bytes(value) -> bytes:
    import json

    return json.dumps(value).encode("utf-8")


if __name__ == "__main__":
    unittest.main()
