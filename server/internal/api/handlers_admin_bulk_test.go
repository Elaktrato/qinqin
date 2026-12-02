package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/auth"
)

// bulkEnv: the owner (administrator, signed in twice), bobby (two sessions,
// a token, a verified address) and carol (one session, no token, no address).
func bulkEnv(t *testing.T) (*mailEnv, map[string]int64) {
	t.Helper()
	e := newMailEnv(t, mailOpts{configure: true})
	registerUser(t, e.ts.URL, "bobby", e.owner)
	registerUser(t, e.ts.URL, "carol", e.owner)
	login(t, e.ts.URL, "bobby")
	login(t, e.ts.URL, "owner") // the owner's second session
	ids := map[string]int64{}
	for _, n := range []string{"owner", "bobby", "carol"} {
		id, _ := strconv.ParseInt(userIDOf(t, e, n), 10, 64)
		ids[n] = id
	}
	if _, _, err := auth.CreateToken(context.Background(), e.db, ids["bobby"], auth.TokenRequest{Name: "script", Scope: "read", ExpiresInDays: 30}); err != nil {
		t.Fatal(err)
	}
	e.db.Exec(`UPDATE users SET email = 'bobby@example.org', email_norm = 'bobby@example.org', email_verified_at = 't' WHERE id = ?`, ids["bobby"])
	return e, ids
}

