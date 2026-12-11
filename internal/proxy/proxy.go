package proxy

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tahaghafuri/ctxproxy/internal/config"
	"github.com/tahaghafuri/ctxproxy/internal/optimizer"
	"github.com/tahaghafuri/ctxproxy/internal/store"
)

// Server is the transparent HTTP/SSE reverse proxy with context optimization.
type Server struct {
	cfg       config.Config
	opt       *optimizer.Optimizer
	store     *store.SessionStore
	client    *http.Client
	anthropic *url.URL
	openai    *url.URL
}

// NewServer creates a new proxy Server.
func NewServer(cfg config.Config, st *store.SessionStore) (*Server, error) {
	antURL, err := url.Parse(cfg.AnthropicUpstream)
	if err != nil {
		return nil, err
	}
	oaiURL, err := url.Parse(cfg.OpenAIUpstream)
	if err != nil {
		return nil, err
	}
	return &Server{
		cfg:   cfg,
		opt:   optimizer.New(cfg),
		store: st,
		client: &http.Client{
			Timeout: 0, // no overall timeout for long SSE streams
			Transport: &http.Transport{
				Proxy:                 http.ProxyFromEnvironment,
				MaxIdleConns:          100,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   10 * time.Second,
				ResponseHeaderTimeout: 60 * time.Second,
			},
		},
		anthropic: antURL,
		openai:    oaiURL,
	}, nil
}

// ServeHTTP handles incoming agent requests.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/_ctxproxy/stats" && r.Method == http.MethodGet:
		s.handleStats(w)
		return
	case r.URL.Path == "/_ctxproxy/health" && r.Method == http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
		return
	}

	provider, upstream := s.resolveUpstream(r)
	if s.cfg.MaxBodyBytes > 0 {
		r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxBodyBytes)
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		if strings.Contains(err.Error(), "http: request body too large") {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	_ = r.Body.Close()

	if r.Method == http.MethodPost && len(body) > 0 {
		body = s.maybeOptimize(r, provider, body)
	}

	targetURL := *upstream
	targetURL.Path = singleJoin(upstream.Path, r.URL.Path)
	targetURL.RawQuery = r.URL.RawQuery

	upReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL.String(), bytes.NewReader(body))
	if err != nil {
		http.Error(w, "failed to build upstream request", http.StatusInternalServerError)
		return
	}
	copyHeaders(upReq.Header, r.Header)
	upReq.Header.Del("Accept-Encoding") // avoid compressed responses if we ever inspect
	upReq.ContentLength = int64(len(body))

	resp, err := s.client.Do(upReq)
	if err != nil {
		http.Error(w, "upstream error: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)

	if flusher, ok := w.(http.Flusher); ok && strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		streamCopy(w, resp.Body, flusher)
		return
	}
	_, _ = io.Copy(w, resp.Body)
}

func (s *Server) maybeOptimize(r *http.Request, provider string, body []byte) []byte {
	var (
		out []byte
		res optimizer.Result
		err error
	)

	sessionID := r.Header.Get("X-Session-ID")
	if sessionID == "" {
		sessionID = r.RemoteAddr
	}
	s.store.Touch(sessionID)

	switch {
	case provider == "anthropic" && (strings.HasSuffix(r.URL.Path, "/messages") || strings.Contains(r.URL.Path, "/v1/messages")):
		out, res, err = s.opt.OptimizeAnthropicWithSession(body, sessionID, s.store)
	case provider == "openai" && (strings.HasSuffix(r.URL.Path, "/chat/completions") || strings.Contains(r.URL.Path, "/chat/completions")):
		out, res, err = s.opt.OptimizeOpenAIWithSession(body, sessionID, s.store)
	default:
		return body
	}

	if err != nil {
		if s.cfg.Verbose {
			log.Printf("[ctxproxy] optimize skipped (%s): %v", provider, err)
		}
		return body
	}

	s.store.RecordMetric(store.RequestMetric{
		Timestamp:     time.Now(),
		SessionID:     sessionID,
		Provider:      provider,
		TokensBefore:  res.TokensBefore,
		TokensAfter:   res.TokensAfter,
		TokensSaved:   res.TokensSaved,
		SavingsPct:    res.SavingsPct,
		OverheadMs:    res.OverheadMs,
		DedupHits:     res.DedupHits,
		TrimmedBlocks: res.TrimmedBlocks,
		CacheInjected: res.CacheInjected,
	})

	if res.TokensSaved > 0 || s.cfg.Verbose {
		log.Printf("[ctxproxy] provider=%s before=%d after=%d saved=%d (%.1f%%) dedup=%d trimmed=%d cache=%v overhead=%.2fms",
			provider, res.TokensBefore, res.TokensAfter, res.TokensSaved, res.SavingsPct,
			res.DedupHits, res.TrimmedBlocks, res.CacheInjected, res.OverheadMs)
	}

	return out
}

func (s *Server) resolveUpstream(r *http.Request) (string, *url.URL) {
	// Prefer explicit Anthropic signals.
	if r.Header.Get("x-api-key") != "" ||
		r.Header.Get("anthropic-version") != "" ||
		r.Header.Get("anthropic-beta") != "" ||
		strings.Contains(r.URL.Path, "/messages") {
		return "anthropic", s.anthropic
	}
	return "openai", s.openai
}

func (s *Server) handleStats(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	payload := map[string]any{
		"aggregate": s.store.Stats(),
		"recent":    s.store.RecentMetrics(20),
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func copyHeaders(dst, src http.Header) {
	for k, vv := range src {
		// Skip hop-by-hop headers.
		switch strings.ToLower(k) {
		case "connection", "keep-alive", "proxy-authenticate", "proxy-authorization",
			"te", "trailers", "transfer-encoding", "upgrade":
			continue
		}
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

func singleJoin(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}

func streamCopy(w io.Writer, r io.Reader, flusher http.Flusher) {
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			_, _ = w.Write(buf[:n])
			flusher.Flush()
		}
		if err != nil {
			return
		}
	}
}
