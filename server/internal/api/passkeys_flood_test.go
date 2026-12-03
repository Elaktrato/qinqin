package api_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
)

// #330 review accounts-2: anonymous passkey option requests from many client
// addresses (here 400 IPv6 /64s, under 2 /56s) must not fill the ceremony
// store for everyone: a signed-in user's registration and a new visitor's
// sign-in still get their options.
func TestAnonymousPasskeyOptionsCannotBlockOtherCeremonies(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil, api.WithPublicURL(pkOrigin)))
	t.Cleanup(ts.Close)
	owner := registerUser(t, ts.URL, "owner", "")
	begin := func(xff string) int {
		req, _ := http.NewRequest("POST", ts.URL+"/api/auth/passkey/begin", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		// The test server's peer is loopback, a default trusted proxy, as a
		// reverse proxy would be.
		req.Header.Set("X-Forwarded-For", xff)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, r.Body)
		r.Body.Close()
		return r.StatusCode
	}
	for i := 0; i < 400; i++ {
		for j := 0; j < 30; j++ {
			if st := begin(fmt.Sprintf("2001:db8:0:%x::1", i)); st == http.StatusServiceUnavailable {
				t.Fatalf("anonymous options request %d/%d = 503: the store filled", i, j)
			}
		}
	}
	if r := doJSON(t, "POST", ts.URL, "/api/account/passkeys/register/begin", owner,
		map[string]any{"name": "Laptop", "password": "Secret-pass-1-owner"}); r.StatusCode != 200 {
		t.Errorf("a signed-in user's passkey registration after the flood = %d, want 200", r.StatusCode)
	}
	if st := begin("2001:db8:ffff::1"); st != 200 {
		t.Errorf("a new visitor's sign-in options after the flood = %d, want 200", st)
	}
}
