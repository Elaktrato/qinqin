package api_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
	"qinqin/internal/metrics"
)

// The safety routes end to end (#329). In newGroupEnv ann is the class's
// group admin, ben its member and cat in no group; root is the server
// admin. The cross-group refusals are in the authorization matrix; the
// rules in internal/safety.

func TestSafetyRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/safety/blocks"},
		{"POST", "/api/safety/blocks"},
		{"DELETE", "/api/safety/blocks/1"},
		{"POST", "/api/safety/reports"},
		{"GET", "/api/safety/warnings"},
		{"POST", "/api/safety/warnings/1/seen"},
		{"GET", "/api/groups/" + e.group + "/reports"},
		{"POST", "/api/groups/" + e.group + "/reports/1/actions"},
	} {
		if got := e.want(c.method, c.path, "", map[string]any{}, 401); !strings.Contains(got, `"unauthorized"`) {
			t.Errorf("%s %s anonymous: %s", c.method, c.path, got)
		}
	}
	e.want("GET", "/api/admin/reports", "", nil, 403)
	e.want("POST", "/api/admin/reports/1/actions", "", map[string]any{}, 403)
	e.want("GET", "/api/admin/reports", e.ben, nil, 403)
}

func TestBlockingRoutes(t *testing.T) {
	e := newGroupEnv(t)
	e.want("POST", "/api/safety/blocks", e.ben, map[string]any{"userId": e.annID}, 204)
	// cat shares no group with ben: answered like an unknown id.
	unknown := e.want("POST", "/api/safety/blocks", e.ben, map[string]any{"userId": e.catID}, 404)
	if none := e.want("POST", "/api/safety/blocks", e.ben, map[string]any{"userId": 99999}, 404); none != unknown {
		t.Errorf("an unknown id %s and an unknown person %s answer differently", none, unknown)
	}
	e.want("POST", "/api/safety/blocks", e.ben, map[string]any{"userId": e.benID}, 422)
	e.want("POST", "/api/safety/blocks", e.ben, map[string]any{"userId": e.annID, "extra": 1}, 400)
	got := e.want("GET", "/api/safety/blocks", e.ben, nil, 200)
	if !strings.Contains(got, `"username":"ann"`) || !strings.Contains(got, `"userId":`+itoa(e.annID)) {
		t.Errorf("ben's blocks %s", got)
	}
	// Blocking is silent: ann's own list is empty and nothing tells her.
	if got := e.want("GET", "/api/safety/blocks", e.ann, nil, 200); strings.TrimSpace(got) != `{"blocks":[]}` {
		t.Errorf("ann's blocks %s", got)
	}
	e.want("DELETE", "/api/safety/blocks/"+itoa(e.annID), e.ben, nil, 204)
	e.want("DELETE", "/api/safety/blocks/"+itoa(e.annID), e.ben, nil, 204)
	if got := e.want("GET", "/api/safety/blocks", e.ben, nil, 200); strings.TrimSpace(got) != `{"blocks":[]}` {
		t.Errorf("after unblock %s", got)
	}
}

