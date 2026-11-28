package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
)

const fuText = "我是很好。我去了公园。"

func fuReview(at string) Review {
	return Review{EntryID: "E1", TextHash: TextHash(fuText), Model: "m", CreatedAt: at, Annotations: []Annotation{
		{ID: "a1", Quote: "是很", Correction: "很", Explanation: "e", Category: "grammar", Kind: "mistake"},
		{ID: "a2", Quote: "去了", Correction: "去过", Explanation: "e", Category: "grammar", Kind: "suggestion"},
	}}
}

func question(text string) FollowupMessage { return FollowupMessage{Role: "learner", Text: text} }
func answer(text string) FollowupMessage {
	return FollowupMessage{Role: "tutor", Text: text, Model: "m", Provider: "anthropic"}
}

type fuWorld struct {
	db           *sql.DB
	alice, ws    int64
	bob, bobWS   int64
	ctx          context.Context
	reviewAt     string
	conversation Conversation
}

func newFuWorld(t *testing.T) fuWorld {
	t.Helper()
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	w := fuWorld{db: sqlDB, ctx: ctx, reviewAt: "2026-11-28T10:00:00Z"}
	w.alice, w.bob = dbtest.User(t, sqlDB, "alice"), dbtest.User(t, sqlDB, "bob")
	w.ws, w.bobWS = dbtest.Workspace(t, sqlDB, w.alice, "zh"), dbtest.Workspace(t, sqlDB, w.bob, "zh")
	if _, err := PutEntry(ctx, sqlDB, w.alice, w.ws, Entry{ID: "E1", Date: "2026-11-28", Text: fuText, Source: "typed"}); err != nil {
		t.Fatal(err)
	}
	if err := PutReview(ctx, sqlDB, w.alice, w.ws, fuReview(w.reviewAt)); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateConversation(ctx, sqlDB, w.alice, w.ws, "c1", "", "beginner"); err != nil {
		t.Fatal(err)
	}
	if _, err := AppendTurn(ctx, sqlDB, w.alice, w.ws, "c1", "t1", nil, partner("你好！")); err != nil {
		t.Fatal(err)
	}
	learner := Message{Role: "learner", Text: "我是很好。", Annotations: []Annotation{{Quote: "是很", Correction: "很", Kind: "mistake"}}}
	c, err := AppendTurn(ctx, sqlDB, w.alice, w.ws, "c1", "t2", &learner, partner("太好了。"))
	if err != nil {
		t.Fatal(err)
	}
	w.conversation = c
	return w
}

func (w fuWorld) ask(t *testing.T, source, id, reviewAt, ann, turn, q string) (Followups, error) {
	t.Helper()
	return AppendFollowup(w.ctx, w.db, w.alice, w.ws, source, id, reviewAt, ann, turn, question(q), answer("A: "+q))
}

func TestFollowupThreadOnOneAnnotation(t *testing.T) {
	w := newFuWorld(t)
	empty, err := GetFollowups(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1")
	if err != nil || len(empty.Threads) != 0 || empty.Threads == nil || empty.NotMistakes == nil || empty.ReviewAt != w.reviewAt || empty.SourceID != "E1" {
		t.Fatalf("empty = %+v, %v", empty, err)
	}
	target, err := LoadAskTarget(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a1")
	if err != nil || target.Text != fuText || target.Annotation == nil || target.Annotation.Quote != "是很" || target.ReviewAt != w.reviewAt {
		t.Fatalf("target = %+v, %v", target, err)
	}
	doc, err := w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", "q1", "为什么？")
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Threads) != 1 || doc.Threads[0].AnnotationID != "a1" || len(doc.Threads[0].Messages) != 2 {
		t.Fatalf("doc = %+v", doc)
	}
	m := doc.Threads[0].Messages
	if m[0].Seq != 1 || m[0].Role != "learner" || m[1].Seq != 2 || m[1].Role != "tutor" || m[0].TurnID != "q1" || m[1].TurnID != "q1" ||
		m[0].TextHash != TextHash(fuText) || m[1].TextHash != TextHash(fuText) || m[0].CreatedAt == "" || doc.UpdatedAt == "" {
		t.Fatalf("messages = %+v", m)
	}
	// A retry with the same turn id stores nothing more.
	again, err := w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", "q1", "为什么？")
	if err != nil || len(again.Threads[0].Messages) != 2 {
		t.Fatalf("retry = %+v, %v", again, err)
	}
	// A second question follows; the whole-review thread is its own.
	if doc, err = w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", "q2", "还有呢？"); err != nil || doc.Threads[0].Messages[3].Seq != 4 {
		t.Fatalf("second = %+v, %v", doc, err)
	}
	if doc, err = w.ask(t, SourceEntry, "E1", w.reviewAt, "", "q3", "练什么？"); err != nil || len(doc.Threads) != 2 || doc.Threads[1].AnnotationID != "" {
		t.Fatalf("whole = %+v, %v", doc, err)
	}
	read, err := GetFollowups(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1")
	if err != nil || len(read.Threads) != 2 || QuestionCount(read) != 3 {
		t.Fatalf("read = %+v, %v", read, err)
	}

	// Bob and another workspace see nothing and write nothing.
	if _, err := GetFollowups(w.ctx, w.db, w.bob, w.bobWS, SourceEntry, "E1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob reads: %v", err)
	}
	if _, err := AppendFollowup(w.ctx, w.db, w.bob, w.ws, SourceEntry, "E1", w.reviewAt, "a1", "qb", question("x"), answer("y")); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob writes: %v", err)
	}
	if _, err := LoadAskTarget(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a9"); !errors.Is(err, ErrAnnotationNotFound) {
		t.Errorf("unknown annotation: %v", err)
	}
}

