package api_test

import (
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"strconv"
	"testing"
)

// TestClassesAnswersMatchTheContract: the live answers have exactly the keys
// of docs/contracts/classes/rules.json "answers".
func TestClassesAnswersMatchTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/classes/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Answers struct {
			Assignment, TeacherAdds, MineAdds, Student []string
		} `json:"answers"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	keys := func(body, list string) [][]string {
		var m map[string][]map[string]json.RawMessage
		if err := json.Unmarshal([]byte(body), &m); err != nil {
			t.Fatal(err)
		}
		var out [][]string
		for _, row := range m[list] {
			var k []string
			for key := range row {
				k = append(k, key)
			}
			slices.Sort(k)
			out = append(out, k)
		}
		if len(out) == 0 {
			t.Fatalf("no %s in %s", list, body)
		}
		return out
	}
	sorted := func(parts ...[]string) []string {
		out := slices.Concat(parts...)
		slices.Sort(out)
		return out
	}
	e := newClassEnv(t)
	e.call(http.MethodPost, e.path(""), e.tea, map[string]any{"kind": "deck", "target": strconv.FormatInt(e.deck, 10)}, 201)
	for _, c := range []struct {
		body, list string
		want       []string
	}{
		{e.call(http.MethodGet, e.path(""), e.ann, nil, 200), "assignments", sorted(doc.Answers.Assignment)},
		{e.call(http.MethodGet, e.path(""), e.tea, nil, 200), "assignments", sorted(doc.Answers.Assignment, doc.Answers.TeacherAdds)},
		{e.call(http.MethodGet, "/api/assignments", e.ann, nil, 200), "assignments", sorted(doc.Answers.Assignment, doc.Answers.MineAdds)},
		{e.call(http.MethodGet, e.path("/progress"), e.tea, nil, 200), "students", sorted(doc.Answers.Student)},
	} {
		for _, got := range keys(c.body, c.list) {
			if !slices.Equal(got, c.want) {
				t.Errorf("%s keys = %v, want %v", c.list, got, c.want)
			}
		}
	}
}
