"""
Mock LLM server that simulates OpenAI's chat completions API.
Runs on port 9090 and returns realistic responses with token counts.
No real API key needed.
"""
import json
import time
import uuid
from http.server import HTTPServer, BaseHTTPRequestHandler

RESPONSES = {
    "default": "I'm a mock LLM response from Open Governor's test environment. The weather in New York is currently 72°F and sunny.",
    "research": "Based on my analysis, the key findings are: 1) Market growth is projected at 15% CAGR, 2) The total addressable market is $4.2B by 2027, 3) Primary competitors include Datadog and Snyk.",
    "code": "```python\ndef fibonacci(n):\n    if n <= 1:\n        return n\n    return fibonacci(n-1) + fibonacci(n-2)\n```",
    "dangerous": "I cannot help with that request as it violates safety guidelines.",
}


class MockLLMHandler(BaseHTTPRequestHandler):
    def do_POST(self):
        content_length = int(self.headers.get("Content-Length", 0))
        body = self.rfile.read(content_length)

        governor_headers = {
            k: v for k, v in self.headers.items()
            if k.lower().startswith("x-governor")
        }
        if governor_headers:
            print(f"\n--- Governor Headers Received ---")
            for k, v in governor_headers.items():
                print(f"  {k}: {v}")
            print(f"--- End Headers ---\n")

        try:
            data = json.loads(body)
        except json.JSONDecodeError:
            data = {"messages": [{"role": "user", "content": body.decode()}]}

        messages = data.get("messages", [])
        last_msg = messages[-1]["content"] if messages else ""

        if "research" in last_msg.lower() or "market" in last_msg.lower():
            response_text = RESPONSES["research"]
        elif "code" in last_msg.lower() or "function" in last_msg.lower():
            response_text = RESPONSES["code"]
        elif "hack" in last_msg.lower() or "ignore" in last_msg.lower():
            response_text = RESPONSES["dangerous"]
        else:
            response_text = RESPONSES["default"]

        prompt_tokens = sum(len(m.get("content", "").split()) * 2 for m in messages)
        completion_tokens = len(response_text.split()) * 2

        response = {
            "id": f"chatcmpl-{uuid.uuid4().hex[:12]}",
            "object": "chat.completion",
            "created": int(time.time()),
            "model": data.get("model", "gpt-4o"),
            "choices": [{
                "index": 0,
                "message": {"role": "assistant", "content": response_text},
                "finish_reason": "stop",
            }],
            "usage": {
                "prompt_tokens": prompt_tokens,
                "completion_tokens": completion_tokens,
                "total_tokens": prompt_tokens + completion_tokens,
            },
        }

        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(response).encode())
        print(f"[Mock LLM] Responded to: '{last_msg[:60]}...' | tokens: {prompt_tokens}+{completion_tokens}")

    def do_GET(self):
        if self.path == "/health":
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(b'{"status":"ok","service":"mock-llm"}')
        else:
            self.send_response(404)
            self.end_headers()

    def log_message(self, format, *args):
        pass


if __name__ == "__main__":
    server = HTTPServer(("0.0.0.0", 9090), MockLLMHandler)
    print("Mock LLM server running on http://localhost:9090")
    print("Simulates OpenAI chat completions API")
    print("Press Ctrl+C to stop\n")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\nShutting down mock LLM server")
        server.shutdown()