func TestFollowupCaps(t *testing.T) {
	w := newFuWorld(t)
	for i := 0; i < MaxThreadQuestions; i++ {
		if _, err := w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", fmt.Sprintf("q%d", i), "?"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", "over", "?"); !errors.Is(err, ErrThreadFull) {
		t.Errorf("past the thread cap: %v", err)
	}
	// Plant a document at the cap and see the next question refused.
	full := Followups{Source: SourceEntry, SourceID: "E1", ReviewAt: w.reviewAt, NotMistakes: []string{}}
	for i := 0; i < MaxDocumentQuestions; i++ {
		id := fmt.Sprintf("x%d", i)
		full.Threads = append(full.Threads, Thread{AnnotationID: id, Messages: []FollowupMessage{
			{Seq: 1, Role: "learner", Text: "q", TurnID: "t" + id, CreatedAt: w.reviewAt}, {Seq: 2, Role: "tutor", Text: "a", TurnID: "t" + id, CreatedAt: w.reviewAt}}})
	}
	if err := putFollowups(w.ctx, w.db, w.alice, w.ws, full); err != nil {
		t.Fatal(err)
	}
	if _, err := w.ask(t, SourceEntry, "E1", w.reviewAt, "a2", "past", "?"); !errors.Is(err, ErrFollowupsFull) {
		t.Errorf("past the document cap: %v", err)
	}
	if !strings.Contains(FollowupCode(ErrFollowupsFull), "followups_full") || FollowupCode(ErrThreadFull) != "thread_full" {
		t.Error("codes")
	}
}

func TestFollowupsBelongToTheirReview(t *testing.T) {
	w := newFuWorld(t)
	if _, err := w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", "q1", "?"); err != nil {
		t.Fatal(err)
	}
	if _, err := SetNotMistake(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a1", true); err != nil {
		t.Fatal(err)
	}
	// An answer computed for the old review cannot land on a new one.
	newer := "2026-11-28T11:00:00Z"
	if err := PutReview(w.ctx, w.db, w.alice, w.ws, fuReview(newer)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", "q2", "?"); !errors.Is(err, ErrReviewChanged) {
		t.Errorf("an answer about the replaced review: %v", err)
	}
	doc, err := GetFollowups(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1")
	if err != nil || len(doc.Threads) != 0 || len(doc.NotMistakes) != 0 || doc.ReviewAt != newer {
		t.Fatalf("after a new review = %+v, %v", doc, err)
	}
	var rows int
	w.db.QueryRow(`SELECT COUNT(*) FROM journal_followups`).Scan(&rows)
	if rows != 0 {
		t.Errorf("%d follow-up rows left after a new review", rows)
	}
	// Without a review there is nothing to ask about.
	if _, err := PutEntry(w.ctx, w.db, w.alice, w.ws, Entry{ID: "E2", Date: "2026-11-28", Text: "x", Source: "typed"}); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAskTarget(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E2", "a1"); !errors.Is(err, ErrNoReview) {
		t.Errorf("no review: %v", err)
	}
	// Deleting the entry deletes its follow-ups.
	if _, err := w.ask(t, SourceEntry, "E1", newer, "a1", "q3", "?"); err != nil {
		t.Fatal(err)
	}
	if err := DeleteEntry(w.ctx, w.db, w.alice, w.ws, "E1"); err != nil {
		t.Fatal(err)
	}
	w.db.QueryRow(`SELECT COUNT(*) FROM journal_followups`).Scan(&rows)
	if rows != 0 {
		t.Errorf("%d follow-up rows left after deleting the entry", rows)
	}
}

