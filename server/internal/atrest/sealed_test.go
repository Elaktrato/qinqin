package atrest

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/mail"
	"qinqin/internal/offsite"
	"qinqin/internal/reminders"
	"qinqin/internal/secretbox"
)

func sealer(b byte) *secretbox.Sealer {
	s := make([]byte, 32)
	for i := range s {
		s[i] = b + byte(i)
	}
	return secretbox.NewSealer(s)
}

// world holds one value in every sealed column, each sealed with its own
// sealer so a test can mix secrets.
type world struct {
	db    *sql.DB
	user  int64
	plain map[string]string // column -> plaintext
}

func seal(t *testing.T, s *secretbox.Sealer, plain, aad string) ([]byte, []byte) {
	t.Helper()
	ct, nonce, err := s.Seal([]byte(plain), aad)
	if err != nil {
		t.Fatal(err)
	}
	return ct, nonce
}

func exec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// newWorld seals every value with s, except the columns named in other,
// which are sealed with that sealer instead.
func newWorld(t *testing.T, s *secretbox.Sealer, other map[string]*secretbox.Sealer) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, plain: map[string]string{}}
	res, err := db.Exec(`INSERT INTO users (username, hash, admin, updated_at) VALUES ('alice', 'x', 0, 't')`)
	if err != nil {
		t.Fatal(err)
	}
	w.user, _ = res.LastInsertId()
	by := func(col string) *secretbox.Sealer {
		if o, ok := other[col]; ok {
			return o
		}
		return s
	}
	exec(t, db, `INSERT INTO ai_custom_providers (id, name, base_url, default_model, vision, structured, key_required, created_by, created_at, name_key) VALUES ('custom-x', 'X', 'https://ai.example/v1', 'm', 0, 'none', 1, 1, 't', 'x')`)
	for _, p := range []struct{ provider, aad, plain string }{
		{"anthropic", ai.KeyAAD(w.user, "anthropic"), "canary-ai-anthropic-key"},
		{"custom-x", ai.KeyAADCustom(w.user, "custom-x", "https://ai.example/v1"), "canary-ai-custom-key"},
	} {
		sl := by("ai_keys.ciphertext")
		ct, n := seal(t, sl, p.plain, p.aad)
		exec(t, db, `INSERT INTO ai_keys (user_id, provider, ciphertext, nonce, secret_fp, hint, model, created_at) VALUES (?, ?, ?, ?, ?, 'h', 'm', 't')`,
			w.user, p.provider, ct, n, sl.Fingerprint())
	}
	w.plain["ai_keys.ciphertext"] = "canary-ai-anthropic-key"
	sl0 := by("ai_server_key.ciphertext")
	sct, sn := seal(t, sl0, "canary-ai-server-key", ai.ServerKeyAADCustom("custom-x", "https://ai.example/v1"))
	exec(t, db, `INSERT INTO ai_server_key (id, provider, ciphertext, nonce, secret_fp, hint, model, created_at, updated_at) VALUES (1, 'custom-x', ?, ?, ?, 'h', 'm', 't', 't')`,
		sct, sn, sl0.Fingerprint())
	w.plain["ai_server_key.ciphertext"] = "canary-ai-server-key"
	sl := by("mfa_totp.secret_ct")
	ct, n := seal(t, sl, "canary-totp", auth.TOTPAAD(w.user))
	pl := by("mfa_totp.pending_ct")
	pct, pn := seal(t, pl, "canary-totp-pending", auth.TOTPAAD(w.user))
	exec(t, db, `INSERT INTO mfa_totp (user_id, secret_ct, secret_nonce, secret_fp, pending_ct, pending_nonce, pending_fp, pending_at, confirmed_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 't', 't', 't')`, w.user, ct, n, sl.Fingerprint(), pct, pn, pl.Fingerprint())
	w.plain["mfa_totp.secret_ct"] = "canary-totp"
	w.plain["mfa_totp.pending_ct"] = "canary-totp-pending"
	sl = by("smtp_settings.password_ct")
	ct, n = seal(t, sl, "canary-smtp", mail.PasswordAAD)
	exec(t, db, `INSERT INTO smtp_settings (id, host, port, tls_mode, username, password_ct, password_nonce, secret_fp, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example', 587, 'starttls', 'u', ?, ?, ?, 'a@example.org', 'https://q.example', 't')`, ct, n, sl.Fingerprint())
	w.plain["smtp_settings.password_ct"] = "canary-smtp"
	sl = by("offsite_backup_settings.secret_ct")
	ct, n = seal(t, sl, "canary-offsite", offsite.SecretAAD("s3"))
	exec(t, db, `INSERT INTO offsite_backup_settings (id, enabled, target, secret_ct, secret_nonce, secret_fp, updated_at) VALUES (1, 0, 's3', ?, ?, ?, 't')`,
		ct, n, sl.Fingerprint())
	w.plain["offsite_backup_settings.secret_ct"] = "canary-offsite"
	sl = by("push_vapid.private_ct")
	ct, n = seal(t, sl, "canary-vapid", reminders.VAPIDAAD)
	exec(t, db, `INSERT INTO push_vapid (id, public_key, private_ct, private_nonce, secret_fp, created_at) VALUES (1, 'pub', ?, ?, ?, 't')`, ct, n, sl.Fingerprint())
	w.plain["push_vapid.private_ct"] = "canary-vapid"
	sl = by("oidc_providers.secret_ct")
	ct, n = seal(t, sl, "canary-oidc", auth.OIDCClientSecretAAD(1))
	exec(t, db, `INSERT INTO oidc_providers (id, slug, name, issuer, client_id, secret_ct, secret_nonce, secret_fp, created_at, updated_at)
		VALUES (1, 'kc', 'Keycloak', 'https://id.example.org', 'qinqin', ?, ?, ?, 't', 't')`, ct, n, sl.Fingerprint())
	w.plain["oidc_providers.secret_ct"] = "canary-oidc"
	return w
}