func (e *mailEnv) tokenCount(t *testing.T, user string) int {
	t.Helper()
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM access_tokens WHERE user_id = (SELECT id FROM users WHERE username = ?)`, user).Scan(&n)
	return n
}

func (e *mailEnv) mustChange(t *testing.T, user string) bool {
	t.Helper()
	var n int
	e.db.QueryRow(`SELECT must_change_password FROM users WHERE username = ?`, user).Scan(&n)
	return n != 0
}

func bulkBody(scope map[string]any, kv ...any) map[string]any {
	return with(map[string]any{"scope": scope, "currentPassword": "Secret-pass-1-owner"}, kv...)
}

var allScope = map[string]any{"all": true}

func TestBulkPreviewCountsWhatTheActionReaches(t *testing.T) {
	e, ids := bulkEnv(t)
	var p map[string]any
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk/preview", e.owner, map[string]any{"scope": allScope})
	decodeJSON(t, r, &p)
	// sessions: bobby 2 (register + login), carol 1, the owner's second one;
	// never the owner's current session.
	want := map[string]float64{"users": 3, "sessions": float64(e.sessionCount(t, "bobby") + e.sessionCount(t, "carol") + e.sessionCount(t, "owner") - 1),
		"tokens": 1, "tokenOwners": 1, "reachableByEmail": 1}
	for k, v := range want {
		if p[k] != v {
			t.Errorf("preview %s = %v, want %v (%v)", k, p[k], v, p)
		}
	}
	if p["includesSelf"] != true || p["mail"].(map[string]any)["configured"] != true {
		t.Errorf("preview = %v", p)
	}
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk/preview", e.owner, map[string]any{"scope": map[string]any{"userIds": []int64{ids["carol"]}}})
	decodeJSON(t, r, &p)
	if p["users"] != 1.0 || p["tokens"] != 0.0 || p["includesSelf"] != false {
		t.Errorf("selected preview = %v", p)
	}
}

// Require a change for everyone: every other account is flagged, signed out
// and loses its tokens; the acting administrator keeps the current session,
// is not flagged, and loses only the other session; the next password
// sign-in is restricted to the change; one audit row per account and one for
// the action; the verified address is told.
func TestBulkRequirePasswordChangeForEveryone(t *testing.T) {
	e, _ := bulkEnv(t)
	var out map[string]any
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(allScope, "requirePasswordChange", true, "notify", true))
	decodeJSON(t, r, &out)
	if r.StatusCode != 200 || out["users"] != 3.0 || out["skippedSelf"] != true || out["tokens"] != 1.0 || out["emailsQueued"] != 1.0 {
		t.Fatalf("bulk = %d %v", r.StatusCode, out)
	}
	if !e.mustChange(t, "bobby") || !e.mustChange(t, "carol") || e.mustChange(t, "owner") {
		t.Error("flags: want bobby and carol, not the owner")
	}
	if e.sessionCount(t, "bobby") != 0 || e.sessionCount(t, "carol") != 0 || e.tokenCount(t, "bobby") != 0 {
		t.Error("bobby or carol kept a session or a token")
	}
	if e.sessionCount(t, "owner") != 1 {
		t.Errorf("owner sessions = %d, want only the current one", e.sessionCount(t, "owner"))
	}
	if r := doJSON(t, "GET", e.ts.URL, "/api/auth/me", e.owner, nil); r.StatusCode != 200 {
		t.Errorf("the acting administrator's session = %d", r.StatusCode)
	}
	if st, body := loginRaw(t, e.ts.URL, "bobby", "Secret-pass-1-bobby"); st != 200 || body["status"] != "password_change_required" {
		t.Errorf("bobby's sign-in = %d %v", st, body["status"])
	}
	var forced, summary int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'password_change_forced'`).Scan(&forced)
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'bulk_password_change_forced' AND detail LIKE '%"scope":"all"%'`).Scan(&summary)
	if forced != 2 || summary != 1 {
		t.Errorf("audit: %d per-account rows, %d summary rows", forced, summary)
	}
	m := e.waitMails(t, 1)
	if m[0].To != "bobby@example.org" || !strings.Contains(m[0].Subject, "new qinqin password") || !strings.Contains(m[0].Body, "Passkeys keep working") {
		t.Errorf("mail = %+v", m[0])
	}
	e.noMoreMails(t, 1)
}

// A forced change keeps the second step: a password sign-in of an account
// with an authenticator is still asked for the code first.
func TestBulkPasswordChangeKeepsTheSecondStep(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	e.totpUser(t)
	if r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(allScope, "requirePasswordChange", true)); r.StatusCode != 200 {
		t.Fatalf("bulk = %d", r.StatusCode)
	}
	if st, body := e.loginAs(t, "bobby"); st != 200 || body["status"] != "mfa_required" {
		t.Errorf("sign-in = %d %v, want the second step first", st, body["status"])
	}
}

func TestBulkSignOutWithAndWithoutTokens(t *testing.T) {
	e, _ := bulkEnv(t)
	var out map[string]any
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(allScope, "signOut", true, "notify", true))
	decodeJSON(t, r, &out)
	if r.StatusCode != 200 || out["tokens"] != 0.0 || out["skippedSelf"] != false {
		t.Fatalf("sign-out = %d %v", r.StatusCode, out)
	}
	if e.sessionCount(t, "bobby") != 0 || e.sessionCount(t, "carol") != 0 || e.sessionCount(t, "owner") != 1 {
		t.Error("sessions left beyond the owner's current one")
	}
	if e.tokenCount(t, "bobby") != 1 || e.mustChange(t, "bobby") {
		t.Error("a plain sign-out revoked the token or flagged the account")
	}
	m := e.waitMails(t, 1)
	if !strings.Contains(m[0].Subject, "signed out") || strings.Contains(m[0].Body, "access tokens") {
		t.Errorf("mail = %+v", m[0])
	}
	login(t, e.ts.URL, "bobby")
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(allScope, "signOut", true, "revokeTokens", true))
	decodeJSON(t, r, &out)
	if r.StatusCode != 200 || out["tokens"] != 1.0 || e.tokenCount(t, "bobby") != 0 || e.sessionCount(t, "bobby") != 0 {
		t.Errorf("sign-out with tokens = %d %v", r.StatusCode, out)
	}
	var summary int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'bulk_signed_out'`).Scan(&summary)
	if summary != 2 {
		t.Errorf("bulk_signed_out rows = %d", summary)
	}
	e.noMoreMails(t, 1) // notify was off the second time
}

func TestBulkSelectedUsers(t *testing.T) {
	e, ids := bulkEnv(t)
	expect := func(label string, scope map[string]any, status int, code string) {
		t.Helper()
		var eb errBody
		r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(scope, "requirePasswordChange", true))
		if code != "" {
			decodeJSON(t, r, &eb)
		}
		if r.StatusCode != status || eb.Error != code {
			t.Errorf("%s = %d %q, want %d %q", label, r.StatusCode, eb.Error, status, code)
		}
	}
	expect("unknown id", map[string]any{"userIds": []int64{ids["carol"], 99999}}, 404, "not_found")
	expect("empty", map[string]any{"userIds": []int64{}}, 422, "invalid_selection")
	expect("repeated id", map[string]any{"userIds": []int64{ids["carol"], ids["carol"]}}, 422, "invalid_selection")
	expect("all and ids", map[string]any{"all": true, "userIds": []int64{ids["carol"]}}, 422, "invalid_selection")
	if e.mustChange(t, "carol") {
		t.Fatal("a refused selection changed an account")
	}
	expect("carol only", map[string]any{"userIds": []int64{ids["carol"]}}, 200, "")
	if !e.mustChange(t, "carol") || e.mustChange(t, "bobby") || e.sessionCount(t, "bobby") == 0 {
		t.Error("the selection reached the wrong accounts")
	}
	var eb errBody
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(allScope))
	decodeJSON(t, r, &eb)
	if r.StatusCode != 422 || eb.Error != "invalid_selection" {
		t.Errorf("no action = %d %q", r.StatusCode, eb.Error)
	}
}

