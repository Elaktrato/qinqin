package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"qinqin/internal/auth"
)

func mkGroup(t *testing.T, sqlDB *sql.DB, name string) int64 {
	t.Helper()
	res, err := sqlDB.Exec(`INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES (?, ?, 't', 't')`, name, name)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func i64p(v int64) *int64 { return &v }

// A groups claim arrives as an array, one string or an object of roles;
// anything else is no values, and values no rule could name are dropped.
func TestOIDCClaimValues(t *testing.T) {
	for _, c := range []struct {
		raw  any
		want []string
	}{
		{[]any{"staff", 7, "students", " padded", ""}, []string{"staff", "students"}},
		{"staff", []string{"staff"}},
		{map[string]any{"teacher": map[string]any{}, "admin": true}, []string{"admin", "teacher"}},
		{nil, []string{}},
		{42.0, []string{}},
		{[]any{"a\nb"}, []string{}},
	} {
		if got := auth.OIDCClaimValues(c.raw); !reflect.DeepEqual(got, c.want) {
			t.Errorf("OIDCClaimValues(%v) = %q, want %q", c.raw, got, c.want)
		}
	}
	many := make([]any, 600)
	for i := range many {
		many[i] = "g"
	}
	if got := auth.OIDCClaimValues(many); len(got) != 512 {
		t.Errorf("%d values kept, want the cap of 512", len(got))
	}
}

// The rules are an allow-list: only an exact value a rule names grants
// anything, and only an admin rule grants the admin role.
func TestOIDCGroupRulesAreAnAllowList(t *testing.T) {
	ctx := context.Background()
	ps := oidcStore(t)
	prov := mkProvider(t, ps, "kc")
	staff, class := mkGroup(t, ps.DB, "Staff"), mkGroup(t, ps.DB, "Class")
	claim := "groups"
	rules := []auth.OIDCGroupRuleInput{{Value: "staff", GroupID: &staff}, {Value: "staff", GroupID: &class},
		{Value: "students", GroupID: &class}, {Value: "qinqin-admins", Admin: true}}
	p, err := ps.Update(ctx, prov.ID, auth.OIDCProviderUpdate{GroupsClaim: &claim, GroupRules: &rules})
	if err != nil {
		t.Fatal(err)
	}
	if p.GroupsClaim != "groups" || len(p.GroupRules) != 4 || p.GroupRules[0].Group == nil || p.GroupRules[0].Group.Name != "Staff" ||
		p.GroupRules[3].Group != nil || !p.GroupRules[3].Admin {
		t.Fatalf("stored = %q %+v", p.GroupsClaim, p.GroupRules)
	}
	for _, c := range []struct {
		values []string
		want   auth.OIDCGroupGrant
	}{
		{[]string{"staff"}, auth.OIDCGroupGrant{Groups: []int64{staff, class}}},
		{[]string{"students", "STAFF", "admin", "Qinqin-Admins"}, auth.OIDCGroupGrant{Groups: []int64{class}}},
		{[]string{"qinqin-admins"}, auth.OIDCGroupGrant{Admin: true}},
		{nil, auth.OIDCGroupGrant{}},
	} {
		got, err := auth.MapOIDCGroups(ctx, ps.DB, prov.ID, c.values)
		if err != nil || got.Admin != c.want.Admin || len(got.Groups) != len(c.want.Groups) {
			t.Errorf("MapOIDCGroups(%q) = %+v, %v; want %+v", c.values, got, err, c.want)
			continue
		}
		for i := range got.Groups {
			if got.Groups[i] != c.want.Groups[i] {
				t.Errorf("MapOIDCGroups(%q) = %+v, want %+v", c.values, got, c.want)
			}
		}
	}
	// Another provider's rules grant nothing here.
	other := mkProvider(t, ps, "other")
	if got, _ := auth.MapOIDCGroups(ctx, ps.DB, other.ID, []string{"staff", "qinqin-admins"}); got.Admin || len(got.Groups) != 0 {
		t.Errorf("another provider = %+v", got)
	}

	bad := []struct {
		name  string
		rules []auth.OIDCGroupRuleInput
		want  error
	}{
		{"neither group nor admin", []auth.OIDCGroupRuleInput{{Value: "x"}}, auth.ErrOIDCGroupRule},
		{"both", []auth.OIDCGroupRuleInput{{Value: "x", GroupID: &staff, Admin: true}}, auth.ErrOIDCGroupRule},
		{"empty value", []auth.OIDCGroupRuleInput{{Value: "", Admin: true}}, auth.ErrOIDCGroupRule},
		{"padded value", []auth.OIDCGroupRuleInput{{Value: "x ", Admin: true}}, auth.ErrOIDCGroupRule},
		{"twice", []auth.OIDCGroupRuleInput{{Value: "x", Admin: true}, {Value: "x", Admin: true}}, auth.ErrOIDCGroupRule},
		{"unknown group", []auth.OIDCGroupRuleInput{{Value: "x", GroupID: i64p(999)}}, auth.ErrGroupNotFound},
	}
	for _, c := range bad {
		if _, err := ps.Update(ctx, prov.ID, auth.OIDCProviderUpdate{GroupRules: &c.rules}); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	for _, claim := range []string{"has space", string(make([]byte, 65))} {
		if _, err := ps.Update(ctx, prov.ID, auth.OIDCProviderUpdate{GroupsClaim: &claim}); !errors.Is(err, auth.ErrOIDCGroupsClaim) {
			t.Errorf("claim %q: %v", claim, err)
		}
	}
	if p, _ := ps.Get(ctx, prov.ID); len(p.GroupRules) != 4 {
		t.Errorf("a refused update changed the rules: %+v", p.GroupRules)
	}

	// A new account through the provider joins the groups and gets the role.
	u, err := auth.CreateOIDCSignUp(ctx, ps.DB, auth.Settings{EmailPolicy: "off"},
		auth.OIDCSignUp{ProviderID: prov.ID, Subject: "s1", Username: "neo", Groups: []string{"staff", "qinqin-admins"}})
	if err != nil || !u.Admin {
		t.Fatalf("sign-up = %+v, %v", u, err)
	}
	var n int
	ps.DB.QueryRow(`SELECT COUNT(*) FROM group_members WHERE user_id = ? AND status = 'active' AND role = 'member'`, u.ID).Scan(&n)
	if n != 2 {
		t.Errorf("memberships = %d, want 2", n)
	}
	ps.DB.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'admin_granted' AND target_id = ?`, u.ID).Scan(&n)
	if n != 1 {
		t.Errorf("admin_granted audit rows = %d", n)
	}

	// Deleting the provider takes its rules.
	if err := ps.Delete(ctx, other.ID); err != nil {
		t.Fatal(err)
	}
	empty := []auth.OIDCGroupRuleInput{}
	if _, err := ps.Update(ctx, prov.ID, auth.OIDCProviderUpdate{GroupRules: &empty}); err != nil {
		t.Fatal(err)
	}
	ps.DB.QueryRow(`SELECT COUNT(*) FROM oidc_group_rules`).Scan(&n)
	if n != 0 {
		t.Errorf("rules left = %d", n)
	}
}

// A provider sign-up in the approval mode waits as a request (no account),
// once per provider account, and its approval links the new account.
func TestOIDCSignUpWaitsAndApprovalLinks(t *testing.T) {
	ctx := context.Background()
	ps := oidcStore(t)
	prov := mkProvider(t, ps, "kc")
	admin := mkUser(t, ps.DB, "admin", true)
	class := mkGroup(t, ps.DB, "Class")
	claim := "groups"
	rules := []auth.OIDCGroupRuleInput{{Value: "students", GroupID: &class}, {Value: "ops", Admin: true}}
	on := true
	if _, err := ps.Update(ctx, prov.ID, auth.OIDCProviderUpdate{GroupsClaim: &claim, GroupRules: &rules, AllowSignup: &on}); err != nil {
		t.Fatal(err)
	}
	set := auth.Settings{EmailPolicy: "optional"}
	// A provider closed to sign-ups since the sign-in began queues nothing.
	closed := mkProvider(t, ps, "closed")
	shut := false
	if _, err := ps.Update(ctx, closed.ID, auth.OIDCProviderUpdate{AllowSignup: &shut}); err != nil {
		t.Fatal(err)
	}
	if err := auth.SubmitOIDCRegistration(ctx, ps.DB, set, auth.OIDCSignUp{ProviderID: closed.ID, Subject: "x"}, ""); !errors.Is(err, auth.ErrOIDCNotLinked) {
		t.Errorf("provider without sign-ups: %v, want ErrOIDCNotLinked", err)
	}
	su := auth.OIDCSignUp{ProviderID: prov.ID, Subject: "s1", Username: "Neo", Email: "neo@example.org", Groups: []string{"students", "ops"}}
	if err := auth.SubmitOIDCRegistration(ctx, ps.DB, set, su, "de"); err != nil {
		t.Fatal(err)
	}
	if err := auth.SubmitOIDCRegistration(ctx, ps.DB, set, su, "de"); !errors.Is(err, auth.ErrAccountPending) {
		t.Errorf("second submission: %v, want ErrAccountPending", err)
	}
	if waiting, err := auth.OIDCRequestWaiting(ctx, ps.DB, prov.ID, "s1"); err != nil || !waiting {
		t.Errorf("waiting = %v, %v", waiting, err)
	}
	var users int
	ps.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users)
	if users != 1 {
		t.Fatalf("users = %d: a waiting sign-up made an account", users)
	}
	// Another provider account with the same preferred name gets a number.
	su2 := su
	su2.Subject, su2.Groups = "s2", nil
	if err := auth.SubmitOIDCRegistration(ctx, ps.DB, set, su2, ""); err != nil {
		t.Fatal(err)
	}
	list, err := auth.ListRegistrations(ctx, ps.DB)
	if err != nil || len(list) != 2 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	r := list[0]
	if r.Username != "neo" || r.Provider == nil || r.Provider.ID != prov.ID || !r.ProviderAdmin ||
		len(r.ProviderGroups) != 1 || r.ProviderGroups[0].ID != class || r.ProviderGroups[0].Name != "Class" {
		t.Errorf("request = %+v", r)
	}
	if list[1].Username != "neo2" || list[1].ProviderAdmin || len(list[1].ProviderGroups) != 0 {
		t.Errorf("second request = %+v", list[1])
	}

	u, dec, err := auth.ApproveRegistration(ctx, ps.DB, admin, r.ID, []int64{class}, false)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Provider != "Keycloak kc" {
		t.Errorf("decision provider = %q, want the provider's name for the mail", dec.Provider)
	}
	if u.Admin {
		t.Error("an approval gave the admin role")
	}
	if uid, _, err := auth.OIDCLinkBySubject(ctx, ps.DB, prov.ID, "s1"); err != nil || uid != u.ID {
		t.Errorf("link = %d, %v; want the approved account", uid, err)
	}
	if has, _ := auth.HasPassword(ctx, ps.DB, u.ID); has {
		t.Error("the approved provider account has a password")
	}
	// The second request's provider account was linked meanwhile elsewhere.
	other := mkUser(t, ps.DB, "other", false)
	if _, err := auth.AddOIDCLink(ctx, ps.DB, other, prov.ID, "s2", nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.ApproveRegistration(ctx, ps.DB, admin, list[1].ID, nil, false); !errors.Is(err, auth.ErrOIDCSubjectTaken) {
		t.Errorf("approve a linked subject: %v", err)
	}
	// Deleting a provider takes the sign-ups that wait through it.
	if err := auth.SubmitOIDCRegistration(ctx, ps.DB, set, auth.OIDCSignUp{ProviderID: prov.ID, Subject: "s3"}, ""); err != nil {
		t.Fatal(err)
	}
	other2 := mkProvider(t, ps, "gone")
	if _, err := ps.Update(ctx, other2.ID, auth.OIDCProviderUpdate{AllowSignup: &on}); err != nil {
		t.Fatal(err)
	}
	if err := auth.SubmitOIDCRegistration(ctx, ps.DB, set, auth.OIDCSignUp{ProviderID: other2.ID, Subject: "s4"}, ""); err != nil {
		t.Fatal(err)
	}
	if err := ps.Delete(ctx, other2.ID); err != nil {
		t.Fatal(err)
	}
	var waiting int
	ps.DB.QueryRow(`SELECT COUNT(*) FROM registration_requests WHERE oidc_provider_id = ?`, other2.ID).Scan(&waiting)
	if waiting != 0 {
		t.Errorf("requests of a deleted provider = %d", waiting)
	}
	// A provider turned off meanwhile: the approval is refused (the account
	// could not sign in), and the direct sign-up makes nothing.
	if err := auth.SubmitOIDCRegistration(ctx, ps.DB, set, auth.OIDCSignUp{ProviderID: prov.ID, Subject: "s6"}, ""); err != nil {
		t.Fatal(err)
	}
	off := false
	if _, err := ps.Update(ctx, prov.ID, auth.OIDCProviderUpdate{Enabled: &off}); err != nil {
		t.Fatal(err)
	}
	all, _ := auth.ListRegistrations(ctx, ps.DB)
	if _, _, err := auth.ApproveRegistration(ctx, ps.DB, admin, all[len(all)-1].ID, nil, false); !errors.Is(err, auth.ErrOIDCProviderDisabled) {
		t.Errorf("approve with the provider off: %v, want ErrOIDCProviderDisabled", err)
	}
	if _, err := auth.CreateOIDCSignUp(ctx, ps.DB, set, auth.OIDCSignUp{ProviderID: prov.ID, Subject: "s7"}); !errors.Is(err, auth.ErrOIDCNotLinked) {
		t.Errorf("direct sign-up with the provider off: %v, want ErrOIDCNotLinked", err)
	}
	if _, err := ps.Update(ctx, prov.ID, auth.OIDCProviderUpdate{Enabled: &on}); err != nil {
		t.Fatal(err)
	}
	// The required email policy refuses a provider without a usable address.
	if err := auth.SubmitOIDCRegistration(ctx, ps.DB, auth.Settings{EmailPolicy: "required"},
		auth.OIDCSignUp{ProviderID: prov.ID, Subject: "s5"}, ""); !errors.Is(err, auth.ErrOIDCEmailRequired) {
		t.Errorf("required email: %v", err)
	}
}
