package api_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/explain"
	"qinqin/internal/grammar"
)

const explainSentence = "因为下雨所以我没去。"

type explainBody struct {
	Translation     string
	Words           []explain.Word
	Grammar         []explain.GrammarPoint
	Provider, Model string
	CreatedAt       string
	Saved           bool
}

func (e journalEnv) explainCalls(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM ai_calls WHERE kind = 'explain'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (e journalEnv) explain(t *testing.T, body map[string]any) explainBody {
	t.Helper()
	r := doJSON(t, http.MethodPost, e.url, "/api/reader/explain", e.token, body)
	if r.StatusCode != 200 {
		t.Fatalf("explain: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	var got explainBody
	decodeJSON(t, r, &got)
	return got
}

// Explain this sentence: the answer links the installed lesson whose form
// the sentence holds, drops a link to one not listed, is saved so asking
// again makes no call, and asks anew only with again.
func TestExplainSentenceIsSavedAndLinksLessons(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	installWatchOutGrammar(t, e)
	ask := map[string]any{"language": "zh", "sentence": "  " + explainSentence + "\n", "explanationLanguage": "de"}
	got := e.explain(t, ask)
	if got.Saved || got.Provider == "" || got.CreatedAt == "" || got.Translation != "Fake translation (de)" ||
		len(got.Words) != 1 || got.Words[0].Text != explainSentence || len(got.Grammar) != 2 {
		t.Fatalf("first answer = %+v", got)
	}
	if g := got.Grammar[0]; g.Pack != "zh-watch" || g.Lesson != "yinwei" || g.Title != "因为……所以……" {
		t.Errorf("the lesson the sentence uses is not linked first: %+v", g)
	}
	if g := got.Grammar[1]; g.Pack != "" || g.Lesson != "" || g.Title != "" || g.Point != "Invented lesson" {
		t.Errorf("a link to an unlisted lesson stayed: %+v", g)
	}
	if n := e.explainCalls(t); n != 1 {
		t.Fatalf("calls = %d", n)
	}
	again := e.explain(t, map[string]any{"language": "zh", "sentence": explainSentence, "explanationLanguage": "de"})
	if !again.Saved || again.Translation != got.Translation || again.CreatedAt != got.CreatedAt || e.explainCalls(t) != 1 {
		t.Fatalf("the saved answer was not sent: %+v, calls %d", again, e.explainCalls(t))
	}
	// Another user asking the same never gets this one's answer.
	other := registerUser(t, e.url, "other", e.token)
	if r := doJSON(t, http.MethodPut, e.url, "/api/ai/keys/anthropic", other, map[string]string{"key": aiGoodKey}); r.StatusCode != 200 {
		t.Fatalf("other's key: %d", r.StatusCode)
	}
	r := doJSON(t, http.MethodPost, e.url, "/api/reader/explain", other, map[string]any{"language": "zh", "sentence": explainSentence, "explanationLanguage": "de"})
	var theirs explainBody
	if r.StatusCode != 200 {
		t.Fatalf("other: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	decodeJSON(t, r, &theirs)
	if theirs.Saved || e.explainCalls(t) != 2 {
		t.Fatalf("another user got the saved answer: %+v, calls %d", theirs, e.explainCalls(t))
	}
	// Another explanation language is another answer.
	if en := e.explain(t, map[string]any{"language": "zh", "sentence": explainSentence}); en.Saved || en.Translation != "Fake translation (en)" {
		t.Fatalf("english answer = %+v", en)
	}
	ask["again"] = true
	if anew := e.explain(t, ask); anew.Saved || e.explainCalls(t) != 4 {
		t.Fatalf("again = %+v, calls %d", anew, e.explainCalls(t))
	}
	// A lesson uninstalled since is no longer linked.
	if err := grammar.Uninstall(context.Background(), e.db, "zh-watch"); err != nil {
		t.Fatal(err)
	}
	if later := e.explain(t, map[string]any{"language": "zh", "sentence": explainSentence, "explanationLanguage": "de"}); !later.Saved || later.Grammar[0].Pack != "" || later.Grammar[0].Point != "Fake point" {
		t.Fatalf("after uninstall = %+v", later)
	}
}

func TestExplainSentenceRefusals(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	for name, c := range map[string]struct {
		body map[string]any
		want int
	}{
		"no language":                   {map[string]any{"language": "", "sentence": explainSentence}, 400},
		"unlisted explanation language": {map[string]any{"language": "zh", "sentence": explainSentence, "explanationLanguage": "xx"}, 400},
		"empty":                         {map[string]any{"language": "zh", "sentence": " \n "}, 422},
		"too long":                      {map[string]any{"language": "zh", "sentence": strings.Repeat("长", ai.MaxExplainSentenceRunes+1)}, 413},
		"empty reply":                   {map[string]any{"language": "zh", "sentence": "[[fake:empty]]"}, 422},
	} {
		if r := doJSON(t, http.MethodPost, e.url, "/api/reader/explain", e.token, c.body); r.StatusCode != c.want {
			t.Errorf("%s = %d, want %d", name, r.StatusCode, c.want)
		}
	}
	if r := doJSON(t, http.MethodPost, e.url, "/api/reader/explain", "", map[string]any{"language": "zh", "sentence": explainSentence}); r.StatusCode != 401 {
		t.Errorf("anonymous = %d", r.StatusCode)
	}
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM sentence_explanations`).Scan(&n); err != nil || n != 0 {
		t.Errorf("saved after refusals: %d, %v", n, err)
	}
	noKey := newJournalEnv(t, ai.Fake{}, false)
	if r := doJSON(t, http.MethodPost, noKey.url, "/api/reader/explain", noKey.token, map[string]any{"language": "zh", "sentence": explainSentence}); r.StatusCode == 200 {
		t.Errorf("without a key: %d", r.StatusCode)
	}
}
