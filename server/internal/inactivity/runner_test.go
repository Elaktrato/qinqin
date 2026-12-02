package inactivity

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/mail"
)

// fakeMail records the policy's mails; err, when set, refuses them.
type fakeMail struct {
	sent []sent
	err  error
	off  bool
}

type sent struct {
	kind mail.Kind
	user int64
	to   string
	d    mail.InactivityData
}

func (f *fakeMail) Configured(context.Context) bool  { return !f.off }
func (f *fakeMail) PublicURL(context.Context) string { return "https://words.example.org" }
func (f *fakeMail) SendInactivity(_ context.Context, k mail.Kind, id int64, to string, d mail.InactivityData) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, sent{k, id, to, d})
	return nil
}

// world is a database with a policy, a fake mail server and a fake clock.
type world struct {
	t     *testing.T
	db    *sql.DB
	users *auth.Users
	mail  *fakeMail
	now   time.Time
	r     *Runner
	admin int64
}

var t0 = time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC)

func newWorld(t *testing.T, p Policy) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{t: t, db: db, users: auth.NewUsers(db), mail: &fakeMail{}, now: t0}
	w.admin = w.user("root", true, "root@example.org")
	w.r = &Runner{DB: db, Users: w.users, DataDir: t.TempDir(), Mail: w.mail, Now: func() time.Time { return w.now }}
	exec(t, db, `UPDATE auth_settings SET email_policy = 'optional'`)
	p.Enabled = true
	if _, err := Save(context.Background(), db, w.admin, p, t0); err != nil {
		t.Fatal(err)
	}
	return w
}

