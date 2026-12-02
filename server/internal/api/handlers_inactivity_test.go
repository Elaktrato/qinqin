package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// The inactive account policy's routes (#341): administrators only, the
// draft checked, switching on re-authenticated (the registry in
// handlers_admin_reauth_test.go), the dry run changes nothing, exemptions per
// account. The timeline itself: internal/inactivity.

func TestInactivityRoutesAreForAdministrators(t *testing.T) {
	e := newGroupEnv(t)
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/admin/inactivity"},
		{"PUT", "/api/admin/inactivity"},
		{"POST", "/api/admin/inactivity/preview"},
		{"PUT", "/api/admin/users/" + itoa(e.benID) + "/inactivity-exempt"},
	} {
		// Anonymous: 403 like every admin route; a signed-in user who is not
		// an administrator (a group admin included): 403.
		e.want(c.method, c.path, "", map[string]any{}, 403)
		for _, tok := range []string{e.ann, e.ben} {
			if got := e.want(c.method, c.path, tok, map[string]any{"exempt": true, "warnMonths": 11, "deleteMonths": 12}, 403); strings.Contains(got, "ben") {
				t.Errorf("%s %s leaks: %s", c.method, c.path, got)
			}
		}
	}
	// Nothing changed for ben.
	got := e.want("GET", "/api/admin/inactivity", e.root, nil, 200)
	if strings.Contains(got, `"username":"ben"`) {
		t.Errorf("ben was marked exempt by a non-administrator: %s", got)
	}
}

func TestInactivityPolicyRoutes(t *testing.T) {
	e := newGroupEnv(t)
	var view struct {
		Policy struct {
			Enabled      bool    `json:"enabled"`
			WarnMonths   int     `json:"warnMonths"`
			DeleteMonths int     `json:"deleteMonths"`
			EnabledAt    *string `json:"enabledAt"`
			ExemptGroups []int64 `json:"exemptGroups"`
		} `json:"policy"`
		Suggested struct {
			WarnMonths, DeleteMonths int
		} `json:"suggested"`
		Mail   bool `json:"mail"`
		Exempt []struct {
			Username string `json:"username"`
		} `json:"exemptAccounts"`
	}
	if err := json.Unmarshal([]byte(e.want("GET", "/api/admin/inactivity", e.root, nil, 200)), &view); err != nil {
		t.Fatal(err)
	}
	if view.Policy.Enabled || view.Policy.WarnMonths != 11 || view.Policy.DeleteMonths != 12 || view.Suggested.WarnMonths != 11 || view.Mail || len(view.Exempt) != 0 {
		t.Fatalf("defaults %+v", view)
	}
	draft := map[string]any{"enabled": true, "warnMonths": 11, "disableMonths": 0, "deleteMonths": 12, "exemptTokenHolders": true, "exemptGroups": []any{}}
	// A broken draft: 422 with the rule, before any re-authentication.
	bad := with(draft, "deleteMonths", 11)
	if got := e.want("PUT", "/api/admin/inactivity", e.root, bad, 422); !strings.Contains(got, `"rule":"order"`) || !strings.Contains(got, "invalid_inactivity_policy") {
		t.Errorf("broken draft: %s", got)
	}
	if got := e.want("POST", "/api/admin/inactivity/preview", e.root, with(draft, "exemptGroups", []int64{999}), 422); !strings.Contains(got, `"rule":"groups"`) {
		t.Errorf("unknown group: %s", got)
	}
	// The dry run lists every account, the administrator as exempt.
	got := e.want("POST", "/api/admin/inactivity/preview", e.root, with(draft, "exemptGroups", []any{json.Number(e.group)}), 200)
	var pv struct {
		Accounts []struct {
			Username string `json:"username"`
			Next     string `json:"next"`
			Warnable bool   `json:"warnable"`
		} `json:"accounts"`
		Exempt []struct {
			Username, Reason string
		} `json:"exempt"`
	}
	if err := json.Unmarshal([]byte(got), &pv); err != nil {
		t.Fatal(err)
	}
	if len(pv.Accounts) != 1 || pv.Accounts[0].Username != "cat" || pv.Accounts[0].Next != "disable" || pv.Accounts[0].Warnable {
		t.Errorf("preview accounts %s", got)
	}
	reasons := map[string]string{}
	for _, x := range pv.Exempt {
		reasons[x.Username] = x.Reason
	}
	if reasons["root"] != "admin" || reasons["ann"] != "groupAdmin" || reasons["ben"] != "group" {
		t.Errorf("preview exemptions %v", reasons)
	}
	if strings.Contains(got, "@") {
		t.Errorf("the dry run carries an address: %s", got)
	}
	// Switching on without re-authentication is refused; with it, stored.
	if got := e.want("PUT", "/api/admin/inactivity", e.root, draft, 422); !strings.Contains(got, "password_required") {
		t.Errorf("switching on without the password: %s", got)
	}
	got = e.want("PUT", "/api/admin/inactivity", e.root, with(draft, "currentPassword", "Secret-pass-1-root"), 200)
	if !strings.Contains(got, `"enabled":true`) || !strings.Contains(got, `"enabledAt":"`) {
		t.Errorf("after switching on: %s", got)
	}
	// Switching off needs no re-authentication.
	if got := e.want("PUT", "/api/admin/inactivity", e.root, with(draft, "enabled", false), 200); !strings.Contains(got, `"enabled":false`) {
		t.Errorf("after switching off: %s", got)
	}
	// Exempt one account, then remove the mark.
	e.want("PUT", "/api/admin/users/"+itoa(e.catID)+"/inactivity-exempt", e.root, map[string]any{"exempt": true}, 200)
	if got := e.want("GET", "/api/admin/inactivity", e.root, nil, 200); !strings.Contains(got, `"username":"cat"`) {
		t.Errorf("cat not listed as exempt: %s", got)
	}
	e.want("PUT", "/api/admin/users/"+itoa(e.catID)+"/inactivity-exempt", e.root, map[string]any{"exempt": false}, 200)
	if got := e.want("GET", "/api/admin/inactivity", e.root, nil, 200); strings.Contains(got, `"username":"cat"`) {
		t.Errorf("cat still exempt: %s", got)
	}
	e.want("PUT", "/api/admin/users/99999/inactivity-exempt", e.root, map[string]any{"exempt": true}, 404)
	e.want("PUT", "/api/admin/users/"+itoa(e.catID)+"/inactivity-exempt", e.root, map[string]any{}, 422)
	e.want("PUT", "/api/admin/users/"+itoa(e.catID)+"/inactivity-exempt", e.root, map[string]any{"exempt": true, "extra": 1}, 400)
}
