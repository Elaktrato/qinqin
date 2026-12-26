package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"

	"qinqin/internal/maintenance"
)

// docs/contracts/maintenance/routes.json is the class of every route during
// maintenance (#340), generated from maintenanceClasses. Regenerate with
// UPDATE_MAINTENANCE_FIXTURE=1 (or UPDATE_ROUTES_FIXTURE=1) go test -run
// MaintenanceFixture ./internal/api/ and review the diff.
const maintenanceFixturePath = "../../../docs/contracts/maintenance/routes.json"

const maintenanceRoutesDoc = "GENERATED from server/internal/api/maintenance_routes.go by maintenance_test.go (UPDATE_MAINTENANCE_FIXTURE=1). What every route does while maintenance is on (README.md): read passes; write answers 503 maintenance before the handler runs; allow passes (ending maintenance, signing out, containing a credential, updates, backups, repairs); sign-in passes and a session is given to administrators only (503 maintenance for anyone else). A route missing here fails the server's tests."

// queryPOSTs are the POST routes classified mRead: they compute an answer
// and store nothing. A POST joins this list only after its handler was
// read for writes.
var queryPOSTs = map[string]bool{
	"POST /api/entries/bases":                  true,
	"POST /api/library/feeds/read":             true, // a POST so the address stays out of access logs; stores nothing
	"POST /api/drills/conjugation/words":       true,
	"POST /api/drills/measure-words/words":     true,
	"POST /api/drills/collocations/words":      true,
	"POST /api/entries/frequency-ranks":        true,
	"POST /api/study/eligibility":              true,
	"POST /api/segment":                        true,
	"POST /api/library/read-next":              true,
	"POST /api/audio/resolve":                  true,
	"POST /api/admin/users/bulk/preview":       true,
	"POST /api/admin/inactivity/preview":       true, // #341: the dry run reads only (inactivity.PreviewOf)
	"POST /api/shared-decks/file":              true, // #142: reads a deck file and resolves its words; stores nothing
	"POST /api/exam-packs/words":               true, // #659: resolves a report's words against the dictionaries; stores nothing
	"POST /api/import/anki/preview":            true, // #60: reads an Anki file and matches its notes; stores nothing (its temp files go)
	"POST /api/account/dictionaries/check":     true, // #366: reads a Yomitan file back; stores nothing (its temp files go)
	"POST /api/groups/{id}/dictionaries/check": true, // #366: the same for a group
}

func TestEveryRouteHasAMaintenanceClass(t *testing.T) {
	s, _, _, _ := newGateServer(t)
	seen := map[string]bool{}
	for _, rt := range s.routes() {
		seen[rt.pattern] = true
		class, ok := maintenanceClasses[rt.pattern]
		if !ok {
			t.Errorf("%s has no maintenance class: add it to maintenance_routes.go (mRead, mWrite, mAllow or mSignIn; when in doubt mWrite)", rt.pattern)
			continue
		}
		method, _, _ := strings.Cut(rt.pattern, " ")
		switch class {
		case mRead:
			if method != http.MethodGet && !queryPOSTs[rt.pattern] {
				t.Errorf("%s is mRead but not a GET: a write must be mWrite (or a query POST listed in queryPOSTs after reading its handler)", rt.pattern)
			}
		case mWrite, mAllow:
			if method == http.MethodGet {
				t.Errorf("%s: a GET is mRead", rt.pattern)
			}
		case mSignIn:
			if !strings.HasPrefix(rt.pattern, "POST /api/auth/") {
				t.Errorf("%s: mSignIn is for the sign-in steps only", rt.pattern)
			}
		default:
			t.Errorf("%s: unknown class %q", rt.pattern, class)
		}
	}
	for p := range maintenanceClasses {
		if !seen[p] {
			t.Errorf("maintenanceClasses names %s, which is no route", p)
		}
	}
	for p := range queryPOSTs {
		if maintenanceClasses[p] != mRead {
			t.Errorf("%s is listed in queryPOSTs but is not mRead", p)
		}
	}
}

