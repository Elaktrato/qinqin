package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// Retire on first use (#377 follow-up, owner 2026-12-07,
// docs/superpowers/plans/2026-12-07-377-cookie-move-race.md): the token a move
// replaced keeps working as a bearer until the new cookie is first used, so a
// move whose answer is lost does not sign the user out.

type moveWorld struct {
	t   *testing.T
	ctx context.Context
	db  *sql.DB
	uid int64
}

func newMoveWorld(t *testing.T) *moveWorld {
	t.Helper()
	sqlDB := dbtest.Open(t)
	u, err := auth.CreateUser(context.Background(), sqlDB, "alice", "Secret-pass-1-1", true)
	if err != nil {
		t.Fatal(err)
	}
	return &moveWorld{t: t, ctx: context.Background(), db: sqlDB, uid: u.ID}
}

// session signs alice in and returns the token and the session id.
func (w *moveWorld) session() (string, int64) {
	w.t.Helper()
	tok, err := auth.NewSession(w.ctx, w.db, w.uid, auth.LoginOptions{})
	if err != nil {
		w.t.Fatal(err)
	}
	var id int64
	if err := w.db.QueryRow(`SELECT MAX(id) FROM sessions`).Scan(&id); err != nil {
		w.t.Fatal(err)
	}
	return tok, id
}

// moved signs in and moves the session: the old token, the fresh one, the id.
func (w *moveWorld) moved() (string, string, int64) {
	w.t.Helper()
	old, id := w.session()
	fresh, _, err := auth.RotateSession(w.ctx, w.db, id, old)
	if err != nil {
		w.t.Fatal(err)
	}
	return old, fresh, id
}

func (w *moveWorld) bearer(tok string) *auth.Principal {
	w.t.Helper()
	r, _ := http.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	p, err := auth.Authenticate(r, w.db)
	if err != nil {
		w.t.Fatal(err)
	}
	return p
}

func (w *moveWorld) cookie(tok string) *auth.Principal {
	w.t.Helper()
	r, _ := http.NewRequest("GET", "/", nil)
	r = r.WithContext(auth.WithCookieToken(r.Context(), tok))
	p, err := auth.Authenticate(r, w.db)
	if err != nil {
		w.t.Fatal(err)
	}
	return p
}

func TestRotateSessionKeepsTheOldTokenUntilTheCookieIsUsed(t *testing.T) {
	w := newMoveWorld(t)
	old, fresh, id := w.moved()
	// The answer was lost: the client still holds only the old bearer.
	if p := w.bearer(old); p == nil || p.SessionID != id {
		t.Fatalf("the old bearer after the move: %+v, want session %d", p, id)
	}
	if p := w.bearer(old); p == nil {
		t.Fatal("bearer requests must not retire the old token")
	}
	// Only as a bearer: a cookie and key that join to the old token are nothing.
	if p := w.cookie(old); p != nil {
		t.Error("the old token must not authenticate as a cookie")
	}
	// The cookie gate's checks name only the fresh token.
	if alive, _ := auth.SessionAlive(w.ctx, w.db, old); alive {
		t.Error("SessionAlive(old) = true")
	}
	if live, err := auth.LiveSession(w.ctx, w.db, []string{old, fresh}); err != nil || live != fresh {
		t.Errorf("LiveSession = %q %v, want the fresh token", live, err)
	}
	// Only the hash is stored.
	var pending sql.NullString
	if err := w.db.QueryRow(`SELECT old_token_hash FROM sessions WHERE id = ?`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if !pending.Valid || pending.String == old || len(pending.String) != 64 {
		t.Errorf("old_token_hash = %v, want a SHA-256 hex digest", pending)
	}
}

func TestRotateSessionAgainWithThePendingOldToken(t *testing.T) {
	w := newMoveWorld(t)
	old, first, id := w.moved()
	second, _, err := auth.RotateSession(w.ctx, w.db, id, old)
	if err != nil {
		t.Fatalf("a repeated move with the pending old token: %v", err)
	}
	if second == first || second == old {
		t.Fatal("the repeated move must issue a fresh token")
	}
	if p := w.cookie(first); p != nil {
		t.Error("the never-delivered first token still authenticates")
	}
	if p := w.cookie(second); p == nil || p.SessionID != id {
		t.Errorf("the second token: %+v", p)
	}
	var n int
	if err := w.db.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&n); err != nil || n != 1 {
		t.Errorf("sessions = %d %v, want the one row", n, err)
	}
	// The first fresh token cannot move either.
	if _, _, err := auth.RotateSession(w.ctx, w.db, id, first); !errors.Is(err, auth.ErrSessionGone) {
		t.Errorf("rotating the dead first token: %v, want ErrSessionGone", err)
	}
}

