package dashboard_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dashboard"
	"qinqin/internal/dbtest"
)

var ctx = context.Background()

var now = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func exec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatal(err)
	}
}

func user(t *testing.T, db *sql.DB, name string, created time.Time) int64 {
	t.Helper()
	u, err := auth.CreateUserWith(ctx, db, auth.NewUser{Username: name, Hash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	exec(t, db, `UPDATE users SET created_at = ? WHERE id = ?`, stamp(created), u.ID)
	return u.ID
}

var seq int

func event(t *testing.T, db *sql.DB, uid int64, at time.Time, typ, payload string) string {
	t.Helper()
	seq++
	id := fmt.Sprintf("ev-%d", seq)
	exec(t, db, `INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at)
		VALUES (?, ?, 1, 'd', ?, ?, ?, ?)`, id, uid, stamp(at), typ, payload, stamp(at))
	return id
}

func TestComputeAggregatesOverAFixtureDatabase(t *testing.T) {
	db := dbtest.Open(t)
	ann := user(t, db, "ann", now.Add(-40*24*time.Hour))
	ben := user(t, db, "ben", now.Add(-2*time.Hour))
	cat := user(t, db, "cat", now.Add(-26*time.Hour))
	exec(t, db, `UPDATE users SET admin = 1 WHERE id = ?`, ann)
	exec(t, db, `UPDATE users SET disabled_at = ? WHERE id = ?`, stamp(now), cat)

	// Today: ann reviews twice (one replaced), ben once; a lesson by cat.
	first := event(t, db, ann, now.Add(-time.Hour), "review", `{"cardId":"c1","grade":3}`)
	event(t, db, ann, now.Add(-time.Hour), "review", fmt.Sprintf(`{"cardId":"c1","grade":4,"replaces":%q}`, first))
	event(t, db, ann, now.Add(-2*time.Hour), "review", `{"cardId":"c2","grade":3}`)
	event(t, db, ben, now.Add(-time.Hour), "review", `{"cardId":"c3","grade":3}`)
	event(t, db, cat, now.Add(-time.Hour), "lesson", `{}`)
	// Yesterday: ann once. Outside the window and in the future: ignored.
	event(t, db, ann, now.Add(-24*time.Hour), "review", `{"cardId":"c1","grade":3}`)
	event(t, db, ann, now.Add(-31*24*time.Hour), "review", `{"cardId":"c1","grade":3}`)
	event(t, db, ann, now.Add(2*time.Hour), "review", `{"cardId":"c1","grade":3}`)

	exec(t, db, `INSERT INTO journal_entries (user_id, workspace_id, id, date, title, text, source, created_at, updated_at)
		VALUES (?, 1, 'j1', '2026-12-02', 't', 'x', 'typed', ?, ?)`, ben, stamp(now.Add(-time.Hour)), stamp(now))
	exec(t, db, `INSERT INTO reports (created_by, target_id, content_kind, content_id, reason, status, created_at)
		VALUES (?, ?, 'comment', 1, 'spam', 'open', ?), (?, ?, 'comment', 2, 'spam', 'closed', ?)`,
		ann, ben, stamp(now), ann, ben, stamp(now))
	exec(t, db, `INSERT INTO registration_requests (username, username_key, hash, created_at, expires_at)
		VALUES ('dan', 'dan', 'x', ?, ?), ('eve', 'eve', 'x', ?, ?)`,
		stamp(now), stamp(now.Add(time.Hour)), stamp(now.Add(-48*time.Hour)), stamp(now.Add(-time.Hour)))
	exec(t, db, `INSERT INTO offsite_backup_runs (kind, trigger, target, status, started_at, finished_at)
		VALUES ('backup', 'schedule', 's3', 'failed', ?, ?), ('backup', 'schedule', 's3', 'ok', ?, ?),
		       ('restore_test', 'manual', 's3', 'ok', ?, ?)`,
		stamp(now.Add(-48*time.Hour)), stamp(now.Add(-47*time.Hour)), stamp(now.Add(-3*time.Hour)), stamp(now.Add(-2*time.Hour)),
		stamp(now.Add(-time.Hour)), stamp(now.Add(-time.Hour)))
	exec(t, db, `INSERT INTO update_attempts (requested_at, provider, from_version, target_version, state)
		VALUES (?, 'agent', '0.9.0', '0.10.0', 'completed')`, stamp(now.Add(-5*time.Hour)))
	exec(t, db, `INSERT INTO auth_audit (at, action, actor_id, actor_name, target_id, target_name)
		VALUES (?, 'user_disabled', ?, 'ann', ?, 'cat'), (?, 'user_disabled', ?, 'ann', ?, 'ben'),
		       (?, 'invite_created', ?, 'ann', NULL, ''), (?, 'user_created', ?, 'ann', NULL, '')`,
		stamp(now.Add(-time.Hour)), ann, cat, stamp(now.Add(-2*time.Hour)), ann, ben,
		stamp(now.Add(-3*time.Hour)), ann, stamp(now.Add(-40*24*time.Hour)), ann)

	d, err := dashboard.Compute(ctx, db, now, 30)
	if err != nil {
		t.Fatal(err)
	}
	if d.Users != (dashboard.Users{Total: 3, Admins: 1, Disabled: 1}) {
		t.Errorf("users %+v", d.Users)
	}
	if len(d.Days) != 30 || d.Days[0].Day != "2026-11-03" || d.Days[29].Day != "2026-12-02" {
		t.Fatalf("days %d %+v .. %+v", len(d.Days), d.Days[0], d.Days[len(d.Days)-1])
	}
	if got, want := d.Days[29], (dashboard.Day{Day: "2026-12-02", ActiveUsers: 3, Reviews: 3, SignUps: 1, JournalEntries: 1}); got != want {
		t.Errorf("today %+v, want %+v", got, want)
	}
	if got, want := d.Days[28], (dashboard.Day{Day: "2026-12-01", ActiveUsers: 1, Reviews: 1, SignUps: 1}); got != want {
		t.Errorf("yesterday %+v, want %+v", got, want)
	}
	if d.Days[0] != (dashboard.Day{Day: "2026-11-03"}) {
		t.Errorf("first day %+v", d.Days[0])
	}
	if d.Queues != (dashboard.Queues{OpenReports: 1, WaitingSignUps: 1}) {
		t.Errorf("queues %+v", d.Queues)
	}
	if d.Offsite == nil || d.Offsite.Status != "ok" || d.Offsite.StartedAt != stamp(now.Add(-3*time.Hour)) {
		t.Errorf("offsite %+v", d.Offsite)
	}
	if d.Update == nil || d.Update.State != "completed" || d.Update.FinishedAt != nil {
		t.Errorf("update %+v", d.Update)
	}
	want := []dashboard.ActionCount{{Action: "user_disabled", Count: 2}, {Action: "invite_created", Count: 1}}
	if fmt.Sprint(d.AdminActions) != fmt.Sprint(want) {
		t.Errorf("admin actions %+v, want %+v", d.AdminActions, want)
	}
}

func TestComputeOnAnEmptyDatabase(t *testing.T) {
	db := dbtest.Open(t)
	d, err := dashboard.Compute(ctx, db, now, 90)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Days) != 90 || d.Offsite != nil || d.Update != nil || d.AdminActions == nil || len(d.AdminActions) != 0 {
		t.Errorf("%+v", d)
	}
}

func TestParseDays(t *testing.T) {
	for in, want := range map[string]int{"": 30, "30": 30, "90": 90} {
		if got, ok := dashboard.ParseDays(in); !ok || got != want {
			t.Errorf("%q: %d %v", in, got, ok)
		}
	}
	for _, in := range []string{"7", "x", "-30", "900"} {
		if _, ok := dashboard.ParseDays(in); ok {
			t.Errorf("%q accepted", in)
		}
	}
}

// The usage reads go per user through an index: the statement count does
// not grow with the number of users.
func TestComputeStatementsDoNotGrowWithUsers(t *testing.T) {
	count := func(n int) int64 {
		db, path := dbtest.OpenPath(t)
		for i := range n {
			id := user(t, db, fmt.Sprintf("u%03d", i), now.Add(-time.Hour))
			event(t, db, id, now.Add(-time.Hour), "review", `{}`)
		}
		cdb, c := dbtest.Counting(t, path)
		c.Reset()
		if _, err := dashboard.Compute(ctx, cdb, now, 30); err != nil {
			t.Fatal(err)
		}
		return c.Statements()
	}
	if a, b := count(3), count(120); a != b {
		t.Errorf("statements %d for 3 users, %d for 120", a, b)
	}
}

// A day on which four members studied but only one to three reviewed is
// hidden: its reviews would be one or two people's (#382 review). Two
// requests working out the same day answer the one kept row.
func TestGroupUsageHidesADayWithFewReviewers(t *testing.T) {
	db := dbtest.Open(t)
	exec(t, db, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (1, 'g', 'g', ?, ?)`, stamp(now), stamp(now))
	day := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	var ids []int64
	for i, name := range []string{"ann", "ben", "cat", "dan"} {
		id := user(t, db, name, now.Add(-10*24*time.Hour))
		exec(t, db, `INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at) VALUES (1, ?, 'member', 'active', ?, ?, ?)`,
			id, i+1, stamp(now.Add(-5*24*time.Hour)), stamp(now))
		ids = append(ids, id)
		event(t, db, id, day, "lesson", `{}`)
	}
	event(t, db, ids[1], day, "review", `{"cardId":"c1","grade":3}`)
	for range 2 {
		g, err := dashboard.ComputeGroup(ctx, db, 1, now, 2, true)
		if err != nil {
			t.Fatal(err)
		}
		if len(g.Days) != 2 || g.Days[1].Day != "2026-12-01" || !g.Days[1].Hidden || g.Days[1].Reviews != 0 {
			t.Fatalf("days %+v, want 2026-12-01 hidden", g.Days)
		}
	}
	var reviews, reviewers int
	if err := db.QueryRow(`SELECT reviews, reviewers FROM group_usage_days WHERE day = '2026-12-01'`).Scan(&reviews, &reviewers); err != nil || reviews != 1 || reviewers != 1 {
		t.Errorf("kept row %d reviews by %d (%v), want 1 by 1", reviews, reviewers, err)
	}
	// With four reviewers the day shows.
	for _, id := range ids[1:] {
		event(t, db, id, day.Add(time.Hour), "review", `{"cardId":"c2","grade":3}`)
	}
	event(t, db, ids[0], day.Add(time.Hour), "review", `{"cardId":"c2","grade":3}`)
	exec(t, db, `DELETE FROM group_usage_days`)
	g, err := dashboard.ComputeGroup(ctx, db, 1, now, 2, true)
	if err != nil || g.Days[1].Hidden || g.Days[1].Reviews != 5 || g.Days[1].ActiveUsers != 4 {
		t.Errorf("days %+v (%v), want 2026-12-01 shown with 5 reviews", g.Days, err)
	}
}
