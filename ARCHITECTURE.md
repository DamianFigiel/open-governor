# Architecture

This document covers the technical design of Open Governor.

## System Overview

```
┌─────────────────────────────────────────────────────────────┐
│                        Agents                                │
│   (any HTTP client -- Python, TypeScript, curl, etc.)        │
└──────────────────────────┬──────────────────────────────────┘
                           │  HTTP + JWT
                           ▼
┌──────────────────────────────────────────────────────────────┐
│                     Agent Proxy (:8080)                       │
│  ┌──────────┐  ┌──────────┐  ┌───────────┐  ┌────────────┐  │
│  │ JWT Auth │→│  Policy   │→│ Kill Switch│→│  Reverse    │  │
│  │          │  │  Engine   │  │  Check     │  │  Proxy      │  │
│  └──────────┘  └──────────┘  └───────────┘  └─────┬──────┘  │
│       │             │              │               │          │
│       │        blocks 403     blocks 429      forwards        │
│       ▼             ▼              ▼               ▼          │
│                    NATS JetStream                              │
│              (publishes every request)                         │
└──────────────────────────────────────────────────────────────┘
                           │
            ┌──────────────┼──────────────┐
            ▼              ▼              ▼
     ┌────────────┐ ┌───────────┐ ┌────────────────┐
     │  OpenAI    │ │ Anthropic │ │ Google / xAI   │
     └────────────┘ └───────────┘ └────────────────┘
```

## Components

### Agent Proxy (Go)
Transparent reverse proxy. Sits between agents and LLM providers.

**Request flow:**
1. Extract JWT from `Authorization: Bearer` header (falls back to `X-Governor-Passport`)
2. Verify agent is registered (cached lookup against the Registry)
3. Evaluate all active OPA policies against the request body
4. Check kill switch rules against current spend
5. If dry-run header is set, return 200 without forwarding
6. Forward to the appropriate LLM provider with injected API key
7. Publish request metadata to NATS for async processing

**Provider routing:** Set `X-Governor-Provider` header to `openai`, `anthropic`, `google`, or `xai`. The proxy resolves the correct upstream URL and injects the API key from its environment.

**Circuit breakers:** Per-provider circuit breakers prevent cascading failures when a provider is down.

### API Gateway (Go)
REST API for managing configuration. Backed by PostgreSQL.

**Endpoints:** Policies CRUD, Teams/Projects CRUD, Kill Switch rules CRUD, API Keys CRUD, Model Pricing management.

**Pricing:** Seeds default model prices on startup. Supports refreshing from LiteLLM's public pricing data.

### Agent Registry (Go)
Agent lifecycle management. Backed by PostgreSQL.

**Agent registration** requires a valid API key (generated via dashboard or API). Returns a JWT (`agent_token`) containing the agent ID, team, and project. This token is used for all subsequent proxy requests.

**Versioning:** Tracks agent versions. Supports rollback to a previous version.

### Audit Service (Go)
Consumes events from NATS JetStream and writes to ClickHouse.

**Two NATS subjects:**
- `governor.audit` -- high-level audit events
- `governor.requests` -- detailed request/response data including prompts

**Query API** returns audit events enriched with prompt/response text from the requests table via a JOIN.

### FinOps Engine (Python / FastAPI)
Consumes cost events from NATS. Provides burn-rate forecasting and anomaly detection.

### Dashboard (Next.js + TypeScript)
Client-side rendered pages that call the API Gateway, Registry, and Audit services directly.

## Data Stores

| Store | Purpose | Data |
|-------|---------|------|
| **PostgreSQL 16** | Configuration | Agents, teams, projects, policies, kill switches, API keys, pricing |
| **ClickHouse** | Telemetry | Agent requests (with prompt/response), audit events, cost aggregates, compliance flags |
| **Redis 7** | Caching | Rate limiting, token cache |
| **NATS JetStream** | Messaging | Async event delivery between proxy → audit/finops |

## Authentication

**Dashboard / Management APIs:** JWT with HMAC-SHA256. In dev mode, authentication is optional. In production, all mutating requests require a valid JWT.

**Agent Registration:** Requires an API key (`X-API-Key` header). API keys are created in the dashboard and stored as SHA-256 hashes.

**Agent → Proxy:** Agents authenticate with a JWT token received at registration. The token contains `sub` (agent ID), `team_id`, `project_id`, and `role`. The proxy validates the signature and extracts the passport from the claims.

## Policy Engine

Uses Open Policy Agent (OPA) with Rego policies. Policies are loaded from `policies/base/` at startup.

