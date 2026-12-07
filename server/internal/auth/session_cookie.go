package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"qinqin/internal/randx"
)

// The web app's session cookie (#377, docs/contracts/auth/session-cookie.json).
// In cookie mode the session token is split in two: the first half is the
// HttpOnly cookie, the second the key the page keeps and sends as its CSRF
// header. Neither half alone is a credential (a service on another port of
// the same host sees the cookie; a page script sees the key); the API's
// cookie gate joins them and puts the token in the request context, so
// Authenticate never reads a cookie itself.

// ErrSessionGone: the session to rotate does not exist (any more) under the
// presented token.
var ErrSessionGone = errors.New("session gone")

// SessionHalf is the length of each half of a session token: 32 hex
// characters, 128 random bits.
const SessionHalf = 32

// SplitSession is the cookie half and the key half of a session token.
func SplitSession(token string) (cookie, key string) {
	if len(token) != 2*SessionHalf {
		return "", ""
	}
	return token[:SessionHalf], token[SessionHalf:]
}

// JoinSession is the session token of a cookie half and a key half, or ""
// unless both are SessionHalf lower-case hex characters.
func JoinSession(cookie, key string) string {
	if !isHalf(cookie) || !isHalf(key) {
		return ""
	}
	return cookie + key
}

func isHalf(s string) bool {
	if len(s) != SessionHalf {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

type cookieTokenKey struct{}

// WithCookieToken marks ctx with the session token of a cookie the request
// proved it may use. Only the API's cookie gate calls it.
func WithCookieToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, cookieTokenKey{}, token)
}

// sessionToken is the session credential of r: the bearer token, or, when the
// request has no Authorization header at all, the cookie token the gate put
// in its context (cookie true).
func sessionToken(r *http.Request) (token string, cookie bool) {
	if r.Header.Get("Authorization") != "" {
		return bearerToken(r), false
	}
	tok, _ := r.Context().Value(cookieTokenKey{}).(string)
	return tok, tok != ""
}

// RotateSession gives session id a new token in place (same row: id, level,
// device, creation time) and returns the new token and the session's creation
// time. presented is the bearer token the move came with: the row's token
// while nothing is pending (it becomes the pending old token), or the row's
// pending old token (an earlier move whose answer was lost: the token that
// move issued, never delivered, is replaced and dies; the pending old token
// stays). The pending old token keeps working as a bearer until the new
// cookie's first request clears it (Authenticate; retire on first use, #377).
// ErrSessionGone when the row holds presented in neither way (revoked,
// already retired).
func RotateSession(ctx context.Context, sqlDB *sql.DB, id int64, presented string) (string, time.Time, error) {
	fresh := randx.Hex(32) // a new session token, as NewSession makes
	h := hashToken(presented)
	// One statement: the presented token is never dead without the answer that names the new one.
	var created string
	err := sqlDB.QueryRowContext(ctx, `
		UPDATE sessions SET token_hash = ?1, old_token_hash = ?3
		WHERE id = ?2 AND ((token_hash = ?3 AND old_token_hash IS NULL) OR old_token_hash = ?3)
		RETURNING created_at`,
		hashToken(fresh), id, h).Scan(&created)
	if errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, ErrSessionGone
	}
	if err != nil {
		return "", time.Time{}, fmt.Errorf("rotate session: %w", err)
	}
	at, err := time.Parse(time.RFC3339, created)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("rotated session created_at %q: %w", created, err)
	}
	return fresh, at, nil
}

// SessionAlive reports whether a session row still holds token (it may still
// be idle or too old: this only answers whether it was ended). It answers for
// cookie tokens, so a pending old token (a bearer only) is not alive here.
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

// LiveSession is the first of tokens whose session row still exists, or ""
// (one query for all of them).
func LiveSession(ctx context.Context, sqlDB *sql.DB, tokens []string) (string, error) {
	if len(tokens) == 0 {
		return "", nil
	}
	hashes := make([]any, len(tokens))
	for i, t := range tokens {
		hashes[i] = hashToken(t)
	}
	rows, err := sqlDB.QueryContext(ctx, `SELECT token_hash FROM sessions WHERE token_hash IN (?`+strings.Repeat(", ?", len(tokens)-1)+`)`, hashes...)
	if err != nil {
		return "", fmt.Errorf("live session: %w", err)
	}
	defer rows.Close()
	live := map[string]bool{}
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return "", fmt.Errorf("live session: %w", err)
		}
		live[h] = true
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("live session: %w", err)
	}
	for i, t := range tokens {
		if live[hashes[i].(string)] {
			return t, nil
		}
	}
	return "", nil
}
