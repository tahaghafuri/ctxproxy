package store

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestSessionStore_StickyAndIsolation(t *testing.T) {
	st := NewSessionStore(time.Hour, 100)
	defer st.Close()

	st.SetStickyTransform("sess-a", "hash1", "trimmed-a")
	st.MarkUntouched("sess-a", "hash2")

	if got, ok := st.GetStickyTransform("sess-a", "hash1"); !ok || got != "trimmed-a" {
		t.Fatalf("expected trimmed-a, got %q (ok=%v)", got, ok)
	}
	if !st.IsUntouched("sess-a", "hash2") {
		t.Fatalf("expected hash2 to be untouched in sess-a")
	}

	// Different session must not see sess-a state.
	if _, ok := st.GetStickyTransform("sess-b", "hash1"); ok {
		t.Fatalf("sess-b should not see sess-a sticky transform")
	}
	if st.IsUntouched("sess-b", "hash2") {
		t.Fatalf("sess-b should not see sess-a untouched hash")
	}
}

func TestSessionStore_MaxSessionsEviction(t *testing.T) {
	st := NewSessionStore(time.Hour, 3)
	defer st.Close()

	for i := 0; i < 5; i++ {
		st.Touch(fmt.Sprintf("s-%d", i))
		time.Sleep(2 * time.Millisecond)
	}
	if got := st.Stats().ActiveSessions; got > 3 {
		// Trigger prune explicitly since reaper runs every 5m.
		st.prune()
	}
	if got := st.Stats().ActiveSessions; got != 3 {
		t.Fatalf("expected 3 active sessions after prune, got %d", got)
	}
}

func TestSessionStore_ConcurrentAccess(t *testing.T) {
	st := NewSessionStore(time.Hour, 1000)
	defer st.Close()

	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sid := fmt.Sprintf("sess-%d", id%4)
			for i := 0; i < 50; i++ {
				h := fmt.Sprintf("h-%d", i)
				st.Touch(sid)
				st.SetStickyTransform(sid, h, "val")
				_, _ = st.GetStickyTransform(sid, h)
				st.MarkUntouched(sid, h)
				_ = st.IsUntouched(sid, h)
				st.RecordMetric(RequestMetric{
					Timestamp:    time.Now(),
					SessionID:    sid,
					Provider:     "anthropic",
					TokensBefore: 100,
					TokensAfter:  60,
					TokensSaved:  40,
					SavingsPct:   40,
					OverheadMs:   0.5,
				})
			}
		}(g)
	}
	wg.Wait()

	stats := st.Stats()
	if stats.TotalRequests != 16*50 {
		t.Fatalf("expected %d requests, got %d", 16*50, stats.TotalRequests)
	}
}