func exec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// user creates an account last active at t0 (email "" = none; a verified
// address otherwise).
func (w *world) user(name string, admin bool, email string) int64 {
	w.t.Helper()
	res, err := w.db.Exec(`INSERT INTO users (username, hash, admin, created_at, updated_at, email, email_norm, email_verified_at)
		VALUES (?, 'h', ?, '2024-01-01T00:00:00Z', 't', NULLIF(?, ''), NULLIF(?, ''), CASE WHEN ? = '' THEN NULL ELSE 't' END)`, name, admin, email, email, email)
	if err != nil {
		w.t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	w.signIn(id, t0)
	exec(w.t, w.db, `INSERT INTO workspaces (user_id, language, name, updated_at) VALUES (?, 'zh', 'w', 't')`, id)
	return id
}

// signIn writes a session the way a sign-in does (the trigger records the
// activity) at the given time.
func (w *world) signIn(id int64, at time.Time) {
	w.t.Helper()
	s := stamp(at)
	exec(w.t, w.db, `INSERT INTO sessions (token_hash, user_id, level, device, created_at, last_used_at) VALUES (hex(randomblob(32)), ?, 'full', '', ?, ?)`, id, s, s)
}

func (w *world) at(months, days int) Result {
	w.t.Helper()
	w.now = t0.AddDate(0, months, days)
	res, err := w.r.Tick(context.Background())
	if err != nil {
		w.t.Fatal(err)
	}
	return res
}

func (w *world) exists(id int64) bool {
	var one int
	return w.db.QueryRow(`SELECT 1 FROM users WHERE id = ?`, id).Scan(&one) == nil
}

func (w *world) disabled(id int64) bool {
	var d sql.NullString
	w.db.QueryRow(`SELECT disabled_at FROM users WHERE id = ?`, id).Scan(&d)
	return d.Valid
}

func (w *world) audited(action string, id int64) int {
	var n int
	w.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = ? AND target_id = ?`, action, id).Scan(&n)
	return n
}

// Warned at 11 months, deleted at 12 through the normal deletion; the
// administrator untouched.
func TestWarnThenDelete(t *testing.T) {
	w := newWorld(t, Suggested())
	alice := w.user("alice", false, "alice@example.org")
	if res := w.at(10, 27); res != (Result{}) {
		t.Fatalf("before 11 months: %+v", res)
	}
	if res := w.at(11, 0); res.Warned != 1 {
		t.Fatalf("at 11 months: %+v", res)
	}
	if len(w.mail.sent) != 1 || w.mail.sent[0].kind != mail.KindInactiveWarning || w.mail.sent[0].to != "alice@example.org" {
		t.Fatalf("mails %+v", w.mail.sent)
	}
	m := w.mail.sent[0].d
	if m.DeleteOn == nil || !m.DeleteOn.Equal(t0.AddDate(0, 12, 0)) || m.DisableOn != nil || m.Link != "https://words.example.org/login" || m.Username != "alice" {
		t.Errorf("warning %+v", m)
	}
	if w.audited("inactive_warned", alice) != 1 {
		t.Error("the warning is not audited")
	}
	if res := w.at(11, 10); res != (Result{}) || len(w.mail.sent) != 1 {
		t.Fatalf("warned once only: %+v, %d mails", res, len(w.mail.sent))
	}
	if res := w.at(12, 0); res.Deleted != 1 {
		t.Fatalf("at 12 months: %+v", res)
	}
	if w.exists(alice) {
		t.Fatal("alice still exists")
	}
	var ws int
	w.db.QueryRow(`SELECT COUNT(*) FROM workspaces WHERE user_id = ?`, alice).Scan(&ws)
	if ws != 0 {
		t.Error("the deletion left data behind")
	}
	var actor, target string
	w.db.QueryRow(`SELECT actor_name, target_name FROM auth_audit WHERE action = 'inactive_deleted'`).Scan(&actor, &target)
	if actor != ActorName || target == "alice" || target == "" {
		t.Errorf("deletion audit: %q %q", actor, target)
	}
	if !w.exists(w.admin) || w.disabled(w.admin) {
		t.Error("the administrator was touched")
	}
}

// Signing in after the warning clears it: nothing is deleted, the clock
// starts again from the sign-in.
func TestSignInResetsTheClock(t *testing.T) {
	w := newWorld(t, Suggested())
	bob := w.user("bob", false, "bob@example.org")
	w.at(11, 0)
	w.signIn(bob, t0.AddDate(0, 11, 5))
	if res := w.at(11, 6); res.Cleared != 1 {
		t.Fatalf("after the sign-in: %+v", res)
	}
	if w.audited("inactive_cleared", bob) != 1 {
		t.Error("the clearing is not audited")
	}
	if res := w.at(12, 0); res.Deleted != 0 || !w.exists(bob) {
		t.Fatalf("deleted after signing in: %+v", res)
	}
	// The next warning is 11 months after the sign-in.
	if res := w.at(22, 4); res.Warned != 0 {
		t.Fatalf("warned too early: %+v", res)
	}
	if res := w.at(22, 5); res.Warned != 1 {
		t.Fatalf("not warned again 11 months after the sign-in: %+v", res)
	}
}

// The real sign-in path records the activity (the trigger on sessions), and
// so does an access token's use.
func TestSignInPathRecordsActivity(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	u, err := auth.CreateUser(ctx, db, "carol", "Secret-pass-1-1", false)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, db, `UPDATE account_activity SET last_active_at = '2020-01-01T00:00:00Z' WHERE user_id = ?`, u.ID)
	exec(t, db, `INSERT OR IGNORE INTO account_activity (user_id, last_active_at) VALUES (?, '2020-01-01T00:00:00Z')`, u.ID)
	before := time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)
	if _, err := auth.NewSession(ctx, db, u.ID, auth.LoginOptions{}); err != nil {
		t.Fatal(err)
	}
	var last string
	db.QueryRow(`SELECT last_active_at FROM account_activity WHERE user_id = ?`, u.ID).Scan(&last)
	if last < before {
		t.Errorf("a sign-in left the activity at %s", last)
	}
	exec(t, db, `UPDATE account_activity SET last_active_at = '2020-01-01T00:00:00Z' WHERE user_id = ?`, u.ID)
	exec(t, db, `INSERT INTO access_tokens (user_id, name, token_hash, hint, scope, created_at, expires_at) VALUES (?, 'n', 'x', 'h', 'read', 't', '2099-01-01T00:00:00Z')`, u.ID)
	exec(t, db, `UPDATE access_tokens SET last_used_at = '2026-05-05T00:00:00Z' WHERE user_id = ?`, u.ID)
	db.QueryRow(`SELECT last_active_at FROM account_activity WHERE user_id = ?`, u.ID).Scan(&last)
	if last != "2026-05-05T00:00:00Z" {
		t.Errorf("a token's use left the activity at %s", last)
	}
	// Never backwards.
	exec(t, db, `UPDATE access_tokens SET last_used_at = '2021-01-01T00:00:00Z' WHERE user_id = ?`, u.ID)
	db.QueryRow(`SELECT last_active_at FROM account_activity WHERE user_id = ?`, u.ID).Scan(&last)
	if last != "2026-05-05T00:00:00Z" {
		t.Errorf("an older stamp moved the activity back to %s", last)
	}
}

// With a disable step: warned at 11, disabled at 12 (sessions end, a notice
// names the deletion date), deleted at 13. An administrator who re-enables
// the account restarts its clock.
func TestWarnDisableDeleteAndReenable(t *testing.T) {
	w := newWorld(t, Policy{WarnMonths: 11, DisableMonths: 12, DeleteMonths: 13, ExemptTokenHolders: true})
	carol := w.user("carol", false, "carol@example.org")
	dan := w.user("dan", false, "dan@example.org")
	w.at(11, 0)
	if len(w.mail.sent) != 2 || w.mail.sent[0].d.DisableOn == nil || !w.mail.sent[0].d.DisableOn.Equal(t0.AddDate(0, 12, 0)) {
		t.Fatalf("warnings %+v", w.mail.sent)
	}
	if res := w.at(12, 0); res.Disabled != 2 {
		t.Fatalf("at 12 months: %+v", res)
	}
	if !w.disabled(carol) || w.audited("inactive_disabled", carol) != 1 {
		t.Fatal("carol is not disabled, or not audited")
	}
	var sessions int
	w.db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE user_id = ?`, carol).Scan(&sessions)
	if sessions != 0 {
		t.Error("a disabled account kept its sessions")
	}
	notice := w.mail.sent[len(w.mail.sent)-1]
	if notice.kind != mail.KindInactiveDisabled || notice.d.DeleteOn == nil || !notice.d.DeleteOn.Equal(t0.AddDate(0, 13, 0)) {
		t.Errorf("notice %+v", notice)
	}
	// An administrator re-enables dan: his clock starts again.
	if err := w.users.SetDisabled(context.Background(), w.admin, dan, false); err != nil {
		t.Fatal(err)
	}
	if res := w.at(13, 0); res.Deleted != 1 || w.exists(carol) || !w.exists(dan) || w.disabled(dan) {
		t.Fatalf("at 13 months: %+v carol %v dan %v", res, w.exists(carol), w.exists(dan))
	}
}

