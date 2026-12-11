package optimizer

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/tahaghafuri/ctxproxy/internal/config"
	"github.com/tahaghafuri/ctxproxy/internal/store"
	"github.com/tahaghafuri/ctxproxy/internal/tokens"
)

// Result summarizes what the optimizer did for a single request.
type Result struct {
	TokensBefore  int
	TokensAfter   int
	TokensSaved   int
	SavingsPct    float64
	OverheadMs    float64
	DedupHits     int
	TrimmedBlocks int
	CacheInjected bool
}

// Optimizer analyzes and compresses LLM API request payloads.
type Optimizer struct {
	cfg config.Config
}

// New creates an Optimizer with the given configuration.
func New(cfg config.Config) *Optimizer {
	return &Optimizer{cfg: cfg}
}

// OptimizeAnthropic optimizes an Anthropic /v1/messages JSON payload without session state.
func (o *Optimizer) OptimizeAnthropic(raw []byte) ([]byte, Result, error) {
	return o.OptimizeAnthropicWithSession(raw, "", nil)
}

// OptimizeAnthropicWithSession optimizes an Anthropic /v1/messages JSON payload
// using sticky per-session transform state so cached prefixes remain byte-for-byte stable.
func (o *Optimizer) OptimizeAnthropicWithSession(raw []byte, sessionID string, st *store.SessionStore) ([]byte, Result, error) {
	start := time.Now()
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return raw, Result{}, err
	}

	tokensBefore := tokens.Estimate(string(raw))
	res := Result{TokensBefore: tokensBefore}

	msgsRaw, ok := payload["messages"].([]any)
	if !ok || len(msgsRaw) == 0 {
		res.TokensAfter = tokensBefore
		res.OverheadMs = float64(time.Since(start).Microseconds()) / 1000.0
		return raw, res, nil
	}

	// 1. Exact block deduplication & sticky trimming (keep latest occurrence, compact earlier ones).
	seen := make(map[string]bool)
	for i := len(msgsRaw) - 1; i >= 0; i-- {
		msg, ok := msgsRaw[i].(map[string]any)
		if !ok {
			continue
		}
		isOld := i < len(msgsRaw)-o.cfg.RecentTurnsToKeep
		inCachedPrefix := i <= len(msgsRaw)-2
		o.processAnthropicMessage(msg, isOld, inCachedPrefix, sessionID, st, seen, &res)
	}

	// 2. Prompt caching injection for Anthropic.
	if o.cfg.EnablePromptCache {
		if o.injectAnthropicCache(payload, msgsRaw) {
			res.CacheInjected = true
		}
	}

	out, err := json.Marshal(payload)
	if err != nil {
		return raw, res, err
	}

	res.TokensAfter = tokens.Estimate(string(out))
	if res.TokensBefore > res.TokensAfter {
		res.TokensSaved = res.TokensBefore - res.TokensAfter
		res.SavingsPct = float64(res.TokensSaved) * 100.0 / float64(res.TokensBefore)
	}
	res.OverheadMs = float64(time.Since(start).Microseconds()) / 1000.0
	return out, res, nil
}

func (o *Optimizer) processAnthropicMessage(msg map[string]any, isOld, inCachedPrefix bool, sessionID string, st *store.SessionStore, seen map[string]bool, res *Result) {
	switch content := msg["content"].(type) {
	case string:
		updated, changed := o.optimizeTextWithSession(content, false, isOld, inCachedPrefix, sessionID, st, seen, res)
		if changed {
			msg["content"] = updated
		}
	case []any:
		for _, item := range content {
			block, ok := item.(map[string]any)
			if !ok {
				continue
			}
			bType, _ := block["type"].(string)
			switch bType {
			case "text":
				if txt, ok := block["text"].(string); ok {
					updated, changed := o.optimizeTextWithSession(txt, false, isOld, inCachedPrefix, sessionID, st, seen, res)
					if changed {
						block["text"] = updated
					}
				}
			case "tool_result":
				switch tc := block["content"].(type) {
				case string:
					updated, changed := o.optimizeTextWithSession(tc, true, isOld, inCachedPrefix, sessionID, st, seen, res)
					if changed {
						block["content"] = updated
					}
				case []any:
					for _, sub := range tc {
						sb, ok := sub.(map[string]any)
						if !ok {
							continue
						}
						if txt, ok := sb["text"].(string); ok {
							updated, changed := o.optimizeTextWithSession(txt, true, isOld, inCachedPrefix, sessionID, st, seen, res)
							if changed {
								sb["text"] = updated
							}
						}
					}
				}
			}
		}
	}
}

func (o *Optimizer) injectAnthropicCache(payload map[string]any, msgsRaw []any) bool {
	injected := false
	cacheTag := map[string]any{"type": "ephemeral"}

	// Cache system prompt if large enough (>= 1024 tokens).
	switch sys := payload["system"].(type) {
	case string:
		if tokens.Estimate(sys) >= 1024 {
			payload["system"] = []any{
				map[string]any{
					"type":          "text",
					"text":          sys,
					"cache_control": cacheTag,
				},
			}
			injected = true
		}
	case []any:
		if len(sys) > 0 {
			if last, ok := sys[len(sys)-1].(map[string]any); ok {
				if _, exists := last["cache_control"]; !exists {
					last["cache_control"] = cacheTag
					injected = true
				}
			}
		}
	}

	// Cache the stable prefix message (second-to-last message).
	if len(msgsRaw) >= 2 {
		if prevMsg, ok := msgsRaw[len(msgsRaw)-2].(map[string]any); ok {
			if blocks, ok := prevMsg["content"].([]any); ok && len(blocks) > 0 {
				if last, ok := blocks[len(blocks)-1].(map[string]any); ok {
					if _, exists := last["cache_control"]; !exists {
						last["cache_control"] = cacheTag
						injected = true
					}
				}
			}
		}
	}
	return injected
}

