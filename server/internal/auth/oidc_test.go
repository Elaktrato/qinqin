package auth_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/secretbox"
)

func oidcStore(t *testing.T) *auth.OIDCProviders {
	t.Helper()
	sqlDB, _ := usersFixture(t)
	return &auth.OIDCProviders{DB: sqlDB, Current: secretbox.NewSealer(secretSeq(1))}
}

func strp(s string) *string { return &s }

func mkProvider(t *testing.T, ps *auth.OIDCProviders, slug string) auth.OIDCProvider {
	t.Helper()
	p, err := ps.Create(context.Background(), auth.OIDCProviderInput{Slug: slug, Name: "Keycloak " + slug,
		Issuer: "https://id.example.org/realms/" + slug, ClientID: "qinqin", ClientSecret: strp("s3cret-" + slug), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestOIDCClientSecretIsSealedAndBoundToTheProvider(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	a, b := mkProvider(t, ps, "a"), mkProvider(t, ps, "b")
	if a.Secret != auth.SecretSet {
		t.Fatalf("secret state %q", a.Secret)
	}
	var ct []byte
	ps.DB.QueryRow(`SELECT secret_ct FROM oidc_providers WHERE id = ?`, a.ID).Scan(&ct)
	if len(ct) == 0 || bytes.Contains(ct, []byte("s3cret-a")) {
		t.Fatalf("the secret must be sealed, got %q", ct)
	}
	if got, err := ps.ClientSecret(ctx, a.ID); err != nil || got != "s3cret-a" {
		t.Fatalf("open = %q %v", got, err)
	}
	// Copied to another provider's row, the ciphertext does not open (AAD).
	ps.DB.Exec(`UPDATE oidc_providers SET (secret_ct, secret_nonce, secret_fp) =
		(SELECT secret_ct, secret_nonce, secret_fp FROM oidc_providers WHERE id = ?) WHERE id = ?`, a.ID, b.ID)
	if _, err := ps.ClientSecret(ctx, b.ID); !errors.Is(err, secretbox.ErrOpen) {
		t.Fatalf("a moved secret must not open: %v", err)
	}
	// Another QINQIN_SECRET cannot open it either, and the list says so.
	stranger := &auth.OIDCProviders{DB: ps.DB, Current: secretbox.NewSealer(secretSeq(50))}
	got, err := stranger.Get(ctx, a.ID)
	if err != nil || got.Secret != auth.SecretUndecryptable {
		t.Fatalf("stranger sees %q %v", got.Secret, err)
	}
}

func TestOIDCSecretNeedsQinqinSecretButAPublicClientDoesNot(t *testing.T) {
	ps := oidcStore(t)
	ps.Current = nil
	ctx := context.Background()
	in := auth.OIDCProviderInput{Slug: "kc", Name: "KC", Issuer: "https://id.example.org", ClientID: "c", ClientSecret: strp("x")}
	if _, err := ps.Create(ctx, in); !errors.Is(err, auth.ErrNoSealer) {
		t.Fatalf("a secret without QINQIN_SECRET: %v", err)
	}
	in.ClientSecret = nil
	p, err := ps.Create(ctx, in)
	if err != nil || p.Secret != auth.SecretNone {
		t.Fatalf("public client: %+v %v", p, err)
	}
}

func TestOIDCProviderValidation(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	ok := auth.OIDCProviderInput{Slug: "kc", Name: "KC", Issuer: "https://id.example.org/realms/main", ClientID: "c"}
	cases := []struct {
		name string
		edit func(*auth.OIDCProviderInput)
		want error
	}{
		{"slug upper case", func(in *auth.OIDCProviderInput) { in.Slug = "KC" }, auth.ErrOIDCSlug},
		{"slug empty", func(in *auth.OIDCProviderInput) { in.Slug = "" }, auth.ErrOIDCSlug},
		{"slug with slash", func(in *auth.OIDCProviderInput) { in.Slug = "a/b" }, auth.ErrOIDCSlug},
		{"name empty", func(in *auth.OIDCProviderInput) { in.Name = "  " }, auth.ErrOIDCName},
		{"plain http issuer", func(in *auth.OIDCProviderInput) { in.Issuer = "http://id.example.org" }, auth.ErrOIDCIssuer},
		{"issuer with query", func(in *auth.OIDCProviderInput) { in.Issuer = "https://id.example.org/?a=1" }, auth.ErrOIDCIssuer},
		{"issuer with fragment", func(in *auth.OIDCProviderInput) { in.Issuer = "https://id.example.org/#x" }, auth.ErrOIDCIssuer},
		{"issuer with user info", func(in *auth.OIDCProviderInput) { in.Issuer = "https://u:p@id.example.org" }, auth.ErrOIDCIssuer},
		{"issuer not a url", func(in *auth.OIDCProviderInput) { in.Issuer = "id.example.org" }, auth.ErrOIDCIssuer},
		{"client id empty", func(in *auth.OIDCProviderInput) { in.ClientID = "" }, auth.ErrOIDCClientID},
		{"scope with a quote", func(in *auth.OIDCProviderInput) { in.Scopes = `groups "x"` }, auth.ErrOIDCScopes},
	}
	for _, c := range cases {
		in := ok
		c.edit(&in)
		if _, err := ps.Create(ctx, in); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	for _, issuer := range []string{"http://localhost:5556", "http://127.0.0.1:8080/dex", "https://login.microsoftonline.com/0000/v2.0"} {
		if err := auth.CheckIssuerURL(issuer); err != nil {
			t.Errorf("%s: %v", issuer, err)
		}
	}
	if _, err := ps.Create(ctx, ok); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.Create(ctx, ok); !errors.Is(err, auth.ErrOIDCSlugTaken) {
		t.Fatalf("a taken slug: %v", err)
	}
}

func TestOIDCUpdateKeepsIssuerAndSecretUnlessAsked(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	p := mkProvider(t, ps, "kc")
	got, err := ps.Update(ctx, p.ID, auth.OIDCProviderUpdate{Name: strp("Renamed"), TrustMFA: new(bool)})
	if err != nil || got.Name != "Renamed" || got.Issuer != p.Issuer || got.Secret != auth.SecretSet {
		t.Fatalf("update: %+v %v", got, err)
	}
	if s, _ := ps.ClientSecret(ctx, p.ID); s != "s3cret-kc" {
		t.Fatalf("the secret must stay, got %q", s)
	}
	got, err = ps.Update(ctx, p.ID, auth.OIDCProviderUpdate{ClientSecret: strp("")})
	if err != nil || got.Secret != auth.SecretNone {
		t.Fatalf("clear secret: %+v %v", got, err)
	}
	if _, err := ps.Update(ctx, 9999, auth.OIDCProviderUpdate{Name: strp("x")}); !errors.Is(err, auth.ErrOIDCProviderNotFound) {
		t.Fatalf("unknown provider: %v", err)
	}
}

func TestOIDCLinksAreUniquePerSubjectAndPerUser(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	p := mkProvider(t, ps, "kc")
	alice, bob := mkUser(t, ps.DB, "alice", false), mkUser(t, ps.DB, "bob", false)
	l, err := auth.AddOIDCLink(ctx, ps.DB, alice, p.ID, "sub-1", strp("alice@example.org"))
	if err != nil || l.Slug != "kc" || l.Email == nil || *l.Email != "alice@example.org" {
		t.Fatalf("link: %+v %v", l, err)
	}
	if _, err := auth.AddOIDCLink(ctx, ps.DB, bob, p.ID, "sub-1", nil); !errors.Is(err, auth.ErrOIDCSubjectTaken) {
		t.Fatalf("the subject on a second account: %v", err)
	}
	if _, err := auth.AddOIDCLink(ctx, ps.DB, alice, p.ID, "sub-2", nil); !errors.Is(err, auth.ErrOIDCAlreadyLinked) {
		t.Fatalf("a second link to one provider: %v", err)
	}
	uid, linkID, err := auth.OIDCLinkBySubject(ctx, ps.DB, p.ID, "sub-1")
	if err != nil || uid != alice || linkID != l.ID {
		t.Fatalf("by subject: %d %d %v", uid, linkID, err)
	}
	if _, _, err := auth.OIDCLinkBySubject(ctx, ps.DB, p.ID, "sub-9"); !errors.Is(err, auth.ErrOIDCLinkNotFound) {
		t.Fatalf("unknown subject: %v", err)
	}
	list, err := auth.ListOIDCLinks(ctx, ps.DB, bob)
	if err != nil || len(list) != 0 {
		t.Fatalf("bob sees %v %v", list, err)
	}
	at := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	if err := auth.TouchOIDCLink(ctx, ps.DB, l.ID, at); err != nil {
		t.Fatal(err)
	}
	list, _ = auth.ListOIDCLinks(ctx, ps.DB, alice)
	if len(list) != 1 || list[0].LastUsedAt == nil {
		t.Fatalf("alice sees %+v", list)
	}
}

func TestOIDCUnlinkNeverRemovesTheLastSignInMethod(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	kc, gl := mkProvider(t, ps, "kc"), mkProvider(t, ps, "gl")
	// A provider-only account: no password, one link.
	u, err := auth.CreateOIDCUser(ctx, ps.DB, "", auth.NewUser{Username: "carol"}, kc.ID, "sub-c", nil, auth.OIDCGroupGrant{})
	if err != nil {
		t.Fatal(err)
	}
	if has, _ := auth.HasPassword(ctx, ps.DB, u.ID); has {
		t.Fatal("a provider account has no password")
	}
	l1, _ := auth.ListOIDCLinks(ctx, ps.DB, u.ID)
	if err := auth.RemoveOIDCLink(ctx, ps.DB, u.ID, l1[0].ID); !errors.Is(err, auth.ErrLastSignInMethod) {
		t.Fatalf("the only method: %v", err)
	}
	// A second link: the first may go, then the second is the last again.
	l2, err := auth.AddOIDCLink(ctx, ps.DB, u.ID, gl.ID, "sub-g", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.RemoveOIDCLink(ctx, ps.DB, u.ID, l1[0].ID); err != nil {
		t.Fatalf("with another link left: %v", err)
	}
	if err := auth.RemoveOIDCLink(ctx, ps.DB, u.ID, l2.ID); !errors.Is(err, auth.ErrLastSignInMethod) {
		t.Fatalf("the last link: %v", err)
	}
	// A passkey counts as a sign-in method.
	if _, _, err := auth.AddPasskey(ctx, ps.DB, u.ID, "Phone", testCred(4), time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := auth.RemoveOIDCLink(ctx, ps.DB, u.ID, l2.ID); err != nil {
		t.Fatalf("with a passkey left: %v", err)
	}
	// A password account may drop its only link.
	alice := mkUser(t, ps.DB, "alice", false)
	la, _ := auth.AddOIDCLink(ctx, ps.DB, alice, kc.ID, "sub-a", nil)
	if err := auth.RemoveOIDCLink(ctx, ps.DB, alice, la.ID); err != nil {
		t.Fatalf("with a password left: %v", err)
	}
	// Someone else's link is not found.
	lb, _ := auth.AddOIDCLink(ctx, ps.DB, alice, gl.ID, "sub-a2", nil)
	if err := auth.RemoveOIDCLink(ctx, ps.DB, u.ID, lb.ID); !errors.Is(err, auth.ErrOIDCLinkNotFound) {
		t.Fatalf("another user's link: %v", err)
	}
	var n int
	ps.DB.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'oidc_unlinked'`).Scan(&n)
	if n != 3 {
		t.Fatalf("audit rows %d, want 3", n)
	}
}

func TestOIDCProviderWithLinksCannotBeDeletedAndOnlyMethodIsCounted(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	kc := mkProvider(t, ps, "kc")
	if _, err := auth.CreateOIDCUser(ctx, ps.DB, "", auth.NewUser{Username: "carol"}, kc.ID, "sub-c", nil, auth.OIDCGroupGrant{}); err != nil {
		t.Fatal(err)
	}
	alice := mkUser(t, ps.DB, "alice", false)
	if _, err := auth.AddOIDCLink(ctx, ps.DB, alice, kc.ID, "sub-a", nil); err != nil {
		t.Fatal(err)
	}
	got, err := ps.Get(ctx, kc.ID)
	if err != nil || got.Links != 2 || got.OnlyMethod != 1 {
		t.Fatalf("counts: links %d only %d %v", got.Links, got.OnlyMethod, err)
	}
	if err := ps.Delete(ctx, kc.ID); !errors.Is(err, auth.ErrOIDCProviderHasLinks) {
		t.Fatalf("delete with links: %v", err)
	}
	empty := mkProvider(t, ps, "gl")
	if err := ps.Delete(ctx, empty.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.Get(ctx, empty.ID); !errors.Is(err, auth.ErrOIDCProviderNotFound) {
		t.Fatalf("deleted: %v", err)
	}
}

func TestPasswordlessAccountCannotSignInWithAnyPassword(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	kc := mkProvider(t, ps, "kc")
	if _, err := auth.CreateOIDCUser(ctx, ps.DB, "", auth.NewUser{Username: "carol"}, kc.ID, "sub-c", nil, auth.OIDCGroupGrant{}); err != nil {
		t.Fatal(err)
	}
	calls := 0
	restore := auth.SetVerifierForTest(func(hash, pw string) bool { calls++; return auth.Verify(hash, pw) })
	defer restore()
	for _, pw := range []string{"", "anything-at-all"} {
		if _, err := auth.Login(ctx, ps.DB, "carol", pw); !errors.Is(err, auth.ErrBadCredentials) {
			t.Fatalf("password %q: %v", pw, err)
		}
	}
	if calls != 2 {
		t.Fatalf("each attempt must spend one hash run like a wrong password, got %d", calls)
	}
	var uid int64
	ps.DB.QueryRow(`SELECT id FROM users WHERE username = 'carol'`).Scan(&uid)
	if ok, err := auth.VerifyUserPassword(ctx, ps.DB, uid, ""); ok || err != nil {
		t.Fatalf("verify an empty hash: %v %v", ok, err)
	}
}

func TestCreateOIDCUserSpendsTheInviteInOneTransaction(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	kc := mkProvider(t, ps, "kc")
	admin := mkUser(t, ps.DB, "root", true)
	days := 7
	_, token, err := auth.CreateInvite(ctx, ps.DB, admin, 1, &days, "")
	if err != nil {
		t.Fatal(err)
	}
	u, err := auth.CreateOIDCUser(ctx, ps.DB, token, auth.NewUser{Username: "dave"}, kc.ID, "sub-d", strp("d@example.org"), auth.OIDCGroupGrant{})
	if err != nil {
		t.Fatal(err)
	}
	if links, _ := auth.ListOIDCLinks(ctx, ps.DB, u.ID); len(links) != 1 {
		t.Fatalf("links %v", links)
	}
	// The invite is spent: the next account fails and leaves nothing behind.
	if _, err := auth.CreateOIDCUser(ctx, ps.DB, token, auth.NewUser{Username: "erin"}, kc.ID, "sub-e", nil, auth.OIDCGroupGrant{}); !errors.Is(err, auth.ErrInviteInvalid) {
		t.Fatalf("spent invite: %v", err)
	}
	var n int
	ps.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = 'erin'`).Scan(&n)
	if n != 0 {
		t.Fatal("no account without the invite")
	}
	// A subject already linked rolls the new account back.
	if _, err := auth.CreateOIDCUser(ctx, ps.DB, "", auth.NewUser{Username: "frank"}, kc.ID, "sub-d", nil, auth.OIDCGroupGrant{}); !errors.Is(err, auth.ErrOIDCSubjectTaken) {
		t.Fatalf("taken subject: %v", err)
	}
	ps.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = 'frank'`).Scan(&n)
	if n != 0 {
		t.Fatal("the account must roll back with its link")
	}
	ps.DB.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'oidc_user_created'`).Scan(&n)
	if n != 1 {
		t.Fatalf("audit %d", n)
	}
}

func TestOIDCRotateMovesTheSecretToTheCurrentKey(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	p := mkProvider(t, ps, "kc")
	next := &auth.OIDCProviders{DB: ps.DB, Current: secretbox.NewSealer(secretSeq(7)), Previous: ps.Current}
	n, err := next.Rotate(ctx)
	if err != nil || n != 1 {
		t.Fatalf("rotate %d %v", n, err)
	}
	only := &auth.OIDCProviders{DB: ps.DB, Current: next.Current}
	if s, err := only.ClientSecret(ctx, p.ID); err != nil || s != "s3cret-kc" {
		t.Fatalf("after rotation %q %v", s, err)
	}
}

func TestDeletingAUserRemovesTheirLinks(t *testing.T) {
	ps := oidcStore(t)
	ctx := context.Background()
	kc := mkProvider(t, ps, "kc")
	users := auth.NewUsers(ps.DB)
	root := mkUser(t, ps.DB, "root", true)
	alice := mkUser(t, ps.DB, "alice", false)
	if _, err := auth.AddOIDCLink(ctx, ps.DB, alice, kc.ID, "sub-a", nil); err != nil {
		t.Fatal(err)
	}
	prev, err := auth.DeletionPreview(ctx, ps.DB, alice)
	if err != nil || prev.LinkedAccounts != 1 {
		t.Fatalf("preview %+v %v", prev, err)
	}
	if err := users.DeleteUser(ctx, root, alice, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	var n int
	ps.DB.QueryRow(`SELECT COUNT(*) FROM oidc_links`).Scan(&n)
	if n != 0 {
		t.Fatalf("%d links left", n)
	}
}
