# Security & Operational Safety

## Trust Boundary
`ctxproxy` sits between your local AI coding agent and upstream LLM APIs. Because it deduplicates and trims conversation history, it reads request JSON payloads (prompts, source code snippets, and tool outputs) in memory.

## Defaults
- **Localhost-only bind (`127.0.0.1:8080`):** Direct host execution binds only to loopback so other machines on your network cannot send requests through your proxy.
- **Docker bind (`:8080`):** The container image sets `CTXPROXY_ADDR=:8080` so Docker port mapping (`-p 127.0.0.1:8080:8080`) works. Always bind published Docker ports to `127.0.0.1` on shared hosts.
- **Body size limit:** `CTXPROXY_MAX_BODY_BYTES` defaults to 32 MiB (`33554432` bytes) and returns `413 Request Entity Too Large` if exceeded.
- **No credential logging:** `Authorization` and `x-api-key` headers are forwarded to the upstream and are never logged.
- **Non-root container:** The Docker image runs as unprivileged user `ctxproxy` (UID `10001`).
