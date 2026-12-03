package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// keyPaths lists the object keys of v as paths (arrays contribute their
// first element's keys), so two answers can be compared by shape.
func keyPaths(prefix string, v any, out map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			p := prefix + "." + k
			out[p] = true
			keyPaths(p, c, out)
		}
	case []any:
		if len(x) > 0 {
			keyPaths(prefix+"[]", x[0], out)
		}
	}
}

// The live GET /api/admin/offsite-backup has exactly the keys of
// docs/contracts/offsite-backup/offsite-backup.json's answer (with every
// status record present), and the settingFields are the fields the server
// names.
func TestOffsiteAnswerMatchesTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/offsite-backup/offsite-backup.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Answer        any
		SettingFields []string
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	e := newOffsiteEnv(t)
	const pass = "a passphrase for the contract"
	doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/key", e.owner, map[string]any{"passphrase": pass, "currentPassword": "Secret-pass-1-owner"})
	doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, map[string]any{"enabled": true, "target": "local", "frequency": "daily", "time": "03:00",
		"timeZone": "UTC", "keep": 7, "currentPassword": "Secret-pass-1-owner"})
	doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/run", e.owner, nil)
	e.wait(t)
	doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/restore-test", e.owner, map[string]any{"passphrase": "wrong passphrase here"})
	e.wait(t)
	_, live := e.get(t)
	var got any
	json.Unmarshal([]byte(live), &got)
	g, w := map[string]bool{}, map[string]bool{}
	keyPaths("", got, g)
	keyPaths("", c.Answer, w)
	// The live answer has no failed backup and nothing running: those
	// records are null there.
	for p := range w {
		if !g[p] && !hasPrefixAny(p, ".status.lastFailure.", ".status.running.") {
			t.Errorf("the contract has %s, the server does not", p)
		}
	}
	for p := range g {
		if !w[p] {
			t.Errorf("the server answers %s, the contract does not", p)
		}
	}
	// invalid_offsite_setting fields: each one the server can name.
	named := []string{}
	for _, body := range []map[string]any{
		{"target": "ftp"},
		{"target": "s3", "s3": map[string]any{"endpoint": "http://x"}},
		{"target": "s3", "s3": map[string]any{"endpoint": "https://s3.example.com", "region": "X"}},
		{"target": "s3", "s3": map[string]any{"endpoint": "https://s3.example.com", "region": "eu", "bucket": "B"}},
		{"target": "s3", "s3": map[string]any{"endpoint": "https://s3.example.com", "region": "eu", "bucket": "bkt", "prefix": ".."}},
		{"target": "s3", "s3": map[string]any{"endpoint": "https://s3.example.com", "region": "eu", "bucket": "bkt"}},
		{"target": "webdav", "webdav": map[string]any{"url": "ftp://x"}},
		{"target": "webdav", "webdav": map[string]any{"url": "https://dav.example.com", "username": ""}},
		{"target": "local", "frequency": "hourly", "time": "03:00", "timeZone": "UTC", "keep": 7},
		{"target": "local", "frequency": "daily", "time": "03:00", "timeZone": "UTC", "keep": 0},
	} {
		_, b := errCode(t, doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, body))
		if f, ok := b["field"].(string); ok {
			named = append(named, f)
		}
	}
	if !slices.Equal(named, c.SettingFields) {
		t.Errorf("fields = %v, the contract's %v", named, c.SettingFields)
	}
}

func hasPrefixAny(s string, prefixes ...string) bool {
	for _, p := range prefixes {
		if len(s) >= len(p) && s[:len(p)] == p {
			return true
		}
	}
	return false
}
