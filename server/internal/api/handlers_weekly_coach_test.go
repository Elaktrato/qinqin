package api_test

import (
	"net/http"
	"strings"
	"testing"

	"qinqin/internal/ai"
)

// The weekly coach's note: the plan's points written up with the learner's own key; nothing stored.
func TestWeeklyCoachNote(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	body := map[string]any{"language": "zh", "explanationLanguage": "de",
		"facts": []string{"Start 12 new words a day.", "  ", "Rework your 3 leeches."}}
	r := doJSON(t, http.MethodPost, e.url, "/api/weekly/coach", e.token, body)
	if r.StatusCode != 200 {
		t.Fatalf("coach: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	var got struct{ Provider, Model, Text string }
	decodeJSON(t, r, &got)
	// The blank point is dropped before the call: the fake counts two.
	if got.Provider == "" || got.Text != "A fake weekly note (2 points)." {
		t.Fatalf("coach = %+v", got)
	}

	status := func(body map[string]any) int {
		return doJSON(t, http.MethodPost, e.url, "/api/weekly/coach", e.token, body).StatusCode
	}
	for name, b := range map[string]map[string]any{
		"no language":                   {"language": "", "facts": []string{"a"}},
		"unlisted explanation language": {"language": "zh", "facts": []string{"a"}, "explanationLanguage": "xx"},
	} {
		if st := status(b); st != 400 {
			t.Errorf("%s = %d", name, st)
		}
	}
	if st := status(map[string]any{"language": "zh", "facts": []string{" "}}); st != 422 {
		t.Errorf("no points = %d", st)
	}
	many := make([]string, ai.MaxCoachFacts+1)
	for i := range many {
		many[i] = "a point"
	}
	if st := status(map[string]any{"language": "zh", "facts": many}); st == 200 {
		t.Errorf("too many points = %d", st)
	}
	if st := status(map[string]any{"language": "zh", "facts": []string{strings.Repeat("长", ai.MaxCoachFactRunes+1)}}); st == 200 {
		t.Errorf("a long point = %d", st)
	}
	if st := status(map[string]any{"language": "zh", "facts": []string{"[[fake:empty]]"}}); st != 422 {
		t.Errorf("an empty note = %d", st)
	}
	if r := doJSON(t, http.MethodPost, e.url, "/api/weekly/coach", "", body); r.StatusCode != 401 {
		t.Errorf("anonymous = %d", r.StatusCode)
	}
}

// Nothing happens without a key.
func TestWeeklyCoachNeedsAKey(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, false)
	r := doJSON(t, http.MethodPost, e.url, "/api/weekly/coach", e.token, map[string]any{"language": "zh", "facts": []string{"a"}})
	if r.StatusCode == 200 {
		t.Fatalf("without a key: %d", r.StatusCode)
	}
}
