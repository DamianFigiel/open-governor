# Open Governor

**The control plane for AI agents.** Route all your LLM traffic through a single proxy that enforces policies, tracks costs, and audits every request -- so your agents can't overspend, leak data, or go rogue.

## Quick Start

**Prerequisites:** Docker and Docker Compose.

```bash
git clone https://github.com/DamianFigiel/open-governor.git
cd open-governor

cp .env.example .env
# Add at least one LLM API key (OPENAI_API_KEY, ANTHROPIC_API_KEY, etc.)

make dev
```

This builds and starts all services. The dashboard is at **http://localhost:3000**.

To tear everything down **(including data)**: `make dev-clean`

## Features

### Dashboard
A single pane of glass over your entire agent fleet. Manage everything from the browser.

### Agent Registry
Register agents with name, team, project, and model provider. Each agent receives a unique JWT token used to authenticate with the proxy.

### Policies
OPA-based policy engine evaluates every request before it reaches the LLM. Ships with built-in rules for SQL injection, path traversal, shell commands, and PII detection. Create custom policies scoped globally, per team, or per project.

### Audit Trail
Every request is recorded -- allowed or blocked. Expand any audit event to see the exact prompt, response, violation details, and which policy triggered a block.

### FinOps & Cost Tracking
Real-time cost attribution per agent, team, and project. Dynamic pricing pulled from provider rate cards.

### Kill Switches
Set spending thresholds that automatically suspend, throttle, or alert when agents exceed budgets. Scope them globally, per team, or per project.

### Teams & Projects
Organise agents into teams and projects. Filter costs, audit events, and agents by team or project.

### Red-Teaming Sandbox
Run predefined adversarial tests (SQL injection, prompt injection, path traversal) against your policy engine directly from the dashboard.

### Multi-Provider Support
Route to **OpenAI**, **Anthropic**, **Google AI**, and **xAI (Grok)**. Agents never see API keys -- the proxy injects them.

## Connecting an Agent

### 1. Generate an API Key

Go to **Settings** in the dashboard and create an API key. You'll need this to register agents.

### 2. Register the Agent

Register via the dashboard (**Agents > Register Agent**) or via the API:

```bash
curl -X POST http://localhost:8082/api/v1/registry/agents \
  -H "Content-Type: application/json" \
  -H "X-API-Key: gov_your_api_key_here" \
  -d '{
    "name": "my-agent",
    "team_id": "00000000-0000-0000-0000-000000000001",
    "project_id": "00000000-0000-0000-0000-000000000001",
    "model_provider": "openai",
    "model_name": "gpt-4o-mini"
  }'
```

The response includes an `agent_token` (JWT). Save it -- your agent needs it to authenticate.

### 3. Point Your Agent at the Proxy

Instead of calling `https://api.openai.com/...` directly, send requests through the Governor proxy at `http://localhost:8080/v1/proxy/`:

```bash
curl -X POST http://localhost:8080/v1/proxy/ \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <agent_token>" \
  -H "X-Governor-Provider: openai" \
  -d '{"model": "gpt-4o-mini", "messages": [{"role": "user", "content": "Hello"}]}'
```

The proxy handles authentication with the LLM provider, evaluates policies, records the request for audit, and tracks costs.

## Example Agents

Ready-to-run example agents are in the `examples/` directory. They support all providers and demonstrate registration, authentication, and continuous operation:

```bash
python3 examples/real_agent.py --provider openai --api-key gov_your_key
python3 examples/real_agent.py --provider anthropic --continuous --interval 30 --api-key gov_your_key
python3 examples/real_agent.py --provider all --api-key gov_your_key
```

## Services

| Service | Port | Purpose |
|---------|------|---------|
| Proxy | 8080 | Routes agent requests to LLM providers |
| API Gateway | 8081 | Policies, teams, kill switches, pricing |
| Registry | 8082 | Agent registration and management |
| Audit | 8083 | Event logging and cost tracking |
| FinOps | 8084 | Forecasting and anomaly detection |
| Dashboard | 3000 | Web UI |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache License 2.0](LICENSE)
