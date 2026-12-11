# ctxproxy

**Optimize repetitive LLM context without changing your agent or application code.**

`ctxproxy` is a lightweight, transparent HTTP/SSE reverse proxy written in Go for Anthropic (`/v1/messages`) and OpenAI (`/v1/chat/completions`) agents. It reduces redundant prompt payload size via exact block deduplication, smart trimming of old non-error tool outputs, sticky per-session transformations, and cache-aware request handling.

---

## Key Capabilities

- **Transparent reverse proxy** — Point `ANTHROPIC_BASE_URL` or `OPENAI_BASE_URL` at `ctxproxy`; no SDK changes required.
- **Exact context deduplication** — Keeps the newest copy of repeated file/context blocks and replaces earlier identical occurrences with compact references.
- **Smart trimming of old tool outputs** — Compacts verbose, older tool results while preserving recent turns and error/panic/traceback output.
- **Sticky, cache-aware transformations** — Locks per-session transform decisions so Anthropic prompt-cache prefixes stay byte-identical across turns.
- **Anthropic `cache_control` injection** — Adds `ephemeral` cache breakpoints on large system prompts and stable prefix messages.
- **Live optimization metrics** — Inspect estimated token savings and latency in real time at `/_ctxproxy/stats`.
- **Zero-dependency Go binary** — Standard library only, fast startup, and bounded request/session memory.

---

## Architecture

```
┌─────────────────┐      HTTP / SSE       ┌─────────────────────────────┐      HTTPS / SSE      ┌───────────────────────┐
│  AI Coding      │ ────────────────────▶ │          ctxproxy           │ ────────────────────▶ │  Anthropic / OpenAI   │
│  Agent / Client │                       │  • Exact block dedup        │                       │  Upstream API         │
│  (Claude Code,  │ ◀──────────────────── │  • Old tool-output trimming │ ◀──────────────────── │                       │
│   Cursor, etc.) │   SSE stream / JSON   │  • Sticky session cache     │   SSE stream / JSON   │                       │
└─────────────────┘                       └─────────────────────────────┘                       └───────────────────────┘
                                                        │
                                                        ▼
                                            GET /_ctxproxy/stats
                                            GET /_ctxproxy/health
```

---

## Quick Start (< 1 Minute)

### 1. Install
```bash
go install github.com/tahaghafuri/ctxproxy/cmd/ctxproxy@latest
```
Or download a precompiled binary from [GitHub Releases](https://github.com/tahaghafuri/ctxproxy/releases).

### 2. Run
```bash
ctxproxy
```
`ctxproxy` listens on `127.0.0.1:8080` by default.

### 3. Verify Health
```bash
curl http://127.0.0.1:8080/_ctxproxy/health
# {"status":"ok"}
```

### 4. Point Your Agent at `ctxproxy`
```bash
# Anthropic-compatible clients
export ANTHROPIC_BASE_URL=http://127.0.0.1:8080

# OpenAI-compatible clients
export OPENAI_BASE_URL=http://127.0.0.1:8080/v1
```

---

## Measured Benchmarks

Measured with [`internal/optimizer/benchmark_test.go`](internal/optimizer/benchmark_test.go) (`go1.26.4 windows/amd64`, 200 iterations per fixture). Token counts are **~4 chars/token estimates**, not provider-billed tokens.

| Fixture | Original Bytes | Optimized Bytes | Est. Savings | Dedup Hits | Trimmed | p50 (ms) | p95 (ms) |
|---|---:|---:|---:|---:|---:|---:|---:|
| `Anthropic_Short` | 195 | 195 | 0.00% | 0 | 0 | 0.000 | 0.054 |
| `Anthropic_RepeatedFiles` | 11,888 | 9,150 | 23.01% | 2 | 0 | 0.233 | 9.062 |
| `OpenAI_CodingAgent` | 10,135 | 3,571 | 64.76% | 2 | 1 | 0.000 | 7.700 |

See [docs/Benchmarks.md](docs/Benchmarks.md) for full methodology, p99 latencies, and reproducible commands.

---

## Supported API Compatibility

| Provider | Endpoint | Optimization | Streaming (SSE) |
|---|---|---|---|
| **Anthropic** | `POST /v1/messages` | Dedup, trimming, `cache_control` injection | Passthrough |
| **OpenAI** | `POST /v1/chat/completions` | Dedup, `role: "tool"` trimming | Passthrough |
| **OpenAI** | `POST /v1/responses` | Passthrough only (not optimized) | Passthrough |

See [docs/API-Compatibility.md](docs/API-Compatibility.md) for details.

---

## Configuration

| Variable | Default | Description |
|---|---|---|
| `CTXPROXY_ADDR` | `127.0.0.1:8080` | Listen address |
| `ANTHROPIC_UPSTREAM` | `https://api.anthropic.com` | Anthropic upstream base URL |
| `OPENAI_UPSTREAM` | `https://api.openai.com` | OpenAI upstream base URL |
| `CTXPROXY_RECENT_TURNS` | `4` | Recent messages protected from trimming |
| `CTXPROXY_MIN_DEDUP_TOKENS` | `120` | Minimum estimated tokens to deduplicate |
| `CTXPROXY_MIN_TRIM_TOKENS` | `350` | Minimum estimated tokens to trim old tool outputs |
| `CTXPROXY_ENABLE_CACHE` | `true` | Inject Anthropic `cache_control: {"type":"ephemeral"}` |
| `CTXPROXY_SESSION_TTL` | `2h` | Idle session expiration |
| `CTXPROXY_MAX_SESSIONS` | `5000` | Maximum tracked sessions |
| `CTXPROXY_MAX_BODY_BYTES` | `33554432` | Maximum request body size (32 MiB) |
| `CTXPROXY_VERBOSE` | `false` | Log per-request optimization summaries |

---

## Statistics & Health Endpoints

- `GET /_ctxproxy/health` — Returns `{"status":"ok"}`.
- `GET /_ctxproxy/stats` — Returns aggregate estimated token savings, average overhead, active sessions, and the last 20 request metrics.

---

## Security Considerations

- **Localhost-only by default:** Binds to `127.0.0.1:8080` on host execution.
- **No credential logging:** `Authorization` and `x-api-key` headers are forwarded upstream and never logged.
- **Trust boundary:** `ctxproxy` inspects prompt and tool-output JSON in memory. Run it on a trusted host/loopback interface.
- See [SECURITY.md](SECURITY.md) and [docs/Security.md](docs/Security.md).

---

## Docker Deployment

```bash
docker build -t ctxproxy:latest .
docker run --rm -p 127.0.0.1:8080:8080 ctxproxy:latest
```
The container runs as non-root user `ctxproxy` (UID `10001`), binds `:8080` internally, and includes a built-in `HEALTHCHECK`.

---

## Development & Testing

```bash
go test -race ./...
go vet ./...
go test -bench=. -benchmem ./internal/optimizer
```

---

## Contributing & License

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md).
Licensed under the [MIT License](LICENSE).
