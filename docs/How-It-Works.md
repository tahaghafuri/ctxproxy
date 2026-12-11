# How it works

## Request path

1. Your agent sends a normal Anthropic `/v1/messages` or OpenAI `/v1/chat/completions` request to **ctxproxy** (instead of the public API host).
2. ctxproxy reads the JSON body and walks `messages` **from newest → oldest**.
3. For each large text / `tool_result` block:
   - **Dedup**: if the exact same content appears again later in this request, earlier copies become a short placeholder.
   - **Trim**: old tool outputs that are not errors are replaced with a short sticky preview (remembered per session).
   - **Untouched**: blocks already locked into a previous cached prefix are never mutated again.
4. For Anthropic: inject `cache_control: {"type":"ephemeral"}` on a large system prompt and on the second-to-last message (stable breakpoint).
5. Forward the optimized body upstream; stream SSE responses back unchanged.

## Session state

Sticky transforms and untouched hashes are stored in memory, keyed by `X-Session-ID` (or client address). Idle sessions are pruned after `CTXPROXY_SESSION_TTL` (default 2h).

## Why cache stability matters

Anthropic prompt caching only hits when the **prefix bytes** match previous requests. If an optimizer rewrites old messages differently each turn, the cache misses. ctxproxy’s sticky maps keep those decisions fixed for the life of the session.
