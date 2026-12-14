package api_test

import (
	"database/sql"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// The user overview end to end (#315, docs/contracts/user-overview/): who
// sees what, the 404/403 rule for group admins, and no study content in
// any answer. The numbers themselves are tested in internal/overview.

type overviewEnv struct {
	*groupEnv
	db *sql.DB
}

const overviewMarker = "PRIVATE-CONTENT-315"

func newOverviewEnv(t *testing.T) *overviewEnv {
	t.Helper()
	ts, sqlDB := newLooseServer(t)
	e := &groupEnv{url: ts.URL, t: t}
	e.root = registerUser(t, ts.URL, "root", "")
	e.ann = registerUser(t, ts.URL, "ann", e.root)
	e.ben = registerUser(t, ts.URL, "ben", e.root)
	e.cat = registerUser(t, ts.URL, "cat", e.root)
	e.annID, e.benID, e.catID = userID(t, sqlDB, "ann"), userID(t, sqlDB, "ben"), userID(t, sqlDB, "cat")
	var out struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	r := doJSON(t, "POST", e.url, "/api/admin/groups", e.root, map[string]any{"name": "Class 3B"})
	decodeJSON(t, r, &out)
	e.group = itoa(out.Group.ID)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.annID), e.root, map[string]any{"role": "groupAdmin", "currentPassword": "Secret-pass-1-root"}, 201)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.benID), e.root, map[string]any{"role": "member"}, 201)
	// ben studied an hour ago, with content in the payload that must never show.
	ws := 1 // foreign keys are declarative only; the overview never reads the workspace
	at := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	for i, typ := range []string{"review", "review", "journal"} {
		if _, err := sqlDB.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES (?, ?, ?, 'd', ?, ?, ?, ?)`,
			"ov"+itoa(int64(i)), e.benID, ws, at, typ, `{"cardId":"`+overviewMarker+`","grade":3,"entryId":"`+overviewMarker+`"}`, at); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sqlDB.Exec(`INSERT INTO access_tokens (user_id, name, token_hash, hint, scope, created_at, expires_at) VALUES (?, ?, 'hash315', 'abcdef', 'read', ?, ?)`,
		e.benID, overviewMarker, at, time.Now().UTC().Add(48*time.Hour).Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	return &overviewEnv{groupEnv: e, db: sqlDB}
}

func overviewKeys(t *testing.T, raw json.RawMessage) []string {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func TestOverviewRoutesNeedASession(t *testing.T) {
	e := newOverviewEnv(t)
	for _, p := range []string{"/api/admin/user-overview", "/api/admin/user-overview/" + itoa(e.benID), "/api/groups/" + e.group + "/overview"} {
		if got := e.want("GET", p, "", nil, 401); !strings.Contains(got, `"unauthorized"`) {
			t.Errorf("GET %s anonymous: %s", p, got)
		}
	}
	// Not an administrator.
	e.want("GET", "/api/admin/user-overview", e.ann, nil, 403)
	e.want("GET", "/api/admin/user-overview/"+itoa(e.benID), e.ann, nil, 403)
}

func TestServerAdminSeesEveryoneWithTheNumbers(t *testing.T) {
	e := newOverviewEnv(t)
	got := e.want("GET", "/api/admin/user-overview?sort=reviews7&order=desc", e.root, nil, 200)
	if strings.Contains(got, overviewMarker) {
		t.Fatalf("study content or a token name in the answer: %s", got)
	}
	var page struct {
		Total int               `json:"total"`
		Users []json.RawMessage `json:"users"`
	}
	if err := json.Unmarshal([]byte(got), &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 4 || len(page.Users) != 4 {
		t.Fatalf("total %d, users %d", page.Total, len(page.Users))
	}
	var ben struct {
		Username string `json:"username"`
		Activity struct {
			DaysSinceActive *int `json:"daysSinceActive"`
			Reviews7        int  `json:"reviews7"`
		} `json:"activity"`
		Groups   []struct{ Name string } `json:"groups"`
		Security struct {
			Tokens int `json:"tokens"`
		} `json:"security"`
	}
	if err := json.Unmarshal(page.Users[0], &ben); err != nil {
		t.Fatal(err)
	}
	if ben.Username != "ben" || ben.Activity.Reviews7 != 2 || ben.Activity.DaysSinceActive == nil || *ben.Activity.DaysSinceActive != 0 ||
		len(ben.Groups) != 1 || ben.Groups[0].Name != "Class 3B" || ben.Security.Tokens != 1 {
		t.Errorf("ben = %s", page.Users[0])
	}
	want := []string{"activity", "admin", "createdAt", "disabled", "email", "groups", "id", "mustChangePassword", "security", "storageBytes", "username"}
	if k := overviewKeys(t, page.Users[0]); !slices.Equal(k, want) {
		t.Errorf("row keys %v, want %v", k, want)
	}

	got = e.want("GET", "/api/admin/user-overview/"+itoa(e.benID), e.root, nil, 200)
	if strings.Contains(got, overviewMarker) {
		t.Fatalf("study content or a token name in the detail: %s", got)
	}
	for _, s := range []string{`"activeDays30":1`, `"scope":"read"`, `"reviews":2`} {
		if !strings.Contains(got, s) {
			t.Errorf("detail lacks %s: %s", s, got)
		}
	}
	e.want("GET", "/api/admin/user-overview/99999", e.root, nil, 404)
	e.want("GET", "/api/admin/user-overview/x", e.root, nil, 404)
	for _, q := range []string{"limit=0", "sort=email", "inactiveDays=0", "order=sideways"} {
		if got := e.want("GET", "/api/admin/user-overview?"+q, e.root, nil, 400); !strings.Contains(got, `"bad_request"`) {
			t.Errorf("%s: %s", q, got)
		}
	}
	// The filters.
	got = e.want("GET", "/api/admin/user-overview?group="+e.group+"&inactiveDays=1", e.root, nil, 200)
	if !strings.Contains(got, `"total":1`) || !strings.Contains(got, `"username":"ann"`) {
		t.Errorf("group + inactive: %s", got)
	}
}

func TestGroupAdminSeesOnlyActiveMembersActivity(t *testing.T) {
	e := newOverviewEnv(t)
	// cat is asked to join (pending): not shown until accepted.
	e.want("POST", "/api/groups/"+e.group+"/members", e.ann, map[string]any{"username": "cat"}, 201)
	got := e.want("GET", "/api/groups/"+e.group+"/overview?sort=reviews30&order=desc", e.ann, nil, 200)
	if strings.Contains(got, overviewMarker) || strings.Contains(got, `"cat"`) {
		t.Fatalf("answer %s", got)
	}
	var page struct {
		Total   int               `json:"total"`
		Members []json.RawMessage `json:"members"`
	}
	if err := json.Unmarshal([]byte(got), &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 {
		t.Fatalf("members %s", got)
	}
	want := []string{"activity", "id", "joinedAt", "role", "username"}
	for _, m := range page.Members {
		if k := overviewKeys(t, m); !slices.Equal(k, want) {
			t.Errorf("member keys %v, want %v", k, want)
		}
	}
	if !strings.Contains(string(page.Members[0]), `"username":"ben"`) || !strings.Contains(string(page.Members[0]), `"reviews30":2`) {
		t.Errorf("first member %s", page.Members[0])
	}
	// Admin-only filters are refused here.
	e.want("GET", "/api/groups/"+e.group+"/overview?noTwoStep=1", e.ann, nil, 400)
	e.want("GET", "/api/groups/"+e.group+"/overview?sort=storage", e.ann, nil, 400)
	// A plain member knows the group: 403. Someone outside it, or the server
	// admin who is not a member: 404.
	e.want("GET", "/api/groups/"+e.group+"/overview", e.ben, nil, 403)
	e.want("GET", "/api/groups/"+e.group+"/overview", e.cat, nil, 404)
	e.want("GET", "/api/groups/"+e.group+"/overview", e.root, nil, 404)
	// Once cat accepts, cat shows; disabling ben's account hides him.
	e.want("POST", "/api/groups/"+e.group+"/accept", e.cat, nil, 200)
	if _, err := e.db.Exec(`UPDATE users SET disabled_at = ? WHERE id = ?`, time.Now().UTC().Format(time.RFC3339), e.benID); err != nil {
		t.Fatal(err)
	}
	got = e.want("GET", "/api/groups/"+e.group+"/overview", e.ann, nil, 200)
	if !strings.Contains(got, `"username":"cat"`) || strings.Contains(got, `"username":"ben"`) {
		t.Errorf("after accept and disable: %s", got)
	}
	// Removing ann as group admin ends her view at once.
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.annID), e.root, map[string]any{"role": "member"}, 200)
	e.want("GET", "/api/groups/"+e.group+"/overview", e.ann, nil, 403)
}

// A group's dashboard (#382): totals over its active members for its
// admins, never a name, a member's own number or content.
func TestGroupDashboardHasTotalsOnly(t *testing.T) {
	e := newOverviewEnv(t)
	e.want("POST", "/api/groups/"+e.group+"/members", e.ann, map[string]any{"username": "cat"}, 201)
	got := e.want("GET", "/api/groups/"+e.group+"/dashboard?days=30", e.ann, nil, 200)
	for _, leak := range []string{overviewMarker, "ben", "ann", "cat", "root", `"username"`, `"id"`} {
		if strings.Contains(got, leak) {
			t.Errorf("answer holds %q: %s", leak, got)
		}
	}
	// The answer has the fixture's keys (docs/contracts/dashboard/group.json).
	b, err := os.ReadFile("../../../docs/contracts/dashboard/group.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Fields map[string][]string `json:"fields"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	json.Unmarshal([]byte(got), &raw)
	for part, keys := range map[string][]string{"answer": overviewKeys(t, json.RawMessage(got)), "members": overviewKeys(t, raw["members"]),
		"queues": overviewKeys(t, raw["queues"])} {
		if !slices.Equal(keys, c.Fields[part]) {
			t.Errorf("%s keys %v, contract %v", part, keys, c.Fields[part])
		}
	}
	a := groupDashboard(t, got)
	m := a.Members
	// Two counted members: too few for the usage chart (dashboard.MinUsageMembers).
	if a.Days != 30 || len(a.Usage) != 0 || m.Total != 2 || m.GroupAdmins != 1 || m.Pending != 1 || m.Active7 != 1 || m.Active30 != 1 {
		t.Fatalf("answer %s", got)
	}
	e.want("GET", "/api/groups/"+e.group+"/dashboard?days=7", e.ann, nil, 400)
	e.want("GET", "/api/groups/"+e.group+"/dashboard", e.ben, nil, 403)
	e.want("GET", "/api/groups/"+e.group+"/dashboard", e.cat, nil, 404)
	e.want("GET", "/api/groups/"+e.group+"/dashboard", e.root, nil, 404)
	// ben's account disabled: they leave the totals.
	if _, err := e.db.Exec(`UPDATE users SET disabled_at = ? WHERE id = ?`, time.Now().UTC().Format(time.RFC3339), e.benID); err != nil {
		t.Fatal(err)
	}
	got = e.want("GET", "/api/groups/"+e.group+"/dashboard", e.ann, nil, 200)
	if !strings.Contains(got, `"total":1`) || !strings.Contains(got, `"active7":0`) {
		t.Errorf("after disabling ben: %s", got)
	}
}

