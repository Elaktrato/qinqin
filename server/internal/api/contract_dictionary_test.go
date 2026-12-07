package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"qinqin/internal/levels"
	"qinqin/internal/pack"
)

// The dictionary answers of docs/contracts/dictionary/ (#419): each Go test
// seeds a real server, calls the route and compares the live answer's
// members and value types with the fixture's answer (sameMembers);
// the web tests decode the same answers through lib/api.

// contractFixture reads docs/contracts/<rel> as its top-level members.
func contractFixture(t *testing.T, rel string) map[string]json.RawMessage {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/" + rel)
	if err != nil {
		t.Fatal(err)
	}
	var f map[string]json.RawMessage
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return f
}

// fixtureAnswer is the answer of one route member ({route, answer}) of a fixture.
func fixtureAnswer(t *testing.T, f map[string]json.RawMessage, member string) any {
	t.Helper()
	var m struct {
		Route  string `json:"route"`
		Answer any    `json:"answer"`
	}
	if err := json.Unmarshal(f[member], &m); err != nil || m.Route == "" {
		t.Fatalf("fixture member %q: %v (route %q)", member, err, m.Route)
	}
	return m.Answer
}

// liveShape fails unless the live JSON answer has exactly the fixture
// answer's members and JSON value types (sameMembers).
func liveShape(t *testing.T, what, live string, want any) {
	t.Helper()
	var got any
	if err := json.Unmarshal([]byte(live), &got); err != nil {
		t.Fatalf("%s: live answer %q: %v", what, live, err)
	}
	before := t.Failed()
	sameMembers(t, what, want, got)
	if !before && t.Failed() {
		t.Logf("%s live: %s", what, live)
	}
}

// sameMembers compares members and JSON value types recursively; values
// are ignored. An array of the fixture's length is compared element by
// element, any other against the fixture's first element; an empty array
// matches only an empty one, so every element shape is shown.
func sameMembers(t *testing.T, where string, want, got any) {
	t.Helper()
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			t.Errorf("%s: got %T, want an object", where, got)
			return
		}
		for k := range w {
			if _, ok := g[k]; !ok {
				t.Errorf("%s: the answer lacks the contract's member %q", where, k)
			}
		}
		for k, gv := range g {
			wv, ok := w[k]
			if !ok {
				t.Errorf("%s: the answer has the member %q the contract lacks", where, k)
				continue
			}
			sameMembers(t, where+"."+k, wv, gv)
		}
	case []any:
		g, ok := got.([]any)
		if !ok {
			t.Errorf("%s: got %T, want an array", where, got)
			return
		}
		if (len(w) == 0) != (len(g) == 0) {
			t.Errorf("%s: %d elements, the contract shows %d", where, len(g), len(w))
			return
		}
		for i, ge := range g {
			we := w[0]
			if len(w) == len(g) {
				we = w[i]
			}
			sameMembers(t, fmt.Sprintf("%s[%d]", where, i), we, ge)
		}
	default:
		if fmt.Sprintf("%T", want) != fmt.Sprintf("%T", got) {
			t.Errorf("%s: type %T, the contract says %T", where, got, want)
		}
	}
}

// wantStatus calls a route and returns its body, failing on another status.
func wantStatus(t *testing.T, tsURL, method, path, token string, body any, status int) string {
	t.Helper()
	r := doJSON(t, method, tsURL, path, token, body)
	raw := readAll(t, r)
	if r.StatusCode != status {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, r.StatusCode, status, raw)
	}
	return raw
}

func TestContractDictionarySearch(t *testing.T) {
	ts, sqlDB := newServer(t)
	seedEntries(t, sqlDB)
	pk, err := pack.LoadPack(writeLevelsPack(t, "chars", `{"unit":"hanzi","levels":[{"name":"1","entries":["好"]},{"name":"2","entries":["行"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := levels.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	f := contractFixture(t, "dictionary/search.json")
	live := wantStatus(t, ts.URL, "GET", "/api/search?q=hao&lang=zh", "", nil, 200)
	liveShape(t, "search", live, fixtureAnswer(t, f, "search"))
}

func TestContractDictionaryLookup(t *testing.T) {
	tsURL := seedLookup(t)
	f := contractFixture(t, "dictionary/lookup.json")
	live := wantStatus(t, tsURL, "GET", lookupPath("ja", "宿題をした", "3"), "", nil, 200)
	liveShape(t, "lookup", live, fixtureAnswer(t, f, "lookup"))
}
