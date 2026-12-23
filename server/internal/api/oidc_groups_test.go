package api_test

import (
	"testing"
)

// #379: provider sign-ups and the approval queue, and a provider's groups
// claim mapped to groups and the admin role (docs/contracts/auth/oidc.json,
// docs/contracts/auth/registrations.json), against the fake provider.

func (e *oidcEnv) group(t *testing.T, name string) int64 {
	t.Helper()
	res, err := e.db.Exec(`INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES (?, ?, 't', 't')`, name, name)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func TestOIDCSignUpInApprovalModeWaitsForAnAdministrator(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, map[string]any{"allowSignup": true})
	e.registration(t, "approval")
	claims := map[string]any{"sub": "new-1", "preferred_username": "Neo", "email": "neo@corp.example", "email_verified": false}

	for i := range 2 {
		if r, out := e.signIn(t, claims, nil); r.StatusCode != 403 || out["error"] != "account_pending" {
			t.Fatalf("sign-up %d = %d %v, want 403 account_pending", i, r.StatusCode, out)
		}
	}
	if n := e.count(t, `SELECT COUNT(*) FROM registration_requests WHERE oidc_subject = 'new-1'`); n != 1 {
		t.Fatalf("requests = %d, want 1", n)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM users`); n != 1 {
		t.Fatalf("users = %d: a waiting sign-up made an account", n)
	}
	// Still waiting when the mode changes: it is told so, not "not linked".
	e.registration(t, "closed")
	if r, out := e.signIn(t, claims, nil); r.StatusCode != 403 || out["error"] != "account_pending" {
		t.Fatalf("waiting, mode closed = %d %v", r.StatusCode, out)
	}
	e.registration(t, "approval")

	var list struct {
		Requests []struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
			Provider *struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"provider"`
			ProviderGroups []any `json:"providerGroups"`
			ProviderAdmin  bool  `json:"providerAdmin"`
		} `json:"requests"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/admin/registrations", e.owner, nil), &list)
	if len(list.Requests) != 1 || list.Requests[0].Username != "neo" || list.Requests[0].Provider == nil ||
		list.Requests[0].Provider.Name != "Keycloak" || list.Requests[0].ProviderGroups == nil {
		t.Fatalf("list = %+v", list)
	}
	r := doJSON(t, "POST", e.url, "/api/admin/registrations/"+itoa(list.Requests[0].ID)+"/approve", e.owner, map[string]any{})
	if r.StatusCode != 201 {
		t.Fatalf("approve = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	r.Body.Close()
	r2, out := e.signIn(t, claims, nil)
	if r2.StatusCode != 200 || out["status"] != "ok" {
		t.Fatalf("sign-in after approval = %d %v", r2.StatusCode, out)
	}
	// A password sign-in with the approved name gets nowhere: it has none.
	if st := doJSON(t, "POST", e.url, "/api/auth/login", "", map[string]any{"username": "neo", "password": ""}).StatusCode; st == 200 {
		t.Fatal("a password sign-in of a provider account")
	}
}

func TestOIDCSignUpInApprovalModeIsThrottledAndNamesNobody(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, map[string]any{"allowSignup": true})
	e.registration(t, "approval")
	for i := range 3 {
		if r, out := e.signIn(t, sub("s"+itoa(int64(i))), nil); r.StatusCode != 403 || out["error"] != "account_pending" {
			t.Fatalf("sign-up %d = %d %v", i, r.StatusCode, out)
		}
	}
	// The fourth from one client in an hour is the sign-up throttle's.
	if r, out := e.signIn(t, sub("s9"), nil); r.StatusCode != 429 || out["error"] != "rate_limited" {
		t.Fatalf("fourth sign-up = %d %v, want 429", r.StatusCode, out)
	}
	// A taken preferred name gets numbered like a direct sign-up.
	if n := e.count(t, `SELECT COUNT(*) FROM registration_requests WHERE username IN ('user', 'user2', 'user3')`); n != 3 {
		t.Fatalf("numbered names = %d", n)
	}
}

func TestOIDCGroupsClaimMapsGroupsAndAdminOnlyThroughRules(t *testing.T) {
	e := newOIDCEnv(t)
	staff, class := e.group(t, "Staff"), e.group(t, "Class")
	e.addProvider(t, map[string]any{"allowSignup": true, "groupsClaim": "groups", "groupRules": []map[string]any{
		{"value": "staff", "groupId": staff}, {"value": "students", "groupId": class}, {"value": "qinqin-admins", "admin": true}}})
	var admin struct {
		Providers []struct {
			GroupsClaim string `json:"groupsClaim"`
			GroupRules  []struct {
				Value string `json:"value"`
				Group *struct {
					Name string `json:"name"`
				} `json:"group"`
				Admin bool `json:"admin"`
			} `json:"groupRules"`
		} `json:"providers"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/admin/oidc/providers", e.owner, nil), &admin)
	if p := admin.Providers[0]; p.GroupsClaim != "groups" || len(p.GroupRules) != 3 || p.GroupRules[0].Group.Name != "Staff" || !p.GroupRules[2].Admin {
		t.Fatalf("provider = %+v", admin.Providers)
	}
	e.registration(t, "open")

	// A value without a rule grants nothing, whatever it is called.
	r, out := e.signIn(t, map[string]any{"sub": "s1", "preferred_username": "plain", "groups": []any{"admin", "Staff", "root"}}, nil)
	if r.StatusCode != 200 {
		t.Fatalf("sign-up = %d %v", r.StatusCode, out)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM users u JOIN group_members m ON m.user_id = u.id WHERE u.username = 'plain'`); n != 0 {
		t.Errorf("unlisted values joined %d groups", n)
	}
	if n := e.count(t, `SELECT admin FROM users WHERE username = 'plain'`); n != 0 {
		t.Error("an unlisted value granted the admin role")
	}

	r, out = e.signIn(t, map[string]any{"sub": "s2", "preferred_username": "teach", "groups": []any{"staff", "students"}}, nil)
	if r.StatusCode != 200 {
		t.Fatalf("sign-up = %d %v", r.StatusCode, out)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM users u JOIN group_members m ON m.user_id = u.id WHERE u.username = 'teach' AND m.status = 'active'`); n != 2 {
		t.Errorf("mapped groups joined = %d, want 2", n)
	}
	r, out = e.signIn(t, map[string]any{"sub": "s3", "preferred_username": "ops", "groups": "qinqin-admins"}, nil)
	if r.StatusCode != 200 {
		t.Fatalf("admin sign-up = %d %v", r.StatusCode, out)
	}
	if n := e.count(t, `SELECT admin FROM users WHERE username = 'ops'`); n != 1 {
		t.Error("the admin rule did not grant the role")
	}
	// The mapping applies when the account is made, not at later sign-ins.
	e.db.Exec(`DELETE FROM group_members WHERE user_id = (SELECT id FROM users WHERE username = 'teach')`)
	e.signIn(t, map[string]any{"sub": "s2", "groups": []any{"staff"}}, nil)
	if n := e.count(t, `SELECT COUNT(*) FROM users u JOIN group_members m ON m.user_id = u.id WHERE u.username = 'teach'`); n != 0 {
		t.Errorf("a later sign-in joined %d groups", n)
	}

	// In the approval mode the mapped groups wait with the request; the
	// admin role is shown and never given by the approval.
	e.registration(t, "approval")
	if r, out := e.signIn(t, map[string]any{"sub": "s4", "preferred_username": "later", "groups": []any{"students", "qinqin-admins"}}, nil); r.StatusCode != 403 || out["error"] != "account_pending" {
		t.Fatalf("queued = %d %v", r.StatusCode, out)
	}
	var list struct {
		Requests []struct {
			ID             int64 `json:"id"`
			ProviderGroups []struct {
				ID int64 `json:"id"`
			} `json:"providerGroups"`
			ProviderAdmin bool `json:"providerAdmin"`
		} `json:"requests"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/admin/registrations", e.owner, nil), &list)
	if len(list.Requests) != 1 || !list.Requests[0].ProviderAdmin || len(list.Requests[0].ProviderGroups) != 1 || list.Requests[0].ProviderGroups[0].ID != class {
		t.Fatalf("queued request = %+v", list)
	}
	ar := doJSON(t, "POST", e.url, "/api/admin/registrations/"+itoa(list.Requests[0].ID)+"/approve", e.owner, map[string]any{"groupIds": []int64{class}})
	if ar.StatusCode != 201 {
		t.Fatalf("approve = %d %s", ar.StatusCode, readBody(t, ar.Body))
	}
	ar.Body.Close()
	if n := e.count(t, `SELECT admin FROM users WHERE username = 'later'`); n != 0 {
		t.Error("an approval gave the admin role")
	}
}

func TestOIDCGroupRuleChangesNeedReauthentication(t *testing.T) {
	e := newOIDCEnv(t)
	staff := e.group(t, "Staff")
	e.addProvider(t, nil)
	put := func(body map[string]any) (int, string) {
		t.Helper()
		r := doJSON(t, "PUT", e.url, "/api/admin/oidc/providers/"+itoa(e.providerID), e.owner, body)
		return pkStatus(t, r)
	}
	if st, code := put(map[string]any{"groupRules": []map[string]any{{"value": "ops", "admin": true}}}); st != 422 || code != "password_required" {
		t.Errorf("an admin rule without re-authentication = %d %s", st, code)
	}
	if st, code := put(map[string]any{"groupsClaim": "groups"}); st != 422 || code != "password_required" {
		t.Errorf("a groups claim without re-authentication = %d %s", st, code)
	}
	e.setProvider(t, map[string]any{"groupsClaim": "groups", "groupRules": []map[string]any{{"value": "staff", "groupId": staff}}})
	// The same rules again, and a rename, need none.
	if st, code := put(map[string]any{"name": "Corp", "groupsClaim": "groups", "groupRules": []map[string]any{{"value": "staff", "groupId": staff}}}); st != 200 {
		t.Errorf("unchanged rules = %d %s", st, code)
	}
	for _, bad := range []map[string]any{
		{"groupRules": []map[string]any{{"value": "x"}}},
		{"groupRules": []map[string]any{{"value": "x", "groupId": 999}}},
		{"groupsClaim": "has space"},
	} {
		bad["currentPassword"] = "Secret-pass-1-owner"
		if st, code := put(bad); st != 422 || code != "invalid_provider" {
			t.Errorf("%v = %d %s, want 422 invalid_provider", bad, st, code)
		}
	}
	// Deleting the group takes its rules.
	r := doJSON(t, "DELETE", e.url, "/api/admin/groups/"+itoa(staff), e.owner, map[string]any{"confirm": "Staff", "currentPassword": "Secret-pass-1-owner"})
	r.Body.Close()
	if r.StatusCode >= 300 {
		t.Fatalf("delete group = %d", r.StatusCode)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM oidc_group_rules`); n != 0 {
		t.Errorf("rules of a deleted group = %d", n)
	}
}
