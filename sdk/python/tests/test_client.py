import json
import unittest
from unittest.mock import MagicMock, patch

from agent_governor.client import GovernorClient


class TestGovernorClient(unittest.TestCase):
    def setUp(self):
        self.client = GovernorClient(
            proxy_url="http://localhost:8080",
            agent_token="test-token-123",
            agent_id="agent-001",
            team_id="team-001",
            project_id="project-001",
        )

    def test_chat_builds_correct_headers(self):
        mock_response = MagicMock()
        mock_response.json.return_value = {"choices": []}
        mock_response.raise_for_status = MagicMock()

        with patch.object(self.client._client, "request", return_value=mock_response) as mock_req:
            self.client.chat("openai", "gpt-4", [{"role": "user", "content": "hello"}])

            mock_req.assert_called_once()
            call_kwargs = mock_req.call_args
            headers = call_kwargs.kwargs.get("headers") or call_kwargs[1].get("headers", {})

            self.assertEqual(headers["X-Governor-Provider"], "openai")
            self.assertEqual(headers["X-Governor-Model"], "gpt-4")
            self.assertEqual(headers["X-Governor-Target"], "https://api.openai.com")
            self.assertEqual(headers["Authorization"], "Bearer test-token-123")
            self.assertIn("X-Governor-Passport", headers)

    def test_passport_is_properly_formatted(self):
        passport_str = self.client._build_passport()
        passport = json.loads(passport_str)

        self.assertEqual(passport["agent_id"], "agent-001")
        self.assertEqual(passport["team_id"], "team-001")
        self.assertEqual(passport["project_id"], "project-001")
        self.assertEqual(passport["instance_id"], "default")
        self.assertIsInstance(passport["timestamp"], int)

    def test_token_request(self):
        mock_response = MagicMock()
        mock_response.json.return_value = {"token": "short-lived-token", "expires_at": 9999999999}
        mock_response.raise_for_status = MagicMock()

        with patch.object(self.client._client, "request", return_value=mock_response) as mock_req:
            result = self.client.get_token("openai", ttl_seconds=600)

            mock_req.assert_called_once()
            call_args = mock_req.call_args
            self.assertEqual(call_args[0][0], "POST")
            self.assertIn("/v1/token", call_args[0][1])

            body = call_args.kwargs.get("json") or call_args[1].get("json", {})
            self.assertEqual(body["agent_id"], "agent-001")
            self.assertEqual(body["provider"], "openai")
            self.assertEqual(body["ttl_seconds"], 600)

            self.assertEqual(result["token"], "short-lived-token")


if __name__ == "__main__":
    unittest.main()
