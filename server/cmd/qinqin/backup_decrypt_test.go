package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/offsite"
)

func TestBackupDecrypt(t *testing.T) {
	defer offsite.SetWorkFactorForTest(10)()
	dir := t.TempDir()
	k, err := offsite.NewKey("twelve chars or more")
	if err != nil {
		t.Fatal(err)
	}
	var enc bytes.Buffer
	w, _ := offsite.Encrypt(&enc, k.Recipient)
	w.Write([]byte("the tar.gz"))
	w.Close()
	keyFile, in, out := filepath.Join(dir, offsite.KeyName(k.ID)), filepath.Join(dir, "b.tar.gz.age"), filepath.Join(dir, "b.tar.gz")
	os.WriteFile(keyFile, k.Wrapped, 0o600)
	os.WriteFile(in, enc.Bytes(), 0o600)
	env := func(v string) func(string) string {
		return func(k string) string {
			if k == "QINQIN_BACKUP_PASSPHRASE" {
				return v
			}
			return ""
		}
	}
	var stderr bytes.Buffer
	// From standard input.
	if err := backupDecryptCmd([]string{"--key", keyFile, "--in", in, "--out", out}, strings.NewReader("twelve chars or more\n"), nil, &stderr, env("")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(out); string(b) != "the tar.gz" {
		t.Fatalf("out = %q", b)
	}
	if st, _ := os.Stat(out); st.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", st.Mode())
	}
	// From the environment, to standard output.
	var stdout bytes.Buffer
	if err := backupDecryptCmd([]string{"--key", keyFile, "--in", in, "--out", "-"}, strings.NewReader(""), &stdout, &stderr, env("twelve chars or more")); err != nil || stdout.String() != "the tar.gz" {
		t.Fatalf("stdout = %q, %v", stdout.String(), err)
	}
	// A wrong passphrase writes nothing.
	os.Remove(out)
	err = backupDecryptCmd([]string{"--key", keyFile, "--in", in, "--out", out}, strings.NewReader(""), nil, &stderr, env("not the passphrase"))
	if err == nil || !strings.Contains(err.Error(), "passphrase does not open") {
		t.Fatalf("wrong passphrase: %v", err)
	}
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a wrong passphrase left a file")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".qinqin-decrypt-*")); len(left) != 0 {
		t.Fatalf("temporary files left: %v", left)
	}
	if err := backupDecryptCmd([]string{"--key", keyFile}, nil, nil, &stderr, env("")); !errors.Is(err, errUsage) {
		t.Fatalf("missing flags: %v", err)
	}
	if strings.Contains(stderr.String(), "twelve chars") {
		t.Fatal("the passphrase was echoed")
	}
}
