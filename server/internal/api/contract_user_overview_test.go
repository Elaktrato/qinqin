package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/overview"
)

// docs/contracts/user-overview/overview.json (#315): every live answer has
// exactly the fixture's keys (the field list per viewer is the privacy
// rule), and the query bounds are the server's.
type overviewFixture struct {
	Fields struct {
		ServerAdmin struct {
			Row, Activity, Security []string
		} `json:"serverAdmin"`
		GroupAdmin struct {
			Row, Activity []string
		} `json:"groupAdmin"`
	} `json:"fields"`
	Query struct {
		Limit        struct{ Default, Min, Max int } `json:"limit"`
		InactiveDays struct{ Min, Max int }          `json:"inactiveDays"`
		QMaxLength   int                             `json:"qMaxLength"`
		AdminSorts   []string                        `json:"adminSorts"`
		GroupSorts   []string                        `json:"groupSorts"`
		AdminOnly    []string                        `json:"adminOnly"`
	} `json:"query"`
	FreshSeconds int `json:"freshSeconds"`
	DetailDays   int `json:"detailDays"`
	AdminPage    struct {
		Answer json.RawMessage `json:"answer"`
	} `json:"adminPage"`
	AdminDetail struct {
		Answer json.RawMessage `json:"answer"`
	} `json:"adminDetail"`
	GroupPage struct {
		Answer json.RawMessage `json:"answer"`
	} `json:"groupPage"`
}

func readOverviewFixture(t *testing.T) overviewFixture {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/user-overview/overview.json")
	if err != nil {
		t.Fatal(err)
	}
	var f overviewFixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// sameKeys compares the keys of two objects, and of the objects and the
// first element of the arrays under the given paths.
func sameKeys(t *testing.T, what string, got, want json.RawMessage) {
	t.Helper()
	var g, w map[string]json.RawMessage
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatalf("%s fixture: %v", what, err)
	}
	gk, wk := []string{}, []string{}
	for k := range g {
		gk = append(gk, k)
	}
	for k := range w {
		wk = append(wk, k)
	}
	slices.Sort(gk)
	slices.Sort(wk)
	if !slices.Equal(gk, wk) {
		t.Errorf("%s keys %v, fixture %v", what, gk, wk)
	}
}

func firstOf(t *testing.T, raw json.RawMessage, key string) json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	var list []json.RawMessage
	if err := json.Unmarshal(m[key], &list); err != nil || len(list) == 0 {
		t.Fatalf("%s: no first element in %s", key, raw)
	}
	return list[0]
}

func overviewField(t *testing.T, raw json.RawMessage, key string) json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m[key]
}

func TestUserOverviewFixtureFieldsAndBounds(t *testing.T) {
	f := readOverviewFixture(t)
	// The field lists are the fixture answers' keys.
	row := firstOf(t, f.AdminPage.Answer, "users")
	if k := overviewKeys(t, row); !slices.Equal(k, f.Fields.ServerAdmin.Row) {
		t.Errorf("admin row %v, fields %v", k, f.Fields.ServerAdmin.Row)
	}
	if k := overviewKeys(t, overviewField(t, row, "security")); !slices.Equal(k, f.Fields.ServerAdmin.Security) {
		t.Errorf("security %v, fields %v", k, f.Fields.ServerAdmin.Security)
	}
	grow := firstOf(t, f.GroupPage.Answer, "members")
	if k := overviewKeys(t, grow); !slices.Equal(k, f.Fields.GroupAdmin.Row) {
		t.Errorf("group row %v, fields %v", k, f.Fields.GroupAdmin.Row)
	}
	for _, a := range []json.RawMessage{overviewField(t, row, "activity"), overviewField(t, grow, "activity")} {
		if k := overviewKeys(t, a); !slices.Equal(k, f.Fields.ServerAdmin.Activity) || !slices.Equal(k, f.Fields.GroupAdmin.Activity) {
			t.Errorf("activity %v", k)
		}
	}
	q := f.Query
	if q.Limit.Default != overview.DefaultLimit || q.Limit.Min != 1 || q.Limit.Max != overview.MaxLimit ||
		q.InactiveDays.Min != 1 || q.InactiveDays.Max != overview.MaxInactiveDays || q.QMaxLength != overview.MaxText {
		t.Errorf("bounds %+v", q)
	}
	if !slices.Equal(q.AdminSorts, overview.AdminSorts()) || !slices.Equal(q.GroupSorts, overview.GroupSorts()) {
		t.Errorf("sorts %v %v", q.AdminSorts, q.GroupSorts)
	}
	if f.FreshSeconds != int(api.OverviewFresh.Seconds()) || f.DetailDays != overview.DetailDays {
		t.Errorf("freshSeconds %d, detailDays %d", f.FreshSeconds, f.DetailDays)
	}
}

func TestUserOverviewAnswersMatchTheContract(t *testing.T) {
	f := readOverviewFixture(t)
	e := newOverviewEnv(t)
	got := json.RawMessage(e.want("GET", "/api/admin/user-overview?sort=reviews7&order=desc", e.root, nil, 200))
	sameKeys(t, "admin page", got, f.AdminPage.Answer)
	row := firstOf(t, got, "users")
	wantRow := firstOf(t, f.AdminPage.Answer, "users")
	sameKeys(t, "admin row", row, wantRow)
	sameKeys(t, "admin activity", overviewField(t, row, "activity"), overviewField(t, wantRow, "activity"))
	sameKeys(t, "admin security", overviewField(t, row, "security"), overviewField(t, wantRow, "security"))
	sameKeys(t, "admin group", firstOf(t, row, "groups"), firstOf(t, wantRow, "groups"))

	got = json.RawMessage(e.want("GET", "/api/admin/user-overview/"+itoa(e.benID), e.root, nil, 200))
	sameKeys(t, "detail", got, f.AdminDetail.Answer)
	for _, k := range []string{"days", "sessions", "tokens"} {
		sameKeys(t, "detail "+k, firstOf(t, got, k), firstOf(t, f.AdminDetail.Answer, k))
	}
	var days []json.RawMessage
	json.Unmarshal(overviewField(t, got, "days"), &days)
	if len(days) != f.DetailDays {
		t.Errorf("days %d, want %d", len(days), f.DetailDays)
	}

	got = json.RawMessage(e.want("GET", "/api/groups/"+e.group+"/overview?sort=reviews30&order=desc", e.ann, nil, 200))
	sameKeys(t, "group page", got, f.GroupPage.Answer)
	grow := firstOf(t, got, "members")
	wantGrow := firstOf(t, f.GroupPage.Answer, "members")
	sameKeys(t, "group row", grow, wantGrow)
	sameKeys(t, "group activity", overviewField(t, grow, "activity"), overviewField(t, wantGrow, "activity"))
	// The admin-only filters are refused on the group view.
	for _, name := range f.Query.AdminOnly {
		e.want("GET", "/api/groups/"+e.group+"/overview?"+name+"=1", e.ann, nil, 400)
	}
}
