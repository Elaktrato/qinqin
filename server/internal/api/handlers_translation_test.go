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

// translationSpy wraps the fake: it records the translation reviews and the follow-up questions.
type translationSpy struct {
	ai.Fake
	mu        sync.Mutex
	reviews   []ai.TranslationReviewRequest
	followups []ai.FollowUpRequest
}

func (p *translationSpy) ReviewTranslation(ctx context.Context, c ai.Credentials, r ai.TranslationReviewRequest) (ai.TranslationReviewReply, error) {
	p.mu.Lock()
	p.reviews = append(p.reviews, r)
	p.mu.Unlock()
	return p.Fake.ReviewTranslation(ctx, c, r)
}

func (p *translationSpy) FollowUp(ctx context.Context, c ai.Credentials, r ai.FollowUpRequest) (ai.FollowUpReply, error) {
	p.mu.Lock()
	p.followups = append(p.followups, r)
	p.mu.Unlock()
	return p.Fake.FollowUp(ctx, c, r)
}

func (p *translationSpy) reviewCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.reviews)
}

// seedTatoeba files two Tatoeba sentences under 好, a word of a card of workspace ws.
func (e journalEnv) seedTatoeba(t *testing.T, ws int64) {
	t.Helper()
	for _, q := range []string{
		`INSERT OR IGNORE INTO entries (id, language, kind, ext_key, updated_at) VALUES (9001, 'zh', 'word', 'hao-test', 't')`,
		`INSERT INTO sentences (entry_id, source_pack, hanzi, pinyin, translation, updated_at, credit_id, credit_owner, credit_tr_id, credit_tr_owner) VALUES
			(9001, 'zh-sentences-tatoeba', '我很好。', '', 'I am fine.', 't', 101, 'ann', 201, 'ben'),
			(9001, 'zh-sentences-tatoeba', '你好吗？', '', 'How are you?', 't', 102, 'cat', 202, 'dan')`,
		`INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, created_at, version, updated_at, modified_at)
			SELECT user_id, id, 'c-vocab-9001', 'vocab', 9001, 't', 1, 't', 't' FROM workspaces WHERE id = ?1`,
	} {
		if _, err := e.db.Exec(q, ws); err != nil {
			t.Fatal(err)
		}
	}
}

const exA, exB = "01J0000000000000000000000A", "01J0000000000000000000000B"

func (e journalEnv) exercise(t *testing.T, id, key, answer string) (*http.Response, journal.Exercise) {
	t.Helper()
	r := doJSON(t, http.MethodPost, e.url, "/api/translation/exercises"+wsQ(e.ws), e.token, map[string]any{"id": id, "promptKey": key, "answer": answer})
	var ex journal.Exercise
	if r.StatusCode == 200 {
		decodeJSON(t, r, &ex)
	}
	return r, ex
}

func exCode(t *testing.T, r *http.Response) string {
	t.Helper()
	var b struct {
		Error string `json:"error"`
	}
	decodeJSON(t, r, &b)
	return b.Error
}

