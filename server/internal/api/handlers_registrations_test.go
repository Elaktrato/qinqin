package api_test

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/auth"
)

// The registration approval queue (#321, docs/contracts/auth/registrations.json).

func waitingCount(t *testing.T, e *mailEnv) int {
	t.Helper()
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM registration_requests`).Scan(&n)
	return n
}

func pendingLogin(t *testing.T, url, username, password string) (int, string, string) {
	t.Helper()
	resp := doJSON(t, "POST", url, "/api/auth/login", "", map[string]any{"username": username, "password": password})
	var body struct {
		Error string `json:"error"`
		Token string `json:"token"`
	}
	decodeJSON(t, resp, &body)
	return resp.StatusCode, body.Error, body.Token
}

func TestApprovalModeEndToEnd(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	ctx := context.Background()
	if _, err := e.db.Exec(`UPDATE users SET email = 'owner@example.org', email_norm = 'owner@example.org', email_verified_at = 't' WHERE username = 'owner'`); err != nil {
		t.Fatal(err)
	}
	setAuthSetting(t, e.db, "registration", "approval")
	setAuthSetting(t, e.db, "email_policy", "optional")

	// A sign-up answers 202 pending and makes no account.
	status, raw := regRaw(t, e.ts, "", map[string]any{"username": "newbie", "password": "Long-enough-pw1", "email": "newbie@example.org"})
	if status != 202 || strings.TrimSpace(string(raw)) != `{"status":"pending"}` {
		t.Fatalf("sign-up = %d %s, want 202 {\"status\":\"pending\"}", status, raw)
	}
	var users int
	e.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username = 'newbie'`).Scan(&users)
	if users != 0 || waitingCount(t, e) != 1 {
		t.Fatalf("users %d, waiting %d after a sign-up", users, waitingCount(t, e))
	}
	// The administrators are told, naming nobody; a second sign-up within the
	// hour sends no second mail.
	mails := e.waitMails(t, 1)
	if mails[0].To != "owner@example.org" || mails[0].Subject != "A sign-up is waiting on qinqin" || strings.Contains(mails[0].Body, "newbie") {
		t.Errorf("admin notice = %+v", mails[0])
	}
	if st, _ := regRaw(t, e.ts, "", map[string]any{"username": "second", "password": "Long-enough-pw1"}); st != 202 {
		t.Fatalf("second sign-up = %d", st)
	}
	e.noMoreMails(t, 1)

	// Waiting: the right password is told so without a session; a wrong one is a bad credential.
	if st, code, tok := pendingLogin(t, e.ts.URL, "newbie", "Long-enough-pw1"); st != 403 || code != "account_pending" || tok != "" {
		t.Errorf("sign-in while waiting = %d %s token %q", st, code, tok)
	}
	if st, code, _ := pendingLogin(t, e.ts.URL, "newbie", "Wrong-password-1"); st != 401 || code != "bad_credentials" {
		t.Errorf("wrong password while waiting = %d %s", st, code)
	}
	// The name is taken while it waits.
	if st, code := regCode(t, e.ts, "", map[string]any{"username": "NewBie", "password": "Long-enough-pw1"}); st != 409 || code != "username_taken" {
		t.Errorf("same name again = %d %s", st, code)
	}
	// The honeypot: the same answer, nothing stored.
	if st, raw := regRaw(t, e.ts, "", map[string]any{"username": "botty", "password": "Long-enough-pw1", "website": "http://spam.example"}); st != 202 || !strings.Contains(string(raw), "pending") {
		t.Errorf("honeypot = %d %s", st, raw)
	}
	if waitingCount(t, e) != 2 {
		t.Errorf("waiting %d after the honeypot, want 2", waitingCount(t, e))
	}

	var list struct {
		Requests []auth.RegistrationRequest `json:"requests"`
		Max      int                        `json:"max"`
	}
	resp := doJSON(t, "GET", e.ts.URL, "/api/admin/registrations", e.owner, nil)
	decodeJSON(t, resp, &list)
	if resp.StatusCode != 200 || len(list.Requests) != 2 || list.Max != auth.MaxWaitingRegistrations || list.Requests[0].Username != "newbie" {
		t.Fatalf("list = %d %+v", resp.StatusCode, list)
	}
	newbie, second := list.Requests[0].ID, list.Requests[1].ID

	// Refusals.
	long := strings.Repeat("x", auth.MaxDecisionMessageRunes+1)
	for _, c := range []struct {
		path   string
		body   map[string]any
		status int
		code   string
	}{
		{"/api/admin/registrations/999/approve", map[string]any{}, 404, "not_found"},
		{"/api/admin/registrations/abc/deny", map[string]any{}, 404, "not_found"},
		{"/api/admin/registrations/" + itoa64(newbie) + "/approve", map[string]any{"message": long}, 422, "invalid_message"},
		{"/api/admin/registrations/" + itoa64(newbie) + "/deny", map[string]any{"message": "bell\a"}, 422, "invalid_message"},
		{"/api/admin/registrations/" + itoa64(newbie) + "/approve", map[string]any{"groupIds": []int{77}}, 404, "not_found"},
	} {
		r := doJSON(t, "POST", e.ts.URL, c.path, e.owner, c.body)
		var b errBody
		decodeJSON(t, r, &b)
		if r.StatusCode != c.status || b.Error != c.code {
			t.Errorf("%s %v = %d %s, want %d %s", c.path, c.body, r.StatusCode, b.Error, c.status, c.code)
		}
	}

	// Approve with a message: the account exists, signs in, and gets the mail.
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/registrations/"+itoa64(newbie)+"/approve", e.owner, map[string]any{"message": "Welcome!\r\nSee you."})
	var approved struct {
		User     struct{ Username string } `json:"user"`
		Notified bool                      `json:"notified"`
	}
	decodeJSON(t, r, &approved)
	if r.StatusCode != 201 || approved.User.Username != "newbie" || !approved.Notified {
		t.Fatalf("approve = %d %+v", r.StatusCode, approved)
	}
	mails = e.waitMails(t, 2)
	if mails[1].To != "newbie@example.org" || mails[1].Subject != "Your qinqin account was approved" || !strings.Contains(strings.ReplaceAll(mails[1].Body, "\r\n", "\n"), "Welcome!\nSee you.") {
		t.Errorf("approval mail = %+v", mails[1])
	}
	if st, _, tok := pendingLogin(t, e.ts.URL, "newbie", "Long-enough-pw1"); st != 200 || tok == "" {
		t.Errorf("sign-in after approval = %d", st)
	}

	// Deny without an address: deleted, nobody mailed.
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/registrations/"+itoa64(second)+"/deny", e.owner, map[string]any{"message": "No."})
	var denied struct {
		Notified bool `json:"notified"`
	}
	decodeJSON(t, r, &denied)
	if r.StatusCode != 200 || denied.Notified {
		t.Errorf("deny = %d %+v", r.StatusCode, denied)
	}
	e.noMoreMails(t, 2)
	if waitingCount(t, e) != 0 {
		t.Error("the queue is not empty")
	}
	// The audit log: an approval naming the account, a denial naming nobody,
	// never the message.
	rows, _ := e.db.QueryContext(ctx, `SELECT action, target_name, detail FROM auth_audit WHERE action LIKE 'registration_%' ORDER BY id`)
	defer rows.Close()
	var got []string
	for rows.Next() {
		var a, n, d string
		rows.Scan(&a, &n, &d)
		got = append(got, a+" "+n+" "+d)
	}
	want := []string{`registration_approved newbie {"count":0,"notified":true}`, `registration_denied  {"notified":false}`}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("audit = %q, want %q", got, want)
	}
}

