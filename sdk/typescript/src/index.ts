interface GovernorClientOptions {
  proxyUrl: string;
  agentToken: string;
  agentId?: string;
  teamId?: string;
  projectId?: string;
}

interface TokenResponse {
  token: string;
  expires_at: number;
}

const PROVIDER_TARGETS: Record<string, string> = {
  openai: "https://api.openai.com",
  anthropic: "https://api.anthropic.com",
  google: "https://generativelanguage.googleapis.com",
};

export class GovernorClient {
  private proxyUrl: string;
  private agentToken: string;
  private agentId?: string;
  private teamId?: string;
  private projectId?: string;

  constructor(options: GovernorClientOptions) {
    this.proxyUrl = options.proxyUrl.replace(/\/+$/, "");
    this.agentToken = options.agentToken;
    this.agentId = options.agentId;
    this.teamId = options.teamId;
    this.projectId = options.projectId;
  }

  async chat(
    provider: string,
    model: string,
    messages: Array<{ role: string; content: string }>,
    options?: Record<string, any>,
  ): Promise<any> {
    const target = options?.target ?? PROVIDER_TARGETS[provider] ?? "";
    const filteredOptions = { ...options };
    delete filteredOptions.target;

    return this.request("POST", "/v1/proxy/chat/completions", {
      messages,
      model,
      ...filteredOptions,
    }, {
      "X-Governor-Target": target,
      "X-Governor-Provider": provider,
      "X-Governor-Model": model,
    });
  }

  async getToken(provider: string, ttlSeconds: number = 300): Promise<TokenResponse> {
    return this.request("POST", "/v1/token", {
      agent_id: this.agentId,
      provider,
      ttl_seconds: ttlSeconds,
    });
  }

  async register(
    name: string,
    modelProvider: string,
    modelName: string,
    config?: Record<string, any>,
  ): Promise<any> {
    const body: Record<string, any> = {
      name,
      model_provider: modelProvider,
      model_name: modelName,
      team_id: this.teamId ?? "",
      project_id: this.projectId ?? "",
    };
    if (config !== undefined) {
      body.config_json = config;
    }
    return this.request("POST", "/v1/agents", body);
  }

  async getStatus(): Promise<any> {
    return this.request("GET", `/v1/agents/${this.agentId}`);
  }

  private buildPassport(): string {
    return JSON.stringify({
      agent_id: this.agentId ?? "",
      team_id: this.teamId ?? "",
      project_id: this.projectId ?? "",
      instance_id: "default",
      timestamp: Math.floor(Date.now() / 1000),
    });
  }

  private async request(
    method: string,
    path: string,
    body?: any,
    extraHeaders?: Record<string, string>,
  ): Promise<any> {
    const url = `${this.proxyUrl}${path}`;
    const headers: Record<string, string> = {
      "Authorization": `Bearer ${this.agentToken}`,
      "X-Governor-Passport": this.buildPassport(),
      "Content-Type": "application/json",
      ...extraHeaders,
    };

    const init: RequestInit = { method, headers };
    if (body !== undefined) {
      init.body = JSON.stringify(body);
    }

    const response = await fetch(url, init);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(`Governor request failed (${response.status}): ${text}`);
    }
    return response.json();
  }
}
