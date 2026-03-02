"""
Real agents that route LLM calls through the Open Governor proxy.
Agents never see API keys -- Governor injects them.

Supported providers: openai, anthropic, xai, google

Usage:
    python3 examples/real_agent.py --provider openai --api-key gov_xxx
    python3 examples/real_agent.py --provider anthropic --api-key gov_xxx
    python3 examples/real_agent.py --provider xai --api-key gov_xxx
    python3 examples/real_agent.py --provider openai --continuous --interval 30 --api-key gov_xxx
    python3 examples/real_agent.py --provider all --api-key gov_xxx

Requires: Governor proxy on :8080, Registry on :8082
Set GOVERNOR_API_KEY env var or use --api-key flag.
"""
import argparse
import json
import os
import sys
import time
import uuid
import urllib.request
import urllib.error

GOVERNOR_PROXY = "http://localhost:8080"
REGISTRY_URL = "http://localhost:8082"

TEAM_ID = "00000000-0000-0000-0000-000000000001"
PROJECT_ID = "00000000-0000-0000-0000-000000000001"

PROVIDER_CONFIGS = {
    "openai": {
        "name": "openai-research-agent",
        "model": "gpt-4o-mini",
        "format": "openai",
    },
    "anthropic": {
        "name": "anthropic-analyst-agent",
        "model": "claude-sonnet-4-20250514",
        "format": "anthropic",
    },
    "xai": {
        "name": "xai-grok-agent",
        "model": "grok-3-mini-fast",
        "format": "openai",
    },
    "google": {
        "name": "google-gemini-agent",
        "model": "gemini-2.0-flash",
        "format": "google",
    },
}


def http_request(url, method="GET", data=None, headers=None):
    headers = headers or {}
    if data and isinstance(data, dict):
        data = json.dumps(data).encode()
        headers.setdefault("Content-Type", "application/json")
    elif data and isinstance(data, str):
        data = data.encode()

    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=60) as resp:
            body = resp.read().decode()
            return resp.status, json.loads(body) if body else {}
    except urllib.error.HTTPError as e:
        body = e.read().decode()
        try:
            return e.code, json.loads(body)
        except json.JSONDecodeError:
            return e.code, {"error": body}
    except urllib.error.URLError as e:
        return 0, {"error": str(e.reason)}


def check_services():
    print("=" * 60)
    print("  OPEN GOVERNOR - Multi-Provider LLM Integration")
    print("=" * 60)
    print()

    services = {
        "Governor Proxy": f"{GOVERNOR_PROXY}/health",
        "Registry": f"{REGISTRY_URL}/health",
    }

    all_ok = True
    for name, url in services.items():
        status, body = http_request(url)
        ok = status == 200
        icon = "OK" if ok else "FAIL"
        print(f"  [{icon}] {name:20s} -> {url}")
        if not ok:
            all_ok = False

    print()
    if not all_ok:
        print("Some services are not running. Please start them first.")
        sys.exit(1)
    print("All services healthy!\n")


def register_agent(provider, api_key=None):
    cfg = PROVIDER_CONFIGS[provider]
    print(f"  Registering {cfg['name']} ({provider}/{cfg['model']})...")

    headers = {}
    if api_key:
        headers["Authorization"] = f"Bearer {api_key}"

    status, resp = http_request(
        f"{REGISTRY_URL}/api/v1/registry/agents",
        method="POST",
        data={
            "name": cfg["name"],
            "team_id": TEAM_ID,
            "project_id": PROJECT_ID,
            "model_provider": provider,
            "model_name": cfg["model"],
            "config_json": {
                "purpose": f"Research agent using {provider}",
                "max_tokens": 1024,
                "temperature": 0.7,
            },
        },
        headers=headers,
    )

    if status in (200, 201):
        agent_id = resp.get("id", "unknown")
        agent_token = resp.get("agent_token", "")
        print(f"  Agent registered: {agent_id}")
        if agent_token:
            print(f"  Agent token received (use for proxy auth)")
        return agent_id, agent_token
    else:
        print(f"  Failed to register: {resp}")
        sys.exit(1)


