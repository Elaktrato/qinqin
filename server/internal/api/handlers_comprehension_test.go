package api_test

import (
	"net/http"
	"strings"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/comprehension"
)

const comprehensionPassage = "他昨天去了北京。他很高兴。"

// #235: questions about a passage with the learner's own key, checked
// before they reach the learner, and a short answer judged.
func TestComprehensionQuestionsAndJudge(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	ask := map[string]any{"language": "zh", "level": "beginner", "text": comprehensionPassage, "explanationLanguage": "de"}
	var got struct {
		Provider, Model string
		Questions       []comprehension.Question
	}
	r := doJSON(t, http.MethodPost, e.url, "/api/reader/comprehension", e.token, ask)
	if r.StatusCode != 200 {
		t.Fatalf("questions: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	decodeJSON(t, r, &got)
	// The fake's fifth question has its right option out of range: dropped.
	if got.Provider == "" || len(got.Questions) != 4 || got.Questions[0].Kind != "choice" || got.Questions[0].Correct == nil ||
		got.Questions[1].Kind != "short" || got.Questions[1].Correct != nil || got.Questions[0].Quote != "他昨天去了北京。他很高兴。" {
		t.Fatalf("questions = %+v", got)
	}
	judge := func(answer string) (int, comprehension.Verdict) {
		var v comprehension.Verdict
		r := doJSON(t, http.MethodPost, e.url, "/api/reader/comprehension/judge", e.token, map[string]any{
			"language": "zh", "text": comprehensionPassage, "question": got.Questions[1].Question, "expected": got.Questions[1].Answer,
			"quote": got.Questions[1].Quote, "answer": answer})
		if r.StatusCode == 200 {
			decodeJSON(t, r, &v)
		}
		return r.StatusCode, v
	}
	if st, v := judge("the fake answer, I think"); st != 200 || !v.Correct || v.Explanation == "" || !strings.HasPrefix(comprehensionPassage, v.Quote) {
		t.Errorf("right = %d %+v", st, v)
	}
	if st, v := judge("no idea"); st != 200 || v.Correct {
		t.Errorf("wrong = %d %+v", st, v)
	}
	if st, _ := judge("  "); st != 422 {
		t.Errorf("empty answer = %d", st)
	}
	for name, body := range map[string]map[string]any{
		"unknown level":                 {"language": "zh", "level": "expert", "text": comprehensionPassage},
		"no language":                   {"language": "", "level": "beginner", "text": comprehensionPassage},
		"unlisted explanation language": {"language": "zh", "level": "beginner", "text": comprehensionPassage, "explanationLanguage": "zh"},
	} {
		if r := doJSON(t, http.MethodPost, e.url, "/api/reader/comprehension", e.token, body); r.StatusCode != 400 {
			t.Errorf("%s = %d", name, r.StatusCode)
		}
	}
	if r := doJSON(t, http.MethodPost, e.url, "/api/reader/comprehension", e.token, map[string]any{"language": "zh", "level": "beginner", "text": " "}); r.StatusCode != 422 {
		t.Errorf("empty passage = %d", r.StatusCode)
	}
	long := strings.Repeat("长", ai.MaxComprehensionTextRunes+1)
	if r := doJSON(t, http.MethodPost, e.url, "/api/reader/comprehension", e.token, map[string]any{"language": "zh", "level": "beginner", "text": long}); r.StatusCode != 413 {
		t.Errorf("long passage = %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodPost, e.url, "/api/reader/comprehension", "", ask); r.StatusCode != 401 {
		t.Errorf("anonymous = %d", r.StatusCode)
	}
}

// Nothing happens without a key.
func TestComprehensionNeedsAKey(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, false)
	r := doJSON(t, http.MethodPost, e.url, "/api/reader/comprehension", e.token, map[string]any{"language": "zh", "level": "beginner", "text": comprehensionPassage})
	if r.StatusCode == 200 {
		t.Fatalf("without a key: %d", r.StatusCode)
	}
}
