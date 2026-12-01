package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/courses"
	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
)

type exWorld struct {
	db        *sql.DB
	ctx       context.Context
	alice, ws int64
	bob, bWS  int64
}

// newExWorld: alice studies 好 (entry 1) in a zh workspace; two Tatoeba
// sentences are filed under 好 (one twice) and one under 书 (entry 2, not
// studied); the mini zh course is installed and alice started its unit hello.
func newExWorld(t *testing.T) exWorld {
	t.Helper()
	sqlDB := dbtest.Open(t)
	w := exWorld{db: sqlDB, ctx: context.Background()}
	w.alice, w.bob = dbtest.User(t, sqlDB, "alice"), dbtest.User(t, sqlDB, "bob")
	w.ws, w.bWS = dbtest.Workspace(t, sqlDB, w.alice, "zh"), dbtest.Workspace(t, sqlDB, w.bob, "zh")
	for _, q := range []string{
		`INSERT INTO entries (id, language, kind, ext_key, updated_at) VALUES (1, 'zh', 'word', '好', 't'), (2, 'zh', 'word', '书', 't'), (3, 'ja', 'word', '本', 't')`,
		`INSERT INTO sentences (entry_id, source_pack, hanzi, pinyin, translation, updated_at, credit_id, credit_owner, credit_tr_id, credit_tr_owner) VALUES
			(1, 'zh-sentences-tatoeba', '我很好。', '', 'I am fine.', 't', 101, 'ann', 201, 'ben'),
			(1, 'zh-sentences-tatoeba', '你好吗？', '', 'How are you?', 't', 102, 'cat', 202, 'dan'),
			(2, 'zh-sentences-tatoeba', '你好吗？', '', 'How are you?', 't', 102, 'cat', 202, 'dan'),
			(2, 'zh-sentences-tatoeba', '这是书。', '', 'This is a book.', 't', 103, 'eve', 203, 'fay'),
			(3, 'ja-sentences-tatoeba', '本です。', '', 'It is a book.', 't', 104, 'gus', 204, 'hal'),
			(1, 'zh-sentences-tatoeba', '我很好吗？', '', '', 't', 105, 'ivy', 0, '')`,
		`INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, created_at, version, updated_at, modified_at) VALUES (?1, ?2, 'c-vocab-1', 'vocab', 1, 't', 1, 't', 't')`,
	} {
		if _, err := sqlDB.Exec(q, w.alice, w.ws); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(filepath.Join("..", "..", "..", "plugins", "samples", "zh-course-mini"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := courses.Import(w.ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES
		('01J00000000000000000000001', ?1, ?2, 'web', '2026-11-30T10:00:00Z', 'course', '{"kind":"lesson-started","course":"zh-course-mini","unit":"hello","lesson":"words-1"}', 't')`,
		w.alice, w.ws); err != nil {
		t.Fatal(err)
	}
	return w
}

const exID1, exID2 = "01J0000000000000000000000A", "01J0000000000000000000000B"

func exOf(id, key string, p ExercisePrompt) Exercise {
	return Exercise{ID: id, PromptKey: key, Prompt: p, Answer: "我是很好。", Summary: "Fast.", Translations: []string{"我很好。"}, Model: "m", Provider: "anthropic",
		Annotations: []Annotation{{ID: "a1", Quote: "是很", Correction: "很", Explanation: "e", Category: "grammar", Kind: "mistake"}}}
}

func TestPromptSource(t *testing.T) {
	for key, want := range map[string]string{
		"tatoeba:1": FromTatoeba, "tatoeba:123456789012": FromTatoeba, "tatoeba:0": "", "tatoeba:01": "", "tatoeba:": "",
		"course:zh-course:hello:1": FromCourse, "course:zh-course:hello:0": "", "course:zh-course:Hello:1": "", "course:zh:hello": "",
		"ai:d0123456789abcdef": FromAI, "ai:d0123456789ABCDEF": "", "ai:x": "", "": "", "tatoeba:1 ": "",
	} {
		if got := PromptSource(key); got != want {
			t.Errorf("PromptSource(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestCheckAnswerAndCleaning(t *testing.T) {
	for text, want := range map[string]error{"我很好。": nil, "  ": ErrEmptyAnswer, strings.Repeat("好", MaxExerciseAnswerRunes+1): ErrAnswerTooLong, " 好 ": nil} {
		if got := CheckAnswer(text); !errors.Is(got, want) {
			t.Errorf("CheckAnswer(%q) = %v, want %v", text, got, want)
		}
	}
	var inv *InvalidError
	if !errors.As(CheckAnswer("我\n好"), &inv) {
		t.Error("a line break accepted")
	}
	got := CleanTranslations("zh", []string{" 我很好。 ", "我很好。", "", "I am fine.", "我\n  挺好。", strings.Repeat("好", MaxTranslationRunes+1), "还行。", "不错。"})
	if want := []string{"我很好。", "我 挺好。", "还行。"}; !slices.Equal(got, want) {
		t.Errorf("CleanTranslations = %q, want %q", got, want)
	}
	if got := CleanDrafts([]string{"A.", "A.", " ", "B\tc.", strings.Repeat("x", MaxDraftRunes+1), "C.", "D.", "E.", "F."}); !slices.Equal(got, []string{"A.", "B c.", "C.", "D.", "E."}) {
		t.Errorf("CleanDrafts = %q", got)
	}
}

func TestCandidatePrompts(t *testing.T) {
	w := newExWorld(t)
	got, err := CandidatePrompts(w.ctx, w.db, w.alice, w.ws, "zh", FromTatoeba)
	if err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for _, p := range got {
		keys = append(keys, p.Key)
		if p.Original != "" || p.Source != FromTatoeba || p.Language != "en" || p.Credit == nil {
			t.Errorf("candidate = %+v", p)
		}
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"tatoeba:101", "tatoeba:102"}) {
		t.Fatalf("tatoeba candidates = %v (only the studied word's, once each, with a translation)", keys)
	}
	if bob, _ := CandidatePrompts(w.ctx, w.db, w.bob, w.bWS, "zh", FromTatoeba); len(bob) != 0 {
		t.Errorf("bob studies nothing but gets %+v", bob)
	}
	course, err := CandidatePrompts(w.ctx, w.db, w.alice, w.ws, "zh", FromCourse)
	if err != nil || len(course) != 1 || course[0].Key != "course:zh-course-mini:hello:1" || course[0].Text != "Hello! Thank you!" ||
		course[0].Course == nil || course[0].Course.Unit != "hello" || course[0].Original != "" {
		t.Fatalf("course candidates = %+v, %v", course, err)
	}
	if bob, _ := CandidatePrompts(w.ctx, w.db, w.bob, w.bWS, "zh", FromCourse); len(bob) != 0 {
		t.Errorf("bob has no course events but gets %+v", bob)
	}
	// An exercised prompt is no candidate any more.
	p, err := ResolvePrompt(w.ctx, w.db, w.alice, w.ws, "zh", "tatoeba:101")
	if err != nil || p.Text != "I am fine." || p.Original != "我很好。" || p.Credit.Owner != "ann" || p.Credit.TranslationOwner != "ben" {
		t.Fatalf("resolve = %+v, %v", p, err)
	}
	if _, _, err := PutExercise(w.ctx, w.db, w.alice, w.ws, exOf(exID1, "tatoeba:101", p)); err != nil {
		t.Fatal(err)
	}
	if got, _ := CandidatePrompts(w.ctx, w.db, w.alice, w.ws, "zh", FromTatoeba); len(got) != 1 || got[0].Key != "tatoeba:102" {
		t.Errorf("after an exercise: %+v", got)
	}
	if _, err := CandidatePrompts(w.ctx, w.db, w.alice, w.ws, "zh", "ai"); err == nil {
		t.Error("source ai listed")
	}
}

func TestResolvePrompt(t *testing.T) {
	w := newExWorld(t)
	if p, err := ResolvePrompt(w.ctx, w.db, w.alice, w.ws, "zh", "course:zh-course-mini:hello:1"); err != nil || p.Original != "你好！谢谢！" || p.Course.ID != "zh-course-mini" {
		t.Fatalf("course = %+v, %v", p, err)
	}
	for _, key := range []string{"tatoeba:104", "tatoeba:999", "course:zh-course-mini:hello:2", "ai:d0123456789abcdef"} {
		if _, err := ResolvePrompt(w.ctx, w.db, w.alice, w.ws, "zh", key); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: %v, want not found (another language, unknown, no such line, no draft)", key, err)
		}
	}
	drafts, err := ReplaceDrafts(w.ctx, w.db, w.alice, w.ws, []string{"I like tea.", "It rains."}, "en", "beginner", "anthropic", "m")
	if err != nil || len(drafts) != 2 || drafts[0].Text != "I like tea." || !strings.HasPrefix(drafts[0].Key, "ai:d") || PromptSource(drafts[0].Key) != FromAI {
		t.Fatalf("drafts = %+v, %v", drafts, err)
	}
	p, err := ResolvePrompt(w.ctx, w.db, w.alice, w.ws, "zh", drafts[0].Key)
	if err != nil || p.Source != FromAI || p.AI == nil || p.AI.Level != "beginner" || p.Text != "I like tea." {
		t.Fatalf("ai = %+v, %v", p, err)
	}
	if _, err := ResolvePrompt(w.ctx, w.db, w.bob, w.bWS, "zh", drafts[0].Key); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob resolves alice's draft: %v", err)
	}
	// Using the draft removes it; the key still resolves from the exercise.
	if _, created, err := PutExercise(w.ctx, w.db, w.alice, w.ws, exOf(exID1, drafts[0].Key, p)); err != nil || !created {
		t.Fatal(err)
	}
	if left, _ := ListDrafts(w.ctx, w.db, w.alice, w.ws); len(left) != 1 || left[0].Text != "It rains." {
		t.Errorf("drafts after use = %+v", left)
	}
	if again, err := ResolvePrompt(w.ctx, w.db, w.alice, w.ws, "zh", drafts[0].Key); err != nil || again.Text != "I like tea." {
		t.Errorf("resolve after use = %+v, %v", again, err)
	}
	// A new generation replaces the drafts.
	if d, _ := ReplaceDrafts(w.ctx, w.db, w.alice, w.ws, []string{"New."}, "en", "elementary", "anthropic", "m"); len(d) != 1 {
		t.Errorf("replace = %+v", d)
	}
}

func TestPutExercise(t *testing.T) {
	w := newExWorld(t)
	p, _ := ResolvePrompt(w.ctx, w.db, w.alice, w.ws, "zh", "tatoeba:101")
	e, created, err := PutExercise(w.ctx, w.db, w.alice, w.ws, exOf(exID1, "tatoeba:101", p))
	if err != nil || !created || e.CreatedAt == "" {
		t.Fatalf("put = %+v %v %v", e, created, err)
	}
	other := exOf(exID1, "tatoeba:102", p)
	if again, created, err := PutExercise(w.ctx, w.db, w.alice, w.ws, other); err != nil || created || again.PromptKey != "tatoeba:101" {
		t.Errorf("a retry with the same id = %+v %v %v", again, created, err)
	}
	if _, _, err := PutExercise(w.ctx, w.db, w.alice, w.ws, exOf("x1", "tatoeba:101", p)); err == nil {
		t.Error("an id that is no ULID accepted")
	}
	if _, err := GetExercise(w.ctx, w.db, w.bob, w.bWS, exID1); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob reads alice's exercise: %v", err)
	}
	got, err := GetExercise(w.ctx, w.db, w.alice, w.ws, exID1)
	if err != nil || got.Prompt.Original != "我很好。" || len(got.Annotations) != 1 || got.Translations[0] != "我很好。" {
		t.Fatalf("get = %+v, %v", got, err)
	}
	if _, _, err := PutExercise(w.ctx, w.db, w.alice, w.ws, exOf(exID2, "tatoeba:101", p)); err != nil {
		t.Fatal(err)
	}
	if list, _ := ListExercises(w.ctx, w.db, w.alice, w.ws); len(list) != 2 {
		t.Errorf("list = %+v", list)
	}
	// Past the cap the oldest goes, with its follow-ups.
	if _, err := AppendFollowup(w.ctx, w.db, w.alice, w.ws, SourceExercise, exID1, "", "a1", "t1", question("Why?"), answer("Because.")); err != nil {
		t.Fatal(err)
	}
	if err := trimExercises(w.ctx, w.db, w.alice, w.ws, 1); err != nil {
		t.Fatal(err)
	}
	list, _ := ListExercises(w.ctx, w.db, w.alice, w.ws)
	if len(list) != 1 {
		t.Fatalf("after trim = %+v", list)
	}
	var n int
	w.db.QueryRow(`SELECT COUNT(*) FROM journal_followups WHERE source = 'exercise'`).Scan(&n)
	if list[0].ID != exID2 || n != 0 {
		t.Errorf("kept %s, %d follow-ups left: the oldest and its follow-ups should go", list[0].ID, n)
	}
	if err := DeleteExercise(w.ctx, w.db, w.alice, w.ws, list[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := DeleteExercise(w.ctx, w.db, w.alice, w.ws, list[0].ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete = %v", err)
	}
}

func TestExerciseFollowups(t *testing.T) {
	w := newExWorld(t)
	p, _ := ResolvePrompt(w.ctx, w.db, w.alice, w.ws, "zh", "tatoeba:101")
	if _, _, err := PutExercise(w.ctx, w.db, w.alice, w.ws, exOf(exID1, "tatoeba:101", p)); err != nil {
		t.Fatal(err)
	}
	target, err := LoadAskTarget(w.ctx, w.db, w.alice, w.ws, SourceExercise, exID1, "a1")
	if err != nil || target.Text != "我是很好。" || target.Prompt != "I am fine." || target.Annotation == nil || target.Annotation.Quote != "是很" {
		t.Fatalf("target = %+v, %v", target, err)
	}
	if _, err := LoadAskTarget(w.ctx, w.db, w.alice, w.ws, SourceExercise, exID1, ""); err != nil {
		t.Errorf("the whole-review thread of an exercise refused: %v", err)
	}
	if _, err := LoadAskTarget(w.ctx, w.db, w.bob, w.bWS, SourceExercise, exID1, "a1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob asks about alice's exercise: %v", err)
	}
	doc, err := AppendFollowup(w.ctx, w.db, w.alice, w.ws, SourceExercise, exID1, "", "", "t1", question("Und sonst?"), answer("Gut."))
	if err != nil || doc.Source != SourceExercise || len(doc.Threads) != 1 {
		t.Fatalf("append = %+v, %v", doc, err)
	}
	if doc, err := SetNotMistake(w.ctx, w.db, w.alice, w.ws, SourceExercise, exID1, "a1", true); err != nil || len(doc.NotMistakes) != 1 {
		t.Fatalf("mark = %+v, %v", doc, err)
	}
	if err := DeleteExercise(w.ctx, w.db, w.alice, w.ws, exID1); err != nil {
		t.Fatal(err)
	}
	if _, err := GetFollowups(w.ctx, w.db, w.alice, w.ws, SourceExercise, exID1); !errors.Is(err, ErrNotFound) {
		t.Errorf("follow-ups of a deleted exercise: %v", err)
	}
}

func TestExerciseBackupRoundTrip(t *testing.T) {
	w := newExWorld(t)
	p, _ := ResolvePrompt(w.ctx, w.db, w.alice, w.ws, "zh", "tatoeba:101")
	if _, _, err := PutExercise(w.ctx, w.db, w.alice, w.ws, exOf(exID1, "tatoeba:101", p)); err != nil {
		t.Fatal(err)
	}
	if _, err := AppendFollowup(w.ctx, w.db, w.alice, w.ws, SourceExercise, exID1, "", "a1", "t1", question("Why?"), answer("Because.")); err != nil {
		t.Fatal(err)
	}
	if _, err := ReplaceDrafts(w.ctx, w.db, w.alice, w.ws, []string{"Draft."}, "en", "beginner", "a", "m"); err != nil {
		t.Fatal(err)
	}
	var docs []KeyedDoc
	if err := EachKeyed(w.ctx, w.db, w.alice, func(d KeyedDoc) error { docs = append(docs, d); return nil }); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, d := range docs {
		keys = append(keys, d.Key)
	}
	if !slices.Equal(keys, []string{"journal:exercise:" + exID1, "journal:followups:exercise:" + exID1}) {
		t.Fatalf("keys = %v (exercises before their follow-ups; drafts never)", keys)
	}
	// Restore into bob's workspace: the exercise, then its follow-ups.
	for _, d := range docs {
		if ok, err := RestoreKeyed(w.ctx, w.db, w.bob, w.bWS, d.Key, d.Data); err != nil || !ok {
			t.Fatalf("restore %s = %v, %v", d.Key, ok, err)
		}
	}
	if ok, _ := RestoreKeyed(w.ctx, w.db, w.bob, w.bWS, docs[0].Key, docs[0].Data); ok {
		t.Error("a duplicate exercise restored")
	}
	got, err := GetExercise(w.ctx, w.db, w.bob, w.bWS, exID1)
	if err != nil || got.Prompt.Credit.Owner != "ann" || got.Answer != "我是很好。" {
		t.Fatalf("restored = %+v, %v", got, err)
	}
	if fu, err := GetFollowups(w.ctx, w.db, w.bob, w.bWS, SourceExercise, exID1); err != nil || len(fu.Threads) != 1 {
		t.Fatalf("restored follow-ups = %+v, %v", fu, err)
	}
	// The live rules: refused exercises.
	var e Exercise
	json.Unmarshal(docs[0].Data, &e)
	for name, mutate := range map[string]func(*Exercise){
		"a quote not in the answer":       func(e *Exercise) { e.Annotations[0].Quote = "不在" },
		"no translation":                  func(e *Exercise) { e.Translations = nil },
		"a key of another source":         func(e *Exercise) { e.PromptKey = "ai:d0123456789abcdef" },
		"a tatoeba prompt without credit": func(e *Exercise) { e.Prompt.Credit = nil },
		"an answer with a line break":     func(e *Exercise) { e.Answer = "我是\n很好。" },
		"an unknown kind":                 func(e *Exercise) { e.Annotations[0].Kind = "nit" },
	} {
		c := e
		c.ID = "01J0000000000000000000000Z"
		c.Annotations = slices.Clone(e.Annotations)
		mutate(&c)
		b, _ := json.Marshal(c)
		if ok, err := RestoreKeyed(w.ctx, w.db, w.alice, w.ws, "journal:exercise:"+c.ID, b); ok || err != nil {
			t.Errorf("%s: restored (%v)", name, err)
		}
	}
}

// #373: a Tatoeba sentence an id-only pack (OpenJLPT's) also gives, with
// another English translation, resolves to the credited copy as a whole: its
// translation and its translator, never the uncredited copy's text with the
// other copy's credit.
func TestTatoebaPromptPrefersTheCreditedCopy(t *testing.T) {
	w := newExWorld(t)
	for _, pk := range []string{"ja-sentences-openjlpt", "zz-sentences-openjlpt"} {
		if _, err := w.db.Exec(`INSERT INTO sentences (entry_id, source_pack, hanzi, pinyin, translation, updated_at, credit_id, credit_owner, credit_tr_id, credit_tr_owner)
			VALUES (1, ?, '我很好。', '', 'A fine me.', 't', 101, '', 0, '')`, pk); err != nil {
			t.Fatal(err)
		}
	}
	p, err := ResolvePrompt(w.ctx, w.db, w.alice, w.ws, "zh", "tatoeba:101")
	if err != nil || p.Text != "I am fine." || p.Credit.Owner != "ann" || p.Credit.TranslationID != 201 || p.Credit.TranslationOwner != "ben" {
		t.Fatalf("resolve = %+v (credit %+v), %v", p, p.Credit, err)
	}
}
