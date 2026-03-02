const REGISTRY_URL =
  process.env.NEXT_PUBLIC_REGISTRY_URL || "http://localhost:8082/api/v1/registry";
const API_URL =
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081/api/v1";

async function request<T>(
  url: string,
  path: string,
  options?: RequestInit
): Promise<T> {
  const res = await fetch(`${url}${path}`, {
    headers: {
      "Content-Type": "application/json",
      ...options?.headers,
    },
    ...options,
  });

  if (!res.ok) {
    const error = await res.text().catch(() => res.statusText);
    throw new Error(error);
  }

  if (res.status === 204 || res.headers.get("content-length") === "0") {
    return undefined as T;
  }

  const text = await res.text();
  if (!text) return undefined as T;
  return JSON.parse(text);
}

export interface AgentData {
  id: string;
  name: string;
  version: string;
  team_id: string;
  project_id: string;
  model_provider: string;
  model_name: string;
  risk_score: number;
  status: string;
  config_json: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface PolicyData {
  id: string;
  name: string;
  rego_content: string;
  scope: string;
  scope_id?: string;
  priority: number;
  enabled: boolean;
}

export function getAgents(): Promise<{ agents: AgentData[]; total: number }> {
  return request(REGISTRY_URL, "/agents");
}

export function getAgent(id: string): Promise<AgentData> {
  return request(REGISTRY_URL, `/agents/${id}`);
}

export function createAgent(data: Record<string, unknown>): Promise<AgentData & { agent_token?: string }> {
  return request(REGISTRY_URL, "/agents", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export function updateAgent(id: string, data: Record<string, unknown>): Promise<AgentData> {
  return request(REGISTRY_URL, `/agents/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
}

export function deleteAgent(id: string): Promise<void> {
  return request(REGISTRY_URL, `/agents/${id}`, { method: "DELETE" });
}

export function getAgentVersions(id: string): Promise<{ versions: unknown[] }> {
  return request(REGISTRY_URL, `/agents/${id}/versions`);
}

export function rollbackAgent(id: string, versionId: string): Promise<AgentData> {
  return request(REGISTRY_URL, `/agents/${id}/rollback`, {
    method: "POST",
    body: JSON.stringify({ version_id: versionId }),
  });
}

export function getPolicies(): Promise<{ policies: PolicyData[] }> {
  return request(API_URL, "/policies");
}

export function createPolicy(data: Record<string, unknown>): Promise<PolicyData> {
  return request(API_URL, "/policies", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export function updatePolicy(id: string, data: Record<string, unknown>): Promise<PolicyData> {
  return request(API_URL, `/policies/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
}

export function deletePolicy(id: string): Promise<void> {
  return request(API_URL, `/policies/${id}`, { method: "DELETE" });
}

export function getCostSummary(params?: Record<string, string>) {
  const query = params ? `?${new URLSearchParams(params)}` : "";
  return request(AUDIT_URL, `/costs${query}`);
}

export function getAuditEvents(params?: Record<string, string>) {
  const query = params ? `?${new URLSearchParams(params)}` : "";
  return request(AUDIT_URL, `/events${query}`);
}

export interface AgentRequestData {
  request_id: string;
  timestamp: string;
  agent_id: string;
  team_id: string;
  project_id: string;
  provider: string;
  model: string;
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  cost_usd: number;
  latency_ms: number;
  status: string;
  policy_decision: string;
  prompt_text?: string;
  response_text?: string;
}

export function getAgentRequests(): Promise<{ requests: AgentRequestData[]; total: number }> {
  return request(AUDIT_URL, "/requests");
}

export interface KillSwitchRule {
  id: string;
  name: string;
  scope: string;
  scope_id: string;
  threshold_amount: number;
  threshold_window: string;
  action: string;
  enabled: boolean;
  created_at: string;
}

export function getKillSwitchRules(): Promise<{ rules: KillSwitchRule[] }> {
  return request(API_URL, "/killswitch/rules");
}

export function createKillSwitchRule(data: Record<string, unknown>): Promise<KillSwitchRule> {
  return request(API_URL, "/killswitch/rules", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export function updateKillSwitchRule(id: string, data: Record<string, unknown>): Promise<KillSwitchRule> {
  return request(API_URL, `/killswitch/rules/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
}

export function deleteKillSwitchRule(id: string): Promise<void> {
  return request(API_URL, `/killswitch/rules/${id}`, { method: "DELETE" });
}

export interface TeamData {
  id: string;
  name: string;
  org_id: string;
  budget_limit_monthly: number;
  created_at: string;
  updated_at: string;
}

export interface ProjectData {
  id: string;
  name: string;
  team_id: string;
  budget_limit_monthly: number;
  created_at: string;
  updated_at: string;
}

export function getTeams(): Promise<{ teams: TeamData[] }> {
  return request(API_URL, "/teams");
}

export function createTeam(data: Record<string, unknown>): Promise<TeamData> {
  return request(API_URL, "/teams", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export function updateTeam(id: string, data: Record<string, unknown>): Promise<TeamData> {
  return request(API_URL, `/teams/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
}

export function deleteTeam(id: string): Promise<void> {
  return request(API_URL, `/teams/${id}`, { method: "DELETE" });
}

export function getProjects(teamId?: string): Promise<{ projects: ProjectData[] }> {
  if (teamId) {
    return request(API_URL, `/teams/${teamId}/projects`);
  }
  return request(API_URL, "/projects");
}

export function createProject(teamId: string, data: Record<string, unknown>): Promise<ProjectData> {
  return request(API_URL, `/teams/${teamId}/projects`, {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export function updateProject(id: string, data: Record<string, unknown>): Promise<ProjectData> {
  return request(API_URL, `/projects/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
}

export function deleteProject(id: string): Promise<void> {
  return request(API_URL, `/projects/${id}`, { method: "DELETE" });
}

export interface APIKeyData {
  id: string;
  name: string;
  key_prefix: string;
  key?: string;
  created_at: string;
  expires_at?: string;
  revoked: boolean;
}

export function getAPIKeys(): Promise<{ api_keys: APIKeyData[] }> {
  return request(API_URL, "/api-keys");
}

export function createAPIKey(data: Record<string, unknown>): Promise<APIKeyData & { key: string }> {
  return request(API_URL, "/api-keys", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export function deleteAPIKey(id: string): Promise<void> {
  return request(API_URL, `/api-keys/${id}`, { method: "DELETE" });
}

const AUDIT_URL =
  process.env.NEXT_PUBLIC_AUDIT_URL || "http://localhost:8083/api/v1/audit";

export interface AuditEventData {
  event_id: string;
  timestamp: string;
  agent_id: string;
  event_type: string;
  action: string;
  resource: string;
  decision: string;
  correlation_id: string;
  prompt_hash?: string;
  response_hash?: string;
  reasoning_chain?: string;
  metadata_json?: string;
  prompt_text?: string;
  response_text?: string;
}

export function getAuditEventsFromService(): Promise<{ events: AuditEventData[]; total: number }> {
  return request(AUDIT_URL, "/events");
}

export function getDashboardMetrics(): Promise<{
  agents: { agents: AgentData[]; total: number };
  policies: { policies: PolicyData[] };
}> {
  return Promise.all([getAgents(), getPolicies()]).then(([agents, policies]) => ({
    agents,
    policies,
  }));
}

export interface PricingData {
  id: string;
  provider: string;
  model: string;
  input_cost_per_token: number;
  output_cost_per_token: number;
  updated_at: string;
}

export function getPricing(): Promise<{ pricing: PricingData[] }> {
  return request(API_URL, "/pricing");
}

export function refreshPricing(): Promise<{ message: string }> {
  return request(API_URL, "/pricing/refresh", { method: "POST" });
}

export function updatePricing(id: string, data: Record<string, unknown>): Promise<{ message: string }> {
  return request(API_URL, `/pricing/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
}
