package overview_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/overview"
)

var ctx = context.Background()

// now is the clock of every test: a fixed instant, so windows are exact.
var now = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func user(t testing.TB, db *sql.DB, name string) int64 {
	t.Helper()
	u, err := auth.CreateUserWith(ctx, db, auth.NewUser{Username: name, Hash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

var seq int

// event stores one study event of uid at at (workspace 1; foreign keys are
// declarative only).
func event(t testing.TB, db *sql.DB, uid int64, at time.Time, typ, payload string) string {
	t.Helper()
	seq++
	id := fmt.Sprintf("ev-%d", seq)
	if _, err := db.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at)
		VALUES (?, ?, 1, 'd', ?, ?, ?, ?)`, id, uid, stamp(at), typ, payload, stamp(at)); err != nil {
		t.Fatal(err)
	}
	return id
}

func review(t testing.TB, db *sql.DB, uid int64, at time.Time) string {
	return event(t, db, uid, at, "review", `{"cardId":"c1","grade":3}`)
}

func TestActivityCountsReviewsOnceAndIgnoresTheFuture(t *testing.T) {
	db := dbtest.Open(t)
	ann, ben, cat := user(t, db, "ann"), user(t, db, "ben"), user(t, db, "cat")
	first := review(t, db, ann, now.Add(-time.Hour))
	// A changed grade: the same answer, counted once.
	event(t, db, ann, now.Add(-time.Hour), "review", fmt.Sprintf(`{"cardId":"c1","grade":4,"replaces":%q}`, first))
	review(t, db, ann, now.Add(-6*24*time.Hour))
	review(t, db, ann, now.Add(-8*24*time.Hour))
	review(t, db, ann, now.Add(-29*24*time.Hour))
	review(t, db, ann, now.Add(-31*24*time.Hour))
	review(t, db, ann, now.Add(48*time.Hour)) // a wrong device clock
	event(t, db, ann, now.Add(-30*time.Minute), "read", `{"seconds":60}`)
	event(t, db, ben, now.Add(-10*24*time.Hour-time.Hour), "journal", `{"entryId":"e"}`)

	got, err := overview.Activities(ctx, db, now)
	if err != nil {
		t.Fatal(err)
	}
	a := got[ann]
	if a.Reviews7 != 2 || a.Reviews30 != 4 || a.DaysSinceActive == nil || *a.DaysSinceActive != 0 {
		t.Errorf("ann = %+v (days %v), want 2/4/0", a, deref(a.DaysSinceActive))
	}
	b := got[ben]
	if b.Reviews7 != 0 || b.Reviews30 != 0 || b.DaysSinceActive == nil || *b.DaysSinceActive != 10 {
		t.Errorf("ben = %+v (days %v), want 0/0/10", b, deref(b.DaysSinceActive))
	}
	if c, ok := got[cat]; ok && (c.DaysSinceActive != nil || c.Reviews30 != 0) {
		t.Errorf("cat = %+v, want never active", c)
	}
}

func deref(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func TestUsersCarryAccountSecurityAndGroups(t *testing.T) {
	db := dbtest.Open(t)
	ann, ben := user(t, db, "ann"), user(t, db, "ben")
	mustExec(t, db, `UPDATE users SET email = 'ann@example.test', admin = 1 WHERE id = ?`, ann)
	mustExec(t, db, `UPDATE users SET disabled_at = ?, must_change_password = 1 WHERE id = ?`, stamp(now), ben)
	mustExec(t, db, `INSERT INTO mfa_totp (user_id, confirmed_at, created_at) VALUES (?, ?, ?)`, ann, stamp(now), stamp(now))
	mustExec(t, db, `INSERT INTO passkeys (user_id, credential_id, public_key, name, sign_count, created_at)
		VALUES (?, randomblob(16), x'01', 'key', 0, ?)`, ann, stamp(now))
	// Two live sessions and one idle past SessionIdle.
	mustExec(t, db, `INSERT INTO sessions (token_hash, user_id, device, created_at, last_used_at) VALUES ('h1', ?, 'Firefox on Linux', ?, ?)`,
		ann, stamp(now.Add(-48*time.Hour)), stamp(now.Add(-time.Hour)))
	mustExec(t, db, `INSERT INTO sessions (token_hash, user_id, device, created_at, last_used_at) VALUES ('h2', ?, '', ?, ?)`,
		ann, stamp(now.Add(-24*time.Hour)), stamp(now.Add(-2*time.Hour)))
	mustExec(t, db, `INSERT INTO sessions (token_hash, user_id, device, created_at, last_used_at) VALUES ('h3', ?, '', ?, ?)`,
		ann, stamp(now.Add(-200*24*time.Hour)), stamp(now.Add(-100*24*time.Hour)))
	// One live token, one expired.
	mustExec(t, db, `INSERT INTO access_tokens (user_id, name, token_hash, hint, scope, created_at, expires_at) VALUES (?, 'my secret name', 't1', 'aaaaaa', 'read', ?, ?)`,
		ann, stamp(now.Add(-time.Hour)), stamp(now.Add(5*24*time.Hour)))
	mustExec(t, db, `INSERT INTO access_tokens (user_id, name, token_hash, hint, scope, created_at, expires_at) VALUES (?, 'old', 't2', 'bbbbbb', 'read', ?, ?)`,
		ann, stamp(now.Add(-90*24*time.Hour)), stamp(now.Add(-24*time.Hour)))
	g1 := group(t, db, "Zebra class")
	g2 := group(t, db, "Alpha class")
	member(t, db, g1, ann, "active")
	member(t, db, g2, ann, "active")
	member(t, db, g2, ben, "pending")

	users, err := overview.Users(ctx, db, now, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 {
		t.Fatalf("users = %d", len(users))
	}
	a, b := users[0], users[1]
	if a.Username != "ann" || a.Email == nil || *a.Email != "ann@example.test" || !a.Admin || a.Disabled {
		t.Errorf("ann account = %+v", a)
	}
	s := a.Security
	if !s.TwoStep || !s.TOTP || s.EmailCode || s.Passkeys != 1 || s.Sessions != 2 || s.Tokens != 1 {
		t.Errorf("ann security = %+v", s)
	}
	if s.LastSignInAt == nil || *s.LastSignInAt != stamp(now.Add(-24*time.Hour)) {
		t.Errorf("ann last sign-in = %v", s.LastSignInAt)
	}
	if s.LastSeenAt == nil || *s.LastSeenAt != stamp(now.Add(-time.Hour)) {
		t.Errorf("ann last seen = %v", s.LastSeenAt)
	}
	if s.TokenNextExpiry == nil || *s.TokenNextExpiry != stamp(now.Add(5*24*time.Hour)) {
		t.Errorf("ann token expiry = %v", s.TokenNextExpiry)
	}
	if len(a.Groups) != 2 || a.Groups[0].Name != "Alpha class" || a.Groups[1].Name != "Zebra class" {
		t.Errorf("ann groups = %+v", a.Groups)
	}
	if !b.Disabled || !b.MustChangePassword || b.Security.TwoStep || b.Security.LastSignInAt != nil || len(b.Groups) != 0 {
		t.Errorf("ben = %+v (pending memberships are not groups)", b)
	}

	hidden, err := overview.Users(ctx, db, now, true)
	if err != nil {
		t.Fatal(err)
	}
	if hidden[0].Email != nil {
		t.Errorf("email shown under the policy off")
	}
}

func mustExec(t testing.TB, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatal(err)
	}
}

func group(t testing.TB, db *sql.DB, name string) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES (?, lower(?), ?, ?)`,
		name, name, stamp(now), stamp(now))
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

var joinSeq int64

func member(t testing.TB, db *sql.DB, gid, uid int64, status string) {
	memberAs(t, db, gid, uid, status, "member")
}

func memberAs(t testing.TB, db *sql.DB, gid, uid int64, status, role string) {
	t.Helper()
	var js, joined any
	if status == "active" {
		joinSeq++
		js, joined = joinSeq, stamp(now.Add(-24*time.Hour))
	}
	mustExec(t, db, `INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		gid, uid, role, status, js, joined, stamp(now))
}

func TestMembersAreActiveEnabledMembersOfThatGroupOnly(t *testing.T) {
	db := dbtest.Open(t)
	ann, ben, cat, dan, eve := user(t, db, "ann"), user(t, db, "ben"), user(t, db, "cat"), user(t, db, "dan"), user(t, db, "eve")
	g, other := group(t, db, "Class"), group(t, db, "Other")
	memberAs(t, db, g, ann, "active", "group_admin")
	member(t, db, g, ben, "active")
	member(t, db, g, cat, "pending")
	member(t, db, g, dan, "active")
	mustExec(t, db, `UPDATE users SET disabled_at = ? WHERE id = ?`, stamp(now), dan)
	member(t, db, other, eve, "active")

	ms, err := overview.Members(ctx, db, g)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, m := range ms {
		names = append(names, m.Username+":"+m.Role)
	}
	if fmt.Sprint(names) != "[ann:groupAdmin ben:member]" {
		t.Errorf("members = %v", names)
	}
}

func rows() []overview.User {
	d := func(n int) *int { return &n }
	b := func(n int64) *int64 { return &n }
	e := func(s string) *string { return &s }
	return []overview.User{
		{ID: 1, Username: "Cleo", Email: e("cleo@example.test"), Groups: []overview.GroupRef{{ID: 7, Name: "A"}},
			Activity: overview.Activity{DaysSinceActive: d(0), Reviews7: 50, Reviews30: 200}, StorageBytes: b(10),
			Security: overview.Security{TwoStep: true}, CreatedAt: "2026-01-03T00:00:00Z"},
		{ID: 2, Username: "anna", Activity: overview.Activity{DaysSinceActive: d(12), Reviews7: 0, Reviews30: 3},
			StorageBytes: b(500), CreatedAt: "2026-01-01T00:00:00Z"},
		{ID: 3, Username: "bert", Groups: []overview.GroupRef{{ID: 7, Name: "A"}}, Activity: overview.Activity{},
			CreatedAt: "2026-01-02T00:00:00Z"},
	}
}

func ids(us []overview.User) string {
	out := []int64{}
	for _, u := range us {
		out = append(out, u.ID)
	}
	return fmt.Sprint(out)
}

func TestFilterSortAndPage(t *testing.T) {
	cases := []struct {
		query string
		want  string
		total int
	}{
		{"", "[2 3 1]", 3}, // username, case-folded
		{"order=desc", "[1 3 2]", 3},
		{"sort=reviews7&order=desc", "[1 2 3]", 3},
		{"sort=daysSinceActive&order=desc", "[3 2 1]", 3}, // never active is the longest
		{"sort=storage&order=desc", "[2 1 3]", 3},         // not measured last
		{"sort=createdAt", "[2 3 1]", 3},
		{"group=7", "[3 1]", 2},
		{"inactiveDays=7", "[2 3]", 2},
		{"noTwoStep=1", "[2 3]", 2},
		{"q=EXAMPLE", "[1]", 1},
		{"q=ber", "[3]", 1},
		{"limit=1&offset=1", "[3]", 3},
		{"offset=10", "[]", 3},
	}
	for _, c := range cases {
		v, _ := url.ParseQuery(c.query)
		q, err := overview.ParseQuery(v, true)
		if err != nil {
			t.Fatalf("%q: %v", c.query, err)
		}
		page, total := overview.FilterUsers(rows(), q)
		if ids(page) != c.want || total != c.total {
			t.Errorf("%q = %s (%d), want %s (%d)", c.query, ids(page), total, c.want, c.total)
		}
	}
}

func TestParseQueryRefusesBadValues(t *testing.T) {
	for _, s := range []string{"limit=0", "limit=201", "offset=-1", "sort=email", "order=up", "inactiveDays=0",
		"inactiveDays=3651", "group=x", "noTwoStep=yes", "q=" + string(make([]byte, 201))} {
		v, _ := url.ParseQuery(s)
		if _, err := overview.ParseQuery(v, true); err == nil {
			t.Errorf("%q accepted", s)
		}
	}
	// The group view has no admin-only filters or sorts.
	for _, s := range []string{"sort=storage", "sort=lastSignInAt", "group=1", "noTwoStep=1", "q=a"} {
		v, _ := url.ParseQuery(s)
		if _, err := overview.ParseQuery(v, false); err == nil {
			t.Errorf("group view accepted %q", s)
		}
	}
	for _, s := range []string{"sort=joinedAt", "sort=reviews30&order=desc&inactiveDays=3"} {
		v, _ := url.ParseQuery(s)
		if _, err := overview.ParseQuery(v, false); err != nil {
			t.Errorf("group view refused %q: %v", s, err)
		}
	}
}

func TestDetailUsesTheLearnersDaysAndHidesNames(t *testing.T) {
	db := dbtest.Open(t)
	ann := user(t, db, "ann")
	// Tokyo: 2026-12-02 12:00 UTC is 21:00 local, so from 15:00 UTC it is the next local day.
	mustExec(t, db, `INSERT INTO user_time_zones (user_id, seq, zone, effective_from, created_at) VALUES (?, 0, 'Asia/Tokyo', NULL, 't')`, ann)
	review(t, db, ann, now.Add(-time.Hour))
	review(t, db, ann, now.Add(-2*time.Hour))
	event(t, db, ann, now.Add(-3*24*time.Hour), "read", `{"seconds":600}`)
	review(t, db, ann, now.Add(-40*24*time.Hour))

	days, active, err := overview.Days(ctx, db, ann, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 30 || days[29].Day != "2026-12-02" || days[0].Day != "2026-11-03" {
		t.Fatalf("days = %d, first %v, last %v", len(days), days[0], days[len(days)-1])
	}
	if days[29].Reviews != 2 || !days[29].Active || days[26].Reviews != 0 || !days[26].Active || active != 2 {
		t.Errorf("today %+v, three days ago %+v, active %d", days[29], days[26], active)
	}

	mustExec(t, db, `INSERT INTO sessions (token_hash, user_id, device, created_at, last_used_at) VALUES ('h1', ?, '', ?, ?)`,
		ann, stamp(now.Add(-48*time.Hour)), stamp(now.Add(-time.Hour)))
	mustExec(t, db, `INSERT INTO access_tokens (user_id, name, token_hash, hint, scope, created_at, expires_at) VALUES (?, 'my secret name', 't1', 'aaaaaa', 'write', ?, ?)`,
		ann, stamp(now.Add(-time.Hour)), stamp(now.Add(5*24*time.Hour)))
	ss, err := overview.Sessions(ctx, db, ann, now)
	if err != nil || len(ss) != 1 || ss[0].Device != "Unknown device" {
		t.Errorf("sessions = %+v, %v", ss, err)
	}
	ts, err := overview.Tokens(ctx, db, ann, now)
	if err != nil || len(ts) != 1 || ts[0].Scope != "write" {
		t.Errorf("tokens = %+v, %v", ts, err)
	}
}

// TestStatementsDoNotGrowWithUsers is the N+1 guard: reading the overview
// sends the same number of statements for 3 users as for 300, and the
// numbers of 300 users are right.
func TestStatementsDoNotGrowWithUsers(t *testing.T) {
	count := func(n int) (int64, map[int64]overview.Activity, []overview.User) {
		_, path := dbtest.OpenPath(t)
		seed, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		defer seed.Close()
		tx, err := seed.Begin()
		if err != nil {
			t.Fatal(err)
		}
		g := int64(0)
		for i := 0; i < n; i++ {
			res, err := tx.Exec(`INSERT INTO users (username, username_key, hash, admin, created_at, updated_at) VALUES (?, ?, 'x', 0, ?, ?)`,
				fmt.Sprintf("u%03d", i), fmt.Sprintf("u%03d", i), stamp(now), stamp(now))
			if err != nil {
				t.Fatal(err)
			}
			uid, _ := res.LastInsertId()
			if i == 0 {
				r, err := tx.Exec(`INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES ('G', 'g', ?, ?)`, stamp(now), stamp(now))
				if err != nil {
					t.Fatal(err)
				}
				g, _ = r.LastInsertId()
			}
			if _, err := tx.Exec(`INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at) VALUES (?, ?, 'member', 'active', ?, ?, ?)`,
				g, uid, i+1, stamp(now), stamp(now)); err != nil {
				t.Fatal(err)
			}
			if _, err := tx.Exec(`INSERT INTO sessions (token_hash, user_id, device, created_at, last_used_at) VALUES (?, ?, '', ?, ?)`,
				fmt.Sprintf("h%d", i), uid, stamp(now.Add(-time.Hour)), stamp(now.Add(-time.Hour))); err != nil {
				t.Fatal(err)
			}
			// i % 40 reviews, one per hour back.
			for k := 0; k < i%40; k++ {
				if _, err := tx.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES (?, ?, 1, 'd', ?, 'review', '{"cardId":"c","grade":3}', ?)`,
					fmt.Sprintf("e%d-%d", i, k), uid, stamp(now.Add(-time.Duration(k+1)*time.Hour)), stamp(now)); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		db, c := dbtest.Counting(t, path)
		c.Reset()
		acts, err := overview.Activities(ctx, db, now)
		if err != nil {
			t.Fatal(err)
		}
		users, err := overview.Users(ctx, db, now, false)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := overview.Members(ctx, db, g); err != nil {
			t.Fatal(err)
		}
		return c.Statements(), acts, users
	}
	small, _, _ := count(3)
	start := time.Now()
	large, acts, users := count(300)
	t.Logf("300 users (5,850 reviews): seeded and read in %v", time.Since(start))
	if small != large {
		t.Errorf("statements: %d for 3 users, %d for 300", small, large)
	}
	if len(users) != 300 {
		t.Fatalf("users = %d", len(users))
	}
	for _, u := range users {
		var i int
		fmt.Sscanf(u.Username, "u%03d", &i)
		a := acts[u.ID]
		want := int64(i % 40)
		if a.Reviews30 != want || a.Reviews7 != want || u.Security.Sessions != 1 || len(u.Groups) != 1 {
			t.Fatalf("%s: %+v %+v", u.Username, a, u.Security)
		}
	}
}