// OptimizeOpenAI optimizes an OpenAI /v1/chat/completions JSON payload.
func (o *Optimizer) OptimizeOpenAI(raw []byte) ([]byte, Result, error) {
	return o.OptimizeOpenAIWithSession(raw, "", nil)
}

// OptimizeOpenAIWithSession optimizes OpenAI payloads with optional sticky session state.
func (o *Optimizer) OptimizeOpenAIWithSession(raw []byte, sessionID string, st *store.SessionStore) ([]byte, Result, error) {
	start := time.Now()
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return raw, Result{}, err
	}

	tokensBefore := tokens.Estimate(string(raw))
	res := Result{TokensBefore: tokensBefore}

	msgsRaw, ok := payload["messages"].([]any)
	if !ok || len(msgsRaw) == 0 {
		res.TokensAfter = tokensBefore
		res.OverheadMs = float64(time.Since(start).Microseconds()) / 1000.0
		return raw, res, nil
	}

	seen := make(map[string]bool)
	for i := len(msgsRaw) - 1; i >= 0; i-- {
		msg, ok := msgsRaw[i].(map[string]any)
		if !ok {
			continue
		}
		role, _ := msg["role"].(string)
		if role == "system" || role == "developer" {
			continue
		}
		isOld := i < len(msgsRaw)-o.cfg.RecentTurnsToKeep
		isTool := role == "tool"
		inCachedPrefix := false // OpenAI has no Anthropic-style prompt cache breakpoints here

		switch content := msg["content"].(type) {
		case string:
			updated, changed := o.optimizeTextWithSession(content, isTool, isOld, inCachedPrefix, sessionID, st, seen, &res)
			if changed {
				msg["content"] = updated
			}
		case []any:
			for _, item := range content {
				block, ok := item.(map[string]any)
				if !ok {
					continue
				}
				if txt, ok := block["text"].(string); ok {
					updated, changed := o.optimizeTextWithSession(txt, isTool, isOld, inCachedPrefix, sessionID, st, seen, &res)
					if changed {
						block["text"] = updated
					}
				}
			}
		}
	}

	out, err := json.Marshal(payload)
	if err != nil {
		return raw, res, err
	}

	res.TokensAfter = tokens.Estimate(string(out))
	if res.TokensBefore > res.TokensAfter {
		res.TokensSaved = res.TokensBefore - res.TokensAfter
		res.SavingsPct = float64(res.TokensSaved) * 100.0 / float64(res.TokensBefore)
	}
	res.OverheadMs = float64(time.Since(start).Microseconds()) / 1000.0
	return out, res, nil
}

func (o *Optimizer) optimizeText(text string, isTool, isOld bool, seen map[string]bool, res *Result) (string, bool) {
	return o.optimizeTextWithSession(text, isTool, isOld, false, "", nil, seen, res)
}

func (o *Optimizer) optimizeTextWithSession(text string, isTool, isOld, inCachedPrefix bool, sessionID string, st *store.SessionStore, seen map[string]bool, res *Result) (string, bool) {
	est := tokens.Estimate(text)
	if est < o.cfg.MinDedupTokens {
		return text, false
	}

	h := shortHash(text)

	// Exact hash deduplication: always computed per-request from seen[h], never stored in StickyTransforms.
	if seen[h] {
		res.DedupHits++
		return fmt.Sprintf("[ctxproxy: duplicate content omitted (sha256:%s, ~%d tokens; latest copy kept below)]", h, est), true
	}
	seen[h] = true

	if st != nil && sessionID != "" {
		if st.IsUntouched(sessionID, h) {
			return text, false
		}
		if stickyTrim, ok := st.GetStickyTransform(sessionID, h); ok {
			res.TrimmedBlocks++
			return stickyTrim, true
		}
	}

	// Dead-weight tool output trimming for older turns (preserve errors).
	if isTool && isOld && est >= o.cfg.MinTrimTokens && !looksLikeError(text) {
		res.TrimmedBlocks++
		preview := truncateRunes(text, 120)
		out := fmt.Sprintf("%s\n... [ctxproxy: earlier tool output trimmed (~%d tokens saved)]", preview, est-30)
		if st != nil && sessionID != "" {
			st.SetStickyTransform(sessionID, h, out)
		}
		return out, true
	}

	if st != nil && sessionID != "" && inCachedPrefix {
		st.MarkUntouched(sessionID, h)
	}
	return text, false
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:4])
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == maxRunes {
			return s[:i]
		}
		count++
	}
	return s
}

func looksLikeError(s string) bool {
	lower := strings.ToLower(s)
	return strings.Contains(lower, "error") ||
		strings.Contains(lower, "exception") ||
		strings.Contains(lower, "failed") ||
		strings.Contains(lower, "panic") ||
		strings.Contains(lower, "traceback") ||
		strings.Contains(lower, "fatal") ||
		strings.Contains(lower, "stack trace")
}
