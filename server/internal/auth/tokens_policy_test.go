package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"qinqin/internal/auth"
)

// The operator's maximum bounds expiresInDays (#328); zero means 365.
func TestTokenRequestHonoursTheMaximum(t *testing.T) {
	for _, c := range []struct {
		days, max int
		ok        bool
	}{{365, 0, true}, {366, 0, false}, {90, 90, true}, {91, 90, false}, {1, 1, true}, {0, 90, false}} {
		r := req("n", "read", c.days, nil)
		r.MaxDays = c.max
		err := auth.ValidateTokenRequest(r)
		if (err == nil) != c.ok {
			t.Errorf("days %d max %d: err = %v", c.days, c.max, err)
		}
		var re *auth.TokenRequestError
		if err != nil && (!errors.As(err, &re) || re.Field != "expiresInDays") {
			t.Errorf("days %d max %d: err = %v, want the expiresInDays field", c.days, c.max, err)
		}
	}
}

func TestTokenPolicy(t *testing.T) {
	if p := auth.DefaultTokenPolicy; p.DefaultDays != 90 || p.MaxDays != 365 {
		t.Fatalf("default policy %+v, want 90 and 365 (owner decision)", p)
	}
	for _, p := range []auth.TokenPolicy{{0, 365}, {90, 0}, {90, 366}, {91, 90}} {
		if p.Valid() == nil {
			t.Errorf("%+v accepted", p)
		}
	}
	if (auth.TokenPolicy{DefaultDays: 30, MaxDays: 30}).Valid() != nil {
		t.Error("30/30 refused")
	}
}

// A lowered maximum shortens live tokens that outlast it, to created_at +
// max; shorter tokens, expired ones and other values are left alone.
func TestClampTokenExpiry(t *testing.T) {
	sqlDB, _, u1, u2, _, _ := tokenDB(t)
	ctx := context.Background()
	created := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	defer auth.SetClockForTest(func() time.Time { return created })()
	_, long, err := auth.CreateToken(ctx, sqlDB, u1, req("long", "read", 365, nil))
	if err != nil {
		t.Fatal(err)
	}
	_, short, _ := auth.CreateToken(ctx, sqlDB, u2, req("short", "read", 30, nil))
	at := created.Add(40 * 24 * time.Hour)
	n, err := auth.ClampTokenExpiry(ctx, sqlDB, 90, at)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("clamped %d, want 1", n)
	}
	exp := func(id int64) string {
		var s string
		sqlDB.QueryRow(`SELECT expires_at FROM access_tokens WHERE id = ?`, id).Scan(&s)
		return s
	}
	if got := exp(long.ID); got != "2026-08-30T12:00:00Z" {
		t.Errorf("long token expires %s, want created + 90 days", got)
	}
	if got := exp(short.ID); got != short.ExpiresAt {
		t.Errorf("short token changed: %s", got)
	}
	if n, _ := auth.ClampTokenExpiry(ctx, sqlDB, 90, at); n != 0 {
		t.Errorf("a second pass clamped %d", n)
	}
	// A cap shorter than a token's age ends it now (at), not in the past.
	n, _ = auth.ClampTokenExpiry(ctx, sqlDB, 7, at)
	if n != 1 || exp(long.ID) != at.Format(time.RFC3339) {
		t.Errorf("cap below the age: n=%d, expires %s, want %s", n, exp(long.ID), at.Format(time.RFC3339))
	}
}
