package api_test

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
)

// adminReauthRoute is one destructive admin action: fresh() prepares a new
// target and returns the request, and ok is the success status.
type adminReauthRoute struct {
	name  string
	ok    int
	once  bool // a success cannot be repeated in the same test (rate limit, nothing left to remove)
	fresh func(t *testing.T, e *mailEnv, n int) (method, path string, body map[string]any)
}

func adminReauthRoutes() []adminReauthRoute {
	target := func(t *testing.T, e *mailEnv, n int) (string, string) {
		name := "target" + strconv.Itoa(n)
		registerUser(t, e.ts.URL, name, e.owner)
		return name, "/api/admin/users/" + userIDOf(t, e, name)
	}
	return []adminReauthRoute{
		{"grant admin", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			return "PATCH", p, map[string]any{"admin": true}
		}},
		{"create an administrator", http.StatusCreated, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			return "POST", "/api/admin/users", map[string]any{"username": "newadmin" + strconv.Itoa(n), "password": "Temp-password-1", "admin": true}
		}},
		{"delete user", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			name, p := target(t, e, n)
			return "DELETE", p, map[string]any{"confirm": name}
		}},
		{"issue reset link", http.StatusCreated, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			return "POST", p + "/reset-link", map[string]any{}
		}},
		{"reset two-step sign-in", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			return "POST", p + "/mfa/reset", map[string]any{}
		}},
		{"change another user's email", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			setAuthSetting(t, e.db, "email_policy", "optional")
			_, p := target(t, e, n)
			return "PATCH", p, map[string]any{"email": "new" + strconv.Itoa(n) + "@example.org"}
		}},
		{"change one's own email through the admin route", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			setAuthSetting(t, e.db, "email_policy", "optional")
			return "PATCH", "/api/admin/users/" + userIDOf(t, e, "owner"), map[string]any{"email": "own" + strconv.Itoa(n) + "@example.org"}
		}},
		{"remove another user's email", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			setAuthSetting(t, e.db, "email_policy", "optional")
			name, p := target(t, e, n)
			e.db.Exec(`UPDATE users SET email = ?, email_norm = ?, email_verified_at = 't' WHERE username = ?`, name+"@example.org", name+"@example.org", name)
			return "PATCH", p, map[string]any{"email": nil}
		}},
		{"demote another administrator", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			name, p := target(t, e, n)
			e.db.Exec(`UPDATE users SET admin = 1 WHERE username = ?`, name)
			return "PATCH", p, map[string]any{"admin": false}
		}},
		{"disable another administrator", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			name, p := target(t, e, n)
			e.db.Exec(`UPDATE users SET admin = 1 WHERE username = ?`, name)
			return "PATCH", p, map[string]any{"disabled": true}
		}},
		// #367 (design §12): every account action that locks someone out, signs them out or removes their data.
		{"disable a plain user", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			return "PATCH", p, map[string]any{"disabled": true}
		}},
		{"require a new password (signs them out)", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			return "PATCH", p, map[string]any{"mustChangePassword": true}
		}},
		{"sign one account out everywhere", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			return "POST", p + "/sessions/revoke", map[string]any{}
		}},
		{"remove a profile picture", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			name, p := target(t, e, n)
			if _, err := e.db.Exec(`INSERT INTO user_avatars (user_id, hash, updated_at) SELECT id, ?, 't' FROM users WHERE username = ?`,
				strings.Repeat("a", 32), name); err != nil {
				t.Fatal(err)
			}
			return "DELETE", p + "/avatar", map[string]any{}
		}},
		{"remove someone from a group", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			uid := p[len("/api/admin/users/"):]
			var g struct {
				Group struct {
					ID int64 `json:"id"`
				} `json:"group"`
			}
			r := doJSON(t, "POST", e.ts.URL, "/api/admin/groups", e.owner, map[string]any{"name": "Club " + strconv.Itoa(n)})
			decodeJSON(t, r, &g)
			gp := "/api/admin/groups/" + strconv.FormatInt(g.Group.ID, 10)
			if r := doJSON(t, "PUT", e.ts.URL, gp+"/members/"+uid, e.owner, map[string]any{"role": "member"}); r.StatusCode/100 != 2 {
				t.Fatalf("add member = %d", r.StatusCode)
			}
			return "DELETE", gp + "/members/" + uid, map[string]any{}
		}},
		{"turn two-step enforcement off", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			setAuthSetting(t, e.db, "mfa_enforced", "1")
			return "PATCH", "/api/admin/settings/auth", map[string]any{"mfaEnforced": false}
		}},
		{"allow sign-in by emailed code", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			setAuthSetting(t, e.db, "email_code_login", "0")
			return "PATCH", "/api/admin/settings/auth", map[string]any{"emailCodeLogin": true}
		}},
		{"open registration", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			setAuthSetting(t, e.db, "registration", "closed")
			return "PATCH", "/api/admin/settings/auth", map[string]any{"registration": "open"}
		}},
		{"lower the email policy", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			setAuthSetting(t, e.db, "email_policy", "required")
			return "PATCH", "/api/admin/settings/auth", map[string]any{"emailPolicy": "optional"}
		}},
		{"enforce two steps and sign everyone else out", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			setAuthSetting(t, e.db, "mfa_enforced", "0")
			return "PATCH", "/api/admin/settings/auth", map[string]any{"mfaEnforced": true, "signOutOthers": true}
		}},
		{"bulk sign-out (#316)", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			id, _ := strconv.ParseInt(p[len("/api/admin/users/"):], 10, 64)
			return "POST", "/api/admin/users/bulk", map[string]any{"scope": map[string]any{"userIds": []int64{id}}, "signOut": true}
		}},
		{"switch the inactive account policy on (#341)", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			e.db.Exec(`UPDATE inactivity_policy SET enabled = 0`)
			return "PUT", "/api/admin/inactivity", map[string]any{"enabled": true, "warnMonths": 11, "disableMonths": 0, "deleteMonths": 12, "exemptTokenHolders": true, "exemptGroups": []int64{}}
		}},
		{"save the mail settings", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			p := e.smtpPayload()
			delete(p, "currentPassword")
			p["fromName"] = "qinqin " + strconv.Itoa(n)
			return "PUT", "/api/admin/settings/smtp", p
		}},
		{"remove the mail settings", http.StatusNoContent, true, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			return "DELETE", "/api/admin/settings/smtp", map[string]any{}
		}},
		{"server backup", http.StatusOK, true, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			return "POST", "/api/admin/backup", map[string]any{"include": []string{"books"}}
		}},
		// #367 part 2 (design §12): the rest of the destructive admin actions.
		{"uninstall a pack", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			id := reauthDictPack(t, e, n)
			return "DELETE", "/api/admin/packs/dictionary/" + id, map[string]any{}
		}},
		{"uninstall a dictionary", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			id := reauthDictPack(t, e, n)
			var row string
			if err := e.db.QueryRow(`SELECT id FROM dictionaries WHERE pack_id = ?`, id).Scan(&row); err != nil {
				t.Fatal(err)
			}
			return "DELETE", "/api/admin/dictionaries/" + row, map[string]any{}
		}},
		{"uninstall a sentence pack", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			return "DELETE", "/api/admin/sentences/" + reauthSentencePack(t, e, n), map[string]any{}
		}},
		{"uninstall a level scheme", http.StatusNoContent, true, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			return "DELETE", "/api/admin/schemes/" + reauthScheme(t, e), map[string]any{}
		}},
		{"remove a language", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			code := []string{"pt", "fr", "it", "nl"}[n%4]
			if r := doJSON(t, "POST", e.ts.URL, "/api/admin/languages", e.owner, map[string]any{"code": code}); r.StatusCode/100 != 2 {
				t.Fatalf("register %s = %d", code, r.StatusCode)
			}
			return "DELETE", "/api/admin/languages/" + code, map[string]any{}
		}},
		{"remove a language's packs", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			return "DELETE", "/api/admin/language-packs/ja", map[string]any{}
		}},
		{"prune the safety backups", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			return "POST", "/api/admin/storage/backups/prune", map[string]any{}
		}},
		{"remove orphaned files", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			return "POST", "/api/admin/storage/orphans/remove", map[string]any{}
		}},
		{"clear a person's AI voice clips", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			return "DELETE", "/api/admin/storage" + p[len("/api/admin"):] + "/ai-audio", map[string]any{}
		}},
		{"take a shared deck down", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			uid, _ := strconv.ParseInt(p[len("/api/admin/users/"):], 10, 64)
			deck := seedSharedDeck(t, e.db, uid, nil, "Deck "+strconv.Itoa(n))
			return "DELETE", "/api/admin/shared-decks/" + strconv.FormatInt(deck, 10), map[string]any{}
		}},
		{"suspend an account from a report", http.StatusOK, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			_, p := target(t, e, n)
			uid := p[len("/api/admin/users/"):]
			var rid int64
			if err := e.db.QueryRow(`INSERT INTO reports (created_by, target_id, content_kind, content_id, reason, created_at)
				VALUES (NULL, ?, 'user', ?, 'spam', 't') RETURNING id`, uid, uid).Scan(&rid); err != nil {
				t.Fatal(err)
			}
			return "POST", "/api/admin/reports/" + strconv.FormatInt(rid, 10) + "/actions", map[string]any{"action": "suspend"}
		}},
		{"remove a shared AI endpoint", http.StatusNoContent, false, func(t *testing.T, e *mailEnv, n int) (string, string, map[string]any) {
			body := validCustom()
			body["name"] = "Gateway " + strconv.Itoa(n)
			r := doJSON(t, "POST", e.ts.URL, "/api/ai/custom-providers", e.owner, body)
			var sp struct {
				ID string `json:"id"`
			}
			decodeJSON(t, r, &sp)
			if r.StatusCode != http.StatusCreated {
				t.Fatalf("create endpoint = %d", r.StatusCode)
			}
			return "DELETE", "/api/ai/custom-providers/" + sp.ID, map[string]any{}
		}},
	}
}