// #313: a group scope reaches the group's active members only; an unknown
// group is 404, an empty one or a scope with two kinds 422.
func TestBulkGroupScope(t *testing.T) {
	e, ids := bulkEnv(t)
	at := "2026-12-01T00:00:00Z"
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class', 'class', ?, ?), (8, 'Empty', 'empty', ?, ?)`, at, at, at, at)
	mustExec(`INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at) VALUES (7, ?, 'member', 'active', 1, ?, ?)`, ids["carol"], at, at)
	mustExec(`INSERT INTO group_members (group_id, user_id, role, status, created_at) VALUES (7, ?, 'member', 'pending', ?)`, ids["bobby"], at)
	var p map[string]any
	decodeJSON(t, doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk/preview", e.owner, map[string]any{"scope": map[string]any{"groupId": 7}}), &p)
	if p["users"] != 1.0 {
		t.Errorf("group preview = %v, want only the active member", p)
	}
	var eb errBody
	for _, c := range []struct {
		scope  map[string]any
		status int
		code   string
	}{
		{map[string]any{"groupId": 99}, 404, "not_found"},
		{map[string]any{"groupId": 8}, 422, "invalid_selection"},
		{map[string]any{"groupId": 7, "all": true}, 422, "invalid_selection"},
	} {
		r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(c.scope, "requirePasswordChange", true))
		decodeJSON(t, r, &eb)
		if r.StatusCode != c.status || eb.Error != c.code {
			t.Errorf("%v = %d %q, want %d %q", c.scope, r.StatusCode, eb.Error, c.status, c.code)
		}
	}
	if r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(map[string]any{"groupId": 7}, "requirePasswordChange", true)); r.StatusCode != 200 {
		t.Fatalf("group = %d", r.StatusCode)
	}
	if !e.mustChange(t, "carol") || e.mustChange(t, "bobby") {
		t.Error("the group action reached the wrong accounts (a pending invitee is not a member)")
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'bulk_password_change_forced' AND detail LIKE '%"scope":"group"%'`).Scan(&n)
	if n != 1 {
		t.Errorf("group audit rows = %d", n)
	}
}

func TestBulkIsForAdministratorsOnly(t *testing.T) {
	e, _ := bulkEnv(t)
	bob := login(t, e.ts.URL, "bobby")
	for _, p := range []string{"/api/admin/users/bulk", "/api/admin/users/bulk/preview"} {
		// Admin routes answer an anonymous caller 403 forbidden (requireAdmin).
		if r := doJSON(t, "POST", e.ts.URL, p, "", bulkBody(allScope, "signOut", true)); r.StatusCode != 403 {
			t.Errorf("anonymous %s = %d", p, r.StatusCode)
		}
		if r := doJSON(t, "POST", e.ts.URL, p, bob, bulkBody(allScope, "signOut", true)); r.StatusCode != 403 {
			t.Errorf("plain user %s = %d", p, r.StatusCode)
		}
	}
	if e.sessionCount(t, "owner") != 2 {
		t.Error("a refused request signed someone out")
	}
}

func TestBulkNeedsReauthenticationAndIsThrottled(t *testing.T) {
	e, _ := bulkEnv(t)
	var eb errBody
	b := bulkBody(allScope, "signOut", true)
	delete(b, "currentPassword")
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, b)
	decodeJSON(t, r, &eb)
	if r.StatusCode != 422 || eb.Error != "password_required" || e.sessionCount(t, "carol") == 0 {
		t.Fatalf("no password = %d %q", r.StatusCode, eb.Error)
	}
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, with(b, "currentPassword", "wrong-password-x"))
	decodeJSON(t, r, &eb)
	if r.StatusCode != 403 || eb.Error != "wrong_password" {
		t.Fatalf("wrong password = %d %q", r.StatusCode, eb.Error)
	}
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, with(b, "passkeyConfirmation", "not-a-confirmation"))
	decodeJSON(t, r, &eb)
	if r.StatusCode != 403 || eb.Error != "confirmation_invalid" {
		t.Fatalf("unknown passkey confirmation = %d %q", r.StatusCode, eb.Error)
	}
	for i := 0; i < 5; i++ {
		if r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(allScope, "signOut", true)); r.StatusCode != 200 {
			t.Fatalf("run %d = %d", i+1, r.StatusCode)
		}
	}
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(allScope, "signOut", true))
	decodeJSON(t, r, &eb)
	if r.StatusCode != http.StatusTooManyRequests || eb.Error != "rate_limited" {
		t.Errorf("sixth run = %d %q", r.StatusCode, eb.Error)
	}
	if r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk/preview", e.owner, map[string]any{"scope": allScope}); r.StatusCode != 200 {
		t.Errorf("preview after the budget = %d, want free", r.StatusCode)
	}
}

// An administrator whose second step is a passkey gives the password plus a
// recovery code (or a passkey confirmation): the password alone is refused.
func TestBulkAsksAPasskeyAdministratorForMoreThanThePassword(t *testing.T) {
	e, ids := bulkEnv(t)
	if _, err := e.db.Exec(`INSERT INTO passkeys (user_id, credential_id, public_key, sign_count, name, created_at)
		VALUES (?, x'0102030405060708090a0b0c0d0e0f10', x'02', 0, 'key', 't')`, ids["owner"]); err != nil {
		t.Fatal(err)
	}
	codes, err := auth.NewRecoveryCodes(context.Background(), e.db, ids["owner"])
	if err != nil {
		t.Fatal(err)
	}
	var eb errBody
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(allScope, "signOut", true))
	decodeJSON(t, r, &eb)
	if r.StatusCode != 403 || eb.Error != "code_invalid" {
		t.Fatalf("password alone = %d %q", r.StatusCode, eb.Error)
	}
	if r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/bulk", e.owner, bulkBody(allScope, "signOut", true, "code", codes[0])); r.StatusCode != 200 {
		t.Errorf("password + recovery code = %d", r.StatusCode)
	}
}

// docs/contracts/auth/admin-bulk.json: every case answers its status, the
// refusals their exact body, the successes the same keys.
func TestBulkContractFixtures(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/auth/admin-bulk.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	for name, c := range fx {
		if strings.HasPrefix(name, "_") {
			continue
		}
		t.Run(name, func(t *testing.T) {
			e, ids := bulkEnv(t)
			var cs struct {
				Request struct {
					Method, Path string
					Body         map[string]any
				}
				Status int
				Body   map[string]any
			}
			if err := json.Unmarshal(c, &cs); err != nil {
				t.Fatal(err)
			}
			b := cs.Request.Body
			for k, v := range b {
				if s, ok := v.(string); ok && strings.HasPrefix(s, "<") {
					delete(b, k)
				}
			}
			if _, ok := cs.Request.Body["passkeyConfirmation"]; ok || name == "sign_out_selected" {
				delete(b, "passkeyConfirmation")
			}
			if name != "reauth" && cs.Request.Path == "/api/admin/users/bulk" {
				b["currentPassword"] = "Secret-pass-1-owner"
			}
			if sc, ok := b["scope"].(map[string]any); ok {
				if list, ok := sc["userIds"].([]any); ok && len(list) == 2 && list[1] != 99999.0 {
					sc["userIds"] = []int64{ids["bobby"], ids["carol"]}
				} else if ok && len(list) == 2 {
					sc["userIds"] = []int64{ids["bobby"], 99999}
				}
			}
			var got map[string]any
			r := doJSON(t, cs.Request.Method, e.ts.URL, cs.Request.Path, e.owner, b)
			decodeJSON(t, r, &got)
			if r.StatusCode != cs.Status {
				t.Fatalf("status %d %v, want %d", r.StatusCode, got, cs.Status)
			}
			if _, isErr := cs.Body["error"]; isErr {
				if !reflect.DeepEqual(got, cs.Body) {
					t.Errorf("body %v, want %v", got, cs.Body)
				}
				return
			}
			for k := range cs.Body {
				if _, ok := got[k]; !ok {
					t.Errorf("answer lacks %s: %v", k, got)
				}
			}
			for k := range got {
				if _, ok := cs.Body[k]; !ok {
					t.Errorf("answer has %s, not in the fixture", k)
				}
			}
		})
	}
}