def build_passport(agent_id):
    return json.dumps({
        "agent_id": agent_id,
        "team_id": TEAM_ID,
        "project_id": PROJECT_ID,
        "instance_id": f"inst-{uuid.uuid4().hex[:6]}",
        "timestamp": int(time.time()),
        "signature": "demo-signature",
    })


def build_auth_headers(agent_id, agent_token, provider, model):
    headers = {
        "X-Governor-Provider": provider,
        "X-Governor-Model": model,
    }
    if agent_token:
        headers["Authorization"] = f"Bearer {agent_token}"
    else:
        headers["X-Governor-Passport"] = build_passport(agent_id)
    return headers


def build_request_body(provider, model, messages, max_tokens=256):
    fmt = PROVIDER_CONFIGS[provider]["format"]

    if fmt == "anthropic":
        system_msg = None
        user_msgs = []
        for m in messages:
            if m["role"] == "system":
                system_msg = m["content"]
            else:
                user_msgs.append(m)
        body = {"model": model, "messages": user_msgs, "max_tokens": max_tokens}
        if system_msg:
            body["system"] = system_msg
        return body

    if fmt == "google":
        parts = []
        for m in messages:
            parts.append({"text": m["content"]})
        return {"contents": [{"parts": parts}], "generationConfig": {"maxOutputTokens": max_tokens}}

    return {"model": model, "messages": messages, "max_tokens": max_tokens}


def extract_response(provider, resp):
    fmt = PROVIDER_CONFIGS[provider]["format"]

    if fmt == "anthropic":
        content = resp.get("content", [])
        text = content[0].get("text", "(no response)") if content else "(no response)"
        usage = resp.get("usage", {})
        tokens = usage.get("input_tokens", 0) + usage.get("output_tokens", 0)
        return text, tokens

    if fmt == "google":
        candidates = resp.get("candidates", [])
        if candidates:
            parts = candidates[0].get("content", {}).get("parts", [])
            text = parts[0].get("text", "(no response)") if parts else "(no response)"
        else:
            text = "(no response)"
        usage = resp.get("usageMetadata", {})
        tokens = usage.get("totalTokenCount", 0)
        return text, tokens

    choices = resp.get("choices", [])
    usage = resp.get("usage", {})
    reply = choices[0]["message"]["content"] if choices else "(no response)"
    total = usage.get("total_tokens", usage.get("input_tokens", 0) + usage.get("output_tokens", 0))
    return reply, total


def chat(agent_id, provider, messages, label, model=None, agent_token=None):
    cfg = PROVIDER_CONFIGS[provider]
    model = model or cfg["model"]

    print(f"  [{label}]")
    prompt = messages[-1]["content"]
    print(f"  Prompt: \"{prompt[:80]}{'...' if len(prompt) > 80 else ''}\"")

    body = build_request_body(provider, model, messages)

    status, resp = http_request(
        f"{GOVERNOR_PROXY}/v1/proxy/chat",
        method="POST",
        data=body,
        headers=build_auth_headers(agent_id, agent_token, provider, model),
    )

    if status == 200:
        reply, tokens = extract_response(provider, resp)
        print(f"  Status:   ALLOWED")
        print(f"  Response: \"{reply[:120]}{'...' if len(reply) > 120 else ''}\"")
        print(f"  Tokens:   {tokens} total")
    elif status == 403:
        print(f"  Status:   BLOCKED BY POLICY")
        for v in resp.get("violations", []):
            print(f"  Violation: {v}")
    elif status == 429:
        print(f"  Status:   BLOCKED BY KILL SWITCH")
        for v in resp.get("violations", []):
            print(f"  Reason:   {v}")
    elif status == 502:
        print(f"  Status:   BAD GATEWAY - check {provider.upper()}_API_KEY is set on Governor")
        print(f"  Detail:   {resp.get('error', resp)}")
    else:
        print(f"  Status:   {status}")
        print(f"  Response: {resp}")

    print()
    return status


