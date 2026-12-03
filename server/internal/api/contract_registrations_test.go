package api_test

import (
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/auth"
)

// docs/contracts/auth/registrations.json against a running server (#321).
func TestRegistrationsContractFixturesMatchTheServer(t *testing.T) {
	p := api.DefaultAuthPolicy()
	p.Client.Burst = 1000
	ts, sqlDB := newPolicyServer(t, api.WithAuthPolicy(p))
	alice := registerUser(t, ts.URL, "alice", "")
	sqlDB.Exec(`UPDATE auth_settings SET registration = 'approval', email_policy = 'optional'`)
	const pw = "Long-enough-pw1"
	var first int64
	id := func(n int64) string { return strconv.FormatInt(n, 10) }
	runCases(t, "registrations.json", []string{"submit", "pending_login", "username_taken", "list", "invalid_message", "approve", "not_found", "deny", "queue_full"}, map[string]func() (int, any){
		"submit": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/auth/register", "", map[string]any{"username": "newbie", "password": pw, "email": "newbie@example.org"})
		},
		"pending_login": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/auth/login", "", map[string]any{"username": "newbie", "password": pw})
		},
		"username_taken": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/auth/register", "", map[string]any{"username": "NewBie", "password": pw})
		},
		"list": func() (int, any) {
			st, body := callJSON(t, ts, "GET", "/api/admin/registrations", alice, nil)
			if m, ok := body.(map[string]any); ok {
				first = int64(m["requests"].([]any)[0].(map[string]any)["id"].(float64))
			}
			return st, body
		},
		"invalid_message": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/admin/registrations/"+id(first)+"/deny", alice, map[string]any{"message": strings.Repeat("x", 501)})
		},
		"approve": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/admin/registrations/"+id(first)+"/approve", alice, map[string]any{"groupIds": []int{}, "message": "Welcome!"})
		},
		"not_found": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/admin/registrations/"+id(first)+"/approve", alice, map[string]any{})
		},
		"deny": func() (int, any) {
			callJSON(t, ts, "POST", "/api/auth/register", "", map[string]any{"username": "second", "password": pw})
			_, body := callJSON(t, ts, "GET", "/api/admin/registrations", alice, nil)
			second := int64(body.(map[string]any)["requests"].([]any)[0].(map[string]any)["id"].(float64))
			return callJSON(t, ts, "POST", "/api/admin/registrations/"+id(second)+"/deny", alice, map[string]any{"message": "Sorry, this server is for our class only."})
		},
		"queue_full": func() (int, any) {
			for i := range auth.MaxWaitingRegistrations {
				name := "q" + strconv.Itoa(i)
				sqlDB.Exec(`INSERT INTO registration_requests (username, username_key, hash, created_at, expires_at)
					VALUES (?, ?, 'h', '2026-01-01T00:00:00Z', '2999-01-01T00:00:00Z')`, name, name)
			}
			return callJSON(t, ts, "POST", "/api/auth/register", "", map[string]any{"username": "onemore", "password": pw})
		},
	}, false)
}
