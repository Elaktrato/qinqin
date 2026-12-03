package api_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/auth"
)

// The stored policy (#316) is what /api/auth/options shows and what every
// new password meets; a refusal lists the failed rules.
func TestPasswordPolicyOptionsAndRefusal(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	var opts map[string]any
	decodeJSON(t, doJSON(t, "GET", e.ts.URL, "/api/auth/options", "", nil), &opts)
	pol, _ := opts["passwordPolicy"].(map[string]any)
	// No list is bundled: without one the common check is skipped and said so.
	if opts["passwordMinLength"] != 12.0 || pol["minLength"] != 12.0 || pol["notCommon"] != false || pol["special"] != true {
		t.Fatalf("options = %v", opts)
	}
	var eb struct {
		Error, Message string
		Rules          []string
	}
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users", e.owner, map[string]any{"username": "dora", "password": "alllowercase-123"})
	decodeJSON(t, r, &eb)
	if r.StatusCode != 422 || eb.Error != "weak_password" || !reflect.DeepEqual(eb.Rules, []string{"upper"}) || eb.Message != "Use at least one uppercase letter." {
		t.Fatalf("weak = %d %+v", r.StatusCode, eb)
	}

	// The administrator raises the minimum; lowering it below the floor is refused.
	r = doJSON(t, "PATCH", e.ts.URL, "/api/admin/settings/auth", e.owner, map[string]any{"passwordMinLength": 11})
	decodeJSON(t, r, &eb)
	if r.StatusCode != 422 || eb.Error != "invalid_setting" {
		t.Fatalf("min 11 = %d %+v", r.StatusCode, eb)
	}
	var set map[string]any
	r = doJSON(t, "PATCH", e.ts.URL, "/api/admin/settings/auth", e.owner, map[string]any{"passwordMinLength": 16})
	decodeJSON(t, r, &set)
	if r.StatusCode != 200 || set["passwordMinLength"] != 16.0 || set["passwordMaxAgeDays"] != 0.0 {
		t.Fatalf("raise = %d %v", r.StatusCode, set)
	}
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/users", e.owner, map[string]any{"username": "dora", "password": "Correct-Horse-7"})
	decodeJSON(t, r, &eb)
	if r.StatusCode != 422 || !reflect.DeepEqual(eb.Rules, []string{"length"}) || eb.Message != "Use at least 16 characters." {
		t.Fatalf("15 of 16 = %d %+v", r.StatusCode, eb)
	}
	// Lowering it again needs the administrator's password.
	r = doJSON(t, "PATCH", e.ts.URL, "/api/admin/settings/auth", e.owner, map[string]any{"passwordMinLength": 12})
	decodeJSON(t, r, &eb)
	if r.StatusCode != 422 || eb.Error != "password_required" {
		t.Fatalf("lower without reauth = %d %+v", r.StatusCode, eb)
	}
	if r := doJSON(t, "PATCH", e.ts.URL, "/api/admin/settings/auth", e.owner, with(ownerReauth, "passwordMinLength", 12)); r.StatusCode != 200 {
		t.Fatalf("lower with reauth = %d", r.StatusCode)
	}
	var field string
	e.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'settings_changed' ORDER BY id DESC LIMIT 1`).Scan(&field)
	if field != `{"field":"passwordMinLength","to":12}` {
		t.Errorf("audit detail = %s", field)
	}
}

// With a list installed (QINQIN_COMMON_PASSWORDS_FILE), options says so, the
// admin settings show its size, and a listed password is refused.
func TestCommonPasswordListWhenInstalled(t *testing.T) {
	list, err := auth.LoadCommonPasswords(strings.NewReader("password1234\nqwerty123456\n"))
	if err != nil {
		t.Fatal(err)
	}
	e := newMailEnv(t, mailOpts{configure: true, apiOpts: []api.Option{api.WithCommonPasswords(list)}})
	var opts map[string]any
	decodeJSON(t, doJSON(t, "GET", e.ts.URL, "/api/auth/options", "", nil), &opts)
	if opts["passwordPolicy"].(map[string]any)["notCommon"] != true {
		t.Errorf("options = %v", opts)
	}
	var set struct {
		CommonPasswords struct {
			Installed bool
			Entries   int
		}
	}
	decodeJSON(t, doJSON(t, "GET", e.ts.URL, "/api/admin/settings/auth", e.owner, nil), &set)
	if !set.CommonPasswords.Installed || set.CommonPasswords.Entries != 2 {
		t.Errorf("settings = %+v", set)
	}
	var eb struct {
		Error string
		Rules []string
	}
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users", e.owner, map[string]any{"username": "dora", "password": "Password1234!"})
	decodeJSON(t, r, &eb)
	if r.StatusCode != 422 || !reflect.DeepEqual(eb.Rules, []string{"notCommon"}) {
		t.Fatalf("common = %d %+v", r.StatusCode, eb)
	}
}

// A sign-in after the maximum age answers password_change_required, and the
// new session may set the new password without the old one.
func TestPasswordMaxAgeAtSignIn(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	registerUser(t, e.ts.URL, "bobby", e.owner)
	if r := doJSON(t, "PATCH", e.ts.URL, "/api/admin/settings/auth", e.owner, map[string]any{"passwordMaxAgeDays": 90}); r.StatusCode != 200 {
		t.Fatalf("set max age = %d", r.StatusCode)
	}
	e.db.Exec(`UPDATE users SET password_changed_at = ? WHERE username = 'bobby'`, time.Now().AddDate(0, 0, -91).UTC().Format(time.RFC3339))
	st, body := e.loginAs(t, "bobby")
	if st != 200 || body["status"] != "password_change_required" {
		t.Fatalf("sign-in = %d %v", st, body["status"])
	}
	tok, _ := body["token"].(string)
	if r := doJSON(t, "POST", e.ts.URL, "/api/account/password", tok, map[string]any{"newPassword": "Brand-New-Pass-9"}); r.StatusCode != 200 && r.StatusCode != 204 {
		t.Fatalf("change = %d", r.StatusCode)
	}
	if st, body := loginRaw(t, e.ts.URL, "bobby", "Brand-New-Pass-9"); st != 200 || body["status"] != "ok" {
		t.Errorf("after the change = %d %v", st, body["status"])
	}
}
