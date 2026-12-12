package feed

import (
	"slices"
	"strings"
	"time"
)

// reported is whether Since returns events of this type: the bridge's alert, deploy and forge events.
func reported(typ string) bool {
	return strings.HasPrefix(typ, "alert.") || strings.HasPrefix(typ, "deploy.") || strings.HasPrefix(typ, "forge.")
}

// Since is the held alert, deploy and PR events that occurred at or after t, oldest first, and whether the feed has
// evicted any event that occurred at or after t (so the list may be missing some). Posts and fleet events are not
// the bridge's alert, deploy or PR events and are left out.
func (f *Feed) Since(t time.Time) (evs []Event, lost bool) {
	f.mu.Lock()
	for _, es := range f.evs {
		for _, e := range es {
			if !e.Time.Before(t) && reported(e.Type) {
				evs = append(evs, e)
			}
		}
	}
	lost = !f.lostAt.IsZero() && !f.lostAt.Before(t)
	f.mu.Unlock()
	slices.SortFunc(evs, less)
	return evs, lost
}