func TestReportsAnswerAlikeAndReachTheQueues(t *testing.T) {
	e := newGroupEnv(t)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.catID), e.root, map[string]any{"role": "member"}, 201)
	user := func(id int64) map[string]any { return map[string]any{"kind": "user", "id": id} }
	stored := e.want("POST", "/api/safety/reports", e.ann, map[string]any{"target": user(e.benID), "reason": "harassment", "note": "Rude to cat.", "groupId": json.Number(e.group)}, 202)
	// ben cannot see cat (members see no member list): the report is
	// dropped, and the answer is the same.
	dropped := e.want("POST", "/api/safety/reports", e.ben, map[string]any{"target": user(e.catID), "reason": "spam"}, 202)
	unknown := e.want("POST", "/api/safety/reports", e.ben, map[string]any{"target": user(99999), "reason": "spam"}, 202)
	if stored != dropped || dropped != unknown || strings.TrimSpace(stored) != `{}` {
		t.Errorf("answers differ: %q %q %q", stored, dropped, unknown)
	}
	e.want("POST", "/api/safety/reports", e.ben, map[string]any{"target": user(e.annID), "reason": "rude"}, 422)
	e.want("POST", "/api/safety/reports", e.ben, map[string]any{"target": map[string]any{"kind": "challenge", "id": 1}, "reason": "spam"}, 422) // reserved, not registered yet
	// ben reports his group admin in the group: the server sees it, she does not.
	e.want("POST", "/api/safety/reports", e.ben, map[string]any{"target": user(e.annID), "reason": "spam", "groupId": json.Number(e.group)}, 202)

	var server struct {
		Reports []struct {
			ID       int64                  `json:"id"`
			Subject  struct{ Name string }  `json:"subject"`
			Reporter *struct{ Name string } `json:"reporter"`
		} `json:"reports"`
	}
	if err := json.Unmarshal([]byte(e.want("GET", "/api/admin/reports?status=open", e.root, nil, 200)), &server); err != nil {
		t.Fatal(err)
	}
	if len(server.Reports) != 2 || server.Reports[0].Reporter == nil || server.Reports[0].Reporter.Name != "ben" {
		t.Fatalf("server queue %+v", server.Reports)
	}
	group := e.want("GET", "/api/groups/"+e.group+"/reports", e.ann, nil, 200)
	if strings.Contains(group, `"reporter"`) || strings.Contains(group, `"name":"ann"`) || !strings.Contains(group, `"name":"ben"`) {
		t.Errorf("ann's group queue %s: want only the report about ben, without the reporter", group)
	}
	e.want("GET", "/api/groups/"+e.group+"/reports", e.ben, nil, 403)
	e.want("GET", "/api/admin/reports?status=maybe", e.root, nil, 422)

	// ann warns ben; suspending is not hers.
	var aboutBen int64
	for _, r := range server.Reports {
		if r.Subject.Name == "ben" {
			aboutBen = r.ID
		}
	}
	e.want("POST", "/api/groups/"+e.group+"/reports/"+itoa(aboutBen)+"/actions", e.ann, map[string]any{"action": "suspend"}, 403)
	got := e.want("POST", "/api/groups/"+e.group+"/reports/"+itoa(aboutBen)+"/actions", e.ann, map[string]any{"action": "warn", "message": "Please be kind."}, 200)
	if !strings.Contains(got, `"status":"closed"`) || !strings.Contains(got, `"resolution":"warn"`) {
		t.Errorf("warn answer %s", got)
	}
	warnings := e.want("GET", "/api/safety/warnings", e.ben, nil, 200)
	if !strings.Contains(warnings, `"message":"Please be kind."`) || !strings.Contains(warnings, `"source":"group"`) || strings.Contains(warnings, "ann") {
		t.Errorf("ben's warnings %s", warnings)
	}
	var w struct {
		Warnings []struct{ ID int64 } `json:"warnings"`
	}
	json.Unmarshal([]byte(warnings), &w)
	e.want("POST", "/api/safety/warnings/"+itoa(w.Warnings[0].ID)+"/seen", e.cat, nil, 404)
	e.want("POST", "/api/safety/warnings/"+itoa(w.Warnings[0].ID)+"/seen", e.ben, nil, 204)
	if got := e.want("GET", "/api/safety/warnings", e.ben, nil, 200); strings.TrimSpace(got) != `{"warnings":[]}` {
		t.Errorf("a seen warning shows again: %s", got)
	}
	// The server admin suspends ben: his session ends.
	e.want("POST", "/api/admin/reports/"+itoa(aboutBen)+"/actions", e.root, map[string]any{"action": "suspend"}, 422) // #367: re-authenticated
	e.want("POST", "/api/admin/reports/"+itoa(aboutBen)+"/actions", e.root, map[string]any{"action": "suspend", "currentPassword": "Secret-pass-1-root"}, 200)
	e.want("GET", "/api/safety/blocks", e.ben, nil, 401)
	e.want("POST", "/api/admin/reports/99999/actions", e.root, map[string]any{"action": "dismiss"}, 404)
	e.want("POST", "/api/admin/reports/"+itoa(aboutBen)+"/actions", e.root, map[string]any{"action": "hide"}, 422)
}

