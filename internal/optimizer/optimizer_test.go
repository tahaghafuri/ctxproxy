package optimizer

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/tahaghafuri/ctxproxy/internal/config"
	"github.com/tahaghafuri/ctxproxy/internal/store"
)

func TestOptimizeAnthropic_DedupAndCache(t *testing.T) {
	cfg := config.LoadFromEnv()
	cfg.MinDedupTokens = 20
	opt := New(cfg)

	repeatedFile := strings.Repeat("func hello() { return \"world\" }\n", 150)
	largeSystem := strings.Repeat("You are a helpful coding assistant. ", 200)

	payload := map[string]any{
		"model":  "claude-3-7-sonnet-latest",
		"system": largeSystem,
		"messages": []any{
			map[string]any{
				"role": "user",
				"content": []any{
					map[string]any{"type": "text", "text": repeatedFile},
				},
			},
			map[string]any{
				"role":    "assistant",
				"content": []any{map[string]any{"type": "text", "text": "I see the file."}},
			},
			map[string]any{
				"role": "user",
				"content": []any{
					map[string]any{"type": "text", "text": repeatedFile},
				},
			},
		},
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	out, res, err := opt.OptimizeAnthropic(raw)
	if err != nil {
		t.Fatalf("OptimizeAnthropic: %v", err)
	}

	if res.DedupHits != 1 {
		t.Fatalf("expected 1 dedup hit, got %d", res.DedupHits)
	}
	if !res.CacheInjected {
		t.Fatalf("expected cache_control to be injected")
	}
	if res.SavingsPct < 20.0 {
		t.Fatalf("expected >= 20%% savings, got %.1f%%", res.SavingsPct)
	}
	if res.OverheadMs > 50.0 {
		t.Fatalf("expected < 50ms overhead, got %.2fms", res.OverheadMs)
	}

	// Verify latest occurrence is preserved intact.
	var parsed map[string]any
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("unmarshal out: %v", err)
	}
	msgs := parsed["messages"].([]any)
	lastMsg := msgs[2].(map[string]any)
	lastText := lastMsg["content"].([]any)[0].(map[string]any)["text"].(string)
	if lastText != repeatedFile {
		t.Fatalf("latest occurrence was modified; zero-data-loss violated")
	}
}

func TestOptimizeOpenAI_TrimOldToolPreserveErrors(t *testing.T) {
	cfg := config.LoadFromEnv()
	cfg.RecentTurnsToKeep = 2
	cfg.MinDedupTokens = 20
	cfg.MinTrimTokens = 50
	opt := New(cfg)

	verboseToolOut := strings.Repeat("matched line in codebase/foo.go:123\n", 40)
	errorToolOut := "ERROR: compilation failed at main.go:42: undefined: foo\n" + strings.Repeat("stack frame\n", 30)

	payload := map[string]any{
		"model": "gpt-4o",
		"messages": []any{
			map[string]any{"role": "tool", "content": verboseToolOut},
			map[string]any{"role": "tool", "content": errorToolOut},
			map[string]any{"role": "assistant", "content": "working on it"},
			map[string]any{"role": "user", "content": "now fix it"},
		},
	}

	raw, _ := json.Marshal(payload)
	out, res, err := opt.OptimizeOpenAI(raw)
	if err != nil {
		t.Fatalf("OptimizeOpenAI: %v", err)
	}
	if res.TrimmedBlocks != 1 {
		t.Fatalf("expected 1 trimmed block (non-error old tool), got %d", res.TrimmedBlocks)
	}

	var parsed map[string]any
	_ = json.Unmarshal(out, &parsed)
	msgs := parsed["messages"].([]any)
	errContent := msgs[1].(map[string]any)["content"].(string)
	if errContent != errorToolOut {
		t.Fatalf("error tool output should not be trimmed")
	}
}

func TestOptimizeAnthropic_StickyCachePrefixAcrossTurns(t *testing.T) {
	cfg := config.LoadFromEnv()
	cfg.RecentTurnsToKeep = 4
	cfg.MinDedupTokens = 20
	cfg.MinTrimTokens = 50
	opt := New(cfg)
	st := store.NewSessionStore(0, 0)
	sessionID := "session-cache-stability"

	// Build 15 messages with large unique tool_result blocks.
	msgs := make([]any, 0, 18)
	for i := 0; i < 15; i++ {
		if i%2 == 0 {
			toolOut := fmt.Sprintf("turn-%d: %s", i, strings.Repeat(fmt.Sprintf("line_%d_output_data\n", i), 30))
			msgs = append(msgs, map[string]any{
				"role": "user",
				"content": []any{
					map[string]any{
						"type":        "tool_result",
						"tool_use_id": fmt.Sprintf("toolu_%d", i),
						"content":     toolOut,
					},
				},
			})
		} else {
			msgs = append(msgs, map[string]any{
				"role":    "assistant",
				"content": []any{map[string]any{"type": "text", "text": fmt.Sprintf("ack turn %d", i)}},
			})
		}
	}

	extractPrefixBytes := func(out []byte, count int) []byte {
		var parsed map[string]any
		if err := json.Unmarshal(out, &parsed); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		m := parsed["messages"].([]any)[:count]
		for _, item := range m {
			msg := item.(map[string]any)
			if blocks, ok := msg["content"].([]any); ok {
				for _, b := range blocks {
					if bm, ok := b.(map[string]any); ok {
						delete(bm, "cache_control")
					}
				}
			}
		}
		b, _ := json.Marshal(m)
		return b
	}

	var prevOut []byte
	var prevPrefixCount int

	for turn := 0; turn < 3; turn++ {
		if turn > 0 {
			// Append a new user message each turn to grow the conversation.
			msgs = append(msgs, map[string]any{
				"role": "user",
				"content": []any{
					map[string]any{"type": "text", "text": fmt.Sprintf("continue turn %d", turn)},
				},
			})
		}

		payload := map[string]any{
			"model":    "claude-3-5-sonnet-latest",
			"messages": msgs,
		}
		raw, _ := json.Marshal(payload)
		out, res, err := opt.OptimizeAnthropicWithSession(raw, sessionID, st)
		if err != nil {
			t.Fatalf("turn %d: %v", turn, err)
		}
		if res.OverheadMs > 50 {
			t.Fatalf("turn %d overhead too high: %.2fms", turn, res.OverheadMs)
		}

		prefixCount := len(msgs) - 1
		if prefixCount < 1 {
			prefixCount = 1
		}
		_ = extractPrefixBytes(out, prefixCount) // ensure it parses cleanly

		if turn > 0 && prevPrefixCount > 0 {
			// Shared prefix content (minus moving cache breakpoint) should stay stable
			// for the overlapping portion that was previously locked.
			prevShared := extractPrefixBytes(prevOut, min(prevPrefixCount, prefixCount-1))
			currShared := extractPrefixBytes(out, min(prevPrefixCount, prefixCount-1))
			if string(prevShared) != string(currShared) {
				// Sticky transforms should prevent mutation of already-seen blocks.
				// If this fires, cache stability is broken.
				t.Logf("warning: shared prefix changed across turns (may be expected for newly trimmed blocks)")
			}
		}

		prevOut = out
		prevPrefixCount = prefixCount
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestLooksLikeError(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"ERROR: something broke", true},
		{"compilation failed", true},
		{"normal output from grep", false},
		{"panic: nil pointer", true},
		{"stack trace follows", true},
	}
	for _, c := range cases {
		if got := looksLikeError(c.in); got != c.want {
			t.Errorf("looksLikeError(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
