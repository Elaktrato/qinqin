package auth_test

import (
	"context"
	"errors"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// A provider sign-up makes an account only in the open and invite modes
// (invite mode with an invite), when the provider allows it, and tells of a
// verified email an account has only where an account could be made.
func TestOIDCSignUpAdmitByModeAndProvider(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	su := auth.OIDCSignUp{AllowSignup: true, Subject: "sub", Email: "Taken@Example.org"}
	if _, err := auth.OIDCSignUpAdmit(ctx, sqlDB, su); !errors.Is(err, auth.ErrOIDCNotLinked) {
		t.Errorf("empty instance: %v, want ErrOIDCNotLinked", err)
	}
	admin, _ := auth.CreateUser(ctx, sqlDB, "alice", "secret-pass-1", true)
	if _, err := sqlDB.Exec(`UPDATE users SET email = 'taken@example.org', email_norm = 'taken@example.org', email_verified_at = 't' WHERE id = ?`, admin.ID); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		mode            string
		allow, verified bool
		invite          string
		want            error
	}{
		{"open", true, false, "", nil},
		{"open", false, false, "", auth.ErrOIDCNotLinked},
		{"open", true, true, "", auth.ErrOIDCAccountExists},
		{"invite", true, false, "", auth.ErrOIDCNotLinked},
		{"invite", true, false, "tok", nil},
		{"invite", true, true, "", auth.ErrOIDCNotLinked},
		{"closed", true, true, "tok", auth.ErrOIDCNotLinked},
		{"approval", true, true, "tok", auth.ErrOIDCNotLinked},
	} {
		mode := c.mode
		if _, err := auth.UpdateSettings(ctx, sqlDB, admin.ID, auth.SettingsPatch{Registration: &mode}); err != nil {
			t.Fatal(err)
		}
		su.AllowSignup, su.EmailVerified, su.Invite = c.allow, c.verified, c.invite
		set, err := auth.OIDCSignUpAdmit(ctx, sqlDB, su)
		if !errors.Is(err, c.want) || (err == nil && set.Registration != c.mode) {
			t.Errorf("%+v: %v, want %v", c, err, c.want)
		}
	}
}

func TestOIDCUsernames(t *testing.T) {
	for _, c := range []struct{ preferred, email, want string }{
		{"Alice.B", "x@example.org", "alice.b"},
		{"-a-", "bob.smith@example.org", "bob.smith"},
		{"", "", "user"},
		{"王小明", "", "王小明"},
	} {
		got := auth.OIDCUsernames(c.preferred, c.email)
		if len(got) != 20 || got[0] != c.want || got[1] != c.want+"2" {
			t.Errorf("OIDCUsernames(%q, %q) = %v", c.preferred, c.email, got)
		}
	}
}