func TestReportsHaveADailyBudget(t *testing.T) {
	p := api.DefaultAuthPolicy()
	p.Client.Burst = 5000
	b := p.Named["social-report"]
	b.Burst = 2
	p.Named["social-report"] = b
	ts, sqlDB := newPolicyServer(t, api.WithAuthPolicy(p))
	root := registerUser(t, ts.URL, "root", "")
	ben := registerUser(t, ts.URL, "ben", root)
	_ = sqlDB
	body := map[string]any{"target": map[string]any{"kind": "user", "id": 99999}, "reason": "spam"}
	for i := 0; i < 2; i++ {
		if r := doJSON(t, "POST", ts.URL, "/api/safety/reports", ben, body); r.StatusCode != 202 {
			t.Fatalf("report %d = %d", i, r.StatusCode)
		}
	}
	r := doJSON(t, "POST", ts.URL, "/api/safety/reports", ben, body)
	if b := readAll(t, r); r.StatusCode != 429 || r.Header.Get("Retry-After") == "" || !strings.Contains(b, `"rate_limited"`) {
		t.Errorf("third report = %d %s", r.StatusCode, b)
	}
	// Another user has their own budget.
	cat := registerUser(t, ts.URL, "cat", root)
	if r := doJSON(t, "POST", ts.URL, "/api/safety/reports", cat, body); r.StatusCode != 202 {
		t.Errorf("cat's report = %d", r.StatusCode)
	}
}

// The social throttles are generic names (#158's list) with a policy each.
func TestSocialThrottlesAreNamedAndLimited(t *testing.T) {
	names := api.SocialThrottles()
	if len(names) < 6 {
		t.Fatalf("social throttles %v", names)
	}
	pol := api.DefaultAuthPolicy().Named
	for _, n := range names {
		if !metrics.KnownThrottle(n) {
			t.Errorf("%s is not in internal/metrics' throttleNames", n)
		}
		if b, ok := pol[n]; !ok || b.Burst < 1 || b.Every <= 0 {
			t.Errorf("%s has no policy: %+v", n, b)
		}
	}
	for _, want := range []string{"social-friend-request", "social-nudge", "social-comment", "social-share", "social-publish", "social-report", "social-suggest"} {
		if !slices.Contains(names, want) {
			t.Errorf("missing %s", want)
		}
	}
}

// TestEverySocialRouteIsDeclared: a route whose path names a social thing
// is declared in socialRoutes (and so guarded) or exempted with a reason.
func TestEverySocialRouteIsDeclared(t *testing.T) {
	if got := api.UndeclaredSocialRoutes(api.RoutePatterns(dbtest.Open(t)), api.SocialRoutes(), api.NotSocial()); len(got) > 0 {
		t.Errorf("social routes not declared in socialRoutes (api/safety_social.go): %v", got)
	}
	// The rule itself, on routes a later feature might add.
	later := []string{"POST /api/friends/requests", "POST /api/decks/{id}/share", "GET /api/feed", "POST /api/journal/entries/{id}/comments", "GET /api/decks",
		// #330 review authz-2: the shared decks, the activity feed and avatars are social too.
		"DELETE /api/shared-decks/{id}/rating", "GET /api/activity/groups/{id}", "GET /api/avatars/{userId}"}
	got := api.UndeclaredSocialRoutes(later, map[string]string{}, map[string]string{})
	if strings.Join(got, ",") != "POST /api/friends/requests,POST /api/decks/{id}/share,GET /api/feed,POST /api/journal/entries/{id}/comments,"+
		"DELETE /api/shared-decks/{id}/rating,GET /api/activity/groups/{id},GET /api/avatars/{userId}" {
		t.Errorf("undeclared %v", got)
	}
	if got := api.UndeclaredSocialRoutes(later[:2], map[string]string{"POST /api/friends/requests": "body userId"}, map[string]string{"POST /api/decks/{id}/share": "exports a file"}); len(got) != 0 {
		t.Errorf("declared and exempt routes flagged: %v", got)
	}
}

