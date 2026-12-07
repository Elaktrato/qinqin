package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/config"
	"qinqin/internal/db"
	"qinqin/internal/dbtest"
	"qinqin/internal/mail"
	"qinqin/internal/secretbox"
)

func sealerOf(t *testing.T, v string) *secretbox.Sealer {
	t.Helper()
	raw, st := secretbox.ParseSecret(v)
	if st != secretbox.SecretOK {
		t.Fatal(st)
	}
	return secretbox.NewSealer(raw)
}

// secretDataDir makes a data directory whose SMTP password is sealed with
// the secret v.
func secretDataDir(t *testing.T, v string) string {
	t.Helper()
	dir := t.TempDir()
	dbtest.File(t, filepath.Join(dir, "qinqin.db"))
	sqlDB, err := db.Open(filepath.Join(dir, "qinqin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	s := sealerOf(t, v)
	ct, n, _ := s.Seal([]byte("canary-smtp-password"), mail.PasswordAAD)
	if _, err := sqlDB.Exec(`INSERT INTO smtp_settings (id, host, port, tls_mode, username, password_ct, password_nonce, secret_fp, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example', 587, 'starttls', 'u', ?, ?, ?, 'a@example.org', 'https://q.example', 't')`, ct, n, s.Fingerprint()); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSecretCommandRotatesAndRefusesAWrongOldSecret(t *testing.T) {
	old, cur, wrong := b64(1), b64(100), b64(50)
	dir := secretDataDir(t, old)
	var out, errOut bytes.Buffer

	// A wrong old secret: refused, nothing changes, the output names it.
	err := secretCmd([]string{"rotate", "--data", dir}, &out, &errOut, envOf(map[string]string{"QINQIN_SECRET": cur, "QINQIN_SECRET_PREVIOUS": wrong}))
	if err == nil || !strings.Contains(err.Error(), "nothing was changed") || !strings.Contains(err.Error(), "SMTP password") {
		t.Fatalf("wrong old secret: err = %v", err)
	}
	out.Reset()
	if err := secretCmd([]string{"status", "--data", dir}, &out, &errOut, envOf(map[string]string{"QINQIN_SECRET": cur, "QINQIN_SECRET_PREVIOUS": old})); err != nil {
		t.Fatal(err)
	}
	if !countsLine(out.String(), "SMTP password", "0", "1", "0") {
		t.Fatalf("status after the refused rotation:\n%s", out.String())
	}

	// The right one: moved.
	out.Reset()
	if err := secretCmd([]string{"rotate", "--data", dir}, &out, &errOut, envOf(map[string]string{"QINQIN_SECRET": cur, "QINQIN_SECRET_PREVIOUS": old})); err != nil {
		t.Fatalf("rotate: %v\n%s", err, out.String())
	}
	if !countsLine(out.String(), "SMTP password", "0", "1", "0") || !strings.Contains(out.String(), "done") {
		t.Fatalf("rotate output:\n%s", out.String())
	}
	out.Reset()
	secretCmd([]string{"status", "--data", dir}, &out, &errOut, envOf(map[string]string{"QINQIN_SECRET": cur}))
	if !countsLine(out.String(), "SMTP password", "1", "0", "0") {
		t.Fatalf("status after rotation:\n%s", out.String())
	}
	for _, s := range []string{old, cur, wrong, sealerOf(t, cur).Fingerprint(), sealerOf(t, old).Fingerprint(), "canary-smtp-password"} {
		if strings.Contains(out.String()+errOut.String(), s) {
			t.Fatalf("the command printed a secret or a fingerprint")
		}
	}
}

func TestSecretCommandForgetsUnreadable(t *testing.T) {
	dir := secretDataDir(t, b64(1))
	var out bytes.Buffer
	env := envOf(map[string]string{"QINQIN_SECRET": b64(100)})
	if err := secretCmd([]string{"status", "--data", dir}, &out, &out, env); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "open with neither secret") {
		t.Fatalf("status did not report the unreadable value:\n%s", out.String())
	}
	out.Reset()
	if err := secretCmd([]string{"forget-unreadable", "--data", dir}, &out, &out, env); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := secretCmd([]string{"rotate", "--data", dir}, &out, &out, env); err != nil {
		t.Fatalf("check after forgetting: %v\n%s", err, out.String())
	}
}

func TestSecretCommandUsage(t *testing.T) {
	var out bytes.Buffer
	env := envOf(map[string]string{"QINQIN_SECRET": b64(1)})
	for _, args := range [][]string{nil, {"--data", "x"}, {"spin"}, {"rotate", "--data", t.TempDir(), b64(2)}} {
		if err := secretCmd(args, &out, &out, env); !errors.Is(err, errUsage) {
			t.Errorf("%v: err = %v, want a usage error", args, err)
		}
	}
	for env, want := range map[string]string{
		"":     "not set",
		"nope": "not 32 bytes",
	} {
		err := secretCmd([]string{"status", "--data", t.TempDir()}, &out, &out, envOf(map[string]string{"QINQIN_SECRET": env}))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("QINQIN_SECRET=%q: err = %v", env, err)
		}
	}
	err := secretCmd([]string{"status", "--data", t.TempDir()}, &out, &out, envOf(map[string]string{"QINQIN_SECRET": b64(1), "QINQIN_SECRET_PREVIOUS": "short"}))
	if err == nil || !strings.Contains(err.Error(), "PREVIOUS") {
		t.Errorf("bad previous: err = %v", err)
	}
}

// countsLine reports whether out has a line starting with name followed by
// the three numbers.
func countsLine(out, name string, nums ...string) bool {
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, name) {
			continue
		}
		f := strings.Fields(strings.TrimPrefix(line, name))
		if len(f) == 3 && f[0] == nums[0] && f[1] == nums[1] && f[2] == nums[2] {
			return true
		}
	}
	return false
}

// serve's start-up line after a restore under another secret: a count, no
// secret and no fingerprint.
func TestWarnUnreadableSecrets(t *testing.T) {
	dir := secretDataDir(t, b64(1))
	sqlDB, err := db.Open(filepath.Join(dir, "qinqin.db")) // reopen
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	var lines []string
	logf := func(f string, a ...any) { lines = append(lines, fmt.Sprintf(f, a...)) }
	warnUnreadableSecrets(context.Background(), sqlDB, config.LoadSecrets(envOf(map[string]string{"QINQIN_SECRET": b64(100)})), logf)
	if len(lines) != 1 || !strings.Contains(lines[0], "1 sealed values") {
		t.Fatalf("lines = %q", lines)
	}
	lines = nil
	warnUnreadableSecrets(context.Background(), sqlDB, config.LoadSecrets(envOf(map[string]string{"QINQIN_SECRET": b64(1)})), logf)
	if len(lines) != 0 {
		t.Fatalf("lines with the right secret = %q", lines)
	}
}
