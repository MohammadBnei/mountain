package main

// Health history (plan/33 section 6). The live loop's health transitions and a beat every minute go to
// health_history; GET /api/history/since reads them back with the feed's bridge events and the gaps in the beats.
// Writes never block the live loop: observe drops into a full buffer and counts it.

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MohammadBnei/mountain/internal/feed"
)

const (
	beatEvery  = time.Minute
	beatGap    = 3 * time.Minute // two beats further apart than this are a gap
	histKeep   = 30 * 24 * time.Hour
	histBuffer = 4096
	histLimit  = 5000 // rows of health transitions one read returns; hitting it makes the answer partial and truncated
	histWrite  = 5 * time.Second
)

type histItem struct {
	at     time.Time
	id, to string
}

type healthLog struct {
	db      func() *pgxpool.Pool // nil result: no database (yet)
	ch      chan histItem
	dropped atomic.Uint64
	running atomic.Bool // run has its pool and is draining ch: without it nothing is written, so the endpoint answers 503
}

// newHealthLog: the buffer is far above the app count, so a drop means the writer is stuck. A drop can leave the
// writer's last state stale, so the next row's from may name a state that was not the one just before it.
func newHealthLog(db func() *pgxpool.Pool) *healthLog {
	return &healthLog{db: db, ch: make(chan histItem, histBuffer)}
}

// observe offers id's health now. Nil-safe, never blocks: a full buffer drops the item, counted and logged.
func (h *healthLog) observe(id, to string) {
	if h == nil {
		return
	}
	select {
	case h.ch <- histItem{time.Now(), id, to}:
	default:
		if n := h.dropped.Add(1); n == 1 || n%100 == 0 {
			slog.Warn(fmt.Sprintf("history: buffer full, %d health rows dropped so far", n))
		}
	}
}

// step is the seeding rule: from is id's last known state; a row is written only for a known id whose state changed
// (a first sight, or the same state after a restart, writes nothing). last is updated.
func step(last map[string]string, id, to string) (from string, write bool) {
	from, known := last[id]
	last[id] = to
	return from, known && from != to
}

// run writes until ctx ends: it waits for the database, seeds the last state per id, then writes observed
// transitions, a beat every minute and the retention delete every hour.
func (h *healthLog) run(ctx context.Context) {
	var pool *pgxpool.Pool
	for pool = h.db(); pool == nil; pool = h.db() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
	h.running.Store(true)
	defer h.running.Store(false)
	last := map[string]string{}
	if err := seed(ctx, pool, last); err != nil {
		slog.Warn(fmt.Sprintf("history: seed: %v", err))
	}
	exec := func(q string, args ...any) {
		c, cancel := context.WithTimeout(ctx, histWrite)
		defer cancel()
		if _, err := pool.Exec(c, q, args...); err != nil && ctx.Err() == nil {
			slog.Warn(fmt.Sprintf("history: %v", err))
		}
	}
	beat, keep := time.NewTicker(beatEvery), time.NewTicker(time.Hour)
	defer beat.Stop()
	defer keep.Stop()
	exec("INSERT INTO health_history (at, kind) VALUES ($1, 'beat')", time.Now()) // the app's clock, as the health rows' at
	exec("DELETE FROM health_history WHERE at < now() - interval '30 days'")      // histKeep
	for {
		select {
		case <-ctx.Done():
			return
		case it := <-h.ch:
			if from, w := step(last, it.id, it.to); w {
				exec("INSERT INTO health_history (at, kind, id, \"from\", \"to\") VALUES ($1, 'health', $2, $3, $4)", it.at, it.id, from, it.to)
			}
		case <-beat.C:
			exec("INSERT INTO health_history (at, kind) VALUES ($1, 'beat')", time.Now()) // the app's clock, as the health rows' at
		case <-keep.C:
			exec("DELETE FROM health_history WHERE at < now() - interval '30 days'") // histKeep
		}
	}
}

func seed(ctx context.Context, pool *pgxpool.Pool, last map[string]string) error {
	rows, err := pool.Query(ctx, "SELECT DISTINCT ON (id) id, \"to\" FROM health_history WHERE kind = 'health' ORDER BY id, at DESC")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, to string
		if err := rows.Scan(&id, &to); err != nil {
			return err
		}
		last[id] = to
	}
	return rows.Err()
}

type span struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// gaps are the spans between consecutive beats (sorted) more than beatGap apart, plus [last, now] when the last
// beat is older than beatGap. With no beat at or before t the span [t, first beat] is a gap (or [t, now] with no
// beats at all): nothing is known about it.
func gaps(beats []time.Time, t, now time.Time) []span {
	out := []span{}
	if len(beats) == 0 {
		return append(out, span{t, now})
	}
	if beats[0].After(t) {
		out = append(out, span{t, beats[0]})
	}
	for i := 1; i < len(beats); i++ {
		if beats[i].Sub(beats[i-1]) > beatGap {
			out = append(out, span{beats[i-1], beats[i]})
		}
	}
	if n := len(beats); now.Sub(beats[n-1]) > beatGap {
		out = append(out, span{beats[n-1], now})
	}
	return out
}

