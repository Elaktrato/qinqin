package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
)

// #378: a confirmed address changes only after the old address consents
// and the new one is proven.

func confirmedUser(t *testing.T, sqlDB *sql.DB, name, email string) int64 {
	t.Helper()
	id := mkUser(t, sqlDB, name, false)
	if _, err := sqlDB.Exec(`UPDATE users SET email = ?, email_norm = lower(?), email_verified_at = '2026-01-01T00:00:00Z' WHERE id = ?`, email, email, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func userEmail(t *testing.T, sqlDB *sql.DB, id int64) (email string, verified bool) {
	t.Helper()
	var e, v sql.NullString
	if err := sqlDB.QueryRow(`SELECT email, email_verified_at FROM users WHERE id = ?`, id).Scan(&e, &v); err != nil {
		t.Fatal(err)
	}
	return e.String, v.Valid
}

func auditActions(t *testing.T, sqlDB *sql.DB, action string) []string {
	t.Helper()
	rows, err := sqlDB.Query(`SELECT detail FROM auth_audit WHERE action = ? ORDER BY id`, action)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var d string
		rows.Scan(&d)
		out = append(out, d)
	}
	return out
}

func TestEmailChangeNeedsBothConfirmations(t *testing.T) {
	ctx := context.Background()
	for _, order := range []string{"new first", "old first"} {
		t.Run(order, func(t *testing.T) {
			sqlDB, _ := usersFixture(t)
			u := confirmedUser(t, sqlDB, "carla", "old@example.org")
			tok, ch, err := auth.StartEmailChange(ctx, sqlDB, u, strp("New@example.org"), strp("new@example.org"))
			must(t, err)
			if len(tok) < 40 || ch.NewEmail == nil || *ch.NewEmail != "New@example.org" || ch.NewConfirmed || ch.OldConfirmed {
				t.Fatalf("started %q %+v", tok, ch)
			}
			if ch.ExpiresAt.Sub(ch.CreatedAt) != auth.EmailChangeTTL {
				t.Errorf("lifetime %v", ch.ExpiresAt.Sub(ch.CreatedAt))
			}
			// Nothing changes until both have confirmed.
			if e, v := userEmail(t, sqlDB, u); e != "old@example.org" || !v {
				t.Fatalf("address after start = %q %v", e, v)
			}
			var stored string
			sqlDB.QueryRow(`SELECT token_hash FROM email_changes WHERE user_id = ?`, u).Scan(&stored)
			if stored != auth.HashTokenForTest(tok) {
				t.Errorf("the token is not stored as its hash")
			}
			var first, second auth.EmailChangeOutcome
			if order == "new first" {
				first, err = auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "new@example.org")
				must(t, err)
				second, err = auth.ConfirmEmailChangeOld(ctx, sqlDB, tok)
				must(t, err)
			} else {
				first, err = auth.ConfirmEmailChangeOld(ctx, sqlDB, tok)
				must(t, err)
				second, err = auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "new@example.org")
				must(t, err)
			}
			if first.Completed || !second.Completed || second.UserID != u || second.OldEmail != "old@example.org" {
				t.Errorf("outcomes %+v then %+v", first, second)
			}
			if e, v := userEmail(t, sqlDB, u); e != "New@example.org" || !v {
				t.Errorf("address after both = %q %v", e, v)
			}
			if _, err := auth.LoadEmailChange(ctx, sqlDB, u); !errors.Is(err, auth.ErrNoEmailChange) {
				t.Errorf("pending change after completion: %v", err)
			}
			for _, a := range []string{"email_change_requested", "email_change_new_confirmed", "email_change_old_confirmed", "email_changed"} {
				if n := len(auditActions(t, sqlDB, a)); n != 1 {
					t.Errorf("audit %s: %d rows", a, n)
				}
			}
		})
	}
}

func TestEmailChangeOnlyFromAConfirmedAddress(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := mkUser(t, sqlDB, "dora", false)
	if _, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("a@example.org"), strp("a@example.org")); !errors.Is(err, auth.ErrNoConfirmedEmail) {
		t.Errorf("no address: %v", err)
	}
	sqlDB.Exec(`UPDATE users SET email = 'x@example.org', email_norm = 'x@example.org' WHERE id = ?`, u)
	if _, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("a@example.org"), strp("a@example.org")); !errors.Is(err, auth.ErrNoConfirmedEmail) {
		t.Errorf("unconfirmed address: %v", err)
	}
}

