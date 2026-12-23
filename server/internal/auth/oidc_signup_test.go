package auth_test

import (
	"context"
	"errors"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// A provider sign-up makes an account only in the open and invite modes
// (invite mode with an invite) and queues it in the approval mode (#379),
// when the provider allows it, and tells of a
// verified email an account has only where an account could be made.
func TestOIDCSignUpAdmitByModeAndProvider(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	su := auth.OIDCSignUp{AllowSignup: true, Subject: "sub", Email: "Taken@Example.org"}
	if _, err := sqlDB.Exec(`UPDATE auth_settings SET registration = 'open'`); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.OIDCSignUpAdmit(ctx, sqlDB, su); !errors.Is(err, auth.ErrOIDCNotLinked) {
		t.Errorf("empty open instance: %v, want ErrOIDCNotLinked", err)
	}
	admin, err := auth.CreateUser(ctx, sqlDB, "alice", "secret-pass-1", true)
	if err != nil {
		t.Fatal(err)
	}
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
		{"approval", false, false, "", auth.ErrOIDCNotLinked},
		{"approval", true, false, "", nil},
		{"approval", true, true, "", auth.ErrOIDCAccountExists},
		{"approval", true, false, "tok", auth.ErrInviteInvalid},
	} {
		mode := c.mode
		if _, err := auth.UpdateSettings(ctx, sqlDB, admin.ID, auth.SettingsPatch{Registration: &mode}); err != nil {
			t.Fatal(err)
		}
		su.AllowSignup, su.EmailVerified, su.Invite = c.allow, c.verified, c.invite
		adm, err := auth.OIDCSignUpAdmit(ctx, sqlDB, su)
		if !errors.Is(err, c.want) || (err == nil && (adm.Settings.Registration != c.mode || adm.Queue != (c.mode == "approval"))) {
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

// CreateOIDCSignUp keeps the email as the policy allows, takes the first
// free username and spends the invite.
func TestCreateOIDCSignUp(t *testing.T) {
	ctx := context.Background()
	ps := oidcStore(t)
	prov := mkProvider(t, ps, "kc")
	if _, err := auth.CreateUser(ctx, ps.DB, "carol", "secret-pass-1", false); err != nil {
		t.Fatal(err)
	}
	su := auth.OIDCSignUp{ProviderID: prov.ID, Subject: "s1", Username: "Carol"}
	if _, err := auth.CreateOIDCSignUp(ctx, ps.DB, auth.Settings{EmailPolicy: "required"}, su); !errors.Is(err, auth.ErrOIDCEmailRequired) {
		t.Errorf("required policy without an email: %v", err)
	}
	su.Email = "not-an-address"
	if _, err := auth.CreateOIDCSignUp(ctx, ps.DB, auth.Settings{EmailPolicy: "required"}, su); !errors.Is(err, auth.ErrOIDCEmailRequired) {
		t.Errorf("required policy with an unusable email: %v", err)
	}
	su.Email, su.Invite = "", "nope"
	if _, err := auth.CreateOIDCSignUp(ctx, ps.DB, auth.Settings{EmailPolicy: "optional"}, su); !errors.Is(err, auth.ErrInviteInvalid) {
		t.Errorf("bad invite: %v", err)
	}
	su.Invite, su.Email = "", "carol@example.org"
	u, err := auth.CreateOIDCSignUp(ctx, ps.DB, auth.Settings{EmailPolicy: "optional"}, su)
	if err != nil || u.Username != "carol2" || u.Email == nil || *u.Email != "carol@example.org" {
		t.Fatalf("CreateOIDCSignUp = %+v, %v; want carol2 with the email", u, err)
	}
	su.Subject = "s2"
	if u, err := auth.CreateOIDCSignUp(ctx, ps.DB, auth.Settings{EmailPolicy: "off"}, su); err != nil || u.Email != nil || u.Username != "carol3" {
		t.Errorf("policy off = %+v, %v; want carol3 without an email", u, err)
	}
	admin, err := auth.CreateUser(ctx, ps.DB, "admin", "secret-pass-1", true)
	if err != nil {
		t.Fatal(err)
	}
	days := 7
	_, tok, err := auth.CreateInviteFor(ctx, ps.DB, admin.ID, auth.InviteRequest{MaxUses: 1, ExpiresInDays: &days})
	if err != nil {
		t.Fatal(err)
	}
	su.Subject, su.Invite = "s3", tok
	if _, err := auth.CreateOIDCSignUp(ctx, ps.DB, auth.Settings{EmailPolicy: "off"}, su); err != nil {
		t.Fatalf("with an invite: %v", err)
	}
	su.Subject = "s4"
	if _, err := auth.CreateOIDCSignUp(ctx, ps.DB, auth.Settings{EmailPolicy: "off"}, su); !errors.Is(err, auth.ErrInviteInvalid) {
		t.Errorf("spent invite: %v", err)
	}
	su.Subject, su.Invite = "s1", ""
	if _, err := auth.CreateOIDCSignUp(ctx, ps.DB, auth.Settings{EmailPolicy: "off"}, su); !errors.Is(err, auth.ErrOIDCSubjectTaken) {
		t.Errorf("linked subject: %v", err)
	}
}