func itoa64(n int64) string { return strconv.FormatInt(n, 10) }

// The sign-up throttles count only sign-ups that would be queued.
func TestSignUpThrottles(t *testing.T) {
	p := api.DefaultAuthPolicy()
	p.Client.Burst = 5000
	ts, sqlDB := newPolicyServer(t, api.WithAuthPolicy(p))
	registerUser(t, ts.URL, "owner", "")
	setAuthSetting(t, sqlDB, "registration", "approval")
	for i, name := range []string{"one1", "two2", "three3"} {
		if st, _ := regRaw(t, ts, "", map[string]any{"username": name, "password": "Long-enough-pw1"}); st != 202 {
			t.Fatalf("sign-up %d = %d", i, st)
		}
	}
	if st, code := regCode(t, ts, "", map[string]any{"username": "four4", "password": "Long-enough-pw1"}); st != 429 || code != "rate_limited" {
		t.Errorf("fourth sign-up = %d %s, want 429 rate_limited", st, code)
	}
}

func TestSignUpQueueFull(t *testing.T) {
	ts, sqlDB := newLooseServer(t)
	registerUser(t, ts.URL, "owner", "")
	setAuthSetting(t, sqlDB, "registration", "approval")
	for i := range auth.MaxWaitingRegistrations {
		name := "w" + itoa64(int64(i))
		if _, err := sqlDB.Exec(`INSERT INTO registration_requests (username, username_key, hash, created_at, expires_at)
			VALUES (?, ?, 'h', '2026-01-01T00:00:00Z', '2999-01-01T00:00:00Z')`, name, name); err != nil {
			t.Fatal(err)
		}
	}
	if st, code := regCode(t, ts, "", map[string]any{"username": "onemore", "password": "Long-enough-pw1"}); st != 503 || code != "queue_full" {
		t.Errorf("over the cap = %d %s, want 503 queue_full", st, code)
	}
}

