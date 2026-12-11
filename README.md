# ctxproxy

**Transparent reverse proxy that optimizes LLM context for Anthropic & OpenAI agents.**

Saves tokens. Keeps Anthropic prompt cache stable. Zero changes to your agent code.

```bash
# Point your agent at localhost:8080 instead of api.anthropic.com / api.openai.com
ctxproxy
```

---

## Why?

Long-running coding agents (Cursor, Claude Code, Aider, Continue, custom loops…) keep re-sending the same large files, tool outputs, and system prompts on every turn.

That burns tokens, money, and latency — and often breaks Anthropic’s prompt caching because the prefix changes slightly between requests.

**ctxproxy** sits in front of the API and:

| Feature | What it does |
|---------|--------------|
| **Exact dedup** | Detects identical content blocks (files, tool results) and replaces earlier copies with a short placeholder. Latest copy is always kept intact. |
| **Smart trim** | Compresses old, non-error tool outputs that are no longer useful. Errors and recent turns are never touched. |
| **Sticky transforms** | Remembers previous decisions per session so cached prefixes stay **byte-for-byte identical** across turns → Anthropic prompt cache actually hits. |
| **Cache injection** | Automatically adds `cache_control: {type: "ephemeral"}` on large system prompts and stable message breakpoints. |
| **Stats** | Live metrics: tokens saved, overhead, cache hits. |

Overhead is typically **< 5 ms**. Zero data loss on the latest turn.

---

## Quick Start

### Install

```bash
go install github.com/tahaghafuri/ctxproxy/cmd/ctxproxy@latest
```

Or with Docker:

```bash
docker run --rm -p 8080:8080 ghcr.io/tahaghafuri/ctxproxy:latest
```

### Run

```bash
ctxproxy
# listening on :8080
```

### Point your agent at it

| Provider  | Original base URL              | Use instead              |
|-----------|--------------------------------|--------------------------|
| Anthropic | `https://api.anthropic.com`    | `http://localhost:8080`  |
| OpenAI    | `https://api.openai.com`       | `http://localhost:8080`  |

Your API keys still go in the normal headers (`x-api-key`, `Authorization`, etc.). ctxproxy just forwards them.

**Claude Code / Cursor / similar:** set the base URL / proxy env to `http://localhost:8080`.

---

## Example savings

On a realistic multi-turn coding session that repeatedly includes the same large files and tool outputs:

| Metric            | Value      |
|-------------------|------------|
| Tokens before     | ~62 000    |
| Tokens after      | ~31 000    |
| **Savings**       | **~50%**   |
| Overhead          | < 5 ms   |
| Cache injected    | yes        |

Exact numbers depend on how repetitive your agent’s context is. Check live stats:

```bash
curl http://localhost:8080/_ctxproxy/stats | jq
```

---

## How it works

1. Agent sends a normal Anthropic `/v1/messages` or OpenAI `/v1/chat/completions` request to ctxproxy.
2. ctxproxy parses the JSON, walks messages **from newest to oldest**.
3. For each large text / tool_result block:
   - If the exact content was already seen **later** in the same request → replace with a short “duplicate omitted” marker.
   - If it’s an old tool output and not an error → trim to a short preview (sticky per session).
   - If the block is already locked in a previous cached prefix → leave it completely untouched.
4. For Anthropic: inject `cache_control` on the system prompt (if large) and on the second-to-last message (stable breakpoint).
5. Forward the optimized body upstream and stream the response back (SSE supported).

Session state is kept in memory and automatically pruned after idle TTL.

---

## Configuration

All settings are environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `CTXPROXY_ADDR` | `:8080` | Listen address |
| `ANTHROPIC_UPSTREAM` | `https://api.anthropic.com` | Anthropic API base |
| `OPENAI_UPSTREAM` | `https://api.openai.com` | OpenAI API base |
| `CTXPROXY_RECENT_TURNS` | `4` | Number of newest turns that are never trimmed |
| `CTXPROXY_MIN_DEDUP_TOKENS` | `120` | Min estimated tokens before a block is considered for dedup |
| `CTXPROXY_MIN_TRIM_TOKENS` | `350` | Min tokens before old tool output is trimmed |
| `CTXPROXY_ENABLE_CACHE` | `true` | Inject Anthropic `cache_control` |
| `CTXPROXY_VERBOSE` | `false` | Log every optimization |
| `CTXPROXY_SESSION_TTL` | `2h` | Idle session prune time |
| `CTXPROXY_MAX_SESSIONS` | `5000` | Soft cap on concurrent sessions |

---

## Endpoints

| Path | Method | Description |
|------|--------|-------------|
| `/_ctxproxy/health` | GET | Liveness |
| `/_ctxproxy/stats` | GET | Aggregate + recent metrics (JSON) |
| `/*` | * | Transparent proxy to Anthropic / OpenAI |

---

## Development

```bash
git clone https://github.com/tahaghafuri/ctxproxy
cd ctxproxy
make test
make build
./bin/ctxproxy
```

```bash
make docker
make docker-run
```

---

## Design principles

- **Zero data loss** on the latest turn — the agent always sees the full current context.
- **Byte-stable prefixes** — critical for Anthropic prompt caching to actually work.
- **Transparent** — no SDK changes, no agent code changes.
- **Fast** — pure Go, no tokenizer dependency, sub-5 ms typical overhead.
- **Safe defaults** — errors and recent turns are never trimmed.

---

## Roadmap

- [ ] Optional LLM-based summarization of very long old turns
- [ ] Redis / durable session store
- [ ] Prometheus metrics endpoint
- [ ] OpenAI prompt caching support when available
- [ ] Native binary releases via GoReleaser

---

## License

MIT

---

**If this saves you money or latency, a star helps others find it.**