// blockProbes are, per declared social route, a call across a block that
// must be refused like an unknown id: ann (the class's group admin) has
// blocked ben; the probe calls as ben toward ann. A later feature adds its
// route here with its own seed.
var blockProbes = map[string]func(t *testing.T, e *groupEnv){}

// TestEverySocialRouteHasABlockProbe: the declared social routes and the
// probes name the same patterns, and each probe holds.
func TestEverySocialRouteHasABlockProbe(t *testing.T) {
	declared := api.SocialRoutes()
	for p := range declared {
		if _, ok := blockProbes[p]; !ok {
			t.Errorf("social route %s has no block probe (handlers_safety_test.go blockProbes)", p)
		}
	}
	for p := range blockProbes {
		if _, ok := declared[p]; !ok {
			t.Errorf("block probe %s names no declared social route", p)
		}
	}
	if len(blockProbes) == 0 {
		return
	}
	e := newGroupEnv(t)
	e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
	for p, probe := range blockProbes {
		t.Run(p, func(t *testing.T) { probe(t, e) })
	}
}

// The guard on test routes: a route that makes the check refuses across a
// block (404, like an unknown id) and lets others through; one that forgets
// it answers 500 in tests; a list route passes with blockedPeers.
func TestTheSocialGuard(t *testing.T) {
	ts, sqlDB := newPolicyServer(t, api.WithSocialTestRoutes())
	root := registerUser(t, ts.URL, "root", "")
	ann := registerUser(t, ts.URL, "ann", root)
	ben := registerUser(t, ts.URL, "ben", root)
	cat := registerUser(t, ts.URL, "cat", root)
	annID, benID := userID(t, sqlDB, "ann"), userID(t, sqlDB, "ben")
	// ann blocks ben (the store; the route needs a shared group).
	if _, err := sqlDB.Exec(`INSERT INTO user_blocks (user_id, target_id, created_at) VALUES (?, ?, 't')`, annID, benID); err != nil {
		t.Fatal(err)
	}
	status := func(token, path string) (int, string) {
		r := doJSON(t, "GET", ts.URL, path, token, nil)
		return r.StatusCode, readAll(t, r)
	}
	if s, b := status(ben, "/api/social/test-checked/"+itoa(annID)); s != 404 || !strings.Contains(b, `"not_found"`) {
		t.Errorf("ben toward ann across the block = %d %s, want 404", s, b)
	}
	if s, _ := status(ann, "/api/social/test-checked/"+itoa(benID)); s != 404 {
		t.Errorf("ann toward ben (her own block) = %d, want 404", s)
	}
	if s, _ := status(ben, "/api/social/test-checked/99999"); s != 404 {
		t.Errorf("an unknown person = %d, want 404", s)
	}
	if s, _ := status(cat, "/api/social/test-checked/"+itoa(annID)); s != 200 {
		t.Errorf("cat toward ann = %d, want 200", s)
	}
	if s, b := status(cat, "/api/social/test-list"); s != 200 || !strings.Contains(b, `"blocked":0`) {
		t.Errorf("a list route = %d %s", s, b)
	}
	before := api.SocialGuardTrips()
	if s, _ := status(cat, "/api/social/test-forgot/"+itoa(annID)); s != http.StatusInternalServerError {
		t.Errorf("a social route without the check = %d, want 500 in tests", s)
	}
	if api.SocialGuardTrips() != before+1 {
		t.Error("the trip was not counted")
	}
	// A refusal before the check (401) is not a trip.
	if s, _ := status("", "/api/social/test-forgot/1"); s != 401 {
		t.Errorf("anonymous = %d", s)
	}
	api.ForgiveSocialGuardTrip() // the trip above was on purpose
}
