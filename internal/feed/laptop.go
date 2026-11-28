package feed

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// Posts: a session's own posts, one event each (type dev.bnei.laptop.post.created, subject laptop/session/<session>).
// Nothing is read out of a post's text: what it is about, whether it needs the owner and what it corrects are fields.
//
// The event's fields:
//
//	session        a lowercase UUID
//	session_label  the session's name for itself (optional)
//	repo, branch   where the session works (optional)
//	post_id        a UUID
//	text           the post, as Markdown
//	about          a list of {repo "<owner>/<name>", number}
//	needs_you      absent, or a list of strings; an empty list clears an earlier one; null is not a value
//	corrects       a UUID: the post_id of an earlier post of the same session
//	reply_to       a UUID: the post_id of the post this one answers (any session)
//	topic          one line, 1 to 120 characters, opens a talk; not with reply_to
//
// The source is LaptopSource, and the time of a post is the event's time.
const (
	laptopType   = "laptop.post.created"
	LaptopSource = "ingest/laptop"
	KindLaptop   = "laptop"
	KindTopic    = "topic"

	// LaptopClose: a laptop thread counts as closed this long after its last post (no event ends a session).
	LaptopClose = 24 * time.Hour
	// NeedsLife: a needs_you list stands this long after its post, unless a newer post replaces or clears it.
	NeedsLife = 7 * 24 * time.Hour

	maxPostRunes = 4000 // a post is kept to this many runes
	maxAbout     = 10   // PRs per post
	maxPRClaims  = 50   // claims per PR thread, the oldest dropped
	claimRunes   = 280
	maxNeeds     = 20  // items in a needs_you list
	needRunes    = 200 // each
	listRunes    = 400 // an entry's text in the list answer (the thread has it whole)
	topicRunes   = 120 // a topic's words
	talkLast     = 2   // replies a talk card shows
)

// Claim is a PR a post is about: Repo is "<owner>/<repo>" as a forge subject names it.
type Claim struct {
	Repo string
	N    int
}

// uuid is a lowercase UUID, the form session, post_id and corrects have.
func uuid(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < 36; i++ {
		switch c := s[i]; {
		case i == 8 || i == 13 || i == 18 || i == 23:
			if c != '-' {
				return false
			}
		case (c < '0' || c > '9') && (c < 'a' || c > 'f'):
			return false
		}
	}
	return true
}

func parseLaptop(e Event, r Raw) (Event, bool) {
	var d struct {
		Session      string `json:"session"`
		SessionLabel string `json:"session_label"`
		Repo         string `json:"repo"`
		Branch       string `json:"branch"`
		PostID       string `json:"post_id"`
		Text         string `json:"text"`
		About        []struct {
			Repo   string `json:"repo"`
			Number int    `json:"number"`
		} `json:"about"`
		NeedsYou json.RawMessage `json:"needs_you"`
		Corrects string          `json:"corrects"`
		ReplyTo  string          `json:"reply_to"`
		Topic    string          `json:"topic"`
	}
	if r.Source != LaptopSource || json.Unmarshal(r.Data, &d) != nil || !uuid(d.Session) || !uuid(d.PostID) ||
		(d.Corrects != "" && !uuid(d.Corrects)) || (d.ReplyTo != "" && !uuid(d.ReplyTo)) {
		return e, false
	}
	e.Key = line(d.Session, 128)
	e.Repo, e.Branch, e.Title = line(d.Repo, 100), line(d.Branch, 100), line(d.SessionLabel, 120)
	e.PostID, e.Corrects = line(d.PostID, 128), line(d.Corrects, 128)
	e.Text = clean(d.Text, maxPostRunes)
	if d.ReplyTo != d.PostID { // a post cannot answer itself
		e.ReplyTo = d.ReplyTo
	}
	if e.ReplyTo == "" { // a topic opens a talk: a reply joins one
		e.Topic = line(d.Topic, topicRunes)
	}
	for _, a := range d.About[:min(len(d.About), 4*maxAbout)] {
		repo := a.Repo
		if o, n, ok := strings.Cut(repo, "/"); ok && name(o) && name(n) && a.Number > 0 && len(e.About) < maxAbout {
			if c := (Claim{repo, a.Number}); !slices.Contains(e.About, c) {
				e.About = append(e.About, c)
			}
		}
	}
	if len(d.NeedsYou) > 0 {
		var items []json.RawMessage
		if json.Unmarshal(d.NeedsYou, &items) != nil || items == nil { // null and non-lists are no value
			return e, false
		}
		e.NeedsSet = true
		for _, raw := range items[:min(len(items), 4*maxNeeds)] {
			var item string
			if json.Unmarshal(raw, &item) == nil {
				if item = line(item, needRunes); item != "" && len(e.NeedsList) < maxNeeds {
					e.NeedsList = append(e.NeedsList, item)
				}
			}
		}
	}
	return e, e.Text != ""
}

