package feed

import (
	"slices"
	"strings"
	"time"
)

// Since is the held alert, deploy and PR events that occurred at or after t, oldest first, and whether the feed has
// evicted any event that occurred at or after t (so the list may be missing some). Posts and fleet events are not
// the bridge's alert, deploy or PR events and are left out.
func (f *Feed) Since(t time.Time) (evs []Event, lost bool) {
	f.mu.Lock()
	for _, es := range f.evs {
		for _, e := range es {
			if !e.Time.Before(t) && (strings.HasPrefix(e.Type, "alert.") || strings.HasPrefix(e.Type, "deploy.") || strings.HasPrefix(e.Type, "forge.")) {
				evs = append(evs, e)
			}
		}
	}
	lost = !f.lostAt.IsZero() && !f.lostAt.Before(t)
	f.mu.Unlock()
	slices.SortFunc(evs, less)
	return evs, lost
}