// In approval mode a server admin's invite makes the account at once; a
// group admin's invite is spent and the person waits, with the group.
func TestApprovalModeInvites(t *testing.T) {
	ts, sqlDB := newLooseServer(t)
	ctx := context.Background()
	registerUser(t, ts.URL, "owner", "")
	var owner int64
	sqlDB.QueryRow(`SELECT id FROM users WHERE username = 'owner'`).Scan(&owner)
	teacher, _ := auth.CreateUser(ctx, sqlDB, "teacher", "Secret-pass-1-teacher", false)
	res, _ := sqlDB.Exec(`INSERT INTO user_groups (name, name_norm, allow_new_accounts, created_at, updated_at) VALUES ('Class', 'class', 1, 't', 't')`)
	gid, _ := res.LastInsertId()
	if err := auth.ActivateMembership(ctx, sqlDB, gid, teacher.ID, auth.RoleGroupAdmin); err != nil {
		t.Fatal(err)
	}
	days := 7
	_, plain, _ := auth.CreateInviteFor(ctx, sqlDB, owner, auth.InviteRequest{MaxUses: 5, ExpiresInDays: &days})
	_, byTeacher, _ := auth.CreateInviteFor(ctx, sqlDB, teacher.ID, auth.InviteRequest{MaxUses: 5, ExpiresInDays: &days, GroupID: &gid})
	setAuthSetting(t, sqlDB, "registration", "approval")
	if st, _ := regRaw(t, ts, "", map[string]any{"username": "vouched", "password": "Long-enough-pw1", "invite": plain}); st != 201 {
		t.Errorf("server admin's invite = %d, want 201", st)
	}
	if st, _ := regRaw(t, ts, "", map[string]any{"username": "pupil", "password": "Long-enough-pw1", "invite": byTeacher}); st != 202 {
		t.Errorf("group admin's invite = %d, want 202", st)
	}
	if st, code := regCode(t, ts, "", map[string]any{"username": "pupil2", "password": "Long-enough-pw1", "invite": "nonsense"}); st != 403 || code != "invite_invalid" {
		t.Errorf("bad invite = %d %s", st, code)
	}
	var uses, group int64
	sqlDB.QueryRow(`SELECT uses FROM invites WHERE group_id = ?`, gid).Scan(&uses)
	sqlDB.QueryRow(`SELECT group_id FROM registration_requests WHERE username = 'pupil'`).Scan(&group)
	if uses != 1 || group != gid {
		t.Errorf("group admin's invite: uses %d, request group %d", uses, group)
	}
}

