# Configuration

All settings are environment variables.

| Variable | Default | Description |
|----------|---------|-------------|
| `CTXPROXY_ADDR` | `:8080` | Listen address |
| `ANTHROPIC_UPSTREAM` | `https://api.anthropic.com` | Anthropic base URL |
| `OPENAI_UPSTREAM` | `https://api.openai.com` | OpenAI base URL |
| `CTXPROXY_RECENT_TURNS` | `4` | Newest turns never trimmed |
| `CTXPROXY_MIN_DEDUP_TOKENS` | `120` | Min size for dedup |
| `CTXPROXY_MIN_TRIM_TOKENS` | `350` | Min size for old tool trim |
| `CTXPROXY_ENABLE_CACHE` | `true` | Inject Anthropic `cache_control` |
| `CTXPROXY_VERBOSE` | `false` | Log every request |
| `CTXPROXY_SESSION_TTL` | `2h` | Idle session lifetime |
| `CTXPROXY_MAX_SESSIONS` | `5000` | Soft session cap |

## Endpoints

| Path | Method | Description |
|------|--------|-------------|
| `/_ctxproxy/health` | GET | Liveness |
| `/_ctxproxy/stats` | GET | Aggregate + recent metrics |
| `/*` | * | Transparent proxy |
