package api_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// #378: a confirmed address changes only after the old address consents
// (a link mailed to it) and the new address is proven (a code mailed to it).

type emailChangeView struct {
	NewEmail     *string `json:"newEmail"`
	NewConfirmed bool    `json:"newConfirmed"`
	OldConfirmed bool    `json:"oldConfirmed"`
	CreatedAt    string  `json:"createdAt"`
	ExpiresAt    string  `json:"expiresAt"`
}

type emailPutResp struct {
	Email         *string          `json:"email"`
	EmailVerified bool             `json:"emailVerified"`
	Verification  string           `json:"verification"`
	EmailChange   *emailChangeView `json:"emailChange"`
}

var emailChangeLink = regexp.MustCompile(`https?://\S+/email-change#t=(\S+)`)

// confirmAddress gives user a confirmed address directly in the database.
func (e *mailEnv) confirmAddress(t *testing.T, user, email string) {
	t.Helper()
	if _, err := e.db.Exec(`UPDATE users SET email = ?, email_norm = lower(?), email_verified_at = '2026-01-01T00:00:00Z' WHERE username = ?`, email, email, user); err != nil {
		t.Fatal(err)
	}
}

func (e *mailEnv) putEmail(t *testing.T, tok string, body map[string]any) (int, emailPutResp, errBody) {
	t.Helper()
	r := doJSON(t, "PUT", e.ts.URL, "/api/account/email", tok, body)
	b := readBody(t, r.Body)
	var v emailPutResp
	var eb errBody
	decodeString(t, b, &v)
	decodeString(t, b, &eb)
	return r.StatusCode, v, eb
}

func (e *mailEnv) pendingChange(t *testing.T, tok string) *emailChangeView {
	t.Helper()
	r := doJSON(t, "GET", e.ts.URL, "/api/account/email/change", tok, nil)
	if r.StatusCode != 200 {
		t.Fatalf("GET email/change = %d", r.StatusCode)
	}
	var out struct {
		EmailChange *emailChangeView `json:"emailChange"`
	}
	decodeJSON(t, r, &out)
	return out.EmailChange
}

func (e *mailEnv) myEmail(t *testing.T, tok string) (string, bool) {
	t.Helper()
	var me struct {
		Email         *string
		EmailVerified bool
	}
	decodeJSON(t, doJSON(t, "GET", e.ts.URL, "/api/auth/me", tok, nil), &me)
	if me.Email == nil {
		return "", me.EmailVerified
	}
	return *me.Email, me.EmailVerified
}

// mailTo returns the mails to one address.
func mailTo(mails []inboxMail, to string) []inboxMail {
	var out []inboxMail
	for _, m := range mails {
		if m.To == to {
			out = append(out, m)
		}
	}
	return out
}

func linkToken(t *testing.T, m inboxMail) string {
	t.Helper()
	g := emailChangeLink.FindStringSubmatch(m.Body)
	if g == nil {
		t.Fatalf("no email-change link in %q", m.Body)
	}
	return g[1]
}

func (e *mailEnv) linkCall(t *testing.T, action, token string) (int, map[string]any) {
	t.Helper()
	r := doJSON(t, "POST", e.ts.URL, "/api/auth/email-change/"+action, "", map[string]any{"token": token})
	var out map[string]any
	decodeJSON(t, r, &out)
	return r.StatusCode, out
}

