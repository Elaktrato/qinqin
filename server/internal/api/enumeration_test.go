package api_test

import (
	"database/sql"
	"encoding/json"
	"testing"
)

// #325 finding 1 (handed on by #323): an address belongs to the account that
// proved it. Registration and an email change answer the same for an address
// another account uses as for a free one; the conflict is told only to whoever
// enters the code from the mailbox.

// enumEnv: mail works, registration is open, addresses are optional, and
// alice owns (has verified) alice@example.org.
func enumEnv(t *testing.T) *mailEnv {
	t.Helper()
	e := newMailEnv(t, mailOpts{configure: true})
	setAuthSetting(t, e.db, "email_policy", "optional")
	setAuthSetting(t, e.db, "registration", "open")
	registerUser(t, e.ts.URL, "alice", e.owner)
	if _, err := e.db.Exec(`UPDATE users SET email = 'alice@example.org', email_norm = 'alice@example.org',
		email_verified_at = '2026-01-01T00:00:00Z' WHERE username = 'alice'`); err != nil {
		t.Fatal(err)
	}
	return e
}

func emailOf(t *testing.T, sqlDB *sql.DB, user string) (email string, verified bool) {
	t.Helper()
	var at sql.NullString
	if err := sqlDB.QueryRow(`SELECT COALESCE(email, ''), email_verified_at FROM users WHERE username = ?`, user).Scan(&email, &at); err != nil {
		t.Fatal(err)
	}
	return email, at.Valid
}

// answerShape is a JSON answer with every value replaced by its type, so two
// answers can be compared without their ids and names.
func answerShape(t *testing.T, raw []byte) string {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	var walk func(any) any
	walk = func(v any) any {
		switch x := v.(type) {
		case map[string]any:
			out := map[string]any{}
			for k, w := range x {
				out[k] = walk(w)
			}
			return out
		case []any:
			out := []any{}
			for _, w := range x {
				out = append(out, walk(w))
			}
			return out
		case nil:
			return "null"
		default:
			return typeName(x)
		}
	}
	b, _ := json.Marshal(walk(v))
	return string(b)
}

func typeName(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "bool"
	}
	return "other"
}

func TestRegistrationDoesNotTellWhetherAnAddressHasAnAccount(t *testing.T) {
	e := enumEnv(t)
	reg := func(name, email string) (int, []byte) {
		return regRaw(t, e.ts, "", map[string]any{"username": name, "password": "Long-enough-pw1", "email": email})
	}
	stFree, free := reg("probe1", "nobody@example.org")
	stTaken, taken := reg("probe2", "Alice@Example.org")
	if stFree != 201 || stTaken != stFree || answerShape(t, taken) != answerShape(t, free) {
		t.Fatalf("a used address = %d %s, a free one = %d %s: the answers differ", stTaken, taken, stFree, free)
	}
	if email, verified := emailOf(t, e.db, "probe2"); email != "Alice@example.org" || verified {
		t.Errorf("probe2 stored %q verified %v, want the address unverified", email, verified)
	}
	if email, verified := emailOf(t, e.db, "alice"); email != "alice@example.org" || !verified {
		t.Errorf("alice lost her address: %q %v", email, verified)
	}
	// An unverified address on another account does not block a third one either.
	if st, _ := reg("probe3", "alice@example.org"); st != 201 {
		t.Errorf("a second unverified holder = %d", st)
	}
}

