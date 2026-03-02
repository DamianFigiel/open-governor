# Open Governor TypeScript SDK

TypeScript client library for [Open Governor](../../README.md) -- the control plane for AI agents.

---

## Installation

```bash
npm install @open-governor/sdk
```

Or with Yarn:

```bash
yarn add @open-governor/sdk
```

Requires Node.js 18+ (uses the built-in `fetch` API).

---

## Quick Start

```typescript
import { GovernorClient } from "@open-governor/sdk";

const client = new GovernorClient({
  proxyUrl: "http://localhost:8080",
  agentToken: "your-jwt-token",
  agentId: "research-agent-001",
  teamId: "data-science",
  projectId: "market-analysis",
});

const agent = await client.register(
  "Research Agent",
  "openai",
  "gpt-4o",
);

const response = await client.chat("openai", "gpt-4o", [
  { role: "user", content: "Summarise today's market trends." },
]);

console.log(response);
```

---

## API Reference

### Constructor

```typescript
new GovernorClient(options: GovernorClientOptions)
```

| Option | Type | Required | Description |
|--------|------|----------|-------------|
| `proxyUrl` | `string` | Yes | Base URL of the Open Governor proxy (e.g. `http://localhost:8080`) |
| `agentToken` | `string` | Yes | JWT bearer token for authentication |
| `agentId` | `string` | No | Unique identifier for this agent |
| `teamId` | `string` | No | Team that owns this agent |
| `projectId` | `string` | No | Project this agent belongs to |

---

### `chat`

Send a chat completion request through the Governor proxy.

```typescript
async chat(
  provider: string,
  model: string,
  messages: Array<{ role: string; content: string }>,
  options?: Record<string, any>,
): Promise<any>
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `provider` | `string` | Yes | LLM provider (`openai`, `anthropic`, `google`) |
| `model` | `string` | Yes | Model name (e.g. `gpt-4o`, `claude-sonnet-4-20250514`) |
| `messages` | `Array<{ role: string; content: string }>` | Yes | Conversation messages in OpenAI format |
| `options` | `Record<string, any>` | No | Additional parameters forwarded to the provider (e.g. `temperature`, `max_tokens`) |

**Returns:** Provider response as a parsed JSON object.

**Example:**

```typescript
const response = await client.chat("openai", "gpt-4o", [
  { role: "system", content: "You are a helpful assistant." },
  { role: "user", content: "What is Open Governor?" },
], { temperature: 0.7 });
```

---

### `getToken`

Request a scoped, short-lived credential for a specific provider.

```typescript
async getToken(
  provider: string,
  ttlSeconds?: number,
): Promise<TokenResponse>
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `provider` | `string` | Yes | LLM provider to get a token for |
| `ttlSeconds` | `number` | No | Token lifetime in seconds (default: 300) |

**Returns:** `TokenResponse` with `token` and `expires_at` fields.

**Example:**

```typescript
const tokenInfo = await client.getToken("openai", 600);
console.log(tokenInfo.token);
console.log(tokenInfo.expires_at);
```

---

### `register`

Register a new agent in the Governor registry.

```typescript
async register(
  name: string,
  modelProvider: string,
  modelName: string,
  config?: Record<string, any>,
): Promise<any>
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `name` | `string` | Yes | Human-readable agent name |
| `modelProvider` | `string` | Yes | LLM provider this agent uses |
| `modelName` | `string` | Yes | Model this agent uses |
| `config` | `Record<string, any>` | No | Additional configuration metadata |

**Returns:** The created agent record including its assigned `id`.

**Example:**

```typescript
const agent = await client.register(
  "Support Bot",
  "anthropic",
  "claude-sonnet-4-20250514",
  { max_turns: 10 },
);
console.log(agent.id);
```

---

### `getStatus`

Retrieve the current status and trust score of the agent.

```typescript
async getStatus(): Promise<any>
```

**Returns:** The agent record including `status`, `trust_score`, and `last_seen`.

**Example:**

```typescript
const status = await client.getStatus();
console.log(status.trust_score);
```

---

## Error Handling

Methods throw a standard `Error` when the server returns a non-2xx response. The error message includes the HTTP status code and the response body:

```typescript
try {
  const response = await client.chat("openai", "gpt-4o", [
    { role: "user", content: "Hello" },
  ]);
} catch (error) {
  console.error(error.message);
}
```

---

## License

Apache License 2.0. See [LICENSE](../../LICENSE).