func TestFirstCookieRequestRetiresTheOldToken(t *testing.T) {
	w := newMoveWorld(t)
	old, fresh, id := w.moved()
	if p := w.cookie(fresh); p == nil || p.SessionID != id {
		t.Fatalf("the cookie: %+v", p)
	}
	if p := w.bearer(old); p != nil {
		t.Error("the old bearer still authenticates after the cookie's first use")
	}
	if _, _, err := auth.RotateSession(w.ctx, w.db, id, old); !errors.Is(err, auth.ErrSessionGone) {
		t.Errorf("a move with the retired token: %v, want ErrSessionGone", err)
	}
	if p := w.cookie(fresh); p == nil {
		t.Error("the cookie stops working")
	}
}

func TestEndingTheSessionEndsThePendingOldToken(t *testing.T) {
	cases := []struct {
		name string
		end  func(w *moveWorld, id int64)
		// expired: the row stays until the janitor; Authenticate refuses it
		// (and so the move route, which authenticates first).
		expired bool
	}{
		{"sign-out", func(w *moveWorld, id int64) {
			if _, err := auth.RevokeSession(w.ctx, w.db, w.uid, id); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"revoke one", func(w *moveWorld, id int64) {
			if _, err := auth.RevokeSessionAudited(w.ctx, w.db, w.uid, id); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"sign out others from this session", func(w *moveWorld, id int64) {
			if _, err := auth.RevokeOthersAudited(w.ctx, w.db, w.uid, id, "others"); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"sign out others from another session", func(w *moveWorld, id int64) {
			_, other := w.session()
			if _, err := auth.RevokeOthersAudited(w.ctx, w.db, w.uid, other, "others"); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"password change keeping this session", func(w *moveWorld, id int64) {
			if err := auth.ChangePassword(w.ctx, w.db, w.uid, "x-new-hash", id, true); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"password change keeping every session", func(w *moveWorld, id int64) {
			if err := auth.ChangePassword(w.ctx, w.db, w.uid, "x-new-hash", id, false); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"admin signs out everyone else", func(w *moveWorld, id int64) {
			if _, err := auth.RevokeAllExcept(w.ctx, w.db, w.uid, id); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"admin revokes the user's sessions", func(w *moveWorld, id int64) {
			if _, err := auth.NewUsers(w.db).RevokeAllSessions(w.ctx, w.uid, w.uid); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"idle too long", func(w *moveWorld, id int64) {
			stale := time.Now().UTC().Add(-auth.SessionIdle - time.Hour).Format(time.RFC3339)
			if _, err := w.db.Exec(`UPDATE sessions SET last_used_at = ? WHERE id = ?`, stale, id); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"older than the absolute lifetime", func(w *moveWorld, id int64) {
			old := time.Now().UTC().Add(-auth.SessionMaxAge - time.Hour).Format(time.RFC3339)
			if _, err := w.db.Exec(`UPDATE sessions SET created_at = ? WHERE id = ?`, old, id); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"the janitor prunes it", func(w *moveWorld, id int64) {
			if _, _, err := auth.Prune(w.ctx, w.db, time.Now().Add(auth.SessionIdle+time.Hour)); err != nil {
				t.Fatal(err)
			}
		}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newMoveWorld(t)
			old, _, id := w.moved()
			if w.bearer(old) == nil {
				t.Fatal("precondition: the old bearer works while pending")
			}
			c.end(w, id)
			if p := w.bearer(old); p != nil {
				t.Errorf("the pending old bearer outlived %s: %+v", c.name, p)
			}
			if c.expired {
				return
			}
			if _, _, err := auth.RotateSession(w.ctx, w.db, id, old); !errors.Is(err, auth.ErrSessionGone) {
				t.Errorf("a move after %s: %v, want ErrSessionGone", c.name, err)
			}
		})
	}
}