// An administrator is never warned, disabled or deleted, even the only one
// and even when disabled; a group admin, a marked account, an exempt
// group's member and a token holder neither.
func TestExemptions(t *testing.T) {
	w := newWorld(t, Suggested())
	ctx := context.Background()
	other := w.user("other-admin", true, "o@example.org")
	exec(t, w.db, `UPDATE users SET disabled_at = 't' WHERE id = ?`, other)
	ga := w.user("teacher", false, "t@example.org")
	member := w.user("pupil", false, "p@example.org")
	marked := w.user("marked", false, "m@example.org")
	holder := w.user("holder", false, "h@example.org")
	exec(t, w.db, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (5, 'C', 'c', 't', 't'), (6, 'D', 'd', 't', 't')`)
	exec(t, w.db, `INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at) VALUES (5, ?, 'group_admin', 'active', 1, 't', 't'), (6, ?, 'member', 'active', 2, 't', 't')`, ga, member)
	exec(t, w.db, `INSERT INTO access_tokens (user_id, name, token_hash, hint, scope, created_at, expires_at) VALUES (?, 'n', 'x', 'h', 'read', 't', '2099-01-01T00:00:00Z')`, holder)
	p := Suggested()
	p.Enabled, p.ExemptGroups = true, []int64{6}
	if _, err := Save(ctx, w.db, w.admin, p, t0); err != nil {
		t.Fatal(err)
	}
	if err := SetExempt(ctx, w.db, w.admin, marked, true, t0); err != nil {
		t.Fatal(err)
	}
	for _, m := range []int{11, 12, 24, 60} {
		w.at(m, 0)
	}
	for _, id := range []int64{w.admin, other, ga, member, marked, holder} {
		if !w.exists(id) {
			t.Errorf("user %d was deleted", id)
		}
	}
	if len(w.mail.sent) != 0 || w.disabled(w.admin) || w.disabled(ga) {
		t.Errorf("exempt accounts were touched: %d mails", len(w.mail.sent))
	}
	if w.audited("inactivity_exempt_set", marked) != 1 {
		t.Error("the exemption is not audited")
	}
	// Removing the exemption starts the account's clock again.
	if err := SetExempt(ctx, w.db, w.admin, marked, false, t0.AddDate(0, 60, 0)); err != nil {
		t.Fatal(err)
	}
	if res := w.at(70, 0); res.Warned != 0 {
		t.Errorf("warned before 11 months after the exemption ended: %+v", res)
	}
	if res := w.at(71, 0); res.Warned != 1 {
		t.Errorf("not warned 11 months after the exemption ended: %+v", res)
	}
}

// An account without a verified address is never warned and never deleted:
// it is disabled at the first action point (not sooner after switching on
// than a warning's notice).
func TestUnwarnableIsDisabledNeverDeleted(t *testing.T) {
	w := newWorld(t, Suggested())
	eve := w.user("eve", false, "")
	frank := w.user("frank", false, "frank@example.org")
	exec(t, w.db, `UPDATE users SET email_verified_at = NULL WHERE id = ?`, frank)
	if res := w.at(11, 0); res != (Result{}) {
		t.Fatalf("at 11 months: %+v", res)
	}
	if res := w.at(12, 0); res.Disabled != 2 {
		t.Fatalf("at 12 months: %+v", res)
	}
	w.at(36, 0)
	if !w.exists(eve) || !w.exists(frank) || !w.disabled(eve) || len(w.mail.sent) != 0 {
		t.Errorf("eve %v/%v frank %v, %d mails", w.exists(eve), w.disabled(eve), w.exists(frank), len(w.mail.sent))
	}
}

// Switching the policy on late never acts at once on an account that cannot
// be warned.
func TestSwitchingOnLateKeepsTheNotice(t *testing.T) {
	w := newWorld(t, Suggested())
	gina := w.user("gina", false, "")
	ctx := context.Background()
	off := Suggested()
	if _, err := Save(ctx, w.db, w.admin, off, t0); err != nil {
		t.Fatal(err)
	}
	on := Suggested()
	on.Enabled = true
	if _, err := Save(ctx, w.db, w.admin, on, t0.AddDate(0, 30, 0)); err != nil {
		t.Fatal(err)
	}
	if res := w.at(30, 1); res.Disabled != 0 {
		t.Fatalf("disabled at once: %+v", res)
	}
	if res := w.at(31, 0); res.Disabled != 1 || !w.disabled(gina) {
		t.Fatalf("one notice period later: %+v", res)
	}
}

// A failed or capped warning is not a warning: nothing follows until one
// was sent. An account an administrator disabled is left alone.
func TestNoActionWithoutAWarning(t *testing.T) {
	w := newWorld(t, Suggested())
	hal := w.user("hal", false, "hal@example.org")
	ivy := w.user("ivy", false, "ivy@example.org")
	if err := w.users.SetDisabled(context.Background(), w.admin, ivy, true); err != nil {
		t.Fatal(err)
	}
	w.mail.err = mail.ErrCapped
	w.at(11, 0)
	w.at(12, 0)
	w.at(20, 0)
	if !w.exists(hal) || w.audited("inactive_warned", hal) != 0 {
		t.Fatal("hal was acted on without a warning")
	}
	w.mail.err = nil
	if res := w.at(20, 1); res.Warned != 1 {
		t.Fatalf("the warning after the cap: %+v", res)
	}
	// The full notice from the late warning.
	if res := w.at(21, 0); res.Deleted != 0 {
		t.Fatalf("deleted before the named date: %+v", res)
	}
	if res := w.at(21, 1); res.Deleted != 1 {
		t.Fatalf("on the named date: %+v", res)
	}
	if !w.exists(ivy) || w.audited("inactive_warned", ivy) != 0 {
		t.Error("the administrator's disabled account was touched")
	}
}

// Off: nothing happens. Paused (maintenance): nothing happens. A run takes
// at most MaxActions.
func TestOffPausedAndBounded(t *testing.T) {
	w := newWorld(t, Suggested())
	for _, n := range []string{"a1", "a2", "a3"} {
		w.user(n, false, n+"@example.org")
	}
	w.r.Paused = func(context.Context) bool { return true }
	if res := w.at(11, 0); res != (Result{}) {
		t.Fatalf("paused: %+v", res)
	}
	w.r.Paused = nil
	w.r.MaxActions = 2
	if res := w.at(11, 0); res.Warned != 2 {
		t.Fatalf("bounded: %+v", res)
	}
	if _, err := Save(context.Background(), w.db, w.admin, Suggested(), t0); err != nil {
		t.Fatal(err)
	}
	if res := w.at(13, 0); res != (Result{}) {
		t.Fatalf("off: %+v", res)
	}
}

// The deletion re-checks inside its transaction: an account that signed in
// after the run planned it is not deleted.
func TestDeletionRechecksInsideTheTransaction(t *testing.T) {
	w := newWorld(t, Suggested())
	jo := w.user("jo", false, "jo@example.org")
	w.at(11, 0)
	w.now = t0.AddDate(0, 12, 0)
	list, err := accounts(context.Background(), w.db, w.now, true, jo)
	if err != nil || len(list) != 1 {
		t.Fatal(err)
	}
	p, _ := Load(context.Background(), w.db)
	w.signIn(jo, t0.AddDate(0, 11, 20))
	if err := w.r.delete(context.Background(), p, list[0], w.now, true); !errors.Is(err, errNotDue) {
		t.Fatalf("err = %v", err)
	}
	if !w.exists(jo) {
		t.Fatal("deleted although the account signed in")
	}
}

func TestSaveValidatesAndAudits(t *testing.T) {
	w := newWorld(t, Suggested())
	ctx := context.Background()
	bad := Suggested()
	bad.DeleteMonths = 5
	if _, err := Save(ctx, w.db, w.admin, bad, t0); err == nil {
		t.Error("an invalid policy was saved")
	}
	unknown := Suggested()
	unknown.ExemptGroups = []int64{99}
	if _, err := Save(ctx, w.db, w.admin, unknown, t0); !errors.Is(err, ErrUnknownGroup) {
		t.Errorf("unknown group: %v", err)
	}
	var n int
	w.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'inactivity_policy_changed'`).Scan(&n)
	if n != 1 {
		t.Errorf("%d policy audit rows, want 1 (the world's)", n)
	}
	p, _ := Load(ctx, w.db)
	if !p.Enabled || p.EnabledAt == nil || !p.EnabledAt.Equal(t0) {
		t.Errorf("stored %+v", p)
	}
}

