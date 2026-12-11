package config

import (
	"encoding/base64"
	"testing"

	"qinqin/internal/secretbox"
)

func TestLoadSecrets(t *testing.T) {
	get := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if s := LoadSecrets(get(nil)); s.State != secretbox.SecretMissing || s.Current != nil {
		t.Errorf("unset: %+v", s)
	}
	if s := LoadSecrets(get(map[string]string{"QINQIN_SECRET": "short"})); s.State != secretbox.SecretInvalid || s.Current != nil {
		t.Errorf("invalid: %+v", s)
	}
	s := LoadSecrets(get(map[string]string{"QINQIN_SECRET": b64seed(1), "QINQIN_SECRET_PREVIOUS": b64seed(2)}))
	if s.State != secretbox.SecretOK || s.Current == nil || s.Previous == nil || s.PreviousInvalid {
		t.Errorf("both: %+v", s)
	}
	s = LoadSecrets(get(map[string]string{"QINQIN_SECRET": b64seed(1), "QINQIN_SECRET_PREVIOUS": "garbage"}))
	if s.Current == nil || s.Previous != nil || !s.PreviousInvalid {
		t.Errorf("bad previous: %+v", s)
	}
}

func b64seed(seed byte) string {
	b := make([]byte, 32)
	for i := range b {
		b[i] = seed + byte(i)
	}
	return base64.StdEncoding.EncodeToString(b)
}
