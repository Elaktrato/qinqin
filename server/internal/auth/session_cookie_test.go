package auth_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// The session cookie (#377, docs/contracts/auth/session-cookie.json).

func TestSplitSessionHalvesTheToken(t *testing.T) {
	tok := "0123456789abcdef0123456789abcdef" + "fedcba9876543210fedcba9876543210"
	cookie, key := auth.SplitSession(tok)
	if cookie != tok[:32] || key != tok[32:] || len(cookie) != auth.SessionHalf || len(key) != auth.SessionHalf {
		t.Fatalf("split %q %q", cookie, key)
	}
	if auth.JoinSession(cookie, key) != tok {
		t.Fatal("join must undo split")
	}
	// Only two lower-case hex halves of the right length make a session token.
	for _, bad := range [][2]string{{cookie, ""}, {"", key}, {cookie, key + "0"}, {cookie, strings.ToUpper(key)}, {cookie, "-"}, {tok, key}} {
		if got := auth.JoinSession(bad[0], bad[1]); got != "" {
			t.Errorf("join(%q, %q) = %q, want none", bad[0], bad[1], got)
		}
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

func TestRotateSessionKeepsTheRowAndRetiresTheOldToken(t *testing.T) {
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
	if p := bearer(fresh); p == nil || p.SessionID != id {
		t.Errorf("the new token: %+v", p)
	}
	// The old token works as a bearer until the new cookie is first used
	// (retire on first use, session_move_race_test.go); then it is dead.
	if p := bearer(old); p == nil || p.SessionID != id {
		t.Errorf("the pending old token: %+v", p)
	}
	cr, _ := http.NewRequest("GET", "/", nil)
	if p, err := auth.Authenticate(cr.WithContext(auth.WithCookieToken(cr.Context(), fresh)), sqlDB); err != nil || p == nil {
		t.Fatalf("the cookie: %+v %v", p, err)
	}
	if bearer(old) != nil {
		t.Error("the old token still authenticates after the cookie's first use")
	}
	// Retired, the old token cannot rotate again (a copied token).
	if _, _, err := auth.RotateSession(ctx, sqlDB, id, old); !errors.Is(err, auth.ErrSessionGone) {
		t.Errorf("second rotation: %v, want ErrSessionGone", err)
	}
	if live, err := auth.LiveSession(ctx, sqlDB, []string{old, "x", fresh}); err != nil || live != fresh {
		t.Errorf("LiveSession = %q %v, want the fresh token", live, err)
	}
	if live, err := auth.LiveSession(ctx, sqlDB, []string{old}); err != nil || live != "" {
		t.Errorf("LiveSession(old) = %q %v", live, err)
	}
	alive, err := auth.SessionAlive(ctx, sqlDB, fresh)
	if err != nil || !alive {
		t.Errorf("alive(fresh) = %v %v", alive, err)
	}
	if alive, _ := auth.SessionAlive(ctx, sqlDB, old); alive {
		t.Error("alive(old) = true")
	}
}
