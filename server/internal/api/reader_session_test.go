package api_test

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"qinqin/internal/auth"
)

// readerTokens caches readerToken's token per test server URL.
var readerTokens sync.Map

// readerName is the account readerToken signs in as.
const readerName = "dict-reader"

// readerToken is a signed-in learner's bearer token on the test server at
// tsURL, made once per server. The dictionary reads (entries, search,
// lookup, characters, components, grammar lessons, level lists, starter
// sets, stroke shapes) need a session; their tests read them as any
// signed-in user. The account is a plain user created in the database, so a
// test's own first registerUser still becomes the administrator only when
// it runs before this.
func readerToken(t *testing.T, tsURL string) string {
	t.Helper()
	if tok, ok := readerTokens.Load(tsURL); ok {
		return tok.(string)
	}
	v, ok := testDBs.Load(tsURL)
	if !ok {
		t.Fatalf("readerToken: %s was not started with newTestServer", tsURL)
	}
	if _, err := auth.CreateUser(context.Background(), v.(*sql.DB), readerName, "Secret-pass-1-"+readerName, false); err != nil {
		t.Fatalf("create %s: %v", readerName, err)
	}
	tok := login(t, tsURL, readerName)
	readerTokens.Store(tsURL, tok)
	return tok
}

// readerOnly: the only account on sqlDB is readerToken's, so registerUser
// still makes a test's first own user the administrator.
func readerOnly(t *testing.T, sqlDB *sql.DB) bool {
	t.Helper()
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, readerName).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}
