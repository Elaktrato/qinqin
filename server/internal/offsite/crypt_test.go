package offsite

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestKeyEncryptsAndOnlyThePassphraseOpensIt(t *testing.T) {
	k, err := NewKey("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if len(k.ID) != 16 || !strings.HasPrefix(k.Recipient, "age1pq1") || len(k.Wrapped) == 0 {
		t.Fatalf("key = %+v", k)
	}
	if bytes.Contains(k.Wrapped, []byte("AGE-SECRET-KEY")) || bytes.Contains(k.Wrapped, []byte("correct horse")) {
		t.Fatal("the wrapped key shows the identity or the passphrase")
	}
	var buf bytes.Buffer
	w, err := Encrypt(&buf, k.Recipient)
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(w, "the archive")
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(buf.Bytes(), []byte("the archive")) {
		t.Fatal("plain text in the ciphertext")
	}
	if _, err := OpenKey(k.Wrapped, "wrong passphrase!"); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("wrong passphrase: %v", err)
	}
	id, err := OpenKey(k.Wrapped, "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Decrypt(bytes.NewReader(buf.Bytes()), id)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "the archive" {
		t.Fatalf("decrypt = %q, %v", got, err)
	}
	// Another key cannot open it.
	k2, _ := NewKey("another passphrase")
	id2, _ := OpenKey(k2.Wrapped, "another passphrase")
	if _, err := Decrypt(bytes.NewReader(buf.Bytes()), id2); err == nil {
		t.Fatal("another key decrypted the backup")
	}
	if KeyID(k.Recipient) != k.ID {
		t.Fatal("KeyID differs from the key's id")
	}
}

func TestPassphraseRule(t *testing.T) {
	for _, c := range []struct {
		p  string
		ok bool
	}{
		{"", false}, {"elevenchars", false}, {"twelve chars", true}, {"一二三四五六七八九十一二", true},
		{strings.Repeat("a", 1024), true}, {strings.Repeat("a", 1025), false},
		{"   twelve   ", false}, // surrounding space does not count
	} {
		if got := ValidPassphrase(c.p) == nil; got != c.ok {
			t.Errorf("ValidPassphrase(%q) ok = %v, want %v", c.p, got, c.ok)
		}
	}
}