// partial: a gap overlaps [t, now], or the feed lost events in it.
func partial(gs []span, t, now time.Time, feedLost bool) bool {
	for _, g := range gs {
		if g.From.Before(now) && g.To.After(t) {
			return true
		}
	}
	return feedLost
}

type transition struct {
	At   time.Time `json:"at"`
	ID   string    `json:"id"`
	From string    `json:"from"`
	To   string    `json:"to"`
}

// since reads the transitions at or after t and the beats around it (from the last beat before t, so a gap that
// spans t shows).
func (h *healthLog) since(ctx context.Context, pool *pgxpool.Pool, t, now time.Time) ([]transition, []span, error) {
	tr := []transition{}
	rows, err := pool.Query(ctx, "SELECT at, id, \"from\", \"to\" FROM health_history WHERE kind = 'health' AND at >= $1 ORDER BY at LIMIT $2", t, histLimit)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var x transition
		if err := rows.Scan(&x.At, &x.ID, &x.From, &x.To); err != nil {
			rows.Close()
			return nil, nil, err
		}
		tr = append(tr, x)
	}
	rows.Close()
	if rows.Err() != nil {
		return nil, nil, rows.Err()
	}
	var beats []time.Time
	rows, err = pool.Query(ctx, "SELECT at FROM health_history WHERE kind = 'beat' AND at >= coalesce((SELECT max(at) FROM health_history WHERE kind = 'beat' AND at < $1), $1) ORDER BY at", t)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var b time.Time
		if err := rows.Scan(&b); err != nil {
			return nil, nil, err
		}
		beats = append(beats, b)
	}
	return tr, gaps(beats, t, now), rows.Err()
}

// busEvent is a bridge event as the feed holds it, trimmed to what a report shows.
type busEvent struct {
	Type      string    `json:"type"`
	Time      time.Time `json:"time"`
	Source    string    `json:"source"`
	ID        string    `json:"id"`
	Key       string    `json:"key,omitempty"`
	Name      string    `json:"name,omitempty"`
	Summary   string    `json:"summary,omitempty"`
	URL       string    `json:"url,omitempty"`
	Status    string    `json:"status,omitempty"`
	Previous  string    `json:"previous,omitempty"`
	Revisions []string  `json:"revisions,omitempty"`
	Repo      string    `json:"repo,omitempty"`
	Num       int       `json:"num,omitempty"`
	Title     string    `json:"title,omitempty"`
	Login     string    `json:"login,omitempty"`
	Merged    bool      `json:"merged,omitempty"`
}

// historyBody is the answer: partial also when the health rows hit histLimit, then "truncated": true.
func historyBody(tr []transition, evs []busEvent, gs []span, t, now time.Time, feedLost bool) map[string]any {
	cut := len(tr) >= histLimit
	return map[string]any{"health": tr, "events": evs, "gaps": gs, "partial": partial(gs, t, now, feedLost || cut), "truncated": cut}
}

// GET /api/history/since?t=<RFC3339>: {health, events, gaps, partial, truncated}. Owner, or the machine principal (the game's forward). health: the transitions since t ({at, id, from, to}); events: the feed's alert.*,
// deploy.* and forge.* events since t; gaps: {from, to} spans the beats do not cover; partial: a gap overlaps
// [t, now] or the feed has evicted events since t or health hit histLimit rows (then truncated is true too). t reaches back 30 days at most. 503 unless the writer runs (it has a database).
func (a *App) serveHistorySince(w http.ResponseWriter, r *http.Request) {
	var pool *pgxpool.Pool
	if a.Hist != nil && a.Hist.running.Load() {
		pool = a.Hist.db()
	}
	if pool == nil {
		http.Error(w, "history is off", http.StatusServiceUnavailable)
		return
	}
	t, err := time.Parse(time.RFC3339, r.URL.Query().Get("t"))
	if err != nil {
		http.Error(w, "t is an RFC 3339 time", http.StatusBadRequest)
		return
	}
	now := time.Now()
	t = t.UTC()
	if old := now.Add(-histKeep); t.Before(old) {
		t = old
	}
	tr, gs, err := a.Hist.since(r.Context(), pool, t, now)
	if err != nil {
		if r.Context().Err() == nil {
			slog.Warn(fmt.Sprintf("history: read: %v", err))
			http.Error(w, "history unavailable", http.StatusInternalServerError)
		}
		return
	}
	evs, lost := []busEvent{}, false
	if a.Feed != nil {
		var fe []feed.Event
		fe, lost = a.Feed.Since(t)
		for _, e := range fe {
			evs = append(evs, busEvent{e.Type, e.Time, e.Source, e.ID, e.Key, e.Name, e.Summary, e.URL, e.Status, e.Previous, e.Revisions, e.Repo, e.Num, e.Title, e.Login, e.Merged})
		}
	}
	feedJSON(w, historyBody(tr, evs, gs, t, now, lost))
}