func TestEmailRemovalNeedsOnlyTheOldAddress(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "erin", "old@example.org")
	tok, ch, err := auth.StartEmailChange(ctx, sqlDB, u, nil, nil)
	must(t, err)
	if ch.NewEmail != nil || !ch.NewConfirmed {
		t.Fatalf("removal %+v", ch)
	}
	out, err := auth.ConfirmEmailChangeOld(ctx, sqlDB, tok)
	must(t, err)
	if !out.Completed || out.NewEmail != nil {
		t.Errorf("outcome %+v", out)
	}
	if e, v := userEmail(t, sqlDB, u); e != "" || v {
		t.Errorf("address after removal = %q %v", e, v)
	}
}

// #448: a removal completes up to a day after it was asked for; when the
// email policy became "required" meanwhile, it is dropped instead of
// leaving the account without an address. A change to another address
// still completes.
func TestEmailRemovalRechecksARequiredPolicyAtCompletion(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "erin", "old@example.org")
	tok, _, err := auth.StartEmailChange(ctx, sqlDB, u, nil, nil)
	must(t, err)
	if _, err := sqlDB.Exec(`UPDATE auth_settings SET email_policy = 'required' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	out, err := auth.ConfirmEmailChangeOld(ctx, sqlDB, tok)
	if !errors.Is(err, auth.ErrEmailRequired) || out.Completed {
		t.Fatalf("confirm under required = %+v %v", out, err)
	}
	if e, v := userEmail(t, sqlDB, u); e != "old@example.org" || !v {
		t.Errorf("address after the refused removal = %q %v", e, v)
	}
	if _, err := auth.LoadEmailChange(ctx, sqlDB, u); !errors.Is(err, auth.ErrNoEmailChange) {
		t.Errorf("the refused removal still pending: %v", err)
	}
	if got := auditActions(t, sqlDB, "email_change_cancelled"); len(got) != 1 || !strings.Contains(got[0], `"policy"`) {
		t.Errorf("cancel audit = %v", got)
	}
	if n := len(auditActions(t, sqlDB, "email_changed")); n != 0 {
		t.Errorf("email_changed audited %d times", n)
	}
	if _, err := auth.ConfirmEmailChangeOld(ctx, sqlDB, tok); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("the link after the refusal: %v", err)
	}

	// A change keeps an address, so the policy does not stop it.
	tok, _, err = auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
	must(t, err)
	_, err = auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "new@example.org")
	must(t, err)
	out, err = auth.ConfirmEmailChangeOld(ctx, sqlDB, tok)
	must(t, err)
	if !out.Completed {
		t.Errorf("change under required = %+v", out)
	}
	if e, v := userEmail(t, sqlDB, u); e != "new@example.org" || !v {
		t.Errorf("address after the change = %q %v", e, v)
	}
}

func TestEmailChangeOldLinkConfirmsOnceAndStillCancels(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "fay", "old@example.org")
	tok, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
	must(t, err)
	_, err = auth.ConfirmEmailChangeOld(ctx, sqlDB, tok)
	must(t, err)
	if _, err := auth.ConfirmEmailChangeOld(ctx, sqlDB, tok); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("second confirm: %v", err)
	}
	id, err := auth.CancelEmailChangeByToken(ctx, sqlDB, tok)
	must(t, err)
	if id != u {
		t.Errorf("cancelled for %d", id)
	}
	if _, err := auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "new@example.org"); !errors.Is(err, auth.ErrNoEmailChange) {
		t.Errorf("new confirm after cancel: %v", err)
	}
	if _, err := auth.CancelEmailChangeByToken(ctx, sqlDB, tok); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("cancel twice: %v", err)
	}
	if e, _ := userEmail(t, sqlDB, u); e != "old@example.org" {
		t.Errorf("address = %q", e)
	}
	if d := auditActions(t, sqlDB, "email_change_cancelled"); len(d) != 1 || d[0] != `{"reason":"old_address"}` {
		t.Errorf("cancel audit %v", d)
	}
}

func TestEmailChangeTokensAreRefusedWhenWrongOrExpired(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "gus", "old@example.org")
	tok, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
	must(t, err)
	for _, bad := range []string{"", "nope", tok + "x"} {
		if _, err := auth.ConfirmEmailChangeOld(ctx, sqlDB, bad); !errors.Is(err, auth.ErrTokenInvalid) {
			t.Errorf("confirm %q: %v", bad, err)
		}
		if _, err := auth.CancelEmailChangeByToken(ctx, sqlDB, bad); !errors.Is(err, auth.ErrTokenInvalid) {
			t.Errorf("cancel %q: %v", bad, err)
		}
	}
	restore := auth.SetClockForTest(func() time.Time { return time.Now().Add(auth.EmailChangeTTL + time.Minute) })
	defer restore()
	if _, err := auth.ConfirmEmailChangeOld(ctx, sqlDB, tok); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("expired confirm: %v", err)
	}
	if _, err := auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "new@example.org"); !errors.Is(err, auth.ErrNoEmailChange) {
		t.Errorf("expired new confirm: %v", err)
	}
	if _, err := auth.LoadEmailChange(ctx, sqlDB, u); !errors.Is(err, auth.ErrNoEmailChange) {
		t.Errorf("expired load: %v", err)
	}
	if _, _, err := auth.Prune(ctx, sqlDB, time.Now().Add(auth.EmailChangeTTL+time.Minute)); err != nil {
		t.Fatal(err)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM email_changes`).Scan(&n)
	if n != 0 {
		t.Errorf("janitor left %d rows", n)
	}
	if d := auditActions(t, sqlDB, "email_change_expired"); len(d) != 1 {
		t.Errorf("expiry audit %v", d)
	}
}