func TestEmailChangeDoesNotTellWhetherAnAddressHasAnAccount(t *testing.T) {
	e := enumEnv(t)
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	carl := registerUser(t, e.ts.URL, "carla", e.owner)
	put := func(tok, pw, email string) (int, []byte) {
		r := doJSON(t, "PUT", e.ts.URL, "/api/account/email", tok, map[string]any{"email": email, "currentPassword": pw})
		return r.StatusCode, []byte(readBody(t, r.Body))
	}
	stFree, free := put(carl, "Secret-pass-1-carla", "carla@example.org")
	stTaken, taken := put(bob, "Secret-pass-1-bobby", "ALICE@example.org")
	if stFree != 200 || stTaken != stFree || answerShape(t, taken) != answerShape(t, free) {
		t.Fatalf("a used address = %d %s, a free one = %d %s: the answers differ", stTaken, taken, stFree, free)
	}
	var v verifyResp
	decodeString(t, string(taken), &v)
	if v.Verification != "sent" || v.EmailVerified {
		t.Errorf("used address answer = %+v, want an unverified address and a code sent", v)
	}
	// The code goes to the mailbox, whose owner is the only one who can enter it;
	// entering it on the second account is refused as taken.
	var code string
	for _, m := range e.waitMails(t, 2) {
		if m.To == "ALICE@example.org" {
			code = codeIn(t, m)
		}
	}
	if code == "" {
		t.Fatalf("no code went to the address: %+v", e.inbox())
	}
	r := doJSON(t, "POST", e.ts.URL, "/api/account/email/verify", bob, map[string]any{"code": code})
	var eb errBody
	decodeJSON(t, r, &eb)
	if r.StatusCode != 409 || eb.Error != "email_taken" {
		t.Errorf("verifying an address another account owns = %d %s, want 409 email_taken", r.StatusCode, eb.Error)
	}
	if _, verified := emailOf(t, e.db, "bobby"); verified {
		t.Error("bob's copy of alice's address became verified")
	}
	if email, verified := emailOf(t, e.db, "alice"); email != "alice@example.org" || !verified {
		t.Errorf("alice lost her address: %q %v", email, verified)
	}
}

// The first account to prove a shared unverified address owns it; the other
// copy stays unverified and its verification is refused.
func TestTheFirstToVerifyASharedAddressOwnsIt(t *testing.T) {
	e := enumEnv(t)
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	carl := registerUser(t, e.ts.URL, "carla", e.owner)
	for _, u := range []struct{ tok, pw string }{{bob, "Secret-pass-1-bobby"}, {carl, "Secret-pass-1-carla"}} {
		if r := doJSON(t, "PUT", e.ts.URL, "/api/account/email", u.tok, map[string]any{"email": "shared@example.org", "currentPassword": u.pw}); r.StatusCode != 200 {
			t.Fatalf("set = %d", r.StatusCode)
		}
	}
	mails := e.waitMails(t, 2)
	codes := []string{codeIn(t, mails[0]), codeIn(t, mails[1])}
	// Which mail belongs to whom is not told; try each code on bob, then carl.
	verified := ""
	for _, c := range codes {
		if r := doJSON(t, "POST", e.ts.URL, "/api/account/email/verify", bob, map[string]any{"code": c}); r.StatusCode == 200 {
			verified = c
		}
	}
	if verified == "" {
		t.Fatal("bob could not verify the shared address")
	}
	for _, c := range codes {
		if c == verified {
			continue
		}
		r := doJSON(t, "POST", e.ts.URL, "/api/account/email/verify", carl, map[string]any{"code": c})
		var eb errBody
		decodeJSON(t, r, &eb)
		if r.StatusCode != 409 || eb.Error != "email_taken" {
			t.Errorf("carl verifies after bob = %d %s, want 409 email_taken", r.StatusCode, eb.Error)
		}
	}
}

// Reset links and sign-in codes go to the account that proved the address,
// never to another account that only typed it in.
func TestResetMailGoesToTheVerifiedHolderOnly(t *testing.T) {
	e := enumEnv(t)
	if st, _ := regRaw(t, e.ts, "", map[string]any{"username": "mallory", "password": "Long-enough-pw1", "email": "alice@example.org"}); st != 201 {
		t.Fatalf("register = %d", st)
	}
	r := doJSON(t, "POST", e.ts.URL, "/api/auth/reset-request", "", map[string]any{"login": "alice@example.org"})
	if r.StatusCode != 202 {
		t.Fatalf("reset request = %d", r.StatusCode)
	}
	m := e.waitMails(t, 1)[0]
	link := resetLink.FindStringSubmatch(m.Body)
	if link == nil {
		t.Fatalf("no reset link in %q", m.Body)
	}
	var out struct {
		Username string `json:"username"`
	}
	r = doJSON(t, "POST", e.ts.URL, "/api/auth/reset/check", "", map[string]any{"token": link[1]})
	decodeJSON(t, r, &out)
	if r.StatusCode != 200 || out.Username != "alice" {
		t.Errorf("the reset link opens %q (%d), want alice", out.Username, r.StatusCode)
	}
}
