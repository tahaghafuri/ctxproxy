# Troubleshooting

## 1. `413 Request Entity Too Large`
Your agent sent a request larger than `CTXPROXY_MAX_BODY_BYTES` (default 32 MiB). Increase it via:
```bash
export CTXPROXY_MAX_BODY_BYTES=67108864 # 64 MiB
```

## 2. Port already in use
Change the bind address:
```bash
export CTXPROXY_ADDR=127.0.0.1:8081
```

## 3. Verifying health and optimization stats
```bash
curl http://127.0.0.1:8080/_ctxproxy/health
curl http://127.0.0.1:8080/_ctxproxy/stats
```
