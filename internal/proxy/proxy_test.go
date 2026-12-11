package proxy

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tahaghafuri/ctxproxy/internal/config"
	"github.com/tahaghafuri/ctxproxy/internal/store"
)

func newTestServer(t *testing.T, antURL, oaiURL string, maxBody int64) (*Server, *store.SessionStore) {
	t.Helper()
	cfg := config.LoadFromEnv()
	cfg.AnthropicUpstream = antURL
	cfg.OpenAIUpstream = oaiURL
	if maxBody > 0 {
		cfg.MaxBodyBytes = maxBody
	}
	st := store.NewSessionStore(time.Hour, 100)
	t.Cleanup(st.Close)

	srv, err := NewServer(cfg, st)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv, st
}

func TestHealthAndStatsEndpoints(t *testing.T) {
	srv, _ := newTestServer(t, "http://127.0.0.1:1", "http://127.0.0.1:1", 0)

	req := httptest.NewRequest(http.MethodGet, "/_ctxproxy/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("unexpected health body: %s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/_ctxproxy/stats", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid stats json: %v", err)
	}
	if _, ok := payload["aggregate"]; !ok {
		t.Fatalf("missing aggregate key in stats")
	}
}

func TestAnthropicRoutingAndOptimization(t *testing.T) {
	var gotAuth string
	var gotBody map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("x-api-key")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_1","type":"message"}`))
	}))
	defer upstream.Close()

	srv, st := newTestServer(t, upstream.URL, "http://127.0.0.1:1", 0)

	dup := strings.Repeat("const x = 1;\n", 80)
	reqBody, _ := json.Marshal(map[string]any{
		"model": "claude-sonnet-4-20250514",
		"messages": []any{
			map[string]any{"role": "user", "content": dup},
			map[string]any{"role": "assistant", "content": "ok"},
			map[string]any{"role": "user", "content": dup},
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(reqBody))
	req.Header.Set("x-api-key", "sk-ant-secret")
	req.Header.Set("X-Session-ID", "s1")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if gotAuth != "sk-ant-secret" {
		t.Fatalf("expected x-api-key forwarded, got %q", gotAuth)
	}
	if st.Stats().TotalRequests != 1 || st.Stats().TotalTokensSaved <= 0 {
		t.Fatalf("expected recorded savings, got %+v", st.Stats())
	}
}

func TestSSEStreamingPassthrough(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data: {\"delta\":\"hello\"}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer upstream.Close()

	srv, _ := newTestServer(t, "http://127.0.0.1:1", upstream.URL, 0)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}`))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "data: [DONE]") {
		t.Fatalf("expected SSE body, got %q", rec.Body.String())
	}
}

func TestMaxBodyBytesLimit(t *testing.T) {
	srv, _ := newTestServer(t, "http://127.0.0.1:1", "http://127.0.0.1:1", 64)
	big := strings.Repeat("a", 128)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(big))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", rec.Code)
	}
}

func BenchmarkProxy_ServeHTTP_Anthropic(b *testing.B) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_1","type":"message"}`))
	}))
	defer upstream.Close()

	cfg := config.LoadFromEnv()
	cfg.AnthropicUpstream = upstream.URL
	st := store.NewSessionStore(time.Hour, 100)
	defer st.Close()
	srv, err := NewServer(cfg, st)
	if err != nil {
		b.Fatal(err)
	}

	dup := strings.Repeat("package main\nfunc ok() {}\n", 40)
	body, _ := json.Marshal(map[string]any{
		"model": "claude-sonnet-4-20250514",
		"messages": []any{
			map[string]any{"role": "user", "content": dup},
			map[string]any{"role": "assistant", "content": "ok"},
			map[string]any{"role": "user", "content": dup},
		},
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(body))
		req.Header.Set("x-api-key", "sk-ant-bench")
		req.Header.Set("X-Session-ID", "bench-http")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status %d", rec.Code)
		}
	}
}
