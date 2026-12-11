# ctxproxy Wiki

**Transparent reverse proxy that optimizes LLM context for Anthropic & OpenAI agents.**

## Pages

- [How it works](How-It-Works.md)
- [Configuration](Configuration.md)
- [Installation & Release](Installation.md)

## One-liner

```bash
go install github.com/tahaghafuri/ctxproxy/cmd/ctxproxy@latest
ctxproxy
# Point your agent (Cursor / Claude Code / Aider) at http://localhost:8080
```

## What you get

| Feature | Benefit |
|---------|---------|
| Exact dedup | Drop repeated file/tool blocks; keep the latest intact |
| Smart trim | Shrink old non-error tool output |
| Sticky transforms | Keep Anthropic prompt-cache prefixes byte-stable |
| Cache injection | Auto `cache_control` on system + stable breakpoint |
| Stats | `GET /_ctxproxy/stats` |

Typical overhead: **&lt; 5 ms**. Zero data loss on the latest turn.
