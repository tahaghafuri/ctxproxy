# API Compatibility

`ctxproxy` inspects and optimizes specific JSON chat/messages endpoints while passing all other paths through unchanged.

## Supported & Optimized Endpoints

| Provider | Endpoint | Request Features Handled | Streaming (SSE) |
|---|---|---|---|
| **Anthropic** | `POST /v1/messages` | `system` (string or array), `messages` (`string` or `[]content` with `text` and `tool_result`), `cache_control` injection (`ephemeral`) | Passthrough (`text/event-stream` flushed per chunk) |
| **OpenAI** | `POST /v1/chat/completions` | `messages` (`string` or `[]content` with `text`), `role: "tool"` trimming, `system`/`developer` preserved | Passthrough (`text/event-stream` flushed per chunk) |

## Passthrough-Only Endpoints (Not Optimized)
- OpenAI **Responses API** (`/v1/responses`) — forwarded as-is without context optimization.
- Embeddings, models list, files, batches, or other auxiliary endpoints — forwarded as-is.
- Non-POST requests — forwarded as-is.
