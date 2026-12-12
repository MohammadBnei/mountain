package feed

import "testing"

func TestSince(t *testing.T) {
	f := New(3, 1<<20)
	for i := 1; i <= 5; i++ { // minutes 1..5; minutes 1 and 2 are evicted
		f.Ingest(fire(int64(i), "f"+string(rune('0'+i)), i))
	}
	evs, lost := f.Since(at(3))
	if len(evs) != 3 || evs[0].Time != at(3) || evs[2].Time != at(5) {
		t.Errorf("events %d, first %v", len(evs), evs)
	}
	if lost {
		t.Error("evicted events are older than t: nothing since t is missing")
	}
	if evs, lost = f.Since(at(2)); !lost || len(evs) != 3 {
		t.Errorf("an evicted event at minute 2 is since t=2: lost=%v", lost)
	}
}