**Input to policies:**
```json
{
  "body": "<raw request body>",
  "path": "/v1/proxy/...",
  "agent_id": "uuid",
  "team_id": "uuid",
  "project_id": "uuid",
  "risk_score": 30,
  "requests_last_hour": 42
}
```

**Built-in policies:** SQL injection detection, path traversal blocking, shell command injection, PII (SSN) detection, rate limiting.

**Scoping:** Policies can be scoped to `global`, `team`, `project`, or `agent`.

## Kill Switches

Rules stored in PostgreSQL. The proxy fetches and caches them (10s TTL). Before each request, the proxy queries the audit service for current spend within the rule's time window and compares against the threshold.

**Actions:** `suspend` (block with 429), `throttle`, `alert`.

## Cost Tracking

The proxy extracts token usage from provider responses in `ModifyResponse`. Cost is calculated using dynamic pricing from the `model_pricing` table (cached 5 minutes in the proxy).

ClickHouse stores per-request cost data. A materialized view (`cost_by_agent_hourly`) pre-aggregates for fast dashboard queries.

## Project Structure

```
cmd/
  proxy/            Agent Proxy entrypoint
  api/              API Gateway entrypoint
  registry/         Registry Service entrypoint
  audit/            Audit Service entrypoint
internal/
  proxy/            Proxy handler, provider routing, kill switch checker,
                    agent verifier, pricing cache, circuit breakers
  policy/           OPA policy engine and loader
  registry/         Agent store, versioning, JWT generation
  audit/            Event recorder, NATS consumers
  auth/             JWT middleware, API key middleware
  config/           Configuration loader
  db/               PostgreSQL and ClickHouse clients
  nats/             NATS JetStream client
  models/           Shared domain models
finops/             Python FastAPI service (cost, forecasting, killswitch)
dashboard/          Next.js 15 + Tailwind + shadcn/ui
policies/base/      Built-in OPA/Rego policies
deploy/
  docker-compose.yaml
  init/postgres/    PostgreSQL init scripts (auto-run on first start)
  init/clickhouse/  ClickHouse init scripts (auto-run on first start)
migrations/         Incremental migration files
examples/           Example agent scripts (Python, multi-provider)
```

## Environment Variables

All configuration is via environment variables. See `.env.example` for the full list.

Key variables:

| Variable | Description |
|----------|-------------|
| `OPENAI_API_KEY` | OpenAI API key (injected by proxy into agent requests) |
| `ANTHROPIC_API_KEY` | Anthropic API key |
| `GOOGLE_API_KEY` | Google AI API key |
| `XAI_API_KEY` | xAI (Grok) API key |
| `JWT_SECRET` | Secret for signing agent JWTs |
| `CREDENTIAL_ENCRYPTION_KEY` | AES-256 key for credential storage |

## API Reference

### Proxy (:8080)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/v1/proxy/{path}` | Forward request to LLM provider |
| POST | `/v1/token` | Issue short-lived provider credential |
| GET | `/health` | Health check |

**Headers:** `Authorization: Bearer <agent_token>`, `X-Governor-Provider`, `X-Governor-Model`, `X-Governor-Dry-Run`

### Registry (:8082)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/registry/agents` | List agents |
| POST | `/api/v1/registry/agents` | Register agent (returns JWT) |
| GET | `/api/v1/registry/agents/:id` | Get agent |
| PUT | `/api/v1/registry/agents/:id` | Update agent |
| DELETE | `/api/v1/registry/agents/:id` | Delete agent |
| GET | `/api/v1/registry/agents/:id/versions` | List versions |
| POST | `/api/v1/registry/agents/:id/rollback` | Rollback version |

### API Gateway (:8081)

| Method | Path | Description |
|--------|------|-------------|
| GET/POST/PUT/DELETE | `/api/v1/policies` | Policy CRUD |
| GET/POST/PUT/DELETE | `/api/v1/teams` | Team CRUD |
| GET/POST/PUT/DELETE | `/api/v1/projects` | Project CRUD |
| GET/POST/PUT/DELETE | `/api/v1/killswitch/rules` | Kill switch CRUD |
| GET/POST/DELETE | `/api/v1/api-keys` | API key management |
| GET/POST/PUT | `/api/v1/pricing` | Model pricing |

### Audit (:8083)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/audit/events` | Audit events (with prompt/response) |
| GET | `/api/v1/audit/requests` | Raw request log |
| GET | `/api/v1/audit/costs` | Cost summary by agent |
