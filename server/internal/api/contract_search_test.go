package api_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/search"
)

// docs/contracts/search/results.json: every answer decodes into the route's
// answer type without unknown members and encodes back to the same JSON, so
// the fixture the web reads is the shape GET /api/search/own writes.
func TestSearchResultsContractIsTheRoutesShape(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/search/results.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Rule    string `json:"rule"`
		Answers []struct {
			Answer json.RawMessage `json:"answer"`
		} `json:"answers"`
	}
	if err := json.Unmarshal(raw, &f); err != nil || f.Rule != "search/results" || len(f.Answers) == 0 {
		t.Fatalf("fixture: %v %q", err, f.Rule)
	}
	for i, a := range f.Answers {
		dec := json.NewDecoder(bytes.NewReader(a.Answer))
		dec.DisallowUnknownFields()
		var ans search.Answer
		if err := dec.Decode(&ans); err != nil {
			t.Fatalf("answer %d: %v", i, err)
		}
		out, err := json.Marshal(ans)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := canonJSON(t, out), canonJSON(t, a.Answer); got != want {
			t.Errorf("answer %d round trip:\n got %s\nwant %s", i, got, want)
		}
	}
}
