package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

func pendingUser(name, password string) auth.NewUser {
	return auth.NewUser{Username: name, Hash: auth.Hash(password)}
}

func TestSettingsAcceptTheApprovalMode(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	admin, _ := auth.CreateUser(ctx, sqlDB, "alice", "secret-pass-1", true)
	mode := "approval"
	got, err := auth.UpdateSettings(ctx, sqlDB, admin.ID, auth.SettingsPatch{Registration: &mode})
	if err != nil || got.Registration != "approval" {
		t.Fatalf("approval mode = %+v (%v)", got, err)
	}
}

// A waiting sign-up is no account: it cannot sign in (the right password
// tells it is waiting, a wrong one is a bad credential), its name is taken
// for others, and approval turns it into an account with the same password.
func TestRegistrationRequestLifecycle(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	admin, _ := auth.CreateUser(ctx, sqlDB, "alice", "secret-pass-1", true)
	email, norm := "New@Example.org", "new@example.org"
	nu := pendingUser("newbie", "waiting-pass-1")
	nu.Email, nu.EmailNorm = &email, &norm
	if err := auth.SubmitRegistration(ctx, sqlDB, nu, "de", ""); err != nil {
		t.Fatal(err)
	}
	var users int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = 'newbie'`).Scan(&users)
	if users != 0 {
		t.Fatal("a waiting sign-up made an account")
	}
	if _, err := auth.Login(ctx, sqlDB, "newbie", "waiting-pass-1"); !errors.Is(err, auth.ErrAccountPending) {
		t.Errorf("right password while waiting = %v, want ErrAccountPending", err)
	}
	if _, err := auth.Login(ctx, sqlDB, "newbie", "wrong-pass-123"); !errors.Is(err, auth.ErrBadCredentials) {
		t.Errorf("wrong password while waiting = %v, want ErrBadCredentials", err)
	}
	var sessions int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&sessions)
	if sessions != 0 {
		t.Errorf("%d sessions after waiting sign-ins", sessions)
	}
	if err := auth.CheckNewUsername(ctx, sqlDB, "NEWBIE"); !errors.Is(err, auth.ErrUsernameTaken) {
		t.Errorf("a waiting name for others = %v, want ErrUsernameTaken", err)
	}
	if err := auth.SubmitRegistration(ctx, sqlDB, pendingUser("Newbie", "other-pass-123"), "", ""); !errors.Is(err, auth.ErrUsernameTaken) {
		t.Errorf("a second request for the name = %v, want ErrUsernameTaken", err)
	}
	list, err := auth.ListRegistrations(ctx, sqlDB)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v (%v)", list, err)
	}
	r := list[0]
	if r.Username != "newbie" || r.Email == nil || *r.Email != email || r.Group != nil || r.ExpiresAt <= r.CreatedAt {
		t.Errorf("request = %+v", r)
	}
	u, dec, err := auth.ApproveRegistration(ctx, sqlDB, admin.ID, r.ID, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if u.Username != "newbie" || u.EmailVerified || u.Email == nil || *u.Email != email {
		t.Errorf("approved user = %+v", u)
	}
	if !dec.Notified || dec.Email == nil || *dec.Email != email || dec.Language != "de" {
		t.Errorf("decision = %+v", dec)
	}
	if _, err := auth.Login(ctx, sqlDB, "newbie", "waiting-pass-1"); err != nil {
		t.Errorf("sign-in after approval: %v", err)
	}
	if list, _ := auth.ListRegistrations(ctx, sqlDB); len(list) != 0 {
		t.Errorf("queue after approval = %v", list)
	}
	if _, _, err := auth.ApproveRegistration(ctx, sqlDB, admin.ID, r.ID, nil, true); !errors.Is(err, auth.ErrRequestNotFound) {
		t.Errorf("approving twice = %v", err)
	}
	var action string
	var target int64
	sqlDB.QueryRow(`SELECT action, target_id FROM auth_audit WHERE action LIKE 'registration_%'`).Scan(&action, &target)
	if action != "registration_approved" || target != u.ID {
		t.Errorf("audit = %s %d", action, target)
	}
}

func TestRegistrationApprovalIntoGroups(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	admin, _ := auth.CreateUser(ctx, sqlDB, "alice", "secret-pass-1", true)
	res, err := sqlDB.Exec(`INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES ('Class', 'class', 't', 't')`)
	if err != nil {
		t.Fatal(err)
	}
	gid, _ := res.LastInsertId()
	if err := auth.SubmitRegistration(ctx, sqlDB, pendingUser("pupil", "waiting-pass-1"), "", ""); err != nil {
		t.Fatal(err)
	}
	list, _ := auth.ListRegistrations(ctx, sqlDB)
	if _, _, err := auth.ApproveRegistration(ctx, sqlDB, admin.ID, list[0].ID, []int64{gid + 99}, false); !errors.Is(err, auth.ErrGroupNotFound) {
		t.Fatalf("approve into an unknown group = %v", err)
	}
	u, dec, err := auth.ApproveRegistration(ctx, sqlDB, admin.ID, list[0].ID, []int64{gid, gid}, true)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Notified {
		t.Error("notified without an address")
	}
	var status, role string
	sqlDB.QueryRow(`SELECT status, role FROM group_members WHERE group_id = ? AND user_id = ?`, gid, u.ID).Scan(&status, &role)
	if status != "active" || role != "member" {
		t.Errorf("membership = %s %s", status, role)
	}
}

func TestRegistrationDenyAndExpiry(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	admin, _ := auth.CreateUser(ctx, sqlDB, "alice", "secret-pass-1", true)
	email, norm := "x@example.org", "x@example.org"
	nu := pendingUser("spammer", "waiting-pass-1")
	nu.Email, nu.EmailNorm = &email, &norm
	if err := auth.SubmitRegistration(ctx, sqlDB, nu, "", ""); err != nil {
		t.Fatal(err)
	}
	list, _ := auth.ListRegistrations(ctx, sqlDB)
	dec, err := auth.DenyRegistration(ctx, sqlDB, admin.ID, list[0].ID, false)
	if err != nil || dec.Notified || dec.Email == nil {
		t.Fatalf("deny = %+v (%v)", dec, err)
	}
	if _, err := auth.Login(ctx, sqlDB, "spammer", "waiting-pass-1"); !errors.Is(err, auth.ErrBadCredentials) {
		t.Errorf("sign-in after denial = %v", err)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM registration_requests`).Scan(&n)
	if n != 0 {
		t.Error("a denied request is kept")
	}
	var detail, targetName string
	sqlDB.QueryRow(`SELECT detail, target_name FROM auth_audit WHERE action = 'registration_denied'`).Scan(&detail, &targetName)
	if detail != `{"notified":false}` || targetName != "" {
		t.Errorf("denial audit = %s %q", detail, targetName)
	}

	// Expiry: 30 days, then the janitor deletes the request and the name is free.
	if err := auth.SubmitRegistration(ctx, sqlDB, pendingUser("slowpoke", "waiting-pass-1"), "", ""); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(auth.RegistrationLifetime + time.Hour)
	restore := auth.SetClockForTest(func() time.Time { return later })
	defer restore()
	if _, err := auth.Login(ctx, sqlDB, "slowpoke", "waiting-pass-1"); !errors.Is(err, auth.ErrBadCredentials) {
		t.Errorf("sign-in of an expired request = %v", err)
	}
	if list, _ := auth.ListRegistrations(ctx, sqlDB); len(list) != 0 {
		t.Errorf("an expired request is listed: %v", list)
	}
	if err := auth.CheckNewUsername(ctx, sqlDB, "slowpoke"); err != nil {
		t.Errorf("an expired request still holds its name: %v", err)
	}
	if _, _, err := auth.Prune(ctx, sqlDB, later); err != nil {
		t.Fatal(err)
	}
	sqlDB.QueryRow(`SELECT COUNT(*) FROM registration_requests`).Scan(&n)
	if n != 0 {
		t.Error("the janitor kept an expired request")
	}
	sqlDB.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'registration_expired'`).Scan(&detail)
	if detail != `{"count":1}` {
		t.Errorf("expiry audit = %s", detail)
	}
}

func TestRegistrationQueueIsCapped(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for i := range auth.MaxWaitingRegistrations {
		if _, err := sqlDB.Exec(`INSERT INTO registration_requests (username, username_key, hash, created_at, expires_at)
			VALUES (?, ?, 'h', '2026-01-01T00:00:00Z', '2999-01-01T00:00:00Z')`, "u"+itoa(i), "u"+itoa(i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := auth.SubmitRegistration(ctx, sqlDB, pendingUser("onemore", "waiting-pass-1"), "", ""); !errors.Is(err, auth.ErrQueueFull) {
		t.Errorf("over the cap = %v, want ErrQueueFull", err)
	}
}

// A group admin's invite is spent when the person joins the queue; the
// request carries the group.
func TestRegistrationWithAGroupAdminsInvite(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	admin, _ := auth.CreateUser(ctx, sqlDB, "alice", "secret-pass-1", true)
	teacher, _ := auth.CreateUser(ctx, sqlDB, "teacher", "secret-pass-1", false)
	res, _ := sqlDB.Exec(`INSERT INTO user_groups (name, name_norm, allow_new_accounts, created_at, updated_at) VALUES ('Class', 'class', 1, 't', 't')`)
	gid, _ := res.LastInsertId()
	if err := auth.ActivateMembership(ctx, sqlDB, gid, teacher.ID, auth.RoleGroupAdmin); err != nil {
		t.Fatal(err)
	}
	days := 7
	_, byTeacher, err := auth.CreateInviteFor(ctx, sqlDB, teacher.ID, auth.InviteRequest{MaxUses: 1, ExpiresInDays: &days, GroupID: &gid})
	if err != nil {
		t.Fatal(err)
	}
	_, byAdmin, err := auth.CreateInviteFor(ctx, sqlDB, admin.ID, auth.InviteRequest{MaxUses: 1, ExpiresInDays: &days, GroupID: &gid})
	if err != nil {
		t.Fatal(err)
	}
	if q, err := auth.InviteQueues(ctx, sqlDB, byTeacher); err != nil || !q {
		t.Errorf("a group admin's invite queues = %v (%v), want true", q, err)
	}
	if q, err := auth.InviteQueues(ctx, sqlDB, byAdmin); err != nil || q {
		t.Errorf("a server admin's invite queues = %v (%v), want false", q, err)
	}
	if err := auth.SubmitRegistration(ctx, sqlDB, pendingUser("pupil", "waiting-pass-1"), "", byTeacher); err != nil {
		t.Fatal(err)
	}
	if err := auth.SubmitRegistration(ctx, sqlDB, pendingUser("pupil2", "waiting-pass-1"), "", byTeacher); !errors.Is(err, auth.ErrInviteInvalid) {
		t.Errorf("a used-up invite = %v, want ErrInviteInvalid", err)
	}
	list, _ := auth.ListRegistrations(ctx, sqlDB)
	if len(list) != 1 || list[0].Group == nil || list[0].Group.ID != gid || list[0].Group.Name != "Class" {
		t.Fatalf("list = %+v", list)
	}
}

func itoa(i int) string {
	const digits = "0123456789"
	if i < 10 {
		return digits[i : i+1]
	}
	return itoa(i/10) + digits[i%10:i%10+1]
}

// Every invite expires within 90 days (#321, #325 finding 10).
func TestEveryInviteExpires(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	admin, _ := auth.CreateUser(ctx, sqlDB, "alice", "secret-pass-1", true)
	if _, _, err := auth.CreateInvite(ctx, sqlDB, admin.ID, 1, nil, ""); !errors.Is(err, auth.ErrInviteInput) {
		t.Errorf("an invite without an expiry = %v, want ErrInviteInput", err)
	}
	for _, days := range []int{0, 91} {
		if _, _, err := auth.CreateInvite(ctx, sqlDB, admin.ID, 1, &days, ""); !errors.Is(err, auth.ErrInviteInput) {
			t.Errorf("%d days = %v, want ErrInviteInput", days, err)
		}
	}
	days := 90
	if _, _, err := auth.CreateInvite(ctx, sqlDB, admin.ID, 1, &days, ""); err != nil {
		t.Errorf("90 days: %v", err)
	}
}

// #316's bulk actions reach accounts only: a waiting sign-up (with the
// group of a group admin's invite) is in no scope.
func TestBulkActionsSkipWaitingSignUps(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	admin, _ := auth.CreateUser(ctx, sqlDB, "alice", "Secret-pass-1!", true)
	res, _ := sqlDB.Exec(`INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES ('Class', 'class', 't', 't')`)
	gid, _ := res.LastInsertId()
	if err := auth.ActivateMembership(ctx, sqlDB, gid, admin.ID, auth.RoleMember); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO registration_requests (username, username_key, hash, group_id, created_at, expires_at)
		VALUES ('waiter', 'waiter', 'h', ?, 't', '2999-01-01T00:00:00Z')`, gid); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []auth.BulkScope{{All: true}, {GroupID: gid}} {
		ids, err := auth.ResolveBulkTargets(ctx, sqlDB, scope)
		if err != nil || len(ids) != 1 || ids[0] != admin.ID {
			t.Errorf("scope %+v = %v (%v), want only the account", scope, ids, err)
		}
	}
}
