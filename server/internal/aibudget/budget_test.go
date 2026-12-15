package aibudget_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"qinqin/internal/aibudget"
	"qinqin/internal/dbtest"
)

var ctx = context.Background()

func n(v int64) *int64 { return &v }

func exec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// world: alice and bob; alice is an active member of "Class" (and a
// pending one of "Club"), bob of nothing.
type world struct {
	db          *sql.DB
	alice, bob  int64
	class, club int64
}

func newWorld(t *testing.T) world {
	t.Helper()
	db := dbtest.Open(t)
	w := world{db: db}
	w.alice, w.bob = dbtest.User(t, db, "alice"), dbtest.User(t, db, "bob")
	for _, g := range []struct {
		name string
		id   *int64
	}{{"Class", &w.class}, {"Club", &w.club}} {
		res, err := db.Exec(`INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES (?, lower(?), 't', 't')`, g.name, g.name)
		if err != nil {
			t.Fatal(err)
		}
		*g.id, _ = res.LastInsertId()
	}
	exec(t, db, `INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at) VALUES (?, ?, 'member', 'active', 1, 't', 't')`, w.class, w.alice)
	exec(t, db, `INSERT INTO group_members (group_id, user_id, role, status, created_at) VALUES (?, ?, 'member', 'pending', 't')`, w.club, w.alice)
	return w
}

func TestEffectiveForCombinesTheStoredBudgets(t *testing.T) {
	w := newWorld(t)
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	person, total, err := aibudget.EffectiveFor(ctx, w.db, w.alice)
	if err != nil || person != (aibudget.Effective{}) || total != (aibudget.Effective{}) {
		t.Fatalf("nothing set: %+v %+v %v", person, total, err)
	}
	if err := aibudget.SetServerDefault(ctx, w.db, aibudget.Limits{Calls: n(10), Tokens: n(1000)}, now); err != nil {
		t.Fatal(err)
	}
	if err := aibudget.SetGroup(ctx, w.db, w.class, aibudget.Limits{Calls: n(50)}, now); err != nil {
		t.Fatal(err)
	}
	// A pending membership does not count: Club's budget does not count.
	if err := aibudget.SetGroup(ctx, w.db, w.club, aibudget.Limits{Calls: n(0)}, now); err != nil {
		t.Fatal(err)
	}
	if err := aibudget.SetTotal(ctx, w.db, aibudget.Limits{Tokens: n(99)}, now); err != nil {
		t.Fatal(err)
	}
	person, total, err = aibudget.EffectiveFor(ctx, w.db, w.alice)
	if err != nil || person != (aibudget.Effective{Calls: 50, Tokens: 1000}) || total != (aibudget.Effective{Tokens: 99}) {
		t.Errorf("alice: %+v %+v %v", person, total, err)
	}
	bob, _, _ := aibudget.EffectiveFor(ctx, w.db, w.bob)
	if bob != (aibudget.Effective{Calls: 10, Tokens: 1000}) {
		t.Errorf("bob (no group): %+v", bob)
	}
	if err := aibudget.SetUser(ctx, w.db, w.bob, aibudget.Limits{Tokens: n(0)}, now); err != nil {
		t.Fatal(err)
	}
	bob, _, _ = aibudget.EffectiveFor(ctx, w.db, w.bob)
	if bob != (aibudget.Effective{Calls: 10, Tokens: 0}) {
		t.Errorf("bob with an override: %+v", bob)
	}
	// Empty limits remove a budget; unknown subjects are refused.
	if err := aibudget.SetUser(ctx, w.db, w.bob, aibudget.Limits{}, now); err != nil {
		t.Fatal(err)
	}
	var rows int
	w.db.QueryRow(`SELECT COUNT(*) FROM user_ai_budgets`).Scan(&rows)
	if rows != 0 {
		t.Errorf("%d overrides after the removal", rows)
	}
	if err := aibudget.SetGroup(ctx, w.db, 9999, aibudget.Limits{Calls: n(1)}, now); !errors.Is(err, aibudget.ErrNoSuchGroup) {
		t.Errorf("unknown group: %v", err)
	}
	if err := aibudget.SetUser(ctx, w.db, 9999, aibudget.Limits{Calls: n(1)}, now); !errors.Is(err, aibudget.ErrNoSuchUser) {
		t.Errorf("unknown user: %v", err)
	}
	server, tot, groups, users, err := aibudget.Budgets(ctx, w.db)
	if err != nil || *server.Calls != 10 || *tot.Tokens != 99 || tot.Calls != nil || len(groups) != 2 || groups[0].Name != "Class" || len(users) != 0 {
		t.Errorf("budgets %+v %+v %+v %+v %v", server, tot, groups, users, err)
	}
}

