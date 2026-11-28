package feed

import (
	"strings"
	"testing"
	"time"
)

func topicOf(th []Thread) (Thread, bool) {
	for _, t := range th {
		if t.Kind == KindTopic {
			return t, true
		}
	}
	return Thread{}, false
}

func byID(th []Thread, id string) Thread {
	for _, t := range th {
		if t.ID == id {
			return t
		}
	}
	return Thread{}
}

// A talk: a root, replies from two more sessions (one a reply to a reply), an orphan and a plain post that is not in it.
func TestTopicChain(t *testing.T) {
	root := laptopRaw(1, "s1", 0, "root", map[string]any{"topic": "who owns the marker"})
	r2 := laptopRaw(2, "s2", 1, "from two", map[string]any{"reply_to": pid(1)})
	r3 := laptopRaw(3, "s3", 2, "from three", map[string]any{"reply_to": pid(2), "needs_you": []string{"decide"}})
	orphan := laptopRaw(4, "s4", 3, "orphan", map[string]any{"reply_to": pid(99)})
	plain := laptopRaw(5, "s1", 4, "plain", nil)
	th := fold(t, 10, root, r2, r3, orphan, plain)
	top, ok := topicOf(th)
	if !ok || top.ID != threadID(KindTopic, pid(1)) || top.Title != "Topic: who owns the marker" || !top.TitleQuoted {
		t.Fatalf("topic %+v", top)
	}
	if len(top.Entries) != 3 || top.Entries[1].ReplyTo != pid(1) || top.Entries[2].ReplyTo != pid(2) || top.Entries[1].ReplyToLabel != "demo@work" || top.Entries[2].Session == top.Entries[1].Session {
		t.Errorf("entries %+v", top.Entries)
	}
	if top.NeedsOwner || top.State != StateOpen || top.OpenedAt != at(0) || top.LastActivityAt != at(2) {
		t.Errorf("state %+v", top)
	}
	for _, l := range byKind(th, KindLaptop) {
		for _, e := range l.Entries {
			if e.PostID == pid(4) && (e.ReplyTo != pid(99) || e.ReplyToLabel != "") {
				t.Errorf("orphan %+v", e)
			}
		}
	}
	if len(top.Entries) != 3 {
		t.Errorf("orphan or plain joined")
	}
	if n := len(byKind(th, KindLaptop)); n != 4 {
		t.Errorf("%d session threads", n)
	}
	// needs stays per session: s3's thread asks, the talk does not
	var asks int
	for _, l := range byKind(th, KindLaptop) {
		if l.NeedsOwner {
			asks++
		}
	}
	if asks != 1 {
		t.Errorf("%d threads need the owner", asks)
	}
	if !top.Entries[2].AsksOwner || len(top.Entries[2].NeedsList) != 1 {
		t.Errorf("the ask is not copied: %+v", top.Entries[2])
	}
}

func TestTopicClosesAt24h(t *testing.T) {
	root := laptopRaw(1, "s1", 0, "root", map[string]any{"topic": "x"})
	reply := laptopRaw(2, "s2", 60, "late", map[string]any{"reply_to": pid(1)})
	if top, _ := topicOf(fold(t, 60+23*60, root, reply)); top.State != StateOpen {
		t.Errorf("state at 23 h: %s", top.State)
	}
	if top, _ := topicOf(fold(t, 60+25*60, root, reply)); top.State != StateClosed {
		t.Errorf("state at 25 h: %s", top.State)
	}
}

// The first post by seq is the one a reply finds; a copy of the id from another session is ignored.
func TestTopicFirstBySeq(t *testing.T) {
	root := laptopRaw(1, "s1", 0, "root", map[string]any{"topic": "x", "session_label": "one"})
	dup := laptopRaw(2, "s2", 1, "same id", map[string]any{"post_id": pid(1), "session_label": "two"})
	reply := laptopRaw(3, "s3", 2, "reply", map[string]any{"reply_to": pid(1)})
	top, _ := topicOf(fold(t, 10, root, dup, reply))
	if len(top.Entries) != 2 || top.Entries[1].ReplyToLabel != "one" {
		t.Errorf("%+v", top.Entries)
	}
}

// A reply to a plain post shows under it in its session's thread, and changes nothing of that thread.
func TestReplyToPlainPost(t *testing.T) {
	plain := laptopRaw(1, "s1", 0, "plain", nil)
	reply := laptopRaw(2, "s2", 5, "answer", map[string]any{"reply_to": pid(1)})
	base := lap(t, 10, plain)
	var home Thread
	for _, l := range byKind(fold(t, 10, plain, reply), KindLaptop) {
		if l.ID == base.ID {
			home = l
		}
	}
	if len(home.Entries) != 2 || home.Entries[1].ReplyTo != pid(1) || home.Entries[1].Thread == "" || home.Entries[1].ReplyToLabel == "" {
		t.Fatalf("no nested reply: %+v", home.Entries)
	}
	if home.Title != base.Title || home.State != base.State || home.LastActivityAt != base.LastActivityAt || home.NeedsOwner != base.NeedsOwner {
		t.Errorf("the thread changed: %+v vs %+v", home, base)
	}
	if _, ok := topicOf(fold(t, 10, plain, reply)); ok {
		t.Error("a talk without a topic")
	}
}