func TestEmailChangeNewConfirmNeedsTheAskedAddress(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "hal", "old@example.org")
	_, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
	must(t, err)
	if _, err := auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "other@example.org"); !errors.Is(err, auth.ErrNoEmailChange) {
		t.Errorf("another address: %v", err)
	}
	other := confirmedUser(t, sqlDB, "ida", "x@example.org")
	if _, err := auth.ConfirmEmailChangeNew(ctx, sqlDB, other, "new@example.org"); !errors.Is(err, auth.ErrNoEmailChange) {
		t.Errorf("another user: %v", err)
	}
}

func TestANewRequestReplacesThePendingChange(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "jo", "old@example.org")
	first, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("a@example.org"), strp("a@example.org"))
	must(t, err)
	_, _, err = auth.StartEmailChange(ctx, sqlDB, u, strp("b@example.org"), strp("b@example.org"))
	must(t, err)
	if _, err := auth.ConfirmEmailChangeOld(ctx, sqlDB, first); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("the replaced link still works: %v", err)
	}
	ch, err := auth.LoadEmailChange(ctx, sqlDB, u)
	must(t, err)
	if *ch.NewEmail != "b@example.org" {
		t.Errorf("pending = %v", *ch.NewEmail)
	}
	if d := auditActions(t, sqlDB, "email_change_cancelled"); len(d) != 1 || d[0] != `{"reason":"replaced"}` {
		t.Errorf("replace audit %v", d)
	}
}

func TestEmailChangeToATakenAddressIsDropped(t *testing.T) {
	ctx := context.Background()
	for _, last := range []string{"new", "old"} {
		t.Run(last+" last", func(t *testing.T) {
			sqlDB, _ := usersFixture(t)
			u := confirmedUser(t, sqlDB, "kim", "old@example.org")
			tok, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
			must(t, err)
			if last == "new" {
				confirmedUser(t, sqlDB, "lee", "new@example.org")
				_, err = auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "new@example.org")
			} else {
				_, err = auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "new@example.org")
				must(t, err)
				confirmedUser(t, sqlDB, "lee", "new@example.org")
				_, err = auth.ConfirmEmailChangeOld(ctx, sqlDB, tok)
			}
			if !errors.Is(err, auth.ErrEmailTaken) {
				t.Fatalf("err = %v", err)
			}
			if _, err := auth.LoadEmailChange(ctx, sqlDB, u); !errors.Is(err, auth.ErrNoEmailChange) {
				t.Errorf("pending after taken: %v", err)
			}
			if e, v := userEmail(t, sqlDB, u); e != "old@example.org" || !v {
				t.Errorf("address = %q %v", e, v)
			}
		})
	}
}