func with(body map[string]any, kv ...any) map[string]any {
	out := map[string]any{}
	for k, v := range body {
		out[k] = v
	}
	for i := 0; i+1 < len(kv); i += 2 {
		out[kv[i].(string)] = kv[i+1]
	}
	return out
}

// Every destructive admin action asks for the acting administrator's own
// password and, from an administrator with an authenticator, a code: a
// stolen admin session alone (or with a phished password) is not enough.
func TestDestructiveAdminActionsAskAnAdminWithTwoFactorForACode(t *testing.T) {
	for _, rt := range adminReauthRoutes() {
		t.Run(rt.name, func(t *testing.T) {
			e := newReauthEnv(t, rt)
			secret, recovery := e.enrolTOTP(t, e.owner, "Secret-pass-1-owner")
			e.clk.advance(31 * time.Second) // the enrolment's code is spent for its step
			expect := func(label string, r *http.Response, status int, code string) {
				t.Helper()
				var eb errBody
				if code != "" {
					decodeJSON(t, r, &eb)
				}
				if r.StatusCode != status || eb.Error != code {
					t.Errorf("%s = %d %q, want %d %q", label, r.StatusCode, eb.Error, status, code)
				}
			}
			m, p, b := rt.fresh(t, e, 1)
			expect("no password", doJSON(t, m, e.ts.URL, p, e.owner, b), 422, "password_required")
			expect("no code", doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner")), 403, "code_invalid")
			expect("wrong code", doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner", "code", "000000")), 403, "code_invalid")
			expect("wrong password, right code", doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "wrong-password-x", "code", e.code(secret, 0))), 403, "wrong_password")
			expect("recovery code", doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner", "code", recovery[0])), rt.ok, "")
			if rt.once {
				return // the backup: one per minute (its authenticator code: TestAdminServerBackupAsksAnAdminWithTwoFactorForTheCode); the mail settings: removed
			}
			m, p, b = rt.fresh(t, e, 2)
			expect("used recovery code", doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner", "code", recovery[0])), 403, "code_invalid")
			code := e.code(secret, 0)
			expect("authenticator code", doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner", "code", code)), rt.ok, "")
			m, p, b = rt.fresh(t, e, 3)
			expect("the same authenticator code again", doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner", "code", code)), 403, "code_invalid")
		})
	}
}

// An administrator without an authenticator confirms with the password alone.
func TestDestructiveAdminActionsNeedOnlyThePasswordWithoutAnAuthenticator(t *testing.T) {
	for _, rt := range adminReauthRoutes() {
		t.Run(rt.name, func(t *testing.T) {
			e := newReauthEnv(t, rt)
			m, p, b := rt.fresh(t, e, 1)
			if r := doJSON(t, m, e.ts.URL, p, e.owner, b); r.StatusCode != 422 {
				t.Errorf("no password = %d", r.StatusCode)
			}
			if r := doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner")); r.StatusCode != rt.ok {
				t.Errorf("password = %d, want %d", r.StatusCode, rt.ok)
			}
		})
	}
}

// The review's probe: with nothing but a stolen admin session, mint a second
// administrator and use it to strip the owner's authenticator. The first
// step must fail and leave no account behind.
func TestAStolenAdminSessionAloneCannotMintAnAdministrator(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	var eb errBody
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users", e.owner, map[string]any{"username": "mallory", "password": "Temp-password-1", "admin": true})
	decodeJSON(t, r, &eb)
	if r.StatusCode != 422 || eb.Error != "password_required" {
		t.Fatalf("create admin with a session only = %d %q", r.StatusCode, eb.Error)
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username = 'mallory'`).Scan(&n)
	if n != 0 {
		t.Fatal("the refused administrator exists")
	}
	// a plain user still needs no re-authentication
	if r := doJSON(t, "POST", e.ts.URL, "/api/admin/users", e.owner, map[string]any{"username": "plainuser", "password": "Temp-password-1"}); r.StatusCode != 201 {
		t.Errorf("create a plain user = %d", r.StatusCode)
	}
}

// The review's takeover chain: with only a stolen admin session, point an
// account's address (another user's, or the administrator's own, which would
// then also hand over the re-authentication password) at the attacker and
// ask for a reset link. The address change must be refused and nothing mailed.
func TestAStolenAdminSessionCannotRedirectAnAccountsResetMail(t *testing.T) {
	for _, who := range []string{"owner", "bobby"} {
		t.Run(who, func(t *testing.T) {
			e := newMailEnv(t, mailOpts{configure: true})
			setAuthSetting(t, e.db, "email_policy", "optional")
			registerUser(t, e.ts.URL, "bobby", e.owner)
			var eb errBody
			r := doJSON(t, "PATCH", e.ts.URL, "/api/admin/users/"+userIDOf(t, e, who), e.owner, map[string]any{"email": "evil@attacker.test"})
			decodeJSON(t, r, &eb)
			if r.StatusCode != 422 || eb.Error != "password_required" {
				t.Fatalf("address change with a session only = %d %q", r.StatusCode, eb.Error)
			}
			var stored sql.NullString
			e.db.QueryRow(`SELECT email FROM users WHERE username = ?`, who).Scan(&stored)
			if stored.Valid {
				t.Fatalf("address stored: %q", stored.String)
			}
			doJSON(t, "POST", e.ts.URL, "/api/auth/reset-request", "", map[string]any{"login": who})
			e.noMoreMails(t, 0)
		})
	}
}

// Changes that only tighten, or touch a plain user, keep working with the
// session alone (docs/contracts/auth/admin-reauth.json has the full rule).
func TestTighteningAdminChangesNeedNoReauth(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	registerUser(t, e.ts.URL, "bobby", e.owner)
	bob := "/api/admin/users/" + userIDOf(t, e, "bobby")
	for _, c := range []struct {
		method, path string
		body         map[string]any
	}{
		{"PATCH", bob, map[string]any{"disabled": false}},
		{"PATCH", "/api/admin/settings/auth", map[string]any{"mfaEnforced": true}},
		{"PATCH", "/api/admin/settings/auth", map[string]any{"emailCodeLogin": false}},
		{"PATCH", "/api/admin/settings/auth", map[string]any{"registration": "closed", "emailPolicy": "required"}},
	} {
		if r := doJSON(t, c.method, e.ts.URL, c.path, e.owner, c.body); r.StatusCode != 200 {
			t.Errorf("%s %s %v = %d", c.method, c.path, c.body, r.StatusCode)
		}
	}
}

// Wrong re-authentication codes have their own budget: they cannot lock the
// administrator out of signing in (the sign-in code budget is untouched), and
// they are still limited.
func TestWrongReauthCodesDoNotSpendTheSignInCodeBudget(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	secret, _ := e.enrolTOTP(t, e.owner, "Secret-pass-1-owner")
	e.clk.advance(31 * time.Second)
	registerUser(t, e.ts.URL, "bobby", e.owner)
	path := "/api/admin/users/" + userIDOf(t, e, "bobby") + "/reset-link"
	for i := 0; i < 10; i++ {
		if r := doJSON(t, "POST", e.ts.URL, path, e.owner, map[string]any{"currentPassword": "Secret-pass-1-owner", "code": "000000"}); r.StatusCode != 403 {
			t.Fatalf("wrong code %d = %d", i+1, r.StatusCode)
		}
	}
	if r := doJSON(t, "POST", e.ts.URL, path, e.owner, map[string]any{"currentPassword": "Secret-pass-1-owner", "code": "000000"}); r.StatusCode != 429 {
		t.Errorf("11th wrong reauth code = %d, want 429", r.StatusCode)
	}
	st, body := e.loginAs(t, "owner")
	if st != 200 || body["status"] != "mfa_required" {
		t.Fatalf("login = %d %v", st, body)
	}
	if st, body := e.mfaStep(t, body["challenge"].(string), "totp", e.code(secret, 0)); st != 200 || body["status"] != "ok" {
		t.Errorf("sign-in after wrong reauth codes = %d %v", st, body)
	}
}

// #330 review accounts-1: an administrator whose second step is a passkey
// (no authenticator) is asked for more than the password on every
// re-authenticated route: a recovery code with the password, or a passkey
// confirmation (the same rule as the bulk actions). A stolen admin session
// plus a phished password is not enough.
func TestPasskeyAdminReauthNeedsMoreThanThePassword(t *testing.T) {
	for _, rt := range adminReauthRoutes() {
		t.Run(rt.name, func(t *testing.T) {
			e := newReauthEnv(t, rt)
			ownerID, _ := strconv.ParseInt(userIDOf(t, e, "owner"), 10, 64)
			if _, err := e.db.Exec(`INSERT INTO passkeys (user_id, credential_id, public_key, sign_count, name, created_at)
				VALUES (?, x'0102030405060708090a0b0c0d0e0f10', x'02', 0, 'key', 't')`, ownerID); err != nil {
				t.Fatal(err)
			}
			codes, err := auth.NewRecoveryCodes(context.Background(), e.db, ownerID)
			if err != nil {
				t.Fatal(err)
			}
			m, p, b := rt.fresh(t, e, 1)
			var eb errBody
			r := doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner"))
			decodeJSON(t, r, &eb)
			if r.StatusCode != 403 || eb.Error != "code_invalid" {
				t.Errorf("password alone = %d %q, want 403 code_invalid", r.StatusCode, eb.Error)
			}
			r = doJSON(t, m, e.ts.URL, p, e.owner, with(b, "passkeyConfirmation", "not-a-confirmation"))
			decodeJSON(t, r, &eb)
			if r.StatusCode != 403 || eb.Error != "confirmation_invalid" {
				t.Errorf("unknown passkey confirmation = %d %q, want 403 confirmation_invalid", r.StatusCode, eb.Error)
			}
			if r := doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner", "code", codes[0])); r.StatusCode != rt.ok {
				t.Errorf("password + recovery code = %d, want %d", r.StatusCode, rt.ok)
			}
		})
	}
}

// #367: every re-authenticated admin action is in the activity log: a
// success leaves a new row naming the acting administrator.
func TestEveryReauthenticatedAdminActionIsLogged(t *testing.T) {
	for _, rt := range adminReauthRoutes() {
		t.Run(rt.name, func(t *testing.T) {
			if rt.name == "server backup" {
				t.Skip("logged when the backup is downloaded (server_backup_created, TestAdminServerBackup*)")
			}
			e := newReauthEnv(t, rt)
			m, p, b := rt.fresh(t, e, 1)
			var before, after int
			ownerID := userIDOf(t, e, "owner")
			e.db.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM auth_audit`).Scan(&before)
			if r := doJSON(t, m, e.ts.URL, p, e.owner, with(b, "currentPassword", "Secret-pass-1-owner")); r.StatusCode != rt.ok {
				t.Fatalf("action = %d, want %d", r.StatusCode, rt.ok)
			}
			e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE id > ? AND actor_id = ?`, before, ownerID).Scan(&after)
			if after == 0 {
				t.Errorf("no activity log row for %s %s", m, p)
			}
		})
	}
}
