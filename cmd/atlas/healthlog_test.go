package main

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGaps(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	m := func(n int) time.Time { return t0.Add(time.Duration(n) * time.Minute) }
	for name, c := range map[string]struct {
		beats []time.Time
		now   time.Time
		want  []span
	}{
		"none":      {nil, m(60), []span{{m(0), m(60)}}},
		"no prior":  {[]time.Time{m(5), m(6)}, m(6), []span{{m(0), m(5)}}},
		"steady":    {[]time.Time{m(0), m(1), m(2), m(3)}, m(3), []span{}},
		"exactly 3": {[]time.Time{m(0), m(3)}, m(3), []span{}},
		"hole":      {[]time.Time{m(0), m(1), m(10), m(11)}, m(11), []span{{m(1), m(10)}}},
		"tail":      {[]time.Time{m(0), m(1)}, m(5), []span{{m(1), m(5)}}},
		"both":      {[]time.Time{m(0), m(5)}, m(20), []span{{m(0), m(5)}, {m(5), m(20)}}},
	} {
		got := gaps(c.beats, t0, c.now)
		if len(got) != len(c.want) {
			t.Fatalf("%s: %v, want %v", name, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: %v, want %v", name, got, c.want)
			}
		}
	}
}

func TestPartial(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	g := []span{{t0.Add(10 * time.Minute), t0.Add(20 * time.Minute)}}
	if !partial(g, t0, t0.Add(time.Hour), false) {
		t.Error("a gap inside the window is partial")
	}
	if partial(g, t0.Add(30*time.Minute), t0.Add(time.Hour), false) {
		t.Error("a gap before the window is not")
	}
	if partial(nil, t0, t0, false) || !partial(nil, t0, t0, true) {
		t.Error("the feed's loss alone decides without gaps")
	}
}

func TestHistoryBodyTruncated(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		n    int
		want bool
	}{{histLimit - 1, false}, {histLimit, true}} {
		b := historyBody(make([]transition, c.n), nil, nil, t0, t0, false)
		if b["truncated"] != c.want || b["partial"] != c.want {
			t.Errorf("%d rows: truncated=%v partial=%v, want both %v", c.n, b["truncated"], b["partial"], c.want)
		}
	}
}

func TestStep(t *testing.T) {
	last := map[string]string{"app:a": "Healthy"} // seeded from the table
	if _, w := step(last, "app:a", "Healthy"); w {
		t.Error("a restart that finds the same state writes nothing")
	}
	if from, w := step(last, "app:a", "Degraded"); !w || from != "Healthy" {
		t.Errorf("a real change: %q %v", from, w)
	}
	if _, w := step(last, "app:new", "Healthy"); w {
		t.Error("a first sight writes nothing")
	}
	if _, w := step(last, "app:new", "Healthy"); w {
		t.Error("no change, no row")
	}
	// an app first seen after the first poll: observed every poll, its first change writes a row
	if from, w := step(last, "app:late", "Healthy"); w {
		t.Errorf("first sight wrote a row (from %q)", from)
	}
	if from, w := step(last, "app:late", "Degraded"); !w || from != "Healthy" {
		t.Errorf("late app's first change: %q %v", from, w)
	}
}

func TestObserveDropsWhenFull(t *testing.T) {
	h := newHealthLog(func() *pgxpool.Pool { return nil })
	for range histBuffer + 5 {
		h.observe("app:a", "Healthy")
	}
	if h.dropped.Load() != 5 {
		t.Errorf("dropped %d, want 5", h.dropped.Load())
	}
	var nilLog *healthLog
	nilLog.observe("x", "y") // nil-safe
}

func TestHistoryOff(t *testing.T) {
	a, p := withAuth(t)
	admin := adminCookie(t, a, p)
	if r := a.serveReq("GET", "/api/history/since?t=2026-12-01T00:00:00Z", []*http.Cookie{admin}); r.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("no database: %d, want 503", r.StatusCode)
	}
}

func TestHistoryWriterNotRunning(t *testing.T) {
	a, p := withAuth(t)
	admin := adminCookie(t, a, p)
	a.Hist = newHealthLog(func() *pgxpool.Pool { return &pgxpool.Pool{} }) // a database, but run has not started
	if r := a.serveReq("GET", "/api/history/since?t=2026-12-01T00:00:00Z", []*http.Cookie{admin}); r.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("writer not running: %d, want 503", r.StatusCode)
	}
}

// TestDBHistory: the writer seeds from the table, writes a transition and a beat, and the endpoint reads them back.
func TestDBHistory(t *testing.T) {
	pool := atlasPool(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	now := time.Now()
	for _, q := range []string{
		"INSERT INTO health_history (at, kind, id, \"from\", \"to\") VALUES (now() - interval '1 hour', 'health', 'app:a', 'Progressing', 'Healthy')",
		"INSERT INTO health_history (at, kind) VALUES (now() - interval '40 days', 'beat')", // beyond retention
		"INSERT INTO health_history (at, kind) VALUES (now() - interval '30 minutes', 'beat')",
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	h := newHealthLog(func() *pgxpool.Pool { return pool })
	done := make(chan struct{})
	go func() { h.run(ctx); close(done) }()
	h.observe("app:a", "Healthy") // same as the seed: no row
	h.observe("app:a", "Degraded")
	deadline := time.Now().Add(5 * time.Second)
	for rows(t, pool, "SELECT count(*) FROM health_history WHERE kind = 'health'") < 2 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := rows(t, pool, "SELECT count(*) FROM health_history WHERE kind = 'health'"); n != 2 {
		t.Fatalf("health rows %d, want 2 (the seed's and one transition)", n)
	}
	if n := rows(t, pool, "SELECT count(*) FROM health_history WHERE at < now() - interval '30 days'"); n != 0 {
		t.Errorf("%d rows past retention", n)
	}
	cancel()
	<-done

	tr, gs, err := h.since(context.Background(), pool, now.Add(-2*time.Hour), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(tr) != 2 || tr[1].From != "Healthy" || tr[1].To != "Degraded" {
		t.Errorf("transitions %+v", tr)
	}
	if len(gs) == 0 { // the 30-minutes-old beat, then the run's own beat: at most the run is current, so the earlier span is a gap
		t.Error("expected the gap between the old beat and the new one")
	}
}