func TestSpendingIsCountedPerPersonAndMonth(t *testing.T) {
	w := newWorld(t)
	for _, c := range []struct {
		user          int64
		month         string
		input, output int64
	}{{w.alice, "2026-12", 100, 20}, {w.alice, "2026-12", 50, -5}, {w.bob, "2026-12", 1, 1}, {w.alice, "2026-11", 7, 7}} {
		if err := aibudget.Record(ctx, w.db, c.user, c.month, c.input, c.output); err != nil {
			t.Fatal(err)
		}
	}
	got, err := aibudget.SpentBy(ctx, w.db, w.alice, "2026-12")
	if err != nil || got != (aibudget.Spent{Calls: 2, InputTokens: 150, OutputTokens: 20}) || got.Tokens() != 170 {
		t.Errorf("alice: %+v %v", got, err)
	}
	if got, _ := aibudget.SpentBy(ctx, w.db, w.bob, "2026-10"); got != (aibudget.Spent{}) {
		t.Errorf("a month without spending: %+v", got)
	}
	all, _ := aibudget.SpentTotal(ctx, w.db, "2026-12")
	if all != (aibudget.Spent{Calls: 3, InputTokens: 151, OutputTokens: 21}) {
		t.Errorf("total: %+v", all)
	}
	if err := aibudget.SetGroup(ctx, w.db, w.class, aibudget.Limits{Tokens: n(500)}, time.Now()); err != nil {
		t.Fatal(err)
	}
	people, err := aibudget.SpentByPerson(ctx, w.db, "2026-12")
	if err != nil || len(people) != 2 || people[0].Name != "alice" || people[0].Limits.Tokens != 500 || people[1].Limits.Tokens != 0 {
		t.Errorf("people %+v %v", people, err)
	}
	groups, err := aibudget.SpentByGroup(ctx, w.db, "2026-12")
	if err != nil || len(groups) != 1 || groups[0].Name != "Class" || groups[0].Spent.Calls != 2 {
		t.Errorf("groups %+v %v", groups, err)
	}
	// Thirteen months are kept, the current one included.
	if err := aibudget.Prune(ctx, w.db, time.Date(2027, 12, 3, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	var months int
	w.db.QueryRow(`SELECT COUNT(DISTINCT month) FROM ai_server_usage`).Scan(&months)
	if months != 1 {
		t.Errorf("%d months after the prune, want 1 (2026-12 kept, 2026-11 gone)", months)
	}
}

// The server's total stays when an account's spending goes with the account:
// deleting accounts must not reopen the everyone-together budget.
func TestTotalOutlivesTheAccount(t *testing.T) {
	db := dbtest.Open(t)
	alice := dbtest.User(t, db, "alice")
	for range 3 {
		if err := aibudget.Record(ctx, db, alice, "2026-12", 100, 50); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`DELETE FROM ai_server_usage WHERE user_id = ?`, alice); err != nil {
		t.Fatal(err)
	}
	got, err := aibudget.SpentTotal(ctx, db, "2026-12")
	if err != nil || got != (aibudget.Spent{Calls: 3, InputTokens: 300, OutputTokens: 150}) {
		t.Errorf("SpentTotal = %+v %v, want 3 calls, 300 in, 150 out", got, err)
	}
	if got, err := aibudget.SpentTotal(ctx, db, "2026-11"); err != nil || got != (aibudget.Spent{}) {
		t.Errorf("an empty month = %+v %v", got, err)
	}
}
