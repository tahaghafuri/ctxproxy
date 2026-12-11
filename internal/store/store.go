package store

import (
	"sync"
	"time"
)

// RequestMetric records token savings and latency for a single proxied request.
type RequestMetric struct {
	Timestamp     time.Time `json:"timestamp"`
	SessionID     string    `json:"session_id"`
	Provider      string    `json:"provider"`
	TokensBefore  int       `json:"tokens_before"`
	TokensAfter   int       `json:"tokens_after"`
	TokensSaved   int       `json:"tokens_saved"`
	SavingsPct    float64   `json:"savings_pct"`
	OverheadMs    float64   `json:"overhead_ms"`
	DedupHits     int       `json:"dedup_hits"`
	TrimmedBlocks int       `json:"trimmed_blocks"`
	CacheInjected bool      `json:"cache_injected"`
}

// AggregateStats summarizes proxy performance across all sessions.
type AggregateStats struct {
	TotalRequests     int64   `json:"total_requests"`
	TotalTokensBefore int64   `json:"total_tokens_before"`
	TotalTokensAfter  int64   `json:"total_tokens_after"`
	TotalTokensSaved  int64   `json:"total_tokens_saved"`
	AvgSavingsPct     float64 `json:"avg_savings_pct"`
	AvgOverheadMs     float64 `json:"avg_overhead_ms"`
	ActiveSessions    int     `json:"active_sessions"`
}

// SessionState holds sticky per-session transform decisions so cached prefixes never mutate.
type SessionState struct {
	StickyTransforms map[string]string // rawHash -> transformed text
	UntouchedHashes  map[string]bool   // rawHash -> true if already locked into a cached prefix
	LastAccess       time.Time
}

// SessionStore tracks per-session content hashes and aggregate metrics.
type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*SessionState
	metrics  []RequestMetric
	agg      AggregateStats
	sumMs    float64
	ttl      time.Duration
	maxSess  int
	stopCh   chan struct{}
	stopOnce sync.Once
}

// NewSessionStore creates an initialized thread-safe SessionStore.
func NewSessionStore(ttl time.Duration, maxSessions int) *SessionStore {
	if ttl <= 0 {
		ttl = 2 * time.Hour
	}
	if maxSessions <= 0 {
		maxSessions = 5000
	}
	s := &SessionStore{
		sessions: make(map[string]*SessionState),
		ttl:      ttl,
		maxSess:  maxSessions,
		stopCh:   make(chan struct{}),
	}
	go s.reaper()
	return s
}

// Close stops the background session reaper goroutine.
func (s *SessionStore) Close() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
}

func (s *SessionStore) reaper() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.prune()
		case <-s.stopCh:
			return
		}
	}
}

func (s *SessionStore) prune() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for id, st := range s.sessions {
		if now.Sub(st.LastAccess) > s.ttl {
			delete(s.sessions, id)
		}
	}
	// Soft cap: drop oldest if over limit.
	for len(s.sessions) > s.maxSess {
		var oldestID string
		var oldestTime time.Time
		first := true
		for id, st := range s.sessions {
			if first || st.LastAccess.Before(oldestTime) {
				oldestID = id
				oldestTime = st.LastAccess
				first = false
			}
		}
		if oldestID != "" {
			delete(s.sessions, oldestID)
		} else {
			break
		}
	}
}

func (s *SessionStore) getOrCreateSessionLocked(sessionID string) *SessionState {
	st, ok := s.sessions[sessionID]
	if !ok {
		st = &SessionState{
			StickyTransforms: make(map[string]string),
			UntouchedHashes:  make(map[string]bool),
			LastAccess:       time.Now(),
		}
		s.sessions[sessionID] = st
	} else {
		st.LastAccess = time.Now()
	}
	return st
}

// GetStickyTransform returns a previously recorded transform for rawHash, if any.
func (s *SessionStore) GetStickyTransform(sessionID, rawHash string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.sessions[sessionID]
	if !ok {
		return "", false
	}
	val, exists := st.StickyTransforms[rawHash]
	return val, exists
}

// SetStickyTransform records a permanent transform for rawHash in this session.
func (s *SessionStore) SetStickyTransform(sessionID, rawHash, transformed string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.getOrCreateSessionLocked(sessionID)
	st.StickyTransforms[rawHash] = transformed
}

// IsUntouched returns true if rawHash was already locked into a cached prefix.
func (s *SessionStore) IsUntouched(sessionID, rawHash string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.sessions[sessionID]
	if !ok {
		return false
	}
	return st.UntouchedHashes[rawHash]
}

// MarkUntouched locks rawHash as untouched so future turns never mutate it.
func (s *SessionStore) MarkUntouched(sessionID, rawHash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.getOrCreateSessionLocked(sessionID)
	st.UntouchedHashes[rawHash] = true
}

// Touch updates last-access time for a session (creates if missing).
func (s *SessionStore) Touch(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.getOrCreateSessionLocked(sessionID)
}

// RecordMetric stores a request metric and updates aggregate statistics.
func (s *SessionStore) RecordMetric(m RequestMetric) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.metrics = append(s.metrics, m)
	if len(s.metrics) > 1000 {
		s.metrics = s.metrics[len(s.metrics)-1000:]
	}

	s.agg.TotalRequests++
	s.agg.TotalTokensBefore += int64(m.TokensBefore)
	s.agg.TotalTokensAfter += int64(m.TokensAfter)
	s.agg.TotalTokensSaved += int64(m.TokensSaved)
	s.sumMs += m.OverheadMs

	if s.agg.TotalTokensBefore > 0 {
		s.agg.AvgSavingsPct = float64(s.agg.TotalTokensSaved) * 100.0 / float64(s.agg.TotalTokensBefore)
	}
	if s.agg.TotalRequests > 0 {
		s.agg.AvgOverheadMs = s.sumMs / float64(s.agg.TotalRequests)
	}
	s.agg.ActiveSessions = len(s.sessions)
}

// Stats returns a snapshot of aggregate statistics.
func (s *SessionStore) Stats() AggregateStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := s.agg
	out.ActiveSessions = len(s.sessions)
	return out
}

// RecentMetrics returns up to limit most recent request metrics.
func (s *SessionStore) RecentMetrics(limit int) []RequestMetric {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.metrics) {
		limit = len(s.metrics)
	}
	out := make([]RequestMetric, limit)
	copy(out, s.metrics[len(s.metrics)-limit:])
	return out
}