// #307: every translation route needs a user, is scoped to one of the
// caller's workspaces and never reaches another user's exercises.
func TestTranslationRoutesAccess(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	e.seedTatoeba(t, e.ws)
	if r, _ := e.exercise(t, exA, "tatoeba:101", "我是很好。"); r.StatusCode != 200 {
		t.Fatalf("exercise: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	bob := registerUser(t, e.url, "bob", e.token)
	bobWS := createWorkspace(t, e.url, bob, "zh", "")
	base := "/api/translation/exercises/" + exA
	routes := []struct {
		method, path string
		owned        bool // names alice's exercise: 404 for bob in his own workspace too
	}{
		{http.MethodGet, "/api/translation/prompts?source=tatoeba&workspace=", false},
		{http.MethodGet, "/api/translation/prompts/ai?workspace=", false},
		{http.MethodPost, "/api/translation/prompts/ai?workspace=", false},
		{http.MethodGet, "/api/translation/exercises?workspace=", false},
		{http.MethodPost, "/api/translation/exercises?workspace=", false},
		{http.MethodGet, base + "?workspace=", true},
		{http.MethodDelete, base + "?workspace=", true},
		{http.MethodGet, base + "/followups?workspace=", true},
		{http.MethodPost, base + "/followups/ask?workspace=", true},
		{http.MethodPut, base + "/followups/marks?workspace=", true},
	}
	body := map[string]any{"annotationId": "a1", "text": "?", "turnId": "tb", "notMistake": true, "level": "beginner",
		"id": exB, "promptKey": "tatoeba:101", "answer": "好"}
	ws := func(id int64) string { return strings.TrimPrefix(wsQ(id), "?workspace=") }
	for _, rt := range routes {
		if r := doJSON(t, rt.method, e.url, rt.path+ws(e.ws), "", declared(rt.path, body)); r.StatusCode != 401 {
			t.Errorf("%s %s without a token: %d", rt.method, rt.path, r.StatusCode)
		}
		if r := doJSON(t, rt.method, e.url, rt.path+ws(e.ws), bob, declared(rt.path, body)); r.StatusCode != 404 {
			t.Errorf("%s %s in another user's workspace: %d, want 404", rt.method, rt.path, r.StatusCode)
		}
		if r := doJSON(t, rt.method, e.url, rt.path, e.token, declared(rt.path, body)); r.StatusCode != 400 {
			t.Errorf("%s %s without a workspace: %d, want 400", rt.method, rt.path, r.StatusCode)
		}
		if rt.owned {
			if r := doJSON(t, rt.method, e.url, rt.path+ws(bobWS), bob, declared(rt.path, body)); r.StatusCode != 404 {
				t.Errorf("bob %s %s: %d, want 404", rt.method, rt.path, r.StatusCode)
			}
		}
	}
	// Bob in his own workspace sees none of alice's prompts or exercises.
	var list []journal.Exercise
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/translation/exercises"+wsQ(bobWS), bob, nil), &list)
	if len(list) != 0 {
		t.Errorf("bob lists %+v", list)
	}
	var prompts struct{ Prompts []journal.Prompt }
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/translation/prompts?source=tatoeba&workspace="+ws(bobWS), bob, nil), &prompts)
	if len(prompts.Prompts) != 0 {
		t.Errorf("bob gets alice's prompts: %+v", prompts.Prompts)
	}
	if r := doJSON(t, http.MethodGet, e.url, base+wsQ(e.ws), e.token, nil); r.StatusCode != 200 {
		t.Errorf("alice's exercise after bob: %d", r.StatusCode)
	}
}

func TestTranslationExerciseFlow(t *testing.T) {
	spy := &translationSpy{}
	e := newJournalEnv(t, spy, true)
	e.seedTatoeba(t, e.ws)
	var prompts struct{ Prompts []journal.Prompt }
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/translation/prompts?source=tatoeba&workspace="+strings.TrimPrefix(wsQ(e.ws), "?workspace="), e.token, nil), &prompts)
	if len(prompts.Prompts) != 2 || prompts.Prompts[0].Original != "" {
		t.Fatalf("prompts = %+v", prompts.Prompts)
	}
	r, ex := e.exercise(t, exA, "tatoeba:101", " 我是很好。 ")
	if r.StatusCode != 200 {
		t.Fatalf("exercise: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	if ex.ID != exA || ex.Answer != "我是很好。" || len(ex.Annotations) != 1 || ex.Annotations[0].Kind != "mistake" || ex.Annotations[0].ID != "a1" ||
		len(ex.Translations) != 2 || ex.Translations[0] != "我很好。" || ex.Prompt.Original != "我很好。" || ex.Prompt.Credit.TranslationOwner != "ben" ||
		ex.Provider != "anthropic" || ex.Summary == "" {
		t.Fatalf("exercise = %+v", ex)
	}
	// What was sent: the prompt, its original and the answer.
	sent := spy.reviews[0]
	if sent.Prompt != "I am fine." || sent.Original != "我很好。" || sent.Answer != "我是很好。" || sent.Language != "zh" || sent.ExplanationLanguage != "en" {
		t.Errorf("sent = %+v", sent)
	}
	// A retry with the same id answers the stored exercise without a call.
	if r, again := e.exercise(t, exA, "tatoeba:102", "别的。"); r.StatusCode != 200 || again.PromptKey != "tatoeba:101" || spy.reviewCount() != 1 {
		t.Errorf("retry: %d %+v (%d calls)", r.StatusCode, again, spy.reviewCount())
	}
	// The exercised prompt is no candidate any more.
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/translation/prompts?source=tatoeba&workspace="+strings.TrimPrefix(wsQ(e.ws), "?workspace="), e.token, nil), &prompts)
	if len(prompts.Prompts) != 1 || prompts.Prompts[0].Key != "tatoeba:102" {
		t.Errorf("prompts after = %+v", prompts.Prompts)
	}
	// A follow-up question about a correction sends the prompt.
	path := "/api/translation/exercises/" + exA
	if r, doc := e.ask(t, path, "a1", "Warum?", "t1"); r.StatusCode != 200 || doc.Source != journal.SourceExercise || len(doc.Threads) != 1 {
		t.Fatalf("ask: %d %+v", r.StatusCode, doc)
	}
	if f := spy.followups[0]; f.Prompt != "I am fine." || f.Text != "我是很好。" || f.Annotation == nil || f.Annotation.Quote != "我是" {
		t.Errorf("follow-up sent = %+v", f)
	}
	if r, _ := e.ask(t, path, "", "Und insgesamt?", "t2"); r.StatusCode != 200 {
		t.Errorf("whole-review question: %d", r.StatusCode)
	}
	if r, doc := e.mark(t, path, "a1", true); r.StatusCode != 200 || len(doc.NotMistakes) != 1 {
		t.Errorf("mark: %d %+v", r.StatusCode, doc)
	}
	var list []journal.Exercise
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/translation/exercises"+wsQ(e.ws), e.token, nil), &list)
	if len(list) != 1 || list[0].ID != exA {
		t.Errorf("list = %+v", list)
	}
	if r := doJSON(t, http.MethodDelete, e.url, path+wsQ(e.ws), e.token, nil); r.StatusCode != 204 {
		t.Fatalf("delete: %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodGet, e.url, path+wsQ(e.ws), e.token, nil); r.StatusCode != 404 {
		t.Errorf("after delete: %d", r.StatusCode)
	}
	if _, st := e.followups(t, path); st != 404 {
		t.Errorf("follow-ups after delete: %d", st)
	}
	// The prompt still resolves (from its pack): a new exercise of it.
	if r, _ := e.exercise(t, exB, "tatoeba:101", "我很好。[[fake:clean]]"); r.StatusCode != 200 {
		t.Errorf("again: %d", r.StatusCode)
	}
}

func TestTranslationExerciseRefusals(t *testing.T) {
	spy := &translationSpy{}
	e := newJournalEnv(t, spy, true)
	e.seedTatoeba(t, e.ws)
	for _, c := range []struct {
		name, id, key, answer, want string
	}{
		{"an empty answer", exA, "tatoeba:101", "  ", "422 empty"},
		{"a long answer", exA, "tatoeba:101", strings.Repeat("好", journal.MaxExerciseAnswerRunes+1), "413 too_long"},
		{"a line break", exA, "tatoeba:101", "我\n好", "400 bad_request"},
		{"an id that is no ULID", "e1", "tatoeba:101", "好", "400 bad_request"},
		{"no prompt key", exA, "tatoeba:x", "好", "400 bad_request"},
		{"an unknown prompt", exA, "tatoeba:999", "好", "404 not_found"},
		{"an unknown draft", exA, "ai:d0123456789abcdef", "好", "404 not_found"},
		{"no usable translation", exA, "tatoeba:101", "好[[fake:notranslation]]", "422 bad_reply"},
		{"a rejected key", exA, "tatoeba:101", "好[[fake:401]]", "422 key_rejected"},
	} {
		r, _ := e.exercise(t, c.id, c.key, c.answer)
		if got := fmt.Sprintf("%d %s", r.StatusCode, exCode(t, r)); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
	var list []journal.Exercise
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/translation/exercises"+wsQ(e.ws), e.token, nil), &list)
	if len(list) != 0 {
		t.Errorf("a refused exercise was stored: %+v", list)
	}
	// Without a key: no_key, nothing sent.
	n := newJournalEnv(t, spy, false)
	n.seedTatoeba(t, n.ws)
	before := spy.reviewCount()
	if r, _ := n.exercise(t, exA, "tatoeba:101", "好"); r.StatusCode != 409 || exCode(t, r) != "no_key" || spy.reviewCount() != before {
		t.Errorf("without a key: %d", r.StatusCode)
	}
}

func TestTranslationAIPrompts(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	q := wsQ(e.ws)
	if r := doJSON(t, http.MethodPost, e.url, "/api/translation/prompts/ai"+q, e.token, map[string]any{"level": "expert"}); r.StatusCode != 400 {
		t.Errorf("an unknown level: %d", r.StatusCode)
	}
	var got struct{ Drafts []journal.Draft }
	r := doJSON(t, http.MethodPost, e.url, "/api/translation/prompts/ai"+q, e.token, map[string]any{"level": "elementary"})
	if r.StatusCode != 200 {
		t.Fatalf("generate: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	decodeJSON(t, r, &got)
	if len(got.Drafts) != ai.MaxTranslationPrompts || got.Drafts[0].Level != "elementary" || got.Drafts[0].Language != "en" || journal.PromptSource(got.Drafts[0].Key) != journal.FromAI {
		t.Fatalf("drafts = %+v", got.Drafts)
	}
	r2, ex := e.exercise(t, exA, got.Drafts[0].Key, "我是很好。")
	if r2.StatusCode != 200 || ex.Prompt.Source != journal.FromAI || ex.Prompt.AI == nil || ex.Prompt.AI.Level != "elementary" || ex.Prompt.Original != "" ||
		ex.Translations[0] != "这是假的。" {
		t.Fatalf("an AI prompt's exercise: %d %+v", r2.StatusCode, ex)
	}
	var left struct{ Drafts []journal.Draft }
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/translation/prompts/ai"+q, e.token, nil), &left)
	if len(left.Drafts) != ai.MaxTranslationPrompts-1 {
		t.Errorf("drafts after use = %d", len(left.Drafts))
	}
	// The used draft's key still names its prompt: a second exercise of it.
	if r, again := e.exercise(t, exB, got.Drafts[0].Key, "我很好。"); r.StatusCode != 200 || again.Prompt.Text != got.Drafts[0].Text {
		t.Errorf("again: %d %+v", r.StatusCode, again)
	}
	if r := doJSON(t, http.MethodGet, e.url, "/api/translation/prompts?source=ai&workspace="+strings.TrimPrefix(q, "?workspace="), e.token, nil); r.StatusCode != 400 {
		t.Errorf("source ai listed: %d", r.StatusCode)
	}
}