// post is a laptop thread's latest needs_you (by seq): the entry that carries it and its list, none when it clears.
type post struct {
	at   time.Time
	seq  int64
	idx  int
	list []string
}

type pending struct {
	e   Event
	t   *Thread
	idx int // the post's entry in t
}

// place is where a post sits: entry idx of t's own entries, and the topic whose chain it belongs to ("" for none).
type place struct {
	t     *Thread
	idx   int
	topic string
}

type laptops struct {
	threads map[string]*Thread
	pend    []pending
	first   map[string]int64 // post_id -> the lowest seq that carries it: the one a reply finds
	by      map[string]place
	topics  []*Thread
	copies  [][2]place         // a reply copy under a plain post, and the post it copies
	members map[string][]place // a topic thread -> its posts, in fold order
}

func newLaptops(evs []Event) *laptops {
	l := &laptops{threads: map[string]*Thread{}, first: map[string]int64{}, by: map[string]place{}, members: map[string][]place{}}
	for _, e := range evs {
		if e.Type == laptopType {
			if s, ok := l.first[e.PostID]; !ok || e.Seq < s {
				l.first[e.PostID] = e.Seq
			}
		}
	}
	return l
}

// authorOf is a session's name for a post: its own label, else repo@branch, else its id's start.
func authorOf(e Event) string {
	switch {
	case e.Title != "":
		return e.Title
	case e.Repo != "" && e.Branch != "":
		return e.Repo + "@" + e.Branch
	case e.Repo != "" || e.Branch != "":
		return e.Repo + e.Branch
	}
	return "Session " + string([]rune(e.Key)[:8])
}

// apply folds one post: an entry of its own, quoted, in the session's thread. The thread's state is the clock's (finish).
// A reply also finds its parent (first by seq; a parent folds first, as posts fold by time and seq): the reply names
// it, joins its talk, and, when the parent is a plain post of another session, shows under it there too, a copy that
// changes nothing of that thread. A parent not found leaves the reply flat.
func (l *laptops) apply(e Event, out *[]*Thread) {
	t := l.threads[e.Key]
	if t == nil {
		t = &Thread{ID: threadID(KindLaptop, e.Key), Kind: KindLaptop, State: StateOpen, OpenedAt: e.Time, TitleQuoted: true}
		l.threads[e.Key] = t
		*out = append(*out, t)
	}
	name := authorOf(e)
	switch {
	case e.Title == "" && e.Repo == "" && e.Branch == "":
		t.Title = name
	default:
		t.Title = "Laptop: " + name
	}
	ent := Entry{Time: e.Time, Actor: "session", Text: e.Text, Quoted: true, Markdown: true, PostID: e.PostID, Corrects: e.Corrects, Session: e.Key, SessionLabel: name, ReplyTo: e.ReplyTo, seq: e.Seq}
	here := place{t, len(t.Entries), ""}
	if p, ok := l.by[e.ReplyTo]; ok && e.ReplyTo != "" {
		ent.ReplyToLabel = p.t.Entries[p.idx].SessionLabel
		here.topic = p.topic
		if p.topic == "" && p.t != t {
			cp := ent
			cp.Corrects, cp.Thread = "", t.ID
			l.copies = append(l.copies, [2]place{{p.t, len(p.t.Entries), ""}, here})
			p.t.Entries = append(p.t.Entries, cp)
		}
	}
	if e.Topic != "" && l.first[e.PostID] == e.Seq { // a post_id another session had first opens nothing
		top := &Thread{ID: threadID(KindTopic, e.PostID), Kind: KindTopic, State: StateOpen, OpenedAt: e.Time, Title: "Topic: " + e.Topic, TitleQuoted: true}
		l.topics = append(l.topics, top)
		here.topic = top.ID
	}
	ent.talk = here.topic != ""
	t.Entries = append(t.Entries, ent)
	if s, ok := l.first[e.PostID]; ok && s == e.Seq && e.PostID != "" {
		l.by[e.PostID] = here
	}
	if here.topic != "" {
		l.members[here.topic] = append(l.members[here.topic], here)
	}
	t.LastActivityAt = e.Time
	if e.NeedsSet && (t.post == nil || e.Seq > t.post.seq) { // the latest by seq, whatever order the times put them in
		t.post = &post{e.Time, e.Seq, here.idx, e.NeedsList}
	}
	if len(e.About) > 0 {
		l.pend = append(l.pend, pending{e, t, here.idx})
	}
}

