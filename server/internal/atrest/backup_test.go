package atrest

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/auth"
	"qinqin/internal/backup"
	"qinqin/internal/db"
	"qinqin/internal/mail"
	"qinqin/internal/reminders"
	"qinqin/internal/secretbox"
)

// secretsWorld is newWorld (one canary in every sealed column, under s)
// plus the hashed secrets made by the real code: alice's password, a
// session, an access token, an authenticator with its recovery codes, a
// reset link and an invite. canaries lists every plaintext.
type secretsWorld struct {
	*world
	canaries []string
	totp     string
	recovery []string
}

func newSecretsWorld(t *testing.T, s *secretbox.Sealer) *secretsWorld {
	t.Helper()
	w := &secretsWorld{world: newWorld(t, s, nil)}
	ctx := context.Background()
	for _, p := range w.plain {
		w.canaries = append(w.canaries, p)
	}
	w.canaries = append(w.canaries, "canary-ai-custom-key")
	const pw = "canary-password-of-carol"
	u, err := auth.CreateUser(ctx, w.db, "carol", pw, false)
	if err != nil {
		t.Fatal(err)
	}
	w.canaries = append(w.canaries, pw)
	sess, err := auth.NewSession(ctx, w.db, u.ID, auth.LoginOptions{})
	if err != nil {
		t.Fatal(err)
	}
	tok, _, err := auth.CreateToken(ctx, w.db, u.ID, auth.TokenRequest{Name: "n", Scope: "read", ExpiresInDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	m := &auth.MFA{DB: w.db, Current: s}
	now := time.Now()
	secret, _, err := m.BeginTOTP(ctx, u.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	code, _ := auth.TOTPCode(secret, now)
	codes, err := m.ConfirmTOTP(ctx, u.ID, code, now)
	if err != nil {
		t.Fatal(err)
	}
	w.totp, w.recovery = secret, codes
	raw, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(secret))
	if err != nil {
		t.Fatal(err)
	}
	w.canaries = append(w.canaries, sess, tok, tok[len(auth.TokenPrefix):], secret, string(raw), hex.EncodeToString(raw))
	w.canaries = append(w.canaries, codes...)
	return w
}

// scan fails the test when any canary appears in body.
func scan(t *testing.T, where string, body []byte, canaries []string) {
	t.Helper()
	for _, c := range canaries {
		if len(c) >= 8 && bytes.Contains(body, []byte(c)) {
			t.Errorf("%s holds a secret in plain text (%d bytes, starting %q)", where, len(c), c[:4])
		}
	}
}

// A server backup holds hashes and sealed values only: no secret in plain
// text, in the database or anywhere else in the archive.
func TestServerBackupHoldsNoPlaintextSecret(t *testing.T) {
	w := newSecretsWorld(t, sealer(1))
	// A positive control: plain text in the database shows in the scan.
	exec(t, w.db, `INSERT INTO server_meta (key, value) VALUES ('probe', 'plain-probe-value-328')`)
	dir := t.TempDir()
	var buf bytes.Buffer
	if err := backup.WriteServer(context.Background(), w.db, dir, backup.Include{DB: true}, &buf, backup.Meta{Now: time.Now()}); err != nil {
		t.Fatal(err)
	}
	files := untar(t, buf.Bytes())
	if len(files["qinqin.db"]) == 0 {
		t.Fatalf("no database in the archive (%d files)", len(files))
	}
	if !bytes.Contains(files["qinqin.db"], []byte("plain-probe-value-328")) {
		t.Fatal("the scan cannot see plain text in the snapshot (compressed pages?), so it checks nothing")
	}
	for name, body := range files {
		scan(t, "server backup "+name, body, w.canaries)
	}
	// The sealed values are there, sealed: the database holds the
	// ciphertexts, which open with the secret.
	if !bytes.Contains(files["qinqin.db"], []byte(sealer(1).Fingerprint())) {
		t.Error("the snapshot lacks the sealed values")
	}
}

// A personal backup holds no secret at all, not even sealed or hashed.
func TestPersonalBackupHoldsNoSecret(t *testing.T) {
	w := newSecretsWorld(t, sealer(1))
	var carol int64
	if err := w.db.QueryRow(`SELECT id FROM users WHERE username = 'carol'`).Scan(&carol); err != nil {
		t.Fatal(err)
	}
	for _, uid := range []int64{w.user, carol} {
		var buf bytes.Buffer
		if _, err := backup.WriteUser(context.Background(), w.db, t.TempDir(), uid, &buf, backup.Meta{Now: time.Now()}); err != nil {
			t.Fatal(err)
		}
		zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if err != nil {
			t.Fatal(err)
		}
		// Hashes and sealed values would be secret material too.
		var hashes []string
		rows, _ := w.db.Query(`SELECT hash FROM users UNION ALL SELECT token_hash FROM sessions UNION ALL SELECT token_hash FROM access_tokens
			UNION ALL SELECT code_hash FROM mfa_recovery_codes UNION ALL SELECT secret_fp FROM mfa_totp WHERE secret_fp IS NOT NULL`)
		for rows.Next() {
			var h string
			rows.Scan(&h)
			hashes = append(hashes, h)
		}
		rows.Close()
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(rc)
			rc.Close()
			scan(t, "personal backup "+f.Name, body, append(append([]string{}, w.canaries...), hashes...))
		}
	}
}

// Restoring a server backup under another QINQIN_SECRET (#328): the server
// opens the database; every sealed value reads as unreadable; the
// authenticator cannot be checked but a recovery code still passes the
// second step and the password still signs in; AI keys and the push key
// say so; Forget clears what can be entered again, and a rotation with the
// lost secret as "previous" is refused without changing anything.
func TestRestoreUnderAnotherSecret(t *testing.T) {
	orig, other := sealer(1), sealer(100)
	w := newSecretsWorld(t, orig)
	// A passkey (#156): public material only, so it is not sealed.
	exec(t, w.db, `INSERT INTO passkeys (user_id, credential_id, public_key, name, created_at) VALUES (?, ?, ?, 'laptop', 't')`,
		w.user, bytes.Repeat([]byte{7}, 16), []byte{1, 2, 3})
	var buf bytes.Buffer
	if err := backup.WriteServer(context.Background(), w.db, t.TempDir(), backup.Include{DB: true}, &buf, backup.Meta{Now: time.Now()}); err != nil {
		t.Fatal(err)
	}
	// The offline restore: the archive's files into an empty data directory.
	data := t.TempDir()
	for name, body := range untar(t, buf.Bytes()) {
		p := filepath.Join(data, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o700)
		if err := os.WriteFile(p, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	restored, err := db.Open(filepath.Join(data, "qinqin.db")) // reopen: the restored archive
	if err != nil {
		t.Fatalf("the restored database does not open: %v", err)
	}
	defer restored.Close()
	ctx := context.Background()

	st, err := Status(ctx, restored, other, nil)
	if err != nil {
		t.Fatal(err)
	}
	if Unreadable(st) != 10 { // newWorld's 9 and carol's authenticator
		t.Errorf("unreadable = %d, want 10 (%+v)", Unreadable(st), st)
	}
	var carol int64
	restored.QueryRow(`SELECT id FROM users WHERE username = 'carol'`).Scan(&carol)

	// The password and the hashed recovery codes do not depend on the secret.
	if ok, err := auth.VerifyUserPassword(ctx, restored, carol, "canary-password-of-carol"); err != nil || !ok {
		t.Errorf("password after the restore: %v %v", ok, err)
	}
	m := &auth.MFA{DB: restored, Current: other}
	code, _ := auth.TOTPCode(w.totp, time.Now().Add(30*time.Second))
	if err := m.VerifyTOTP(ctx, carol, code, time.Now().Add(30*time.Second)); !errors.Is(err, auth.ErrMFAUnavailable) {
		t.Errorf("authenticator code under another secret: %v, want ErrMFAUnavailable", err)
	}
	if err := auth.UseRecoveryCode(ctx, restored, carol, w.recovery[0]); err != nil {
		t.Errorf("recovery code after the restore: %v", err)
	}

	keys := &ai.KeyStore{DB: restored, Current: other}
	if _, err := keys.Credentials(ctx, w.user, "anthropic"); !errors.Is(err, ai.ErrKeyUndecryptable) {
		t.Errorf("AI key under another secret: %v, want ErrKeyUndecryptable", err)
	}
	if _, err := reminders.LoadVAPID(ctx, restored, other, nil, time.Now()); !errors.Is(err, secretbox.ErrOpen) {
		t.Errorf("push key under another secret: %v", err)
	}
	ms := &mail.Store{DB: restored, Current: other}
	if s, err := ms.Load(ctx); err != nil || s == nil || s.Password != mail.PasswordUndecryptable {
		t.Errorf("mail settings under another secret: %+v %v", s, err)
	}

	// The lost secret cannot be "previous": nothing changes.
	if _, err := Rotate(ctx, restored, sealer(50), other); err == nil {
		t.Error("a rotation with a wrong previous secret went through")
	}
	got, err := Forget(ctx, restored, other, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.KeptTOTP) != 2 { // alice's (newWorld) and carol's
		t.Errorf("kept authenticators %v", got.KeptTOTP)
	}
	if _, err := reminders.LoadVAPID(ctx, restored, other, nil, time.Now()); err != nil {
		t.Errorf("a new push key after forgetting the old one: %v", err)
	}
	// Passkeys do not depend on the secret and survive forgetting.
	var passkeys int
	restored.QueryRow(`SELECT COUNT(*) FROM passkeys`).Scan(&passkeys)
	if passkeys != 1 {
		t.Errorf("passkeys after the restore and forget-unreadable: %d, want 1", passkeys)
	}
	if _, err := keys.Credentials(ctx, w.user, "anthropic"); errors.Is(err, ai.ErrKeyUndecryptable) {
		t.Error("the unreadable AI key is still there")
	}
}

func untar(t *testing.T, archive []byte) map[string][]byte {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	out := map[string][]byte{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		out[h.Name] = b
	}
	return out
}