func auditCount(t *testing.T, e *mailEnv, action string) int {
	t.Helper()
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = ?`, action).Scan(&n)
	return n
}

func newBob(t *testing.T) (*mailEnv, string) {
	t.Helper()
	e := newMailEnv(t, mailOpts{configure: true})
	setAuthSetting(t, e.db, "email_policy", "optional")
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	e.confirmAddress(t, "bobby", "old@example.org")
	return e, bob
}

const bobPassword = "Secret-pass-1-bobby"

func TestConfirmedAddressChangeWaitsForBothAddresses(t *testing.T) {
	for _, order := range []string{"new first", "old first"} {
		t.Run(order, func(t *testing.T) {
			e, bob := newBob(t)
			st, v, _ := e.putEmail(t, bob, map[string]any{"email": "new@example.org", "currentPassword": bobPassword})
			if st != 200 || v.Email == nil || *v.Email != "old@example.org" || !v.EmailVerified || v.Verification != "sent" ||
				v.EmailChange == nil || v.EmailChange.NewEmail == nil || *v.EmailChange.NewEmail != "new@example.org" ||
				v.EmailChange.NewConfirmed || v.EmailChange.OldConfirmed || v.EmailChange.ExpiresAt == "" {
				t.Fatalf("put = %d %+v %+v", st, v, v.EmailChange)
			}
			mails := e.waitMails(t, 2)
			e.noMoreMails(t, 2)
			toNew, toOld := mailTo(mails, "new@example.org"), mailTo(mails, "old@example.org")
			if len(toNew) != 1 || len(toOld) != 1 {
				t.Fatalf("mails %+v", mails)
			}
			code, token := codeIn(t, toNew[0]), linkToken(t, toOld[0])
			if strings.Contains(toOld[0].Subject, token) || strings.Contains(toOld[0].Subject, "http") || !strings.Contains(toOld[0].Body, "new@example.org") {
				t.Errorf("old-address mail %+v", toOld[0])
			}
			// Nothing has changed yet: the old address still is the account's.
			if a, ok := e.myEmail(t, bob); a != "old@example.org" || !ok {
				t.Errorf("address while pending = %q %v", a, ok)
			}
			if p := e.pendingChange(t, bob); p == nil || *p.NewEmail != "new@example.org" {
				t.Fatalf("GET pending = %+v", p)
			}
			verify := func() map[string]any {
				r := doJSON(t, "POST", e.ts.URL, "/api/account/email/verify", bob, map[string]any{"code": code})
				var out map[string]any
				decodeJSON(t, r, &out)
				if r.StatusCode != 200 {
					t.Fatalf("verify = %d %v", r.StatusCode, out)
				}
				return out
			}
			if order == "new first" {
				out := verify()
				if out["emailChange"] == nil || out["emailChange"].(map[string]any)["newConfirmed"] != true {
					t.Errorf("verify while waiting for the old address = %v", out)
				}
				if a, _ := e.myEmail(t, bob); a != "old@example.org" {
					t.Errorf("changed after the new address alone: %q", a)
				}
				st, out = e.linkCall(t, "confirm", token)
				if st != 200 || out["status"] != "changed" {
					t.Errorf("old confirm = %d %v", st, out)
				}
			} else {
				st, out := e.linkCall(t, "confirm", token)
				if st != 200 || out["status"] != "confirmed" {
					t.Errorf("old confirm = %d %v", st, out)
				}
				if a, _ := e.myEmail(t, bob); a != "old@example.org" {
					t.Errorf("changed after the old address alone: %q", a)
				}
				if out := verify(); out["emailChange"] != nil {
					t.Errorf("verify completing = %v", out)
				}
			}
			if a, ok := e.myEmail(t, bob); a != "new@example.org" || !ok {
				t.Errorf("address after both = %q %v", a, ok)
			}
			if p := e.pendingChange(t, bob); p != nil {
				t.Errorf("pending after completion = %+v", p)
			}
			// The old address is told that the change happened.
			mails = e.waitMails(t, 3)
			if last := mails[2]; last.To != "old@example.org" || !strings.Contains(last.Subject, "was changed") {
				t.Errorf("notice = %+v", last)
			}
			// The link is spent.
			if st, out := e.linkCall(t, "confirm", token); st != 400 || out["error"] != "token_invalid" {
				t.Errorf("link reused = %d %v", st, out)
			}
			for _, a := range []string{"email_change_requested", "email_change_new_confirmed", "email_change_old_confirmed", "email_changed"} {
				if n := auditCount(t, e, a); n != 1 {
					t.Errorf("audit %s = %d", a, n)
				}
			}
		})
	}
}

func TestTheOldAddressCancelsTheChange(t *testing.T) {
	e, bob := newBob(t)
	e.putEmail(t, bob, map[string]any{"email": "new@example.org", "currentPassword": bobPassword})
	mails := e.waitMails(t, 2)
	code, token := codeIn(t, mailTo(mails, "new@example.org")[0]), linkToken(t, mailTo(mails, "old@example.org")[0])
	// Cancelling works even after the link confirmed by mistake.
	if st, _ := e.linkCall(t, "confirm", token); st != 200 {
		t.Fatalf("confirm = %d", st)
	}
	if st, out := e.linkCall(t, "cancel", token); st != 200 || out["status"] != "cancelled" {
		t.Fatalf("cancel = %d %v", st, out)
	}
	if p := e.pendingChange(t, bob); p != nil {
		t.Errorf("pending after cancel = %+v", p)
	}
	// The new address's code is gone with it.
	r := doJSON(t, "POST", e.ts.URL, "/api/account/email/verify", bob, map[string]any{"code": code})
	if r.StatusCode != 403 {
		t.Errorf("code after cancel = %d", r.StatusCode)
	}
	if a, ok := e.myEmail(t, bob); a != "old@example.org" || !ok {
		t.Errorf("address = %q %v", a, ok)
	}
	if st, out := e.linkCall(t, "cancel", token); st != 400 || out["error"] != "token_invalid" {
		t.Errorf("cancel twice = %d %v", st, out)
	}
	if auditCount(t, e, "email_change_cancelled") != 1 {
		t.Error("cancel not audited")
	}
}

func TestTheSessionCancelsItsChange(t *testing.T) {
	e, bob := newBob(t)
	e.putEmail(t, bob, map[string]any{"email": "new@example.org", "currentPassword": bobPassword})
	token := linkToken(t, mailTo(e.waitMails(t, 2), "old@example.org")[0])
	if r := doJSON(t, "DELETE", e.ts.URL, "/api/account/email/change", bob, nil); r.StatusCode != 204 {
		t.Fatalf("DELETE = %d", r.StatusCode)
	}
	if st, _ := e.linkCall(t, "confirm", token); st != 400 {
		t.Errorf("link after session cancel = %d", st)
	}
	if r := doJSON(t, "DELETE", e.ts.URL, "/api/account/email/change", bob, nil); r.StatusCode != 204 {
		t.Errorf("DELETE without a change = %d (idempotent)", r.StatusCode)
	}
}

func TestRemovingAConfirmedAddressNeedsTheOldAddress(t *testing.T) {
	e, bob := newBob(t)
	st, v, _ := e.putEmail(t, bob, map[string]any{"email": nil, "currentPassword": bobPassword})
	if st != 200 || v.Verification != "none" || v.EmailChange == nil || v.EmailChange.NewEmail != nil || !v.EmailChange.NewConfirmed {
		t.Fatalf("remove = %d %+v %+v", st, v, v.EmailChange)
	}
	mails := e.waitMails(t, 1)
	e.noMoreMails(t, 1)
	if mails[0].To != "old@example.org" {
		t.Fatalf("mail %+v", mails[0])
	}
	if a, _ := e.myEmail(t, bob); a != "old@example.org" {
		t.Errorf("removed before consent: %q", a)
	}
	token := linkToken(t, mails[0])
	if st, out := e.linkCall(t, "confirm", token); st != 200 || out["status"] != "changed" {
		t.Errorf("confirm = %d %v", st, out)
	}
	if a, ok := e.myEmail(t, bob); a != "" || ok {
		t.Errorf("address after removal = %q %v", a, ok)
	}
	// #447: the old address is told that it was removed (not "changed", and
	// nothing about a new address), without a link or the token.
	mails = e.waitMails(t, 2)
	e.noMoreMails(t, 2)
	notice := mails[1]
	if notice.To != "old@example.org" || !strings.Contains(notice.Subject, "was removed") ||
		strings.Contains(notice.Body, "new address") || strings.Contains(notice.Body, token) || strings.Contains(notice.Body, "http") {
		t.Errorf("removal notice = %+v", notice)
	}
}

// #447: removing an unconfirmed address (directly, it never was a recovery
// channel) tells the old address with the same removal notice.
func TestRemovingAnUnconfirmedAddressSendsTheRemovalNotice(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	setAuthSetting(t, e.db, "email_policy", "optional")
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	e.putEmail(t, bob, map[string]any{"email": "first@example.org", "currentPassword": bobPassword})
	e.waitMails(t, 1) // the code for first@
	st, v, _ := e.putEmail(t, bob, map[string]any{"email": nil, "currentPassword": bobPassword})
	if st != 200 || v.Email != nil || v.EmailChange != nil {
		t.Fatalf("direct removal = %d %+v", st, v)
	}
	mails := e.waitMails(t, 2)
	e.noMoreMails(t, 2)
	if m := mails[1]; m.To != "first@example.org" || !strings.Contains(m.Subject, "was removed") || strings.Contains(m.Body, "new address") {
		t.Errorf("removal notice = %+v", m)
	}
}

// #448: a removal waits up to a day for the old address; when an
// administrator made addresses required meanwhile, the link's confirmation
// does not remove it: the change is dropped and the page is told why.
func TestARemovalIsRefusedWhenAddressesBecameRequired(t *testing.T) {
	e, bob := newBob(t)
	if st, _, _ := e.putEmail(t, bob, map[string]any{"email": nil, "currentPassword": bobPassword}); st != 200 {
		t.Fatalf("remove = %d", st)
	}
	token := linkToken(t, e.waitMails(t, 1)[0])
	setAuthSetting(t, e.db, "email_policy", "required")
	st, out := e.linkCall(t, "confirm", token)
	if st != 422 || out["error"] != "email_required" {
		t.Fatalf("confirm under required = %d %v", st, out)
	}
	if a, ok := e.myEmail(t, bob); a != "old@example.org" || !ok {
		t.Errorf("address after the refusal = %q %v", a, ok)
	}
	if p := e.pendingChange(t, bob); p != nil {
		t.Errorf("pending after the refusal = %+v", p)
	}
	if st, out := e.linkCall(t, "cancel", token); st != 400 || out["error"] != "token_invalid" {
		t.Errorf("link after the refusal = %d %v", st, out)
	}
	e.noMoreMails(t, 1) // nothing was removed, so nobody is told it was
	if auditCount(t, e, "email_changed") != 0 || auditCount(t, e, "email_change_cancelled") != 1 {
		t.Error("audit rows")
	}
}

// Without mail no consent can be asked, so nothing changes (the more secure
// behaviour); an administrator can still set the address.
func TestAConfirmedAddressDoesNotChangeWithoutMail(t *testing.T) {
	e := newMailEnv(t, mailOpts{})
	setAuthSetting(t, e.db, "email_policy", "optional")
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	e.confirmAddress(t, "bobby", "old@example.org")
	for _, email := range []any{"new@example.org", nil} {
		st, _, eb := e.putEmail(t, bob, map[string]any{"email": email, "currentPassword": bobPassword})
		if st != 409 || eb.Error != "mail_unavailable" {
			t.Errorf("%v without mail = %d %s", email, st, eb.Error)
		}
	}
	if a, ok := e.myEmail(t, bob); a != "old@example.org" || !ok {
		t.Errorf("address = %q %v", a, ok)
	}
	if auditCount(t, e, "email_change_requested") != 0 {
		t.Error("a change was started")
	}
}

func TestEmailChangeKeepsTheReauthentication(t *testing.T) {
	e, bob := newBob(t)
	for _, body := range []map[string]any{
		{"email": "new@example.org"},
		{"email": "new@example.org", "currentPassword": "wrong-wrong-wrong"},
	} {
		if st, _, eb := e.putEmail(t, bob, body); st != 403 {
			t.Errorf("%v = %d %s", body, st, eb.Error)
		}
	}
	e.noMoreMails(t, 0)
	if p := e.pendingChange(t, bob); p != nil {
		t.Errorf("pending after refused re-authentication: %+v", p)
	}
}

func TestEmailChangeRequestsAreLimited(t *testing.T) {
	e, bob := newBob(t)
	for i := 0; i < 3; i++ {
		if st, _, eb := e.putEmail(t, bob, map[string]any{"email": "n" + string(rune('a'+i)) + "@example.org", "currentPassword": bobPassword}); st != 200 {
			t.Fatalf("request %d = %d %s", i, st, eb.Error)
		}
	}
	r := doJSON(t, "PUT", e.ts.URL, "/api/account/email", bob, map[string]any{"email": "nz@example.org", "currentPassword": bobPassword})
	if r.StatusCode != http.StatusTooManyRequests || r.Header.Get("Retry-After") == "" {
		t.Errorf("fourth request = %d", r.StatusCode)
	}
	// Only the newest link works.
	if n := auditCount(t, e, "email_change_requested"); n != 3 {
		t.Errorf("requests audited = %d", n)
	}
}

func TestEmailChangeLinkRoutesAreThrottledPerClient(t *testing.T) {
	e, _ := newBob(t)
	limited := false
	for i := 0; i < 30 && !limited; i++ {
		r := doJSON(t, "POST", e.ts.URL, "/api/auth/email-change/confirm", "", map[string]any{"token": "nope"})
		limited = r.StatusCode == http.StatusTooManyRequests
	}
	if !limited {
		t.Error("30 wrong link tokens were never throttled")
	}
}

func TestEmailChangeResendGoesToTheNewAddress(t *testing.T) {
	e, bob := newBob(t)
	e.putEmail(t, bob, map[string]any{"email": "new@example.org", "currentPassword": bobPassword})
	e.waitMails(t, 2)
	e.db.Exec(`UPDATE auth_challenges SET last_sent_at = '2000-01-01T00:00:00Z'`)
	if r := doJSON(t, "POST", e.ts.URL, "/api/account/email/resend", bob, nil); r.StatusCode != 202 {
		t.Fatalf("resend = %d", r.StatusCode)
	}
	if m := e.waitMails(t, 3)[2]; m.To != "new@example.org" {
		t.Errorf("resent to %s", m.To)
	}
}

func TestEmailChangeToAnAddressProvedElsewhere(t *testing.T) {
	e, bob := newBob(t)
	e.putEmail(t, bob, map[string]any{"email": "new@example.org", "currentPassword": bobPassword})
	mails := e.waitMails(t, 2)
	code := codeIn(t, mailTo(mails, "new@example.org")[0])
	registerUser(t, e.ts.URL, "carla", e.owner)
	e.confirmAddress(t, "carla", "new@example.org")
	r := doJSON(t, "POST", e.ts.URL, "/api/account/email/verify", bob, map[string]any{"code": code})
	var eb errBody
	decodeJSON(t, r, &eb)
	if r.StatusCode != 409 || eb.Error != "email_taken" {
		t.Errorf("verify = %d %s", r.StatusCode, eb.Error)
	}
	if p := e.pendingChange(t, bob); p != nil {
		t.Errorf("pending after taken = %+v", p)
	}
}

func TestAPasswordChangeEndsThePendingChange(t *testing.T) {
	e, bob := newBob(t)
	e.putEmail(t, bob, map[string]any{"email": "new@example.org", "currentPassword": bobPassword})
	token := linkToken(t, mailTo(e.waitMails(t, 2), "old@example.org")[0])
	r := doJSON(t, "POST", e.ts.URL, "/api/account/password", bob, map[string]any{"currentPassword": bobPassword, "newPassword": "Another-pass-2-bobby", "signOutOthers": false})
	if r.StatusCode != 204 && r.StatusCode != 200 {
		t.Fatalf("password change = %d", r.StatusCode)
	}
	if st, _ := e.linkCall(t, "confirm", token); st != 400 {
		t.Errorf("link after password change = %d", st)
	}
}

func TestEmailChangeIsPerAccount(t *testing.T) {
	e, bob := newBob(t)
	carla := registerUser(t, e.ts.URL, "carla", e.owner)
	e.confirmAddress(t, "carla", "carla@example.org")
	e.putEmail(t, bob, map[string]any{"email": "new@example.org", "currentPassword": bobPassword})
	e.waitMails(t, 2)
	if p := e.pendingChange(t, carla); p != nil {
		t.Errorf("carla sees %+v", p)
	}
	doJSON(t, "DELETE", e.ts.URL, "/api/account/email/change", carla, nil)
	if p := e.pendingChange(t, bob); p == nil {
		t.Error("carla cancelled bob's change")
	}
}

func TestEmailChangeRoutesNeedASession(t *testing.T) {
	e, _ := newBob(t)
	for _, m := range []string{"GET", "DELETE"} {
		if r := doJSON(t, m, e.ts.URL, "/api/account/email/change", "", nil); r.StatusCode != 401 {
			t.Errorf("%s without a session = %d", m, r.StatusCode)
		}
	}
}

// An unconfirmed address still changes directly (it never was a recovery
// channel).
func TestAnUnconfirmedAddressStillChangesDirectly(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	setAuthSetting(t, e.db, "email_policy", "optional")
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	e.putEmail(t, bob, map[string]any{"email": "first@example.org", "currentPassword": bobPassword})
	st, v, _ := e.putEmail(t, bob, map[string]any{"email": "second@example.org", "currentPassword": bobPassword})
	if st != 200 || v.Email == nil || *v.Email != "second@example.org" || v.EmailChange != nil {
		t.Errorf("direct change = %d %+v", st, v)
	}
}

// docs/contracts/auth/email-change.json: every case is replayed against the
// server and compared by shape (and the error or status word).
func TestEmailChangeContractFixturesMatchTheServer(t *testing.T) {
	fx := readFixture(t, "email-change.json")
	e, bob := newBob(t)
	carla := registerUser(t, e.ts.URL, "carla", e.owner)
	type result struct {
		status int
		body   any
	}
	got := map[string]result{}
	call := func(name, method, path, tok string, body any) {
		st, b := callJSON(t, e.ts, method, path, tok, body)
		got[name] = result{st, b}
	}
	call("none", "GET", "/api/account/email/change", bob, nil)
	call("direct", "PUT", "/api/account/email", carla, map[string]any{"email": "first@example.org", "currentPassword": "Secret-pass-1-carla"})
	call("start", "PUT", "/api/account/email", bob, map[string]any{"email": "new@example.org", "currentPassword": bobPassword})
	call("pending", "GET", "/api/account/email/change", bob, nil)
	mails := e.waitMails(t, 3)
	code, token := codeIn(t, mailTo(mails, "new@example.org")[0]), linkToken(t, mailTo(mails, "old@example.org")[0])
	call("verify_waiting", "POST", "/api/account/email/verify", bob, map[string]any{"code": code})
	call("confirm_changed", "POST", "/api/auth/email-change/confirm", "", map[string]any{"token": token})
	call("token_invalid", "POST", "/api/auth/email-change/confirm", "", map[string]any{"token": token})
	// bob now has new@example.org, confirmed: remove it, confirm from it first.
	call("start_removal", "PUT", "/api/account/email", bob, map[string]any{"email": nil, "currentPassword": bobPassword})
	removal := linkToken(t, e.waitMails(t, 5)[4])
	call("cancel", "POST", "/api/auth/email-change/cancel", "", map[string]any{"token": removal})
	e.putEmail(t, bob, map[string]any{"email": "third@example.org", "currentPassword": bobPassword})
	third := e.waitMails(t, 7)
	call("confirm_waiting", "POST", "/api/auth/email-change/confirm", "", map[string]any{"token": linkToken(t, mailTo(third[5:], "new@example.org")[0])})
	call("session_cancel", "DELETE", "/api/account/email/change", bob, nil)
	// A removal whose completion the policy no longer allows (#448); carla's,
	// since bob has used his three requests of the hour.
	e.confirmAddress(t, "carla", "carla@example.org")
	e.putEmail(t, carla, map[string]any{"email": nil, "currentPassword": "Secret-pass-1-carla"})
	again := linkToken(t, e.waitMails(t, 8)[7])
	setAuthSetting(t, e.db, "email_policy", "required")
	call("confirm_required", "POST", "/api/auth/email-change/confirm", "", map[string]any{"token": again})
	setAuthSetting(t, e.db, "email_policy", "optional")
	e.db.Exec(`DELETE FROM smtp_settings`)
	call("mail_unavailable", "PUT", "/api/account/email", bob, map[string]any{"email": "fourth@example.org", "currentPassword": bobPassword})
	for name, raw := range fx {
		if strings.HasPrefix(name, "_") {
			continue
		}
		var c fixtureCase
		decodeString(t, string(raw), &c)
		r, ok := got[name]
		if !ok {
			t.Errorf("fixture %q is not exercised", name)
			continue
		}
		if r.status != c.Status {
			t.Errorf("%s: status %d, fixture says %d", name, r.status, c.Status)
		}
		if c.Body == nil {
			if r.body != nil {
				t.Errorf("%s: body %v, fixture says none", name, r.body)
			}
			continue
		}
		sameShape(t, "email-change.json/"+name, c.Body, r.body)
		w, _ := c.Body.(map[string]any)
		g, _ := r.body.(map[string]any)
		for _, k := range []string{"error", "status", "verification"} {
			if w[k] != nil && w[k] != g[k] {
				t.Errorf("%s: %s %v, fixture says %v", name, k, g[k], w[k])
			}
		}
	}
	for name := range got {
		if _, ok := fx[name]; !ok {
			t.Errorf("case %q has no fixture", name)
		}
	}
}
