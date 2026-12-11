package optimizer

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/tahaghafuri/ctxproxy/internal/config"
	"github.com/tahaghafuri/ctxproxy/internal/store"
)

func makeShortFixture() []byte {
	payload := map[string]any{
		"model": "claude-sonnet-4-20250514",
		"messages": []any{
			map[string]any{"role": "user", "content": "What does main.go do?"},
			map[string]any{"role": "assistant", "content": "It starts the HTTP server."},
			map[string]any{"role": "user", "content": "Thanks!"},
		},
	}
	b, _ := json.Marshal(payload)
	return b
}

func makeRepeatedFilesAnthropicFixture() []byte {
	fileA := strings.Repeat("package main\nfunc handle(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }\n", 18)
	fileB := strings.Repeat("type Config struct { ListenAddr string; MaxBodyBytes int64 }\n", 22)
	payload := map[string]any{
		"model":  "claude-sonnet-4-20250514",
		"system": strings.Repeat("You are an expert Go coding assistant. Follow best practices. ", 90),
		"messages": []any{
			map[string]any{"role": "user", "content": fileA},
			map[string]any{"role": "assistant", "content": "I reviewed main.go."},
			map[string]any{"role": "user", "content": fileB},
			map[string]any{"role": "assistant", "content": "I reviewed config.go."},
			map[string]any{"role": "user", "content": fileA},
			map[string]any{"role": "assistant", "content": "Updating main.go now."},
			map[string]any{"role": "user", "content": fileB},
		},
	}
	b, _ := json.Marshal(payload)
	return b
}

func makeOpenAICodingAgentFixture() []byte {
	oldLog := strings.Repeat("ok  github.com/example/pkg/subpkg  0.012s\n", 60)
	errLog := "FAIL github.com/example/pkg/auth 0.041s\npanic: nil pointer dereference\n" + strings.Repeat("goroutine 1 [running]:\n", 40)
	fileSnap := strings.Repeat("func VerifyToken(tok string) (Claims, error) { return Claims{}, nil }\n", 25)

	payload := map[string]any{
		"model": "gpt-4o",
		"messages": []any{
			map[string]any{"role": "system", "content": "You are a coding agent."},
			map[string]any{"role": "user", "content": fileSnap},
			map[string]any{"role": "tool", "content": oldLog},
			map[string]any{"role": "assistant", "content": "Tests passed earlier."},
			map[string]any{"role": "tool", "content": oldLog},
			map[string]any{"role": "user", "content": "Now check auth."},
			map[string]any{"role": "tool", "content": errLog},
			map[string]any{"role": "assistant", "content": "Found a panic in VerifyToken."},
			map[string]any{"role": "user", "content": fileSnap},
		},
	}
	b, _ := json.Marshal(payload)
	return b
}

func BenchmarkOptimizeAnthropic_Short(b *testing.B) {
	opt := New(config.LoadFromEnv())
	raw := makeShortFixture()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := opt.OptimizeAnthropic(raw); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOptimizeAnthropic_RepeatedFiles(b *testing.B) {
	opt := New(config.LoadFromEnv())
	raw := makeRepeatedFilesAnthropicFixture()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := opt.OptimizeAnthropic(raw); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOptimizeOpenAI_CodingAgent(b *testing.B) {
	opt := New(config.LoadFromEnv())
	raw := makeOpenAICodingAgentFixture()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := opt.OptimizeOpenAI(raw); err != nil {
			b.Fatal(err)
		}
	}
}

func TestBenchmarkSummaryReport(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping latency distribution report in -short mode")
	}
	opt := New(config.LoadFromEnv())
	st := store.NewSessionStore(time.Hour, 100)
	defer st.Close()

	type caseSpec struct {
		name string
		fn   func([]byte) ([]byte, Result, error)
		raw  []byte
	}
	cases := []caseSpec{
		{"Anthropic_Short", opt.OptimizeAnthropic, makeShortFixture()},
		{"Anthropic_RepeatedFiles", func(b []byte) ([]byte, Result, error) {
			return opt.OptimizeAnthropicWithSession(b, "bench-ant", st)
		}, makeRepeatedFilesAnthropicFixture()},
		{"OpenAI_CodingAgent", func(b []byte) ([]byte, Result, error) {
			return opt.OptimizeOpenAIWithSession(b, "bench-oai", st)
		}, makeOpenAICodingAgentFixture()},
	}

	const iters = 200
	for _, tc := range cases {
		latencies := make([]float64, 0, iters)
		var lastOut []byte
		var lastRes Result
		for i := 0; i < iters; i++ {
			start := time.Now()
			out, res, err := tc.fn(tc.raw)
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			latencies = append(latencies, float64(time.Since(start).Microseconds())/1000.0)
			lastOut = out
			lastRes = res
		}
		sort.Float64s(latencies)
		p50 := latencies[iters*50/100]
		p95 := latencies[iters*95/100]
		p99 := latencies[iters*99/100]
		fmt.Printf("BENCH_REPORT name=%s orig_bytes=%d opt_bytes=%d est_tokens_before=%d est_tokens_after=%d est_savings_pct=%.2f dedup=%d trimmed=%d p50_ms=%.3f p95_ms=%.3f p99_ms=%.3f\n",
			tc.name, len(tc.raw), len(lastOut), lastRes.TokensBefore, lastRes.TokensAfter, lastRes.SavingsPct,
			lastRes.DedupHits, lastRes.TrimmedBlocks, p50, p95, p99)
	}
}
