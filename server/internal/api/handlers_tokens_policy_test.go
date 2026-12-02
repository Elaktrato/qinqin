package api_test

import (
	"encoding/json"
	"io"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/auth"
)

func tokenDays(t *testing.T, at map[string]any) int {
	t.Helper()
	c, err1 := time.Parse(time.RFC3339, at["createdAt"].(string))
	e, err2 := time.Parse(time.RFC3339, at["expiresAt"].(string))
	if err1 != nil || err2 != nil {
		t.Fatalf("dates %v", at)
	}
	return int(e.Sub(c).Hours() / 24)
}

func tokenLifetime(t *testing.T, url, session string) (int, int) {
	t.Helper()
	resp := doJSON(t, "GET", url, "/api/account/tokens", session, nil)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var out struct {
		DefaultDays *int `json:"defaultDays"`
		MaxDays     *int `json:"maxDays"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.DefaultDays == nil || out.MaxDays == nil {
		t.Fatalf("list %s: %v", raw, err)
	}
	return *out.DefaultDays, *out.MaxDays
}

// Owner decision (#328): a token that names no lifetime expires after 90
// days; the list tells clients the default and the longest.
func TestTokenLifetimeDefaultsTo90Days(t *testing.T) {
	captureLog(t)
	ts, _ := newTokenServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	for _, b := range []map[string]any{
		{"name": "absent", "scope": "read", "workspaceId": nil, "currentPassword": "Secret-pass-1-alice"},
		{"name": "null", "scope": "read", "workspaceId": nil, "expiresInDays": nil, "currentPassword": "Secret-pass-1-alice"},
	} {
		st, c, e, _ := createTok(t, ts.URL, alice, b)
		if st != 201 {
			t.Fatalf("%v: %d %+v", b["name"], st, e)
		}
		if d := tokenDays(t, c.AccessToken); d != 90 {
			t.Errorf("%v: lifetime %d days, want 90", b["name"], d)
		}
	}
	if d, m := tokenLifetime(t, ts.URL, alice); d != 90 || m != 365 {
		t.Errorf("list lifetime %d/%d, want 90/365", d, m)
	}
}

// QINQIN_TOKEN_DAYS and QINQIN_TOKEN_MAX_DAYS reach the routes.
func TestTokenLifetimePolicy(t *testing.T) {
	captureLog(t)
	ts, _ := newPolicyServer(t, api.WithTokenPolicy(auth.TokenPolicy{DefaultDays: 30, MaxDays: 60}))
	alice := registerUser(t, ts.URL, "alice", "")
	st, c, e, _ := createTok(t, ts.URL, alice, map[string]any{"name": "n", "scope": "read", "workspaceId": nil, "currentPassword": "Secret-pass-1-alice"})
	if st != 201 || tokenDays(t, c.AccessToken) != 30 {
		t.Fatalf("default: %d %+v %+v", st, c.AccessToken, e)
	}
	if st, _, e, _ := createTok(t, ts.URL, alice, tokenBody("n", "read", 61, nil, "Secret-pass-1-alice")); st != 422 || e.Message != "The expiry must be 1 to 60 days." {
		t.Errorf("61 days: %d %+v", st, e)
	}
	if st, c, e, _ := createTok(t, ts.URL, alice, tokenBody("n", "read", 60, nil, "Secret-pass-1-alice")); st != 201 || tokenDays(t, c.AccessToken) != 60 {
		t.Errorf("60 days: %d %+v", st, e)
	}
	if d, m := tokenLifetime(t, ts.URL, alice); d != 30 || m != 60 {
		t.Errorf("list lifetime %d/%d, want 30/60", d, m)
	}
	// An invalid policy falls back to the default one.
	ts2, _ := newPolicyServer(t, api.WithTokenPolicy(auth.TokenPolicy{DefaultDays: 400, MaxDays: 500}))
	bob := registerUser(t, ts2.URL, "bob", "")
	if d, m := tokenLifetime(t, ts2.URL, bob); d != 90 || m != 365 {
		t.Errorf("invalid policy: %d/%d", d, m)
	}
}
