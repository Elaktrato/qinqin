package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// The web app's session cookie (#377, docs/contracts/auth/session-cookie.json).
// The cookie holds the same session token a bearer carries; the API's cookie
// gate puts it in the request context only after the request proved it came
// from the app (its session key in X-Qinqin-Csrf), so Authenticate never reads
// a cookie itself.

// ErrSessionGone: the session to rotate does not exist (any more) under the
// presented token.
var ErrSessionGone = errors.New("session gone")

// sessionKeyLabel separates the key's hash from the stored token hash.
const sessionKeyLabel = "qinqin session key v1\x00"

// SessionKey is the per-session key the web app keeps in place of the token
// and sends as its CSRF header: hex SHA-256 of a fixed label and the token.
// It cannot be turned back into the token and is not what the table stores.
func SessionKey(token string) string {
	sum := sha256.Sum256([]byte(sessionKeyLabel + token))
	return hex.EncodeToString(sum[:])
}

type cookieTokenKey struct{}

// WithCookieToken marks ctx with the session token of a cookie the request
// proved it may use. Only the API's cookie gate calls it.
func WithCookieToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, cookieTokenKey{}, token)
}

// sessionToken is the session credential of r: the bearer token, or, when the
// request has no Authorization header at all, the cookie token the gate put
// in its context.
func sessionToken(r *http.Request) string {
	if r.Header.Get("Authorization") != "" {
		return bearerToken(r)
	}
	tok, _ := r.Context().Value(cookieTokenKey{}).(string)
	return tok
}

// RotateSession gives session id a new token in place (same row: id, level,
// device, creation time) when oldToken is its current one, and returns the
// new token and the session's creation time. ErrSessionGone when the row does
// not hold oldToken (revoked, already rotated).
func RotateSession(ctx context.Context, sqlDB *sql.DB, id int64, oldToken string) (string, time.Time, error) {
	fresh := randomToken()
	res, err := sqlDB.ExecContext(ctx, `UPDATE sessions SET token_hash = ? WHERE id = ? AND token_hash = ?`,
		hashToken(fresh), id, hashToken(oldToken))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("rotate session: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "", time.Time{}, ErrSessionGone
	}
	var created string
	if err := sqlDB.QueryRowContext(ctx, `SELECT created_at FROM sessions WHERE id = ?`, id).Scan(&created); err != nil {
		return "", time.Time{}, fmt.Errorf("read rotated session: %w", err)
	}
	at, err := time.Parse(time.RFC3339, created)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("rotated session created_at %q: %w", created, err)
	}
	return fresh, at, nil
}

// SessionAlive reports whether a session row still holds token (it may still
// be idle or too old: this only answers whether it was ended).
func SessionAlive(ctx context.Context, sqlDB *sql.DB, token string) (bool, error) {
	var one int
	err := sqlDB.QueryRowContext(ctx, `SELECT 1 FROM sessions WHERE token_hash = ?`, hashToken(token)).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("session alive: %w", err)
	}
	return true, nil
}

// randomToken is a new session token: 32 random bytes as 64 hex characters.
func randomToken() string { return hex.EncodeToString(randomBytes(32)) }