func TestMaintenanceFixture(t *testing.T) {
	type row struct {
		Pattern string `json:"pattern"`
		Class   string `json:"class"`
	}
	s, _, _, _ := newGateServer(t)
	rows := []row{}
	for _, rt := range s.routes() {
		rows = append(rows, row{rt.pattern, string(maintenanceClasses[rt.pattern])})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Pattern < rows[j].Pattern })
	doc := struct {
		Doc    string `json:"_doc"`
		Routes []row  `json:"routes"`
	}{maintenanceRoutesDoc, rows}
	want, _ := json.MarshalIndent(doc, "", "\t")
	want = append(want, '\n')
	if os.Getenv("UPDATE_MAINTENANCE_FIXTURE") != "" || os.Getenv("UPDATE_ROUTES_FIXTURE") != "" {
		if err := os.WriteFile(maintenanceFixturePath, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(maintenanceFixturePath)
	if err != nil {
		t.Fatalf("read fixture: %v (regenerate with UPDATE_MAINTENANCE_FIXTURE=1)", err)
	}
	if string(have) != string(want) {
		t.Fatalf("maintenanceClasses and %s differ: regenerate with UPDATE_MAINTENANCE_FIXTURE=1 and review the diff", maintenanceFixturePath)
	}
}

// The walk: with maintenance on, every write route answers 503 maintenance
// (anonymous or an administrator, before any handler work), and no other
// route does. With it off, no route does.
func TestMaintenanceGateWalk(t *testing.T) {
	s, h, fresh, _, sqlDB := newGateServerFresh(t)
	ctx := context.Background()
	if _, err := s.maint.sw.Set(ctx, maintenance.Actor{Name: "test"}, maintenance.Change{Active: true, Message: "m"}); err != nil {
		t.Fatal(err)
	}
	for _, rt := range s.routes() {
		class := maintenanceClasses[rt.pattern]
		tokens := []string{""}
		if class == mWrite {
			tokens = append(tokens, fresh().admin)
		}
		for _, tok := range tokens {
			status, code := gateRequest(t, h, rt.pattern, tok)
			refused := status == http.StatusServiceUnavailable && code == "maintenance"
			if refused != (class == mWrite) {
				t.Errorf("%s (%s, admin=%v) during maintenance = %d %s", rt.pattern, class, tok != "", status, code)
			}
		}
	}
	if _, err := sqlDB.Exec(`UPDATE maintenance_state SET active = 0`); err != nil {
		t.Fatal(err)
	}
	for _, rt := range s.routes() {
		if status, code := gateRequest(t, h, rt.pattern, ""); code == "maintenance" {
			t.Errorf("%s after maintenance = %d %s", rt.pattern, status, code)
		}
	}
}

// An unclassified pattern is a write (fail closed).
func TestUnclassifiedRouteIsAWrite(t *testing.T) {
	s, _, _, _ := newGateServer(t)
	ran := false
	h := s.maintenanceGate("POST /api/not-classified", func(w http.ResponseWriter, r *http.Request) { ran = true })
	if _, err := s.maint.sw.Set(context.Background(), maintenance.Actor{Name: "test"}, maintenance.Change{Active: true}); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest(http.MethodPost, "/api/not-classified", strings.NewReader("{}")))
	if ran || w.Code != http.StatusServiceUnavailable {
		t.Fatalf("unclassified route ran=%v status=%d; want refused", ran, w.Code)
	}
	if w.Header().Get("Retry-After") != "" {
		t.Errorf("Retry-After %q without an end time", w.Header().Get("Retry-After"))
	}
}

// The environment's switch: on from the start, and the admin cannot end it.
func TestForcedMaintenanceCannotBeEndedFromTheWeb(t *testing.T) {
	s, h, _, a, _ := newGateServerFresh(t, WithMaintenance(&maintenance.Forced{Message: "Restoring."}))
	if status, code := gateRequest(t, h, "POST /api/workspaces", a.user); status != 503 || code != "maintenance" {
		t.Fatalf("write while forced = %d %s", status, code)
	}
	r := httptest.NewRequest(http.MethodPut, "/api/admin/maintenance", strings.NewReader(`{"active":false}`))
	r.Header.Set("Authorization", "Bearer "+a.admin)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), `"maintenance_forced"`) {
		t.Fatalf("PUT off while forced = %d %s", w.Code, w.Body.String())
	}
	st, err := s.maint.sw.State(context.Background())
	if err != nil || !st.Active || !st.Forced || st.Message != "Restoring." {
		t.Fatalf("state = %+v, %v", st, err)
	}
}
