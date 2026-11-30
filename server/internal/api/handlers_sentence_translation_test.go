package api_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/model"
)

// translateSpy wraps the fake: it records the translate requests and can
// answer a fixed translation.
type translateSpy struct {
	ai.Fake
	mu       sync.Mutex
	requests []ai.TranslateRequest
	answer   *string
}

func (p *translateSpy) Translate(ctx context.Context, c ai.Credentials, r ai.TranslateRequest) (ai.TranslateReply, error) {
	p.mu.Lock()
	p.requests = append(p.requests, r)
	answer := p.answer
	p.mu.Unlock()
	if answer != nil {
		return ai.TranslateReply{Translation: *answer, Model: c.Model}, nil
	}
	return p.Fake.Translate(ctx, c, r)
}

func (p *translateSpy) calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.requests)
}

func (e examplesEnv) ownSentence(t *testing.T, token string, entry int64, hanzi string) model.Sentence {
	t.Helper()
	r := doJSON(t, http.MethodPost, e.url, fmt.Sprintf("/api/entries/%d/sentences", entry), token, map[string]any{"hanzi": hanzi})
	if r.StatusCode != 201 && r.StatusCode != 200 {
		t.Fatalf("add sentence: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	var s model.Sentence
	decodeJSON(t, r, &s)
	return s
}

func translationPath(entry, sentence int64, rest string) string {
	return fmt.Sprintf("/api/entries/%d/sentences/%d/translation%s", entry, sentence, rest)
}

// #184: PUT …/translation stores the learner's cleaned translation on their
// own sentence (an empty one clears it), POST …/translation/ai asks their
// own provider and marks the answer; both are the owner's only.
func TestSentenceTranslationRoutes(t *testing.T) {
	spy := &translateSpy{}
	e := newExamplesEnv(t, spy, true)
	s := e.ownSentence(t, e.token, e.xuexi, "我每天学习中文。")

	r := doJSON(t, http.MethodPut, e.url, translationPath(e.xuexi, s.ID, ""), e.token, map[string]any{"translation": "  I study\nChinese every day. "})
	if r.StatusCode != 200 {
		t.Fatalf("PUT: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	var got model.Sentence
	decodeJSON(t, r, &got)
	if got.Translation != "I study Chinese every day." || got.TranslationAI != nil || got.ID != s.ID {
		t.Fatalf("PUT answer %+v", got)
	}

	r = doJSON(t, http.MethodPost, e.url, translationPath(e.xuexi, s.ID, "/ai"), e.token, nil)
	if r.StatusCode != 200 {
		t.Fatalf("AI: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	decodeJSON(t, r, &got)
	if !strings.Contains(got.Translation, "fake translation") || got.TranslationAI == nil || got.TranslationAI.Provider != "anthropic" || got.TranslationAI.Model == "" {
		t.Fatalf("AI answer %+v", got)
	}
	if spy.calls() != 1 || spy.requests[0].Sentence != "我每天学习中文。" || spy.requests[0].Word != "学习" || spy.requests[0].Language != "zh" ||
		len(spy.requests[0].Glosses) == 0 {
		t.Fatalf("requests %+v", spy.requests)
	}
	// The entry answer carries the mark; a typed translation clears it.
	for _, x := range e.entrySentences(t, e.token, e.xuexi) {
		if x.ID == s.ID && x.TranslationAI == nil {
			t.Fatalf("entry answer lost the mark: %+v", x)
		}
	}
	r = doJSON(t, http.MethodPut, e.url, translationPath(e.xuexi, s.ID, ""), e.token, map[string]any{"translation": ""})
	got = model.Sentence{}
	decodeJSON(t, r, &got)
	if r.StatusCode != 200 || got.Translation != "" || got.TranslationAI != nil {
		t.Fatalf("clear: %d %+v", r.StatusCode, got)
	}

	// Malformed and too long.
	for _, body := range []any{nil, map[string]any{}, map[string]any{"translation": 5}} {
		if r := doJSON(t, http.MethodPut, e.url, translationPath(e.xuexi, s.ID, ""), e.token, body); r.StatusCode != 400 {
			t.Errorf("PUT %v: %d, want 400", body, r.StatusCode)
		}
	}
	if r := doJSON(t, http.MethodPut, e.url, translationPath(e.xuexi, s.ID, ""), e.token, map[string]any{"translation": strings.Repeat("a", 401)}); r.StatusCode != 422 {
		t.Errorf("401 code points: %d, want 422", r.StatusCode)
	}

	// An empty or over-long AI answer stores nothing.
	empty, long := "  ", strings.Repeat("b", 401)
	for _, answer := range []*string{&empty, &long} {
		spy.mu.Lock()
		spy.answer = answer
		spy.mu.Unlock()
		r := doJSON(t, http.MethodPost, e.url, translationPath(e.xuexi, s.ID, "/ai"), e.token, nil)
		if r.StatusCode == 200 {
			t.Errorf("AI answer %q was stored", *answer)
		}
		if body := aiBodyOf(t, r); !strings.Contains(body, "bad_reply") {
			t.Errorf("AI answer %q: %d %s, want bad_reply", *answer, r.StatusCode, body)
		}
	}
	for _, x := range e.entrySentences(t, e.token, e.xuexi) {
		if x.ID == s.ID && x.Translation != "" {
			t.Fatalf("a bad AI answer changed the sentence: %+v", x)
		}
	}

	// A pack sentence, a sentence of another entry, an unknown one: 404 for both routes.
	var pack int64
	if err := e.db.QueryRow(`INSERT INTO sentences (entry_id, source_pack, user_id, hanzi, pinyin, translation, updated_at)
		VALUES (?, 'zh-pack', NULL, '学习很好。', '', 'Studying is good.', '2026-11-01T00:00:00Z') RETURNING id`, e.xuexi).Scan(&pack); err != nil {
		t.Fatal(err)
	}
	calls := spy.calls()
	for name, p := range map[string]string{
		"pack":    translationPath(e.xuexi, pack, ""),
		"entry":   translationPath(e.nihao, s.ID, ""),
		"unknown": translationPath(e.xuexi, 999999, ""),
		"bad id":  "/api/entries/" + fmt.Sprint(e.xuexi) + "/sentences/x/translation",
	} {
		if r := doJSON(t, http.MethodPut, e.url, p, e.token, map[string]any{"translation": "x"}); r.StatusCode != 404 {
			t.Errorf("PUT %s: %d, want 404", name, r.StatusCode)
		}
		if r := doJSON(t, http.MethodPost, e.url, p+"/ai", e.token, nil); r.StatusCode != 404 {
			t.Errorf("AI %s: %d, want 404", name, r.StatusCode)
		}
	}
	if spy.calls() != calls {
		t.Errorf("a refused AI translation called the provider")
	}
}

// #184: both routes need a user (401), refuse access tokens (no token rule)
// and never reach another user's sentence (404, nothing changed).
func TestSentenceTranslationAccess(t *testing.T) {
	spy := &translateSpy{}
	e := newExamplesEnv(t, spy, true)
	s := e.ownSentence(t, e.token, e.xuexi, "我喜欢学习。")
	put, post := translationPath(e.xuexi, s.ID, ""), translationPath(e.xuexi, s.ID, "/ai")
	if r := doJSON(t, http.MethodPut, e.url, put, "", map[string]any{"translation": "x"}); r.StatusCode != 401 {
		t.Errorf("PUT without a token: %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodPost, e.url, post, "", nil); r.StatusCode != 401 {
		t.Errorf("AI without a token: %d", r.StatusCode)
	}
	bob := registerUser(t, e.url, "bob", e.token)
	if r := doJSON(t, http.MethodPut, e.url, put, bob, map[string]any{"translation": "mine now"}); r.StatusCode != 404 {
		t.Errorf("bob PUT: %d, want 404", r.StatusCode)
	}
	if r := doJSON(t, http.MethodPost, e.url, post, bob, nil); r.StatusCode != 404 {
		t.Errorf("bob AI: %d, want 404", r.StatusCode)
	}
	if spy.calls() != 0 {
		t.Errorf("bob's AI request reached the provider")
	}
	for _, x := range e.entrySentences(t, e.token, e.xuexi) {
		if x.ID == s.ID && x.Translation != "" {
			t.Fatalf("bob changed alice's sentence: %+v", x)
		}
	}
	// Without a key: the journal's no_key.
	nokey := newExamplesEnv(t, spy, false)
	s2 := nokey.ownSentence(t, nokey.token, nokey.xuexi, "我在学习。")
	r := doJSON(t, http.MethodPost, nokey.url, translationPath(nokey.xuexi, s2.ID, "/ai"), nokey.token, nil)
	if body := aiBodyOf(t, r); r.StatusCode != 409 || !strings.Contains(body, "no_key") {
		t.Errorf("no key: %d %s", r.StatusCode, body)
	}
}
