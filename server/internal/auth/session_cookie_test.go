package auth_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// The session cookie (#377, docs/contracts/auth/session-cookie.json).

func TestSessionKeyIsDerivedAndNotTheTokenOrItsHash(t *testing.T) {
	tok := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	k := auth.SessionKey(tok)
	if len(k) != 64 {
		t.Fatalf("key length %d, want 64 hex", len(k))
	}
	sum := sha256.Sum256([]byte(tok))
	if k == tok || k == hex.EncodeToString(sum[:]) {
		t.Fatal("the key must be neither the token nor its stored hash")
	}
	if auth.SessionKey(tok) != k || auth.SessionKey(tok[:63]+"0") == k {
		t.Fatal("the key must be a function of the token")
	}
	// The contract pins the derivation (session-cookie.json).
	want := sha256.Sum256([]byte("qinqin session key v1\x00" + tok))
	if k != hex.EncodeToString(want[:]) {
		t.Fatalf("key %s does not follow the contract", k)
	}
}

func TestAuthenticateReadsTheCookieTokenOnlyWithoutAnAuthorizationHeader(t *testing.T) {
	sqlDB := dbtest.Open(t)
	u, err := auth.CreateUser(context.Background(), sqlDB, "alice", "Secret-pass-1-1", false)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := auth.NewSession(context.Background(), sqlDB, u.ID, auth.LoginOptions{})
	if err != nil {
		t.Fatal(err)
	}
	r, _ := http.NewRequest("GET", "/", nil)
	r = r.WithContext(auth.WithCookieToken(r.Context(), tok))
	p, err := auth.Authenticate(r, sqlDB)
	if err != nil || p == nil || p.User.ID != u.ID {
		t.Fatalf("cookie token: %+v %v", p, err)
	}
	// Any Authorization header wins: the cookie is not read at all.
	r.Header.Set("Authorization", "Bearer nonsense")
	if p, _ := auth.Authenticate(r, sqlDB); p != nil {
		t.Fatal("an Authorization header must keep the cookie out")
	}
	// No context token: anonymous.
	r2, _ := http.NewRequest("GET", "/", nil)
	if p, _ := auth.Authenticate(r2, sqlDB); p != nil {
		t.Fatal("no credential must be anonymous")
	}
}

func TestRotateSessionKeepsTheRowAndKillsTheOldToken(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	u, err := auth.CreateUser(ctx, sqlDB, "alice", "Secret-pass-1-1", false)
	if err != nil {
		t.Fatal(err)
	}
	old, err := auth.NewSession(ctx, sqlDB, u.ID, auth.LoginOptions{Device: "Pixel", Level: auth.LevelEnroll})
	if err != nil {
		t.Fatal(err)
	}
	var id int64
	var created string
	if err := sqlDB.QueryRow(`SELECT id, created_at FROM sessions`).Scan(&id, &created); err != nil {
		t.Fatal(err)
	}
	fresh, createdAt, err := auth.RotateSession(ctx, sqlDB, id, old)
	if err != nil {
		t.Fatal(err)
	}
	if fresh == old || len(fresh) != 64 {
		t.Fatalf("rotated token %q", fresh)
	}
	if createdAt.UTC().Format("2006-01-02T15:04:05Z07:00") != created {
		t.Errorf("created %v, want %s", createdAt, created)
	}
	var n int
	var id2 int64
	var level, device, created2 string
	if err := sqlDB.QueryRow(`SELECT COUNT(*), MAX(id), MAX(level), MAX(device), MAX(created_at) FROM sessions`).Scan(&n, &id2, &level, &device, &created2); err != nil {
		t.Fatal(err)
	}
	if n != 1 || id2 != id || level != auth.LevelEnroll || device != "Pixel" || created2 != created {
		t.Errorf("row after rotation: n=%d id=%d level=%s device=%s created=%s", n, id2, level, device, created2)
	}
	bearer := func(tok string) *auth.Principal {
		r, _ := http.NewRequest("GET", "/", nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		p, err := auth.Authenticate(r, sqlDB)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if bearer(old) != nil {
		t.Error("the old token still authenticates")
	}
	if p := bearer(fresh); p == nil || p.SessionID != id {
		t.Errorf("the new token: %+v", p)
	}
	// The old token cannot rotate again (a second tab, a copied token).
	if _, _, err := auth.RotateSession(ctx, sqlDB, id, old); !errors.Is(err, auth.ErrSessionGone) {
		t.Errorf("second rotation: %v, want ErrSessionGone", err)
	}
	alive, err := auth.SessionAlive(ctx, sqlDB, fresh)
	if err != nil || !alive {
		t.Errorf("alive(fresh) = %v %v", alive, err)
	}
	if alive, _ := auth.SessionAlive(ctx, sqlDB, old); alive {
		t.Error("alive(old) = true")
	}
}
