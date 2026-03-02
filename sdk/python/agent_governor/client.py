import json
import time

import httpx

_PROVIDER_TARGETS = {
    "openai": "https://api.openai.com",
    "anthropic": "https://api.anthropic.com",
    "google": "https://generativelanguage.googleapis.com",
}


class GovernorClient:
    def __init__(
        self,
        proxy_url: str,
        agent_token: str,
        agent_id: str = None,
        team_id: str = None,
        project_id: str = None,
    ):
        self.proxy_url = proxy_url.rstrip("/")
        self.agent_token = agent_token
        self.agent_id = agent_id
        self.team_id = team_id
        self.project_id = project_id
        self._client = httpx.Client()

    def chat(self, provider: str, model: str, messages: list[dict], **kwargs) -> dict:
        target = kwargs.pop("target", _PROVIDER_TARGETS.get(provider, ""))
        headers = {
            "X-Governor-Target": target,
            "X-Governor-Provider": provider,
            "X-Governor-Model": model,
        }
        body = {"messages": messages, "model": model, **kwargs}
        return self._request("POST", "/v1/proxy/chat/completions", headers=headers, json=body)

    def get_token(self, provider: str, ttl_seconds: int = 300) -> dict:
        body = {
            "agent_id": self.agent_id,
            "provider": provider,
            "ttl_seconds": ttl_seconds,
        }
        return self._request("POST", "/v1/token", json=body)

    def register(self, name: str, model_provider: str, model_name: str, config: dict = None) -> dict:
        body = {
            "name": name,
            "model_provider": model_provider,
            "model_name": model_name,
            "team_id": self.team_id or "",
            "project_id": self.project_id or "",
        }
        if config is not None:
            body["config_json"] = config
        return self._request("POST", "/v1/agents", json=body)

    def get_status(self) -> dict:
        return self._request("GET", f"/v1/agents/{self.agent_id}")

    def _build_passport(self) -> str:
        passport = {
            "agent_id": self.agent_id or "",
            "team_id": self.team_id or "",
            "project_id": self.project_id or "",
            "instance_id": "default",
            "timestamp": int(time.time()),
        }
        return json.dumps(passport)

    def _request(self, method: str, path: str, **kwargs) -> dict:
        url = f"{self.proxy_url}{path}"
        headers = kwargs.pop("headers", {})
        headers["Authorization"] = f"Bearer {self.agent_token}"
        headers["X-Governor-Passport"] = self._build_passport()
        response = self._client.request(method, url, headers=headers, **kwargs)
        response.raise_for_status()
        return response.json()