// finishCopies gives each reply copy the corrected state its own session's finish set on the post it copies.
func (l *laptops) finishCopies() {
	for _, c := range l.copies {
		h, e := c[1].t.Entries[c[1].idx], &c[0].t.Entries[c[0].idx]
		e.Correction, e.Corrects, e.CorrectedBy = h.Correction, h.Corrects, h.CorrectedBy
	}
}

// addTopics adds the talks as threads, after every session thread: a talk is a view of posts that stay in their
// sessions (finish fills it).
func (l *laptops) addTopics(out *[]*Thread) { *out = append(*out, l.topics...) }

// finish sets what the clock decides. The thread closes 24 h after its last post (the timeline's end), but a
// standing needs_you keeps needs_owner for NeedsLife after its post whatever the thread's state.
func (l *laptops) finish(t *Thread, now time.Time) {
	if t.Kind == KindTopic { // a talk: copies of its posts as their sessions finished them, closed 24 h after the last
		for _, m := range l.members[t.ID] {
			e := m.t.Entries[m.idx]
			t.Entries = append(t.Entries, e)
			t.LastActivityAt = e.Time
		}
		t.State = StateClosed
		if now.Sub(t.LastActivityAt) < LaptopClose {
			t.State = StateOpen
		}
		return
	}
	if t.Kind != KindLaptop {
		return
	}
	t.State = StateClosed
	if now.Sub(t.LastActivityAt) < LaptopClose {
		t.State = StateOpen
	}
	// A correction names an earlier post of this session (by seq, so no loop is possible); any other is a plain post.
	at := make(map[string]int, len(t.Entries))
	for i, e := range t.Entries {
		if _, dup := at[e.PostID]; !dup && e.PostID != "" && e.Thread == "" { // not a copy of another session's reply
			at[e.PostID] = i
		}
	}
	for i := range t.Entries {
		e := &t.Entries[i]
		if e.Corrects == "" || e.Thread != "" {
			continue
		}
		if j, ok := at[e.Corrects]; ok && t.Entries[j].seq < e.seq {
			e.Correction = true
			t.Entries[j].CorrectedBy = e.PostID
		} else {
			e.Corrects = ""
		}
	}
	if p := t.post; p != nil && len(p.list) > 0 && now.Sub(p.at) < NeedsLife {
		t.NeedsOwner, t.NeedsBy = true, "session"
		t.Entries[p.idx].AsksOwner, t.Entries[p.idx].NeedsList = true, p.list
	}
}

// claims shows each post in the PR threads it names, as a claim entry of its first 280 characters with a link to the
// post's thread. A claim changes nothing else of the PR thread (not its state, title, last activity or needs), and a
// PR the feed has no thread for gets none. Each PR thread keeps its newest maxPRClaims claims: posts are taken newest
// first and a full thread takes no more, so what is built stays small however many posts there are.
func (l *laptops) claims(pr *prs) {
	kept := map[*Thread][]Entry{}
	for i := len(l.pend) - 1; i >= 0; i-- {
		p := l.pend[i]
		cut := ""
		for _, c := range p.e.About {
			t := pr.threads[prKey{c.Repo, c.N}]
			ref := Ref{Repo: c.Repo, Number: c.N}
			if t != nil {
				ref.Thread = t.ID
			}
			he := &p.t.Entries[p.idx]
			if he.About == nil {
				he.About = make([]Ref, 0, len(p.e.About))
			}
			he.About = append(he.About, ref)
			if t == nil || len(kept[t]) >= maxPRClaims {
				continue
			}
			if cut == "" {
				text := []rune(p.e.Text)
				cut = string(text[:min(len(text), claimRunes)])
				if len(text) > claimRunes {
					cut += "…"
				}
			}
			kept[t] = append(kept[t], Entry{Time: p.e.Time, Actor: "session", Text: cut, Quoted: true, Claim: true, Thread: p.t.ID, PostID: p.e.PostID, SessionLabel: clean(authorOf(p.e), 80), Session: p.e.Key, seq: p.e.Seq})
		}
	}
	for t, cl := range kept {
		t.Entries = append(t.Entries, cl...)
		slices.SortStableFunc(t.Entries, func(a, b Entry) int {
			return cmp.Or(a.Time.Compare(b.Time), cmp.Compare(a.seq, b.seq))
		})
	}
}