type groupDashboardBody struct {
	Days    int `json:"days"`
	Members struct {
		Total, GroupAdmins, Pending, Active7, Active30 int
	} `json:"members"`
	Usage []struct {
		Day                  string
		ActiveUsers, Reviews int
		Hidden               bool
	} `json:"usage"`
}

func groupDashboard(t *testing.T, body string) groupDashboardBody {
	t.Helper()
	var a groupDashboardBody
	if err := json.Unmarshal([]byte(body), &a); err != nil {
		t.Fatal(err)
	}
	return a
}

// The usage chart (#382 review): closed days only, a member's study only
// from when they joined, days kept once worked out so a member leaving
// changes no past day, and only for groups of at least MinUsageMembers.
func TestGroupDashboardUsageShowsNoOnePersonsDays(t *testing.T) {
	e := newOverviewEnv(t)
	var ids []int64
	for _, name := range []string{"dan", "eve", "fay"} {
		registerUser(t, e.url, name, e.root)
		ids = append(ids, userID(t, e.db, name))
		e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(ids[len(ids)-1]), e.root, map[string]any{"role": "member"}, 201)
	}
	now := time.Now().UTC()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	at := func(d time.Duration) string { return now.Add(d).Format(time.RFC3339) }
	// Everyone joined three days ago. Yesterday ann, dan, eve and fay
	// reviewed once each; dan also four days ago (before joining) and two
	// days ago (alone that day); fay also today. ben's reviews move to the
	// start of today (UTC days).
	if _, err := e.db.Exec(`UPDATE group_members SET joined_at = ?`, at(-72*time.Hour)); err != nil {
		t.Fatal(err)
	}
	review := func(id string, user int64, ts string) {
		if _, err := e.db.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES (?, ?, 1, 'd', ?, 'review', '{"grade":3}', ?)`,
			id, user, ts, ts); err != nil {
			t.Fatal(err)
		}
	}
	review("d1", ids[0], yesterday+"T12:00:00Z")
	review("d0", ids[0], at(-96*time.Hour))
	review("e1", ids[1], yesterday+"T13:00:00Z")
	review("a1", e.annID, yesterday+"T14:00:00Z")
	review("f0", ids[2], yesterday+"T15:00:00Z")
	review("d2", ids[0], now.AddDate(0, 0, -2).Format("2006-01-02")+"T12:00:00Z")
	today := now.Format("2006-01-02") + "T00:00:00Z"
	review("f1", ids[2], today)
	if _, err := e.db.Exec(`UPDATE study_events SET ts = ? WHERE user_id = ?`, today, e.benID); err != nil {
		t.Fatal(err)
	}
	sum := func(a groupDashboardBody) (reviews int, day map[string]int) {
		day = map[string]int{}
		for _, u := range a.Usage {
			reviews += u.Reviews
			day[u.Day] = u.Reviews
		}
		return
	}
	// Had eve and fay only joined today, no past day had four members:
	// nothing shows (and nothing is kept).
	if _, err := e.db.Exec(`UPDATE group_members SET joined_at = ? WHERE user_id IN (?, ?)`, today, ids[1], ids[2]); err != nil {
		t.Fatal(err)
	}
	if a := groupDashboard(t, e.want("GET", "/api/groups/"+e.group+"/dashboard", e.ann, nil, 200)); len(a.Usage) != 0 {
		t.Errorf("usage with two members joined today: %v", a.Usage)
	}
	if _, err := e.db.Exec(`UPDATE group_members SET joined_at = ? WHERE user_id IN (?, ?)`, at(-72*time.Hour), ids[1], ids[2]); err != nil {
		t.Fatal(err)
	}
	// While maintenance is on, no day is worked out and kept: they show hidden.
	if _, err := e.db.Exec(`UPDATE maintenance_state SET active = 1, message = 'm', since_at = ? WHERE id = 1`, at(0)); err != nil {
		t.Fatal(err)
	}
	if a := groupDashboard(t, e.want("GET", "/api/groups/"+e.group+"/dashboard", e.ann, nil, 200)); len(a.Usage) != 3 || !a.Usage[2].Hidden {
		t.Errorf("usage during maintenance: %+v", a.Usage)
	}
	var kept int
	e.db.QueryRow(`SELECT COUNT(*) FROM group_usage_days`).Scan(&kept)
	if _, err := e.db.Exec(`UPDATE maintenance_state SET active = 0, message = '', since_at = NULL WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if kept != 0 {
		t.Errorf("%d days kept during maintenance", kept)
	}
	got := e.want("GET", "/api/groups/"+e.group+"/dashboard", e.ann, nil, 200)
	var raw struct {
		Usage []json.RawMessage `json:"usage"`
	}
	json.Unmarshal([]byte(got), &raw)
	if len(raw.Usage) == 0 || !slices.Equal(overviewKeys(t, raw.Usage[0]), []string{"activeUsers", "day", "hidden", "reviews"}) {
		t.Errorf("usage day keys (contract dashboard/group.json usageDay): %s", got)
	}
	a := groupDashboard(t, got)
	// Everyone joined three days ago: the three closed days since.
	if len(a.Usage) != 3 || a.Usage[2].Day != yesterday {
		t.Fatalf("usage %v, want the 3 days ending yesterday", a.Usage)
	}
	// ben's and fay's reviews today are not in a closed day; dan's
	// from before they joined never counts; the day dan studied alone is
	// hidden.
	if total, day := sum(a); total != 4 || day[yesterday] != 4 || !a.Usage[1].Hidden || a.Usage[1].Reviews != 0 {
		t.Errorf("usage before dan leaves: %d, %v, %+v", total, day, a.Usage)
	}
	// dan is removed: yesterday stays as it was kept.
	e.want("DELETE", "/api/groups/"+e.group+"/members/"+itoa(ids[0]), e.ann, nil, 204)
	a = groupDashboard(t, e.want("GET", "/api/groups/"+e.group+"/dashboard", e.ann, nil, 200))
	if total, day := sum(a); total != 4 || day[yesterday] != 4 {
		t.Errorf("usage after dan left: %d, %v", total, day)
	}
	// Three counted members are too few.
	e.want("DELETE", "/api/groups/"+e.group+"/members/"+itoa(ids[1]), e.ann, nil, 204)
	if a = groupDashboard(t, e.want("GET", "/api/groups/"+e.group+"/dashboard", e.ann, nil, 200)); len(a.Usage) != 0 {
		t.Errorf("usage of three members: %v", a.Usage)
	}
}

// The dashboard's queue counts follow the queues themselves: a group admin
// never counts a report about themselves (safety's rule), so a reported
// admin learns nothing from the number (#382 review).
func TestGroupDashboardQueuesFollowTheQueues(t *testing.T) {
	e := newOverviewEnv(t)
	at := time.Now().UTC().Format(time.RFC3339)
	for _, target := range []int64{e.annID, e.benID} {
		if _, err := e.db.Exec(`INSERT INTO reports (created_by, target_id, content_kind, content_id, group_id, reason, created_at)
			VALUES (?, ?, 'profile', ?, ?, 'spam', ?)`, e.catID, target, target, e.group, at); err != nil {
			t.Fatal(err)
		}
	}
	got := e.want("GET", "/api/groups/"+e.group+"/dashboard", e.ann, nil, 200)
	if !strings.Contains(got, `"openReports":1`) {
		t.Errorf("ann sees a count with the report about themselves: %s", got)
	}
	list := e.want("GET", "/api/groups/"+e.group+"/reports?status=open", e.ann, nil, 200)
	if strings.Count(list, `"reason"`) != 1 {
		t.Errorf("the queue lists %s", list)
	}
}