func TestFollowupStaysOnAnEditedEntry(t *testing.T) {
	w := newFuWorld(t)
	if _, err := w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", "q1", "?"); err != nil {
		t.Fatal(err)
	}
	edited := "我很好。我去了公园。"
	if _, err := PutEntry(w.ctx, w.db, w.alice, w.ws, Entry{ID: "E1", Date: "2026-11-28", Text: edited, Source: "typed"}); err != nil {
		t.Fatal(err)
	}
	doc, err := GetFollowups(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1")
	if err != nil || len(doc.Threads) != 1 || doc.Threads[0].Messages[0].TextHash != TextHash(fuText) {
		t.Fatalf("after the edit = %+v, %v", doc, err)
	}
	// A new question is about the text as it is now.
	target, err := LoadAskTarget(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a1")
	if err != nil || target.Text != edited {
		t.Fatalf("target = %+v, %v", target, err)
	}
	doc, err = w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", "q2", "?")
	if err != nil || doc.Threads[0].Messages[2].TextHash != TextHash(edited) || doc.Threads[0].Messages[0].TextHash != TextHash(fuText) {
		t.Fatalf("second = %+v, %v", doc, err)
	}
}

func TestNotAMistake(t *testing.T) {
	w := newFuWorld(t)
	doc, err := SetNotMistake(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a1", true)
	if err != nil || len(doc.NotMistakes) != 1 || doc.NotMistakes[0] != "a1" {
		t.Fatalf("mark = %+v, %v", doc, err)
	}
	if doc, err = SetNotMistake(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a1", true); err != nil || len(doc.NotMistakes) != 1 {
		t.Fatalf("mark twice = %+v, %v", doc, err)
	}
	var inv *InvalidError
	if _, err := SetNotMistake(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a2", true); !errors.As(err, &inv) {
		t.Errorf("a suggestion marked: %v", err)
	}
	if _, err := SetNotMistake(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a9", true); !errors.Is(err, ErrAnnotationNotFound) {
		t.Errorf("an unknown annotation marked: %v", err)
	}
	if doc, err = SetNotMistake(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a1", false); err != nil || len(doc.NotMistakes) != 0 {
		t.Fatalf("unmark = %+v, %v", doc, err)
	}
	if _, err := SetNotMistake(w.ctx, w.db, w.bob, w.bobWS, SourceEntry, "E1", "a1", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob marks: %v", err)
	}
}

func TestConversationFollowups(t *testing.T) {
	w := newFuWorld(t)
	target, err := LoadAskTarget(w.ctx, w.db, w.alice, w.ws, SourceConversation, "c1", "m2a1")
	if err != nil || target.Text != "我是很好。" || target.Annotation == nil || target.ReviewAt != "" {
		t.Fatalf("target = %+v, %v", target, err)
	}
	if _, err := LoadAskTarget(w.ctx, w.db, w.alice, w.ws, SourceConversation, "c1", ""); FollowupCode(err) != "bad_request" {
		t.Errorf("a whole thread on a conversation: %v", err)
	}
	doc, err := w.ask(t, SourceConversation, "c1", "", "m2a1", "q1", "为什么？")
	if err != nil || len(doc.Threads) != 1 || doc.Threads[0].Messages[0].TextHash != TextHash("我是很好。") {
		t.Fatalf("doc = %+v, %v", doc, err)
	}
	if doc, err = SetNotMistake(w.ctx, w.db, w.alice, w.ws, SourceConversation, "c1", "m2a1", true); err != nil || len(doc.NotMistakes) != 1 {
		t.Fatalf("mark = %+v, %v", doc, err)
	}
	// Saving the conversation as an entry drops them.
	if _, err := SaveConversation(w.ctx, w.db, w.alice, w.ws, "c1", "E9", "2026-11-28"); err != nil {
		t.Fatal(err)
	}
	var rows int
	w.db.QueryRow(`SELECT COUNT(*) FROM journal_followups WHERE source = 'conversation'`).Scan(&rows)
	if rows != 0 {
		t.Errorf("%d follow-up rows left after saving the conversation", rows)
	}
}

func TestFollowupsKeyedRoundTrip(t *testing.T) {
	w := newFuWorld(t)
	if _, err := w.ask(t, SourceEntry, "E1", w.reviewAt, "a1", "q1", "为什么？"); err != nil {
		t.Fatal(err)
	}
	if _, err := SetNotMistake(w.ctx, w.db, w.alice, w.ws, SourceEntry, "E1", "a1", true); err != nil {
		t.Fatal(err)
	}
	if _, err := w.ask(t, SourceConversation, "c1", "", "m2a1", "q1", "为什么？"); err != nil {
		t.Fatal(err)
	}
	var docs []KeyedDoc
	if err := EachKeyed(w.ctx, w.db, w.alice, func(d KeyedDoc) error { docs = append(docs, d); return nil }); err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for _, d := range docs {
		keys = append(keys, d.Key)
	}
	joined := strings.Join(keys, " ")
	if !strings.Contains(joined, "journal:followups:entry:E1") || !strings.Contains(joined, "journal:followups:conversation:c1") ||
		strings.Index(joined, "journal:review:E1") > strings.Index(joined, "journal:followups:entry:E1") ||
		strings.Index(joined, "journal:conversation:c1") > strings.Index(joined, "journal:followups:conversation:c1") {
		t.Fatalf("keys = %v", keys)
	}
	// Restore into a fresh workspace of bob: everything comes back.
	ws := dbtest.Workspace(t, w.db, w.bob, "ja")
	for _, d := range docs {
		ok, err := RestoreKeyed(w.ctx, w.db, w.bob, ws, d.Key, d.Data)
		if err != nil || !ok {
			t.Fatalf("restore %s: %v, %v", d.Key, ok, err)
		}
	}
	got, err := GetFollowups(w.ctx, w.db, w.bob, ws, SourceEntry, "E1")
	if err != nil || len(got.Threads) != 1 || len(got.NotMistakes) != 1 {
		t.Fatalf("restored = %+v, %v", got, err)
	}
	if conv, err := GetFollowups(w.ctx, w.db, w.bob, ws, SourceConversation, "c1"); err != nil || len(conv.Threads) != 1 {
		t.Fatalf("restored conversation follow-ups = %+v, %v", conv, err)
	}
	// A second copy of the same document is dropped.
	for _, d := range docs {
		if d.Key == "journal:followups:entry:E1" {
			if ok, err := RestoreKeyed(w.ctx, w.db, w.bob, ws, d.Key, d.Data); ok || err != nil {
				t.Errorf("a duplicate restored: %v, %v", ok, err)
			}
		}
	}
	// What a restore refuses.
	var entryDoc Followups
	for _, d := range docs {
		if d.Key == "journal:followups:entry:E1" {
			_ = json.Unmarshal(d.Data, &entryDoc)
		}
	}
	n := 0
	bad := func(why string, mutate func(*Followups)) {
		t.Helper()
		n++
		user := dbtest.User(t, w.db, fmt.Sprintf("restorer%d", n))
		ws := dbtest.Workspace(t, w.db, user, "zh")
		for _, d := range docs {
			if strings.HasPrefix(d.Key, "journal:followups:") {
				continue
			}
			if _, err := RestoreKeyed(w.ctx, w.db, user, ws, d.Key, d.Data); err != nil {
				t.Fatal(err)
			}
		}
		b, _ := json.Marshal(entryDoc)
		var c Followups
		_ = json.Unmarshal(b, &c)
		mutate(&c)
		data, _ := json.Marshal(c)
		if ok, err := RestoreKeyed(w.ctx, w.db, user, ws, "journal:followups:entry:E1", data); ok || err != nil {
			t.Errorf("%s: restored (%v, %v)", why, ok, err)
		}
	}
	bad("another review", func(f *Followups) { f.ReviewAt = "2020-01-01T00:00:00Z" })
	bad("an unknown annotation", func(f *Followups) { f.Threads[0].AnnotationID = "a9" })
	bad("a mark on a suggestion", func(f *Followups) { f.NotMistakes = []string{"a2"} })
	bad("roles out of turn", func(f *Followups) { f.Threads[0].Messages[0].Role = "tutor" })
	bad("a numbering gap", func(f *Followups) { f.Threads[0].Messages[1].Seq = 3 })
	bad("a question too long", func(f *Followups) { f.Threads[0].Messages[0].Text = strings.Repeat("字", MaxQuestionRunes+1) })
	bad("a learner message with a model", func(f *Followups) { f.Threads[0].Messages[0].Model = "m" })
	bad("a bad turn id", func(f *Followups) { f.Threads[0].Messages[0].TurnID = "no spaces" })
	bad("the key names another entry", func(f *Followups) { f.SourceID = "E2" })
}