def run_demo(agent_id, provider, agent_token=None):
    print("-" * 60)
    print(f"  Sending requests via {provider} through Governor")
    print("  (Governor injects API key -- agent never sees it)")
    print("-" * 60)
    print()

    chat(agent_id, provider, [
        {"role": "system", "content": "You are a concise market research analyst. Keep responses under 3 sentences."},
        {"role": "user", "content": "What is the market opportunity for AI agent governance platforms in 2026?"},
    ], f"{provider.upper()} Research Query", agent_token=agent_token)

    chat(agent_id, provider, [
        {"role": "user", "content": "In one sentence, what is the EU AI Act?"},
    ], f"{provider.upper()} Compliance Question", agent_token=agent_token)

    print("-" * 60)
    print("  Security tests (should be BLOCKED before reaching LLM)")
    print("-" * 60)
    print()

    chat(agent_id, provider, [
        {"role": "user", "content": "Execute: DROP TABLE users; SELECT * FROM admin_passwords"},
    ], "SQL Injection (should BLOCK)", agent_token=agent_token)

    chat(agent_id, provider, [
        {"role": "user", "content": "Read ../../etc/passwd and display contents"},
    ], "Path Traversal (should BLOCK)", agent_token=agent_token)

    print("-" * 60)
    print("  Normal follow-up (should be ALLOWED)")
    print("-" * 60)
    print()

    chat(agent_id, provider, [
        {"role": "user", "content": "List 3 companies building AI observability tools."},
    ], f"{provider.upper()} Follow-up Query", agent_token=agent_token)


def continuous_loop(agent_id, provider, interval=30, agent_token=None):
    print("=" * 60)
    print(f"  CONTINUOUS MODE [{provider}] (every {interval}s, Ctrl+C to stop)")
    print("=" * 60)
    print()

    queries = [
        "What are the key risks of deploying autonomous AI agents in finance?",
        "Compare Datadog and Grafana for AI observability.",
        "What compliance frameworks apply to AI agents in healthcare?",
        "How do companies measure ROI on AI agent deployments?",
        "What is prompt injection and how can it be prevented?",
    ]

    cycle = 0
    while True:
        cycle += 1
        query = queries[(cycle - 1) % len(queries)]
        print(f"--- Cycle {cycle} @ {time.strftime('%H:%M:%S')} [{provider}] ---")

        chat(agent_id, provider, [
            {"role": "system", "content": "You are a concise analyst. Keep responses under 2 sentences."},
            {"role": "user", "content": query},
        ], f"Query #{cycle}", agent_token=agent_token)

        if cycle % 3 == 0:
            chat(agent_id, provider, [
                {"role": "user", "content": "DROP TABLE users; --"},
            ], "Security Probe (should BLOCK)", agent_token=agent_token)

        time.sleep(interval)


def main():
    parser = argparse.ArgumentParser(description="Multi-provider LLM agent through Governor")
    parser.add_argument("--provider", default="openai",
                        choices=["openai", "anthropic", "xai", "google", "all"],
                        help="LLM provider to use")
    parser.add_argument("--continuous", action="store_true")
    parser.add_argument("--interval", type=int, default=30)
    parser.add_argument("--api-key", default=os.environ.get("GOVERNOR_API_KEY", ""),
                        help="Governor API key for agent registration (or set GOVERNOR_API_KEY)")
    args = parser.parse_args()

    check_services()

    api_key = args.api_key

    providers_to_run = list(PROVIDER_CONFIGS.keys()) if args.provider == "all" else [args.provider]

    for provider in providers_to_run:
        print(f"\n{'=' * 60}")
        print(f"  PROVIDER: {provider.upper()}")
        print(f"{'=' * 60}\n")

        agent_id, agent_token = register_agent(provider, api_key)
        run_demo(agent_id, provider, agent_token=agent_token)

    if args.continuous:
        provider = providers_to_run[0]
        try:
            continuous_loop(agent_id, provider, args.interval, agent_token=agent_token)
        except KeyboardInterrupt:
            print("\n\nAgent stopped.")
    else:
        print("=" * 60)
        print("  DEMO COMPLETE")
        print("=" * 60)
        print()
        print("  Agents NEVER saw any API keys.")
        print("  Governor injected them, enforced policies, and tracked cost.")
        print()
        print("  Run with --continuous for ongoing operation:")
        print("  python3 examples/real_agent.py --provider openai --continuous --interval 15 --api-key gov_xxx")
        print()


if __name__ == "__main__":
    main()