// The corrected flag of a reply is copied into the talk; a topic with a reply_to is no topic.
func TestTopicCorrection(t *testing.T) {
	root := laptopRaw(1, "s1", 0, "root", map[string]any{"topic": "x"})
	r := laptopRaw(2, "s2", 1, "wrong", map[string]any{"reply_to": pid(1)})
	fix := laptopRaw(3, "s2", 2, "right", map[string]any{"reply_to": pid(1), "corrects": pid(2)})
	top, _ := topicOf(fold(t, 10, root, r, fix))
	if len(top.Entries) != 3 || top.Entries[1].CorrectedBy != pid(3) || !top.Entries[2].Correction || top.Entries[2].Corrects != pid(2) {
		t.Errorf("%+v", top.Entries)
	}
	both := laptopRaw(4, "s1", 3, "x", map[string]any{"topic": "t", "reply_to": pid(1)})
	if th := fold(t, 10, root, both); len(byKind(th, KindTopic)) != 1 {
		t.Error("a topic with reply_to opened a talk")
	}
}

// The list: a talk's card, and no session card for a session whose newest post is in the talk.
func TestTopicList(t *testing.T) {
	f := New(1000, 1<<24)
	f.now = func() time.Time { return at(10) }
	for _, r := range []Raw{
		laptopRaw(1, "s1", 0, "root", map[string]any{"topic": "x"}),
		laptopRaw(2, "s2", 1, "a", map[string]any{"reply_to": pid(1)}),
		laptopRaw(3, "s3", 2, "b", map[string]any{"reply_to": pid(2)}),
		laptopRaw(4, "s2", 3, "c", map[string]any{"reply_to": pid(3)}),
	} {
		f.Ingest(r)
	}
	page, _, _ := f.List(10, "")
	if len(page) != 1 || page[0].Kind != KindTopic {
		t.Fatalf("%d rows, first %s", len(page), page[0].Kind)
	}
	tk := page[0].Talk
	if tk == nil || tk.Root.Text != "root" || tk.Replies != 3 || tk.Sessions != 3 || len(tk.Last) != 2 || tk.Last[1].Text != "c" || len(page[0].Entries) != 0 {
		t.Errorf("talk %+v", tk)
	}
}

// A post's about carries the PR thread's id when the feed holds that thread, so the page can link to it.
func TestAboutRefs(t *testing.T) {
	post := laptopRaw(10, "s1", 3, "x", map[string]any{"about": about{{"repo": "acme/demo-a", "number": 7}, {"repo": "acme/demo-b", "number": 1}}})
	th := fold(t, 10, prOpened(t, "demo-a", 7, 1), post)
	e := lap2(th).Entries[0]
	if len(e.About) != 2 || e.About[0].Thread != byKind(th, KindPR)[0].ID || e.About[1].Thread != "" {
		t.Errorf("%+v", e.About)
	}
}

func lap2(th []Thread) Thread { return byKind(th, KindLaptop)[0] }

// Two sessions may carry the same post_id: only the first by seq opens the talk, one thread has the id.
func TestTopicDuplicateID(t *testing.T) {
	a := laptopRaw(1, "s1", 0, "first", map[string]any{"topic": "one"})
	b := laptopRaw(2, "s2", 1, "second", map[string]any{"topic": "two", "post_id": pid(1)})
	r := laptopRaw(3, "s3", 2, "reply", map[string]any{"reply_to": pid(1)})
	th := fold(t, 10, a, b, r)
	var n int
	for _, x := range th {
		if x.Kind == KindTopic {
			n++
			if x.Title != "Topic: one" || len(x.Entries) != 2 {
				t.Errorf("%+v", x)
			}
		}
	}
	ids := map[string]bool{}
	for _, x := range th {
		if ids[x.ID] {
			t.Errorf("two threads with id %s", x.ID)
		}
		ids[x.ID] = true
	}
	if n != 1 {
		t.Errorf("%d topics", n)
	}
}

func entryOf(th []Thread, thread string, post string) Entry {
	for _, x := range th {
		if x.ID == thread {
			for _, e := range x.Entries {
				if e.PostID == post {
					return e
				}
			}
		}
	}
	return Entry{}
}

// A reply copy under another session's post is not that session's to correct; its own session's correction reaches it.
func TestReplyCopyCorrections(t *testing.T) {
	p1 := laptopRaw(1, "s1", 0, "plain", nil)
	r := laptopRaw(2, "s2", 1, "reply", map[string]any{"reply_to": pid(1)})
	bad := laptopRaw(3, "s1", 2, "tries to correct s2's reply", map[string]any{"corrects": pid(2)})
	home := threadID(KindLaptop, "00000000-0000-4000-8000-000000000001")
	th := fold(t, 10, p1, r, bad)
	if c := entryOf(th, home, pid(2)); c.CorrectedBy != "" {
		t.Errorf("another session corrected the copy: %+v", c)
	}
	if e := entryOf(th, home, pid(3)); e.Correction || e.Corrects != "" {
		t.Errorf("a correction of another session's post: %+v", e)
	}
	fix := laptopRaw(4, "s2", 3, "fixed reply", map[string]any{"reply_to": pid(1), "corrects": pid(2)})
	th = fold(t, 10, p1, r, fix)
	if c := entryOf(th, home, pid(2)); c.CorrectedBy != pid(4) {
		t.Errorf("the copy is not marked corrected: %+v", c)
	}
	if c := entryOf(th, home, pid(4)); !c.Correction || c.Corrects != pid(2) {
		t.Errorf("the correcting copy: %+v", c)
	}
}

// One CI run with two results is one link, with the later words.
func TestRunLinkOnce(t *testing.T) {
	rs := append(prLife(t), forge(t, 7, "action_run_failure", "action_run.recover", "forge/MohammadBnei/editable-blog/run/117", "d-run2", 6))
	for _, th := range byKind(fold(t, 10, rs...), KindPR) {
		var runs []Link
		for _, l := range th.Links {
			if l.Kind == "run" {
				runs = append(runs, l)
			}
		}
		if len(runs) != 1 || !strings.Contains(runs[0].Text, "recovered") {
			t.Errorf("run links: %+v", runs)
		}
	}
}