func TestEmailChangeCompletionDropsResetLinksAndCodes(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "max", "old@example.org")
	tok, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
	must(t, err)
	_, _, err = auth.IssueSelfServiceReset(ctx, sqlDB, u, time.Hour)
	must(t, err)
	_, err = auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "new@example.org")
	must(t, err)
	_, err = auth.ConfirmEmailChangeOld(ctx, sqlDB, tok)
	must(t, err)
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM password_resets WHERE user_id = ? AND used_at IS NULL`, u).Scan(&n)
	if n != 0 {
		t.Errorf("%d reset links survive the change", n)
	}
}

func TestSessionCancelsItsOwnEmailChange(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "ned", "old@example.org")
	other := confirmedUser(t, sqlDB, "ola", "o@example.org")
	_, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
	must(t, err)
	_, _, err = auth.StartEmailChange(ctx, sqlDB, other, strp("p@example.org"), strp("p@example.org"))
	must(t, err)
	ok, err := auth.CancelEmailChange(ctx, sqlDB, u)
	must(t, err)
	if !ok {
		t.Error("nothing cancelled")
	}
	if ok, _ := auth.CancelEmailChange(ctx, sqlDB, u); ok {
		t.Error("cancelled twice")
	}
	if _, err := auth.LoadEmailChange(ctx, sqlDB, other); err != nil {
		t.Errorf("the other user's change went: %v", err)
	}
	if d := auditActions(t, sqlDB, "email_change_cancelled"); len(d) != 1 || d[0] != `{"reason":"session"}` {
		t.Errorf("cancel audit %v", d)
	}
}

// Every containment action ends the user's pending email change (an owner
// who reacts by changing the password ends the attacker's change too);
// another user's stays.
func TestEveryContainmentActionDropsThePendingEmailChange(t *testing.T) {
	ctx := context.Background()
	for _, p := range containmentPaths() {
		t.Run(p.name, func(t *testing.T) {
			sqlDB, users := usersFixture(t)
			admin := mkUser(t, sqlDB, "admin", true)
			u1 := confirmedUser(t, sqlDB, "user-one", "one@example.org")
			u2 := confirmedUser(t, sqlDB, "user-two", "two@example.org")
			_, _, err := auth.StartEmailChange(ctx, sqlDB, u1, strp("n1@example.org"), strp("n1@example.org"))
			must(t, err)
			_, _, err = auth.StartEmailChange(ctx, sqlDB, u2, strp("n2@example.org"), strp("n2@example.org"))
			must(t, err)
			p.run(t, users, admin, u1)
			var n1, n2 int
			sqlDB.QueryRow(`SELECT COUNT(*) FROM email_changes WHERE user_id = ?`, u1).Scan(&n1)
			sqlDB.QueryRow(`SELECT COUNT(*) FROM email_changes WHERE user_id = ?`, u2).Scan(&n2)
			if n1 != 0 || n2 != 1 {
				t.Errorf("pending changes: user 1 %d (want 0), user 2 %d (want 1)", n1, n2)
			}
		})
	}
}

func TestSettingTheAddressDirectlyDropsThePendingChange(t *testing.T) {
	ctx := context.Background()
	t.Run("administrator", func(t *testing.T) {
		sqlDB, users := usersFixture(t)
		admin := mkUser(t, sqlDB, "admin", true)
		u := confirmedUser(t, sqlDB, "pia", "old@example.org")
		_, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
		must(t, err)
		must(t, users.SetEmail(ctx, admin, u, strp("admin-set@example.org"), strp("admin-set@example.org")))
		if _, err := auth.LoadEmailChange(ctx, sqlDB, u); !errors.Is(err, auth.ErrNoEmailChange) {
			t.Errorf("pending after the admin's change: %v", err)
		}
	})
	t.Run("sign everyone out", func(t *testing.T) {
		sqlDB, _ := usersFixture(t)
		admin := mkUser(t, sqlDB, "admin", true)
		u := confirmedUser(t, sqlDB, "quin", "old@example.org")
		_, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
		must(t, err)
		_, err = auth.RevokeAllExcept(ctx, sqlDB, admin, 0)
		must(t, err)
		if _, err := auth.LoadEmailChange(ctx, sqlDB, u); !errors.Is(err, auth.ErrNoEmailChange) {
			t.Errorf("pending after sign everyone out: %v", err)
		}
	})
}

// The audit rows of the flow never carry an address or a token.
func TestEmailChangeAuditHoldsNoAddressOrToken(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "rua", "old@example.org")
	tok, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
	must(t, err)
	_, err = auth.ConfirmEmailChangeOld(ctx, sqlDB, tok)
	must(t, err)
	_, err = auth.ConfirmEmailChangeNew(ctx, sqlDB, u, "new@example.org")
	must(t, err)
	rows, err := sqlDB.Query(`SELECT action, detail FROM auth_audit`)
	must(t, err)
	defer rows.Close()
	for rows.Next() {
		var a, d string
		rows.Scan(&a, &d)
		for _, secret := range []string{"@", tok, auth.HashTokenForTest(tok)} {
			if secret != "" && strings.Contains(d, secret) {
				t.Errorf("audit %s detail %s holds %q", a, d, secret)
			}
		}
	}
}

// SetOwnEmail never replaces a confirmed address itself, whatever the
// caller read before (a code proved between the read and the write): only
// the same address (a case change) passes and stays confirmed.
func TestSetOwnEmailRefusesToReplaceAConfirmedAddress(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	u := confirmedUser(t, sqlDB, "sol", "old@example.org")
	if err := auth.SetOwnEmail(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org")); !errors.Is(err, auth.ErrEmailNeedsConsent) {
		t.Fatalf("replace: %v, want ErrEmailNeedsConsent", err)
	}
	if err := auth.SetOwnEmail(ctx, sqlDB, u, nil, nil); !errors.Is(err, auth.ErrEmailNeedsConsent) {
		t.Fatalf("clear: %v, want ErrEmailNeedsConsent", err)
	}
	if e, v := userEmail(t, sqlDB, u); e != "old@example.org" || !v {
		t.Fatalf("address now %q verified=%v", e, v)
	}
	must(t, auth.SetOwnEmail(ctx, sqlDB, u, strp("Old@Example.org"), strp("old@example.org")))
	if e, v := userEmail(t, sqlDB, u); e != "Old@Example.org" || !v {
		t.Fatalf("case change: %q verified=%v", e, v)
	}
	if err := auth.SetOwnEmail(ctx, sqlDB, 99999, nil, nil); !errors.Is(err, auth.ErrUserNotFound) {
		t.Fatalf("missing user: %v", err)
	}
}

// Sign everyone out audits every change it drops and takes the new
// addresses' codes with it.
func TestSignEveryoneOutAuditsTheDroppedChanges(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := usersFixture(t)
	admin := mkUser(t, sqlDB, "admin", true)
	u := confirmedUser(t, sqlDB, "tam", "old@example.org")
	_, _, err := auth.StartEmailChange(ctx, sqlDB, u, strp("new@example.org"), strp("new@example.org"))
	must(t, err)
	_, err = sqlDB.Exec(`INSERT INTO auth_challenges (token_hash, user_id, kind, code_hash, email_norm, sends, created_at, expires_at)
		SELECT 'h378', ?, ?, 'x', 'new@example.org', 1, created_at, expires_at FROM email_changes WHERE user_id = ?`, u, auth.ChallengeEmailVerify, u)
	must(t, err)
	before := len(auditActions(t, sqlDB, "email_change_cancelled"))
	_, err = auth.RevokeAllExcept(ctx, sqlDB, admin, 0)
	must(t, err)
	got := auditActions(t, sqlDB, "email_change_cancelled")
	if len(got) != before+1 || !strings.Contains(got[len(got)-1], "containment") {
		t.Fatalf("cancel audits %v", got)
	}
	var n int
	must(t, sqlDB.QueryRow(`SELECT count(*) FROM auth_challenges WHERE user_id = ? AND kind = ?`, u, auth.ChallengeEmailVerify).Scan(&n))
	if n != 0 {
		t.Fatalf("%d verify codes left", n)
	}
}