// snapshot is every sealed column's bytes and fingerprints, to prove that a
// refused rotation changed nothing.
func (w *world) snapshot(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	for _, s := range sealedColumns() {
		c := s.Column
		rows, err := w.db.Query(`SELECT ` + c.Ct + `, ` + c.Nonce + `, ` + c.FP + ` FROM ` + c.Table + ` ORDER BY rowid`)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var ct, n []byte
			var fp sql.NullString
			rows.Scan(&ct, &n, &fp)
			buf.Write(ct)
			buf.Write(n)
			buf.WriteString(fp.String)
		}
		rows.Close()
	}
	return buf.Bytes()
}

// open reads one sealed value with s (the first row of the column).
func (w *world) open(t *testing.T, s *secretbox.Sealer, table, ct string) string {
	t.Helper()
	for _, sv := range columns(map[string]string{"custom-x": "https://ai.example/v1"}) {
		c := sv.Column
		if c.Table != table || c.Ct != ct {
			continue
		}
		keys := make([]any, len(c.Keys))
		var ctb, n []byte
		dest := []any{}
		for i := range keys {
			dest = append(dest, &keys[i])
		}
		dest = append(dest, &ctb, &n)
		q := `SELECT ` + joinKeys(c.Keys) + `, ` + c.Ct + `, ` + c.Nonce + ` FROM ` + c.Table + ` ORDER BY rowid LIMIT 1`
		if err := w.db.QueryRow(q).Scan(dest...); err != nil {
			t.Fatal(err)
		}
		aad, err := c.AAD(keys)
		if err != nil {
			t.Fatal(err)
		}
		plain, err := s.Open(ctb, n, aad)
		if err != nil {
			return ""
		}
		return string(plain)
	}
	t.Fatalf("no column %s.%s", table, ct)
	return ""
}

func joinKeys(k []string) string {
	out := k[0]
	for _, s := range k[1:] {
		out += ", " + s
	}
	return out
}

func TestRotateReSealsEverySealedValueInOneGo(t *testing.T) {
	old, cur := sealer(1), sealer(100)
	w := newWorld(t, old, nil)
	counts, err := Rotate(context.Background(), w.db, old, cur)
	if err != nil {
		t.Fatalf("Rotate: %v", err)
	}
	moved := 0
	for _, c := range counts {
		moved += c.Previous
		if c.Unreadable != 0 || c.Current != 0 {
			t.Errorf("%s: %+v", c.Column, c)
		}
	}
	if moved != 9 { // two AI keys and one value in each other column
		t.Errorf("moved %d values, want 9 (%+v)", moved, counts)
	}
	for col, plain := range w.plain {
		var table, ct string
		for i := range col {
			if col[i] == '.' {
				table, ct = col[:i], col[i+1:]
			}
		}
		if got := w.open(t, cur, table, ct); got != plain {
			t.Errorf("%s under the new secret = %q, want %q", col, got, plain)
		}
	}
	st, err := Status(context.Background(), w.db, cur, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range st {
		if c.Current == 0 || c.Previous != 0 || c.Unreadable != 0 {
			t.Errorf("status after rotation %s: %+v", c.Column, c)
		}
	}
	// A second run finds everything current and changes nothing.
	before := w.snapshot(t)
	if _, err := Rotate(context.Background(), w.db, old, cur); err != nil {
		t.Fatalf("second Rotate: %v", err)
	}
	if !bytes.Equal(before, w.snapshot(t)) {
		t.Error("a second rotation re-sealed values that were already current")
	}
}

// A wrong old secret refuses the whole rotation and changes nothing.
func TestRotateWithAWrongOldSecretChangesNothing(t *testing.T) {
	real, wrong, cur := sealer(1), sealer(50), sealer(100)
	w := newWorld(t, real, nil)
	before := w.snapshot(t)
	_, err := Rotate(context.Background(), w.db, wrong, cur)
	var ue *UnreadableError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v, want an UnreadableError", err)
	}
	if !bytes.Equal(before, w.snapshot(t)) {
		t.Fatal("a refused rotation changed stored values")
	}
	if got := w.open(t, real, "smtp_settings", "password_ct"); got != "canary-smtp" {
		t.Errorf("the value no longer opens with the real secret: %q", got)
	}
}

