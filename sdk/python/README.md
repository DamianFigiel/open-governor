# Open Governor Python SDK

Python client library for [Open Governor](../../README.md) -- the control plane for AI agents.

---

## Installation

```bash
pip install open-governor
```

Or install from source:

```bash
cd sdk/python
pip install -e .
```

Requires Python 3.10+.

---

## Quick Start

```python
from open_governor import GovernorClient

client = GovernorClient(
    proxy_url="http://localhost:8080",
    agent_token="your-jwt-token",
    agent_id="research-agent-001",
    team_id="data-science",
    project_id="market-analysis",
)

registration = client.register(
    name="Research Agent",
    model_provider="openai",
    model_name="gpt-4o",
)

response = client.chat(
    provider="openai",
    model="gpt-4o",
    messages=[{"role": "user", "content": "Summarise today's market trends."}],
)
print(response)
```

---

## API Reference

### `GovernorClient`

```python
GovernorClient(
    proxy_url: str,
    agent_token: str,
    agent_id: str = None,
    team_id: str = None,
    project_id: str = None,
)
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `proxy_url` | `str` | Yes | Base URL of the Open Governor proxy (e.g. `http://localhost:8080`) |
| `agent_token` | `str` | Yes | JWT bearer token for authentication |
| `agent_id` | `str` | No | Unique identifier for this agent |
| `team_id` | `str` | No | Team that owns this agent |
| `project_id` | `str` | No | Project this agent belongs to |

---

### `chat`

Send a chat completion request through the Governor proxy.

```python
client.chat(
    provider: str,
    model: str,
    messages: list[dict],
    **kwargs,
) -> dict
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `provider` | `str` | Yes | LLM provider (`openai`, `anthropic`, `google`) |
| `model` | `str` | Yes | Model name (e.g. `gpt-4o`, `claude-sonnet-4-20250514`) |
| `messages` | `list[dict]` | Yes | Conversation messages in OpenAI format |
| `**kwargs` | | No | Additional parameters forwarded to the provider (e.g. `temperature`, `max_tokens`) |

**Returns:** Provider response as a `dict`.

**Example:**

```python
response = client.chat(
    provider="openai",
    model="gpt-4o",
    messages=[
        {"role": "system", "content": "You are a helpful assistant."},
        {"role": "user", "content": "What is Open Governor?"},
    ],
    temperature=0.7,
)
```

---

### `get_token`

Request a scoped, short-lived credential for a specific provider.

```python
client.get_token(
    provider: str,
    ttl_seconds: int = 300,
) -> dict
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `provider` | `str` | Yes | LLM provider to get a token for |
| `ttl_seconds` | `int` | No | Token lifetime in seconds (default: 300) |

**Returns:** `dict` with `token` and `expires_at` fields.

**Example:**

```python
token_info = client.get_token(provider="openai", ttl_seconds=600)
print(token_info["token"])
print(token_info["expires_at"])
```

---

### `register`

Register a new agent in the Governor registry.

```python
client.register(
    name: str,
    model_provider: str,
    model_name: str,
    config: dict = None,
) -> dict
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `name` | `str` | Yes | Human-readable agent name |
| `model_provider` | `str` | Yes | LLM provider this agent uses |
| `model_name` | `str` | Yes | Model this agent uses |
| `config` | `dict` | No | Additional configuration metadata |

**Returns:** `dict` with the created agent record including its assigned `id`.

**Example:**

```python
agent = client.register(
    name="Support Bot",
    model_provider="anthropic",
    model_name="claude-sonnet-4-20250514",
    config={"max_turns": 10},
)
print(agent["id"])
```

---

### `get_status`

Retrieve the current status and trust score of the agent.

```python
client.get_status() -> dict
```

**Returns:** `dict` with the agent record, including `status`, `trust_score`, and `last_seen`.

**Example:**

```python
status = client.get_status()
print(status["trust_score"])
```

---

## Error Handling

All methods raise `httpx.HTTPStatusError` on non-2xx responses. Wrap calls in a try/except block:

```python
import httpx

try:
    response = client.chat(
        provider="openai",
        model="gpt-4o",
        messages=[{"role": "user", "content": "Hello"}],
    )
except httpx.HTTPStatusError as e:
    print(f"Request failed: {e.response.status_code}")
    print(e.response.text)
```

---

## License

Apache License 2.0. See [LICENSE](../../LICENSE).
