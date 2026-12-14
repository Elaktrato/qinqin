package api_test

import "testing"

// POST /api/account/email/verify spends the per-user code budget (#424
// review): /resend after an exhausted challenge starts a fresh one with five
// new attempts, so without the budget a signed-in user could guess the
// six-digit code of an address they do not own in rounds.
func TestEmailVerifyCodeHasABudget(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	setAuthSetting(t, e.db, "email_policy", "optional")
	mallory := registerUser(t, e.ts.URL, "mallory", e.owner)
	doJSON(t, "PUT", e.ts.URL, "/api/account/email", mallory, map[string]any{"email": "victim@example.org", "currentPassword": "Secret-pass-1-mallory"})
	e.waitMails(t, 1)
	guesses, rounds := 0, 0
	for rounds = 0; rounds < 60; rounds++ {
		for i := 0; i < 5; i++ {
			r := doJSON(t, "POST", e.ts.URL, "/api/account/email/verify", mallory, map[string]any{"code": "123456"})
			r.Body.Close()
			guesses++
			if r.StatusCode == 429 {
				t.Logf("throttled after %d guesses", guesses)
				return
			}
			if r.StatusCode == 200 {
				t.Fatalf("guessed the code of an address mallory never saw after %d guesses", guesses)
			}
		}
		r := doJSON(t, "POST", e.ts.URL, "/api/account/email/resend", mallory, nil)
		r.Body.Close()
		if r.StatusCode != 202 {
			t.Logf("resend refused (%d) after %d guesses", r.StatusCode, guesses)
			return
		}
	}
	t.Errorf("%d wrong codes over %d fresh challenges, never throttled (the sign-in second step stops at 10 per 90 s / 30 per day)", guesses, rounds)
}
