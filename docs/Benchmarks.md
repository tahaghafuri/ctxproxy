# Benchmarks

All measurements below were collected from the reproducible benchmark suite in [`internal/optimizer/benchmark_test.go`](../internal/optimizer/benchmark_test.go).

> **Important:** `ctxproxy` uses a fast character-based estimator (~4 UTF-8 runes per token) rather than a provider-specific BPE tokenizer. Token counts and savings percentages are **estimated tokens**, not exact provider-billed tokens.

## Environment
- **Go version:** `go1.26.4 windows/amd64`
- **Iterations:** 200 runs per fixture for latency percentiles (`TestBenchmarkSummaryReport`)

## Reproducible Commands

```bash
# Latency distribution (p50, p95, p99) and payload size/token estimates
go test -run TestBenchmarkSummaryReport -v ./internal/optimizer

# Standard Go microbenchmarks with memory allocations
go test -bench=. -benchmem -benchtime=500ms ./internal/optimizer
```

## Measured Results

| Fixture | Original Bytes | Optimized Bytes | Est. Tokens Before | Est. Tokens After | Est. Savings | Dedup Hits | Trimmed Blocks | p50 (ms) | p95 (ms) | p99 (ms) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `Anthropic_Short` | 195 | 195 | 49 | 49 | 0.00% | 0 | 0 | 0.000 | 0.054 | 5.038 |
| `Anthropic_RepeatedFiles` | 11,888 | 9,150 | 2,972 | 2,288 | 23.01% | 2 | 0 | 0.233 | 9.062 | 68.485 |
| `OpenAI_CodingAgent` | 10,135 | 3,571 | 2,534 | 893 | 64.76% | 2 | 1 | 0.000 | 7.700 | 17.395 |

## Methodology & Limitations
- **Short conversations:** Payloads below `CTXPROXY_MIN_DEDUP_TOKENS` (default 120) are not deduplicated or trimmed; only JSON unmarshal/check overhead applies.
- **Repeated files:** Keeping the newest copy and replacing earlier identical blocks yields ~23% estimated savings on the 7-turn fixture.
- **Coding-agent logs:** Combining deduplication with trimming of old non-error tool outputs yields ~64.8% estimated savings while preserving error/panic traces.
- **Upstream network latency:** These benchmarks measure in-process CPU optimization overhead only, not upstream LLM API network round-trip time.