// The dry run changes nothing and lists who would be warned, disabled or
// deleted and when; exempt accounts with their reason.
func TestPreview(t *testing.T) {
	w := newWorld(t, Suggested())
	ctx := context.Background()
	if _, err := Save(ctx, w.db, w.admin, Suggested(), t0); err != nil { // off
		t.Fatal(err)
	}
	kim := w.user("kim", false, "kim@example.org")
	w.user("lee", false, "")
	w.signIn(kim, t0.AddDate(0, 6, 0))
	draft := Suggested()
	pv, err := PreviewOf(ctx, w.db, draft, true, t0.AddDate(0, 12, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(pv.Accounts) != 2 || pv.Accounts[0].Username != "lee" || pv.Accounts[0].Next != StepDisable || pv.Accounts[0].Due || pv.Accounts[0].Warnable {
		t.Fatalf("accounts %+v", pv.Accounts)
	}
	if pv.Accounts[1].Username != "kim" || pv.Accounts[1].Next != StepWarn || *pv.Accounts[1].At != "2026-06-10T00:00:00Z" {
		t.Errorf("kim %+v", pv.Accounts[1])
	}
	if len(pv.Exempt) != 1 || pv.Exempt[0].Reason != ReasonAdmin || pv.Counts.Exempt != 1 || pv.Counts.Later != 2 || pv.Counts.WarnNow != 0 {
		t.Errorf("exempt %+v counts %+v", pv.Exempt, pv.Counts)
	}
	var marks int
	w.db.QueryRow(`SELECT COUNT(*) FROM inactivity_marks`).Scan(&marks)
	if marks != 0 || len(w.mail.sent) != 0 {
		t.Error("the dry run changed something")
	}
}