// The approval mode ranks between invite and open: moving up to it asks for
// the administrator's password; /api/auth/options shows it.
func TestApprovalModeSettings(t *testing.T) {
	ts, sqlDB := newLooseServer(t)
	owner := registerUser(t, ts.URL, "owner", "")
	setAuthSetting(t, sqlDB, "registration", "invite")
	r := doJSON(t, "PATCH", ts.URL, "/api/admin/settings/auth", owner, map[string]any{"registration": "approval"})
	if r.StatusCode != 422 {
		t.Errorf("invite → approval without the password = %d, want 422", r.StatusCode)
	}
	r = doJSON(t, "PATCH", ts.URL, "/api/admin/settings/auth", owner, map[string]any{"registration": "approval", "currentPassword": "Secret-pass-1-owner"})
	if r.StatusCode != 200 {
		t.Fatalf("invite → approval = %d", r.StatusCode)
	}
	r = doJSON(t, "PATCH", ts.URL, "/api/admin/settings/auth", owner, map[string]any{"registration": "invite"})
	if r.StatusCode != 200 {
		t.Errorf("approval → invite = %d, want 200 without the password", r.StatusCode)
	}
	setAuthSetting(t, sqlDB, "registration", "approval")
	var opts struct {
		Registration string `json:"registration"`
	}
	decodeJSON(t, doJSON(t, "GET", ts.URL, "/api/auth/options", "", nil), &opts)
	if opts.Registration != "approval" {
		t.Errorf("options registration = %q", opts.Registration)
	}
	if r := doJSON(t, "GET", ts.URL, "/api/admin/registrations", "", nil); r.StatusCode != http.StatusForbidden {
		t.Errorf("anonymous queue list = %d", r.StatusCode)
	}
}

// An approved sign-up is an active member of the groups the administrator
// picked, so #319's permissions of those groups apply to it at once.
func TestApprovedSignUpGetsItsGroupsPermissions(t *testing.T) {
	ts, sqlDB := newLooseServer(t)
	owner := registerUser(t, ts.URL, "owner", "")
	res, _ := sqlDB.Exec(`INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES ('Class', 'class', 't', 't')`)
	gid, _ := res.LastInsertId()
	if r := doJSON(t, "PUT", ts.URL, "/api/admin/groups/"+itoa64(gid)+"/permissions", owner,
		map[string]any{"values": map[string]string{"uploadTexts": "deny"}}); r.StatusCode != 200 {
		t.Fatalf("deny uploadTexts for the group = %d", r.StatusCode)
	}
	setAuthSetting(t, sqlDB, "registration", "approval")
	if st, _ := regRaw(t, ts, "", map[string]any{"username": "pupil", "password": "Secret-pass-1-pupil"}); st != 202 {
		t.Fatalf("sign-up = %d", st)
	}
	var id int64
	sqlDB.QueryRow(`SELECT id FROM registration_requests WHERE username = 'pupil'`).Scan(&id)
	if r := doJSON(t, "POST", ts.URL, "/api/admin/registrations/"+itoa64(id)+"/approve", owner, map[string]any{"groupIds": []int64{gid}}); r.StatusCode != 201 {
		t.Fatalf("approve = %d", r.StatusCode)
	}
	var mine struct {
		Permissions map[string]struct {
			Allowed bool   `json:"allowed"`
			Reason  string `json:"reason"`
		} `json:"permissions"`
	}
	decodeJSON(t, doJSON(t, "GET", ts.URL, "/api/account/permissions", login(t, ts.URL, "pupil"), nil), &mine)
	if p := mine.Permissions["uploadTexts"]; p.Allowed || p.Reason != "denied" {
		t.Errorf("the approved account's uploadTexts = %+v, want denied by its group", p)
	}
}
