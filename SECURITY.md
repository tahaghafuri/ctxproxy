# Security Policy

## Trust Boundary
`ctxproxy` operates as an HTTP/SSE reverse proxy between your local AI coding agent and upstream LLM APIs (Anthropic / OpenAI). By design, it inspects and transforms request JSON payloads (prompts, tool calls, tool outputs) in memory.

- **Default bind address**: `127.0.0.1:8080` (localhost-only) for direct host execution.
- **Credentials**: `ctxproxy` forwards `x-api-key` and `Authorization` headers to the configured upstream and does not log raw API keys or authorization headers.
- **Request size**: Bounded by `CTXPROXY_MAX_BODY_BYTES` (default 32 MiB) to prevent unbounded memory allocation.

## Reporting a Vulnerability
Please report security issues privately via GitHub Security Advisories or by contacting the maintainer directly, rather than opening a public issue.
