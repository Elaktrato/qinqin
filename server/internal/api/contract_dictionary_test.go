package api_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/levels"
	"qinqin/internal/pack"
)

// The dictionary answers of docs/contracts/dictionary/ (#419): each Go test
// seeds a real server, calls the route and compares the live answer's
// members and value types with the fixture's answer (sameShape,
// contract_auth_test.go);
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
// answer's members and JSON value types (sameShape of contract_auth_test.go:
// every array element against the fixture's first).
func liveShape(t *testing.T, what, live string, want any) {
	t.Helper()
	var got any
	if err := json.Unmarshal([]byte(live), &got); err != nil {
		t.Fatalf("%s: live answer %q: %v", what, live, err)
	}
	sameShape(t, what, want, got)
	if t.Failed() {
		t.Logf("%s live: %s", what, live)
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
