package auth_test

import (
	"context"
	"errors"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// Admit decides who may sign up in every registration mode, with and
// without an invite, for an administrator and for anyone else.
func TestAdmitByModeAndInvite(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)

	// No user yet: closed whatever the mode, except for an administrator.
	for _, mode := range []string{"closed", "open", "invite", "approval"} {
		if _, err := sqlDB.Exec(`UPDATE auth_settings SET registration = ?`, mode); err != nil {
			t.Fatal(err)
		}
		if _, err := auth.Admit(ctx, sqlDB, false, ""); !errors.Is(err, auth.ErrRegistrationClosed) {
			t.Errorf("empty instance, %s: %v, want ErrRegistrationClosed", mode, err)
		}
		if _, err := auth.Admit(ctx, sqlDB, true, ""); err != nil {
			t.Errorf("empty instance, %s, by an administrator: %v", mode, err)
		}
	}

	admin, err := auth.CreateUser(ctx, sqlDB, "alice", "secret-pass-1", true)
	if err != nil {
		t.Fatal(err)
	}
	teacher, err := auth.CreateUser(ctx, sqlDB, "teacher", "secret-pass-1", false)
	if err != nil {
		t.Fatal(err)
	}
	res, err := sqlDB.Exec(`INSERT INTO user_groups (name, name_norm, allow_new_accounts, created_at, updated_at) VALUES ('Class', 'class', 1, 't', 't')`)
	if err != nil {
		t.Fatal(err)
	}
	gid, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.ActivateMembership(ctx, sqlDB, gid, teacher.ID, auth.RoleGroupAdmin); err != nil {
		t.Fatal(err)
	}
	days := 7
	invite := func(by int64) string {
		_, tok, err := auth.CreateInviteFor(ctx, sqlDB, by, auth.InviteRequest{MaxUses: 5, ExpiresInDays: &days, GroupID: &gid})
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	byAdmin, byTeacher := invite(admin.ID), invite(teacher.ID)

	type want struct {
		err           error
		invite, queue bool
	}
	for _, c := range []struct {
		mode    string
		byAdmin bool
		invite  string
		want    want
	}{
		{"open", false, "", want{}},
		{"open", false, byAdmin, want{invite: true}},
		{"open", false, "nope", want{err: auth.ErrInviteInvalid}},
		{"invite", false, "", want{err: auth.ErrInviteInvalid}},
		{"invite", false, byTeacher, want{invite: true}},
		{"invite", false, "nope", want{err: auth.ErrInviteInvalid}},
		{"closed", false, "", want{err: auth.ErrRegistrationClosed}},
		{"closed", false, byAdmin, want{err: auth.ErrRegistrationClosed}},
		{"closed", true, "", want{}},
		{"approval", false, "", want{queue: true}},
		{"approval", false, byTeacher, want{invite: true, queue: true}},
		{"approval", false, byAdmin, want{invite: true}},
		{"approval", false, "nope", want{err: auth.ErrInviteInvalid}},
		{"approval", true, byTeacher, want{}},
	} {
		mode := c.mode
		if _, err := auth.UpdateSettings(ctx, sqlDB, admin.ID, auth.SettingsPatch{Registration: &mode}); err != nil {
			t.Fatal(err)
		}
		a, err := auth.Admit(ctx, sqlDB, c.byAdmin, c.invite)
		name := c.mode + " admin=" + map[bool]string{true: "yes", false: "no"}[c.byAdmin] + " invite=" + map[bool]string{true: "yes", false: "no"}[c.invite != ""]
		if c.want.err != nil {
			if !errors.Is(err, c.want.err) {
				t.Errorf("%s: %v, want %v", name, err, c.want.err)
			}
			continue
		}
		if err != nil || a.UseInvite != c.want.invite || a.Queue != c.want.queue || a.Settings.Registration != c.mode {
			t.Errorf("%s: %+v, %v; want invite %v, queue %v", name, a, err, c.want.invite, c.want.queue)
		}
	}
}
