package api_test

import (
	"bytes"
	"encoding/base64"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"testing"
)

// The server log never holds a secret (#328): passwords (right and wrong),
// session and access tokens, reset and invite links, the authenticator
// secret and recovery codes, and the SMTP password, also on the mail
// failure paths, where a relay's answer could echo the AUTH exchange.
// Every value below is a canary; the log is checked for each, raw and
// base64 encoded.
func TestLogsNeverHoldSecrets(t *testing.T) {
	logMu.Lock()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() {
		log.SetOutput(os.Stderr)
		logMu.Unlock()
	})

	e := newMailEnv(t, mailOpts{smtp: smtpWith(func(o *mailOptsAlias) { o.RejectAuth = true })})
	e.configure(t)
	var secrets []string
	keep := func(s ...string) { secrets = append(secrets, s...) }
	keep(testSMTPPassword, "Secret-pass-1-owner", "Secret-pass-1-bobby", "wrong-canary-password-77")

	// A mail test that fails at AUTH, then one with a draft password.
	doJSON(t, "POST", e.ts.URL, "/api/admin/settings/smtp/test", e.owner, map[string]any{"to": "bob@example.com"})
	draft := e.smtpPayload()
	draft["password"] = "draft-canary-smtp-pass-9"
	keep("draft-canary-smtp-pass-9")
	doJSON(t, "POST", e.ts.URL, "/api/admin/settings/smtp/test", e.owner, map[string]any{"to": "bob@example.com", "draft": draft})

	// Sign-ins, right and wrong; a session token.
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	keep(bob)
	doJSON(t, "POST", e.ts.URL, "/api/auth/login", "", map[string]any{"username": "bobby", "password": "wrong-canary-password-77"})
	doJSON(t, "POST", e.ts.URL, "/api/auth/login", "", map[string]any{"username": "nobody", "password": "wrong-canary-password-77"})

	// An authenticator and its recovery codes; a sign-in with a wrong code.
	secret, codes := e.enrolTOTP(t, bob, "Secret-pass-1-bobby")
	keep(secret)
	keep(codes...)
	_, ch := e.loginAs(t, "bobby")
	if c, ok := ch["challenge"].(string); ok {
		keep(c)
		doJSON(t, "POST", e.ts.URL, "/api/auth/login/mfa", "", map[string]any{"challenge": c, "code": "000000"})
	}

	// An access token, a reset link and an invite.
	st, tok, _, _ := createTok(t, e.ts.URL, e.owner, tokenBody("canary", "read", 7, nil, "Secret-pass-1-owner"))
	if st == 201 {
		keep(tok.Token)
	}
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/users/"+strconv.FormatInt(userID(t, e.db, "bobby"), 10)+"/reset-link", e.owner,
		map[string]any{"expiresInHours": 1, "currentPassword": "Secret-pass-1-owner"})
	keep(linkSecret(t, r.Body)...)
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/invites", e.owner, map[string]any{"maxUses": 1, "expiresInDays": 1})
	keep(linkSecret(t, r.Body)...)

	// A sign-in that fails inside the server: the typed login name (which
	// may be a mistyped password) and the password stay out of the logged
	// cause.
	if err := e.db.Close(); err != nil {
		t.Fatal(err)
	}
	keep("canary-login-name-31", "wrong-canary-password-77")
	if r := doJSON(t, "POST", e.ts.URL, "/api/auth/login", "", map[string]any{"username": "canary-login-name-31",
		"password": "wrong-canary-password-77"}); r.StatusCode != 500 {
		t.Fatalf("login on a closed database: status %d, want 500", r.StatusCode)
	}

	if len(secrets) < 15 {
		t.Fatalf("only %d canaries were collected; a step of the test failed", len(secrets))
	}
	logged := buf.String()
	if !strings.Contains(logged, `api: internal error on POST "POST /api/auth/login"`) {
		t.Fatalf("the failed sign-in was not logged, so the test checks nothing there:\n%s", logged)
	}
	if !strings.Contains(logged, "mail: test failed") {
		t.Fatalf("the mail failure was not logged, so the test checks nothing there:\n%s", logged)
	}
	for _, s := range secrets {
		if s == "" {
			continue
		}
		for _, form := range []string{s, base64.StdEncoding.EncodeToString([]byte(s)), base64.StdEncoding.EncodeToString([]byte("\x00mailer\x00" + s))} {
			if strings.Contains(logged, form) {
				t.Errorf("the log holds a secret (%d characters):\n%s", len(s), logged)
			}
		}
	}
}

// linkSecret pulls the token out of a reset link or invite answer: every
// string value after a '#…=' or named token.
func linkSecret(t *testing.T, body io.Reader) []string {
	t.Helper()
	raw, _ := io.ReadAll(body)
	var out []string
	for _, part := range strings.FieldsFunc(string(raw), func(r rune) bool { return r == '"' || r == '=' || r == '#' || r == '/' }) {
		if len(part) >= 32 && !strings.ContainsAny(part, " :,{}") {
			out = append(out, part)
		}
	}
	if len(out) == 0 {
		t.Fatalf("no token in %s", raw)
	}
	return out
}
