package api_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/journal"
)

// followupSpy wraps the fake: it records the follow-up requests and can block one.
type followupSpy struct {
	ai.Fake
	mu      sync.Mutex
	asks    []ai.FollowUpRequest
	started chan struct{}
	release chan struct{}
}

func (p *followupSpy) FollowUp(ctx context.Context, c ai.Credentials, r ai.FollowUpRequest) (ai.FollowUpReply, error) {
	p.mu.Lock()
	p.asks = append(p.asks, r)
	p.mu.Unlock()
	if p.release != nil {
		p.started <- struct{}{}
		<-p.release
	}
	return p.Fake.FollowUp(ctx, c, r)
}

func (p *followupSpy) calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.asks)
}

// reviewed stores an entry and reviews it with the fake (two mistakes: 我昨, 我今).
func (e journalEnv) reviewed(t *testing.T, id, text string) journal.Review {
	t.Helper()
	e.putEntry(t, e.ws, id, text)
	r := e.post(t, "/api/journal/review", map[string]any{"workspaceId": e.ws, "entryId": id})
	if r.StatusCode != 200 {
		t.Fatalf("review: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	var rev journal.Review
	decodeJSON(t, r, &rev)
	return rev
}

func (e journalEnv) ask(t *testing.T, path, annotationID, text, turnID string) (*http.Response, journal.Followups) {
	t.Helper()
	r := doJSON(t, http.MethodPost, e.url, path+"/followups/ask"+wsQ(e.ws), e.token, map[string]any{"annotationId": annotationID, "text": text, "turnId": turnID})
	var doc journal.Followups
	if r.StatusCode == 200 {
		decodeJSON(t, r, &doc)
	}
	return r, doc
}

func (e journalEnv) followups(t *testing.T, path string) (journal.Followups, int) {
	t.Helper()
	r := doJSON(t, http.MethodGet, e.url, path+"/followups"+wsQ(e.ws), e.token, nil)
	var doc journal.Followups
	if r.StatusCode == 200 {
		decodeJSON(t, r, &doc)
	}
	return doc, r.StatusCode
}

func (e journalEnv) mark(t *testing.T, path, annotationID string, on bool) (*http.Response, journal.Followups) {
	t.Helper()
	r := doJSON(t, http.MethodPut, e.url, path+"/followups/marks"+wsQ(e.ws), e.token, map[string]any{"annotationId": annotationID, "notMistake": on})
	var doc journal.Followups
	if r.StatusCode == 200 {
		decodeJSON(t, r, &doc)
	}
	return r, doc
}

// #298: every follow-up route needs a user, is scoped to one of the caller's
// workspaces and never reaches another user's entry or conversation.
func TestFollowupRoutesAccess(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	e.reviewed(t, "e1", "我昨天去学校。")
	c := e.startConversation(t, "", "beginner")
	bob := registerUser(t, e.url, "bob", e.token)
	bobWS := createWorkspace(t, e.url, bob, "zh", "")
	for _, base := range []string{"/api/journal/entries/e1", "/api/journal/conversations/" + c.ID} {
		routes := []struct{ method, path string }{
			{http.MethodGet, base + "/followups"},
			{http.MethodPost, base + "/followups/ask"},
			{http.MethodPut, base + "/followups/marks"},
		}
		body := map[string]any{"annotationId": "a1", "text": "?", "turnId": "tb", "notMistake": true}
		for _, rt := range routes {
			if r := doJSON(t, rt.method, e.url, rt.path+wsQ(e.ws), "", declared(rt.path, body)); r.StatusCode != 401 {
				t.Errorf("%s %s without a token: %d", rt.method, rt.path, r.StatusCode)
			}
			if r := doJSON(t, rt.method, e.url, rt.path+wsQ(e.ws), bob, declared(rt.path, body)); r.StatusCode != 404 {
				t.Errorf("%s %s in another user's workspace: %d, want 404", rt.method, rt.path, r.StatusCode)
			}
			if r := doJSON(t, rt.method, e.url, rt.path, e.token, declared(rt.path, body)); r.StatusCode != 400 {
				t.Errorf("%s %s without a workspace: %d, want 400", rt.method, rt.path, r.StatusCode)
			}
			// Bob in his own workspace with Alice's ids: not found.
			if r := doJSON(t, rt.method, e.url, rt.path+wsQ(bobWS), bob, declared(rt.path, body)); r.StatusCode != 404 {
				t.Errorf("bob %s %s: %d, want 404", rt.method, rt.path, r.StatusCode)
			}
		}
	}
	if doc, st := e.followups(t, "/api/journal/entries/e1"); st != 200 || len(doc.Threads) != 0 || len(doc.NotMistakes) != 0 {
		t.Errorf("alice's follow-ups after bob: %d %+v", st, doc)
	}
}

func TestFollowupThreadRetryAndCaps(t *testing.T) {
	spy := &followupSpy{}
	e := newJournalEnv(t, spy, true)
	doJSON(t, http.MethodPut, e.url, "/api/journal/settings"+wsQ(e.ws), e.token, map[string]any{"guidance": "be kind", "explanationLanguage": "de"})
	text := "我昨天去学校。我今天很高兴。"
	rev := e.reviewed(t, "e1", text)
	path := "/api/journal/entries/e1"

	empty, st := e.followups(t, path)
	if st != 200 || len(empty.Threads) != 0 || empty.ReviewAt != rev.CreatedAt || empty.Source != "entry" {
		t.Fatalf("empty = %d %+v", st, empty)
	}
	r, doc := e.ask(t, path, "a1", "  Warum?  ", "q1")
	if r.StatusCode != 200 {
		t.Fatalf("ask: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	th := doc.Threads[0]
	if th.AnnotationID != "a1" || len(th.Messages) != 2 || th.Messages[0].Text != "Warum?" || th.Messages[1].Role != "tutor" ||
		!strings.Contains(th.Messages[1].Text, "fake answer in de about 我昨") || th.Messages[1].Provider != "anthropic" || th.Messages[1].Model == "" ||
		th.Messages[1].OriginalOK == nil || *th.Messages[1].OriginalOK || th.Messages[0].TextHash != journal.TextHash(text) {
		t.Fatalf("thread = %+v", th)
	}
	// What was sent: the text, the annotation, the guidance, the languages; nothing else.
	got := spy.asks[0]
	if got.Text != text || got.Annotation == nil || got.Annotation.Quote != "我昨" || got.Guidance != "be kind" || got.ExplanationLanguage != "de" ||
		got.Language != "zh" || got.Question != "Warum?" || len(got.Thread) != 0 || got.Annotations != nil {
		t.Errorf("request = %+v", got)
	}
	// A retry with the same turn id answers the stored document, no second call.
	if r, again := e.ask(t, path, "a1", "Warum?", "q1"); r.StatusCode != 200 || len(again.Threads[0].Messages) != 2 || spy.calls() != 1 {
		t.Fatalf("retry: %d %+v, %d calls", r.StatusCode, again, spy.calls())
	}
	// The second question sends the thread so far.
	if r, _ := e.ask(t, path, "a1", "Und sonst?", "q2"); r.StatusCode != 200 || len(spy.asks[1].Thread) != 2 || spy.asks[1].Thread[1].Role != "tutor" {
		t.Fatalf("second: %d, thread %+v", r.StatusCode, spy.asks[1].Thread)
	}
	// The whole review: every annotation and the summary.
	r, doc = e.ask(t, path, "", "Was soll ich üben?", "q3")
	if r.StatusCode != 200 || len(doc.Threads) != 2 || spy.asks[2].Annotation != nil || len(spy.asks[2].Annotations) != 2 || !strings.HasPrefix(spy.asks[2].Summary, "Fake review") {
		t.Fatalf("whole: %d %+v / %+v", r.StatusCode, doc, spy.asks[2])
	}
	if !strings.Contains(doc.Threads[1].Messages[1].Text, "the whole review") {
		t.Errorf("whole answer %+v", doc.Threads[1])
	}

	// Refusals, none of which calls the provider.
	n := spy.calls()
	cases := []struct {
		ann, text, turn string
		status          int
		code            string
	}{
		{"a1", "   ", "r1", 422, "empty"},
		{"a1", strings.Repeat("字", journal.MaxQuestionRunes+1), "r2", 413, "too_long"},
		{"a1", "a\x07b", "r3", 400, "bad_request"},
		{"a9", "?", "r4", 404, "annotation_not_found"},
		{"a1", "?", "not valid", 400, "bad_request"},
	}
	for _, c := range cases {
		r, _ := e.ask(t, path, c.ann, c.text, c.turn)
		var b struct{ Error string }
		decodeJSON(t, r, &b)
		if r.StatusCode != c.status || b.Error != c.code {
			t.Errorf("ask %q/%q: %d %q, want %d %q", c.ann, journalCut(c.text), r.StatusCode, b.Error, c.status, c.code)
		}
	}
	if got := spy.calls(); got != n {
		t.Errorf("the refusals called the provider %d times", got-n)
	}
	for i := 2; i < journal.MaxThreadQuestions; i++ {
		if r, _ := e.ask(t, path, "a1", "?", fmt.Sprintf("f%d", i)); r.StatusCode != 200 {
			t.Fatalf("question %d: %d", i+1, r.StatusCode)
		}
	}
	n = spy.calls()
	r, _ = e.ask(t, path, "a1", "?", "past")
	var b struct{ Error string }
	decodeJSON(t, r, &b)
	if r.StatusCode != 409 || b.Error != "thread_full" || spy.calls() != n {
		t.Errorf("past the thread cap: %d %q, %d calls", r.StatusCode, b.Error, spy.calls()-n)
	}
	if _, st := e.followups(t, "/api/journal/entries/nope"); st != 404 {
		t.Errorf("follow-ups of a missing entry: %d", st)
	}
	e.putEntry(t, e.ws, "e2", "x")
	r, _ = e.ask(t, "/api/journal/entries/e2", "a1", "?", "nr")
	decodeJSON(t, r, &b)
	if r.StatusCode != 409 || b.Error != "no_review" {
		t.Errorf("an entry without a review: %d %q", r.StatusCode, b.Error)
	}
}

func journalCut(s string) string {
	r := []rune(s)
	if len(r) > 10 {
		return string(r[:10]) + "…"
	}
	return s
}

// #298: an edited entry keeps its thread, marked by the old text's hash; a
// new review clears it; the entry's delete removes it.
func TestFollowupStaleAndCleared(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	text := "我昨天去学校。我今天很高兴。"
	e.reviewed(t, "e1", text)
	path := "/api/journal/entries/e1"
	if r, _ := e.ask(t, path, "a1", "?", "q1"); r.StatusCode != 200 {
		t.Fatal(r.StatusCode)
	}
	e.putEntry(t, e.ws, "e1", "我昨天去了学校。我今天很高兴。")
	doc, _ := e.followups(t, path)
	if len(doc.Threads) != 1 || doc.Threads[0].Messages[0].TextHash != journal.TextHash(text) {
		t.Fatalf("after the edit: %+v", doc)
	}
	// A new review clears the threads and the marks.
	if r, _ := e.mark(t, path, "a1", true); r.StatusCode != 200 {
		t.Fatal(r.StatusCode)
	}
	e.reviewed(t, "e1", "我昨天去了学校。我今天很高兴。")
	if doc, _ := e.followups(t, path); len(doc.Threads) != 0 || len(doc.NotMistakes) != 0 {
		t.Fatalf("after a new review: %+v", doc)
	}
	if r, _ := e.ask(t, path, "a1", "?", "q2"); r.StatusCode != 200 {
		t.Fatal(r.StatusCode)
	}
	if r := doJSON(t, http.MethodDelete, e.url, path+wsQ(e.ws), e.token, nil); r.StatusCode != 204 {
		t.Fatal(r.StatusCode)
	}
	var left int
	e.db.QueryRow(`SELECT COUNT(*) FROM journal_followups`).Scan(&left)
	if left != 0 {
		t.Errorf("%d follow-up rows after deleting the entry", left)
	}
}

// #298: a new review that lands while the follow-up's provider call runs:
// nothing is stored and the answer is review_changed.
func TestFollowupWhileTheReviewIsReplaced(t *testing.T) {
	spy := &followupSpy{started: make(chan struct{}), release: make(chan struct{})}
	e := newJournalEnv(t, spy, true)
	e.reviewed(t, "e1", "我昨天去学校。")
	done := make(chan *http.Response)
	go func() {
		r, _ := e.ask(t, "/api/journal/entries/e1", "a1", "?", "q1")
		done <- r
	}()
	<-spy.started
	// Another review, written directly (the AI slot is held by the question).
	if _, err := e.db.Exec(`UPDATE journal_reviews SET created_at = '2099-01-01T00:00:00Z' WHERE entry_id = 'e1'`); err != nil {
		t.Fatal(err)
	}
	close(spy.release)
	r := <-done
	var b struct{ Error string }
	decodeJSON(t, r, &b)
	if r.StatusCode != 409 || b.Error != "review_changed" {
		t.Fatalf("answer about a replaced review: %d %q", r.StatusCode, b.Error)
	}
	var left int
	e.db.QueryRow(`SELECT COUNT(*) FROM journal_followups`).Scan(&left)
	if left != 0 {
		t.Errorf("%d follow-up rows stored for a replaced review", left)
	}
}

// #298: a retry while the first call still runs is in_flight and makes no call.
func TestFollowupRetryInFlight(t *testing.T) {
	spy := &followupSpy{started: make(chan struct{}), release: make(chan struct{})}
	e := newJournalEnv(t, spy, true)
	e.reviewed(t, "e1", "我昨天去学校。")
	done := make(chan *http.Response)
	go func() {
		r, _ := e.ask(t, "/api/journal/entries/e1", "a1", "?", "q1")
		done <- r
	}()
	<-spy.started
	r, _ := e.ask(t, "/api/journal/entries/e1", "a1", "?", "q1")
	var b struct{ Error string }
	decodeJSON(t, r, &b)
	if r.StatusCode != 409 || b.Error != "in_flight" {
		t.Errorf("a retry while the first runs: %d %q", r.StatusCode, b.Error)
	}
	close(spy.release)
	if first := <-done; first.StatusCode != 200 {
		t.Fatalf("first: %d", first.StatusCode)
	}
	// Once it is stored, the retry answers it without a call.
	if r, doc := e.ask(t, "/api/journal/entries/e1", "a1", "?", "q1"); r.StatusCode != 200 || len(doc.Threads[0].Messages) != 2 || spy.calls() != 1 {
		t.Errorf("retry after: %d %+v, %d calls", r.StatusCode, doc, spy.calls())
	}
}

func TestFollowupNotAMistakeAndConversation(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	e.reviewed(t, "e1", "我昨天去学校。")
	path := "/api/journal/entries/e1"
	// The model judges the original fine; the learner marks it.
	r, doc := e.ask(t, path, "a1", "Is mine fine too? [[fake:fine]]", "q1")
	if r.StatusCode != 200 || !*doc.Threads[0].Messages[1].OriginalOK {
		t.Fatalf("ask: %d %+v", r.StatusCode, doc)
	}
	if r, doc = e.mark(t, path, "a1", true); r.StatusCode != 200 || len(doc.NotMistakes) != 1 || doc.NotMistakes[0] != "a1" {
		t.Fatalf("mark: %d %+v", r.StatusCode, doc)
	}
	if r, doc = e.mark(t, path, "a1", false); r.StatusCode != 200 || len(doc.NotMistakes) != 0 {
		t.Fatalf("unmark: %d %+v", r.StatusCode, doc)
	}
	if r, _ := e.mark(t, path, "a9", true); r.StatusCode != 404 {
		t.Errorf("mark an unknown annotation: %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodPut, e.url, path+"/followups/marks"+wsQ(e.ws), e.token, map[string]any{"annotationId": "a1"}); r.StatusCode != 400 {
		t.Errorf("mark without notMistake: %d", r.StatusCode)
	}
	// An empty answer stores nothing.
	r, _ = e.ask(t, path, "a1", "[[fake:empty]]", "q2")
	var b struct{ Error string }
	decodeJSON(t, r, &b)
	if r.StatusCode != 422 || b.Error != "bad_reply" {
		t.Errorf("empty answer: %d %q", r.StatusCode, b.Error)
	}
	if doc, _ := e.followups(t, path); len(doc.Threads[0].Messages) != 2 {
		t.Errorf("an empty answer was stored: %+v", doc)
	}

	// The same for a conversation's corrections; no whole-review thread there.
	c := e.startConversation(t, "", "beginner")
	e.turn(t, c.ID, "")
	if r := e.turn(t, c.ID, "我昨天去学校。"); r.StatusCode != 200 {
		t.Fatalf("turn: %d", r.StatusCode)
	}
	conv, _ := e.getConversation(t, c.ID)
	ann := conv.Messages[1].Annotations[0].ID
	cpath := "/api/journal/conversations/" + c.ID
	if r, doc := e.ask(t, cpath, ann, "Warum?", "c1"); r.StatusCode != 200 || doc.Threads[0].Messages[0].TextHash != journal.TextHash("我昨天去学校。") || doc.Source != "conversation" {
		t.Fatalf("conversation ask: %d %+v", r.StatusCode, doc)
	}
	if r, _ := e.ask(t, cpath, "", "Was üben?", "c2"); r.StatusCode != 400 {
		t.Errorf("a whole thread on a conversation: %d", r.StatusCode)
	}
	if r, doc := e.mark(t, cpath, ann, true); r.StatusCode != 200 || len(doc.NotMistakes) != 1 {
		t.Fatalf("conversation mark: %d %+v", r.StatusCode, doc)
	}
	if r := doJSON(t, http.MethodDelete, e.url, cpath+wsQ(e.ws), e.token, nil); r.StatusCode != 204 {
		t.Fatal(r.StatusCode)
	}
	var left int
	e.db.QueryRow(`SELECT COUNT(*) FROM journal_followups WHERE source = 'conversation'`).Scan(&left)
	if left != 0 {
		t.Errorf("%d conversation follow-up rows after the discard", left)
	}
}