// One value sealed with a third secret (or with the right fingerprint but a
// broken ciphertext) blocks the rotation of all the others.
func TestRotateIsAllOrNothing(t *testing.T) {
	old, cur, stray := sealer(1), sealer(100), sealer(200)
	w := newWorld(t, old, map[string]*secretbox.Sealer{"push_vapid.private_ct": stray})
	before := w.snapshot(t)
	_, err := Rotate(context.Background(), w.db, old, cur)
	var ue *UnreadableError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v, want an UnreadableError", err)
	}
	if !bytes.Equal(before, w.snapshot(t)) {
		t.Fatal("a refused rotation changed stored values")
	}

	w2 := newWorld(t, old, nil)
	exec(t, w2.db, `UPDATE smtp_settings SET password_ct = X'00112233'`)
	before = w2.snapshot(t)
	if _, err := Rotate(context.Background(), w2.db, old, cur); !errors.As(err, &ue) {
		t.Fatalf("damaged value: err = %v", err)
	}
	if !bytes.Equal(before, w2.snapshot(t)) {
		t.Fatal("a refused rotation changed stored values")
	}
}

func TestRotateRefusesTheSameSecret(t *testing.T) {
	s := sealer(1)
	w := newWorld(t, s, nil)
	if _, err := Rotate(context.Background(), w.db, sealer(1), s); !errors.Is(err, ErrSameSecret) {
		t.Fatalf("err = %v", err)
	}
}

// Without an old secret, Rotate only checks: all current is fine.
func TestRotateWithoutOldChecks(t *testing.T) {
	cur := sealer(100)
	w := newWorld(t, cur, nil)
	counts, err := Rotate(context.Background(), w.db, nil, cur)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range counts {
		n += c.Current
	}
	if n != 9 {
		t.Errorf("checked %d, want 9", n)
	}
}

// Status after a restore under another secret: every value is unreadable.
func TestStatusCountsUnreadableValues(t *testing.T) {
	w := newWorld(t, sealer(1), nil)
	st, err := Status(context.Background(), w.db, sealer(100), nil)
	if err != nil {
		t.Fatal(err)
	}
	if n := Unreadable(st); n != 9 {
		t.Errorf("unreadable = %d, want 9 (%+v)", n, st)
	}
	st, _ = Status(context.Background(), w.db, sealer(100), sealer(1))
	for _, c := range st {
		if c.Previous == 0 || c.Unreadable != 0 {
			t.Errorf("%s: %+v", c.Column, c)
		}
	}
}

// Forget clears what no secret opens, keeps what one does, never removes a
// confirmed authenticator, and afterwards the strict rotation passes but for
// those authenticators.
func TestForgetClearsUnreadableValues(t *testing.T) {
	foreign, cur := sealer(1), sealer(100)
	w := newWorld(t, foreign, map[string]*secretbox.Sealer{"ai_keys.ciphertext": cur})
	exec(t, w.db, `INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, label, created_at) VALUES (?, 'https://push.example/1', 'p', 'a', 'l', 't')`, w.user)
	got, err := Forget(context.Background(), w.db, cur, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.KeptTOTP) != 1 || got.KeptTOTP[0] != "alice" {
		t.Errorf("kept authenticators = %v, want [alice]", got.KeptTOTP)
	}
	count := func(q string) int {
		var n int
		if err := w.db.QueryRow(q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for q, want := range map[string]int{
		`SELECT COUNT(*) FROM ai_keys`:                                         2, // sealed with the current secret: kept
		`SELECT COUNT(*) FROM smtp_settings WHERE password_ct IS NULL`:         1,
		`SELECT COUNT(*) FROM offsite_backup_settings WHERE secret_ct IS NULL`: 1,
		`SELECT COUNT(*) FROM oidc_providers WHERE secret_ct IS NULL`:          1,
		`SELECT COUNT(*) FROM mfa_totp WHERE pending_ct IS NULL`:               1,
		`SELECT COUNT(*) FROM mfa_totp WHERE secret_ct IS NOT NULL`:            1, // never removed
		`SELECT COUNT(*) FROM push_vapid`:                                      0,
		`SELECT COUNT(*) FROM push_subscriptions`:                              0,
	} {
		if n := count(q); n != want {
			t.Errorf("%s = %d, want %d", q, n, want)
		}
	}
	st, _ := Status(context.Background(), w.db, cur, nil)
	for _, c := range st {
		if c.Unreadable != 0 && c.Column != "mfa_totp.secret_ct" {
			t.Errorf("still unreadable after Forget: %+v", c)
		}
	}
}
