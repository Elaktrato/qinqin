package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/model"
	"qinqin/internal/randx"
)

// SessionIdle is how long a session may go unused before it stops
// authenticating (and the janitor prunes it).
const SessionIdle = 90 * 24 * time.Hour

// SessionMaxAge is how long a session lives at most, however often it is
// used (#325): a copied token does not live forever.
const SessionMaxAge = 365 * 24 * time.Hour

// lastUsedEvery bounds how often a session's last_used_at is written, so
// reads do not become writes.
const lastUsedEvery = 5 * time.Minute

// Session levels.
const (
	LevelFull   = "full"
	LevelEnroll = "enroll"
)

// LoginOptions shape a new session. Level "" means full.
type LoginOptions struct {
	Device string
	Level  string
	// Gate, when set, runs after the password verified (and the account is
	// enabled) and decides what the sign-in becomes: a session of a given
	// level, or no session at all yet (Defer: a second step comes first, so
	// no session row exists before it is passed).
	Gate func(ctx context.Context, u model.User) (SessionPlan, error)
}

// SessionPlan is a Gate's decision.
type SessionPlan struct {
	Level string // "" full, or LevelEnroll
	Defer bool   // create no session
}

// SessionInfo is one row of the session list. No token, no hash.
type SessionInfo struct {
	ID         int64  `json:"id"`
	Device     string `json:"device"`
	CreatedAt  string `json:"createdAt"`
	LastUsedAt string `json:"lastUsedAt"`
	Current    bool   `json:"current"`
}

// NewSession stores a session for userID and returns its bearer token
// (64 hex characters, shown once; only its SHA-256 is stored).
func NewSession(ctx context.Context, sqlDB *sql.DB, userID int64, o LoginOptions) (string, error) {
	level := o.Level
	if level == "" {
		level = LevelFull
	}
	if level != LevelFull && level != LevelEnroll {
		return "", fmt.Errorf("new session: unknown level %q", level)
	}
	token := randx.Hex(32)
	at := now()
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin new session: %w", err)
	}
	defer tx.Rollback()
	if err := expirePasswordTx(ctx, tx, userID); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, level, device, created_at, last_used_at) VALUES (?, ?, ?, ?, ?, ?)`,
		hashToken(token), userID, level, CleanDevice(o.Device), at, at); err != nil {
		return "", fmt.Errorf("insert session: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit new session: %w", err)
	}
	return token, nil
}

// expirePasswordTx applies the password policy's maximum age (#316) at a
// sign-in: a password older than the age (from its last change, else the
// account's creation) must be changed. The flag and the watermark are set
// before the new session exists, so that session may choose the new password
// without the old one, like the temporary-password session; the other
// sessions stay (an expiry is not a compromise) but are restricted to the
// change, since the flag is read on every request.
func expirePasswordTx(ctx context.Context, tx *sql.Tx, userID int64) error {
	p, err := LoadPasswordPolicy(ctx, tx)
	if err != nil {
		return err
	}
	if p.MaxAgeDays <= 0 {
		return nil
	}
	cutoff := nowFunc().UTC().AddDate(0, 0, -p.MaxAgeDays).Format(time.RFC3339)
	res, err := tx.ExecContext(ctx, `
		UPDATE users SET must_change_password = 1, updated_at = ?,
		       must_change_after = COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'sessions'), 0)
		WHERE id = ? AND must_change_password = 0 AND COALESCE(password_changed_at, created_at) < ?`,
		now(), userID, cutoff)
	if err != nil {
		return fmt.Errorf("expire password: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}
	return Audit(ctx, tx, AuditEvent{Action: "password_expired", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"days": p.MaxAgeDays}})
}

// MustChangePassword reports the user's forced-change flag as stored now
// (a sign-in may have just set it: expirePasswordTx).
func MustChangePassword(ctx context.Context, q dbx.Querier, userID int64) (bool, error) {
	var must int
	err := q.QueryRowContext(ctx, `SELECT must_change_password FROM users WHERE id = ?`, userID).Scan(&must)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrUserNotFound
	}
	if err != nil {
		return false, fmt.Errorf("read must change: %w", err)
	}
	return must != 0, nil
}

// Authenticate resolves the session token of r: its bearer token, or the
// session cookie's token the API's cookie gate accepted (session_cookie.go).
// nil, nil means the request is not authenticated (no token, unknown, idle too long, older than
// SessionMaxAge, or the user is disabled); an error means the lookup failed.
//
// A bearer token also matches a session's pending old token (the token a move
// to the cookie replaced, kept until the new cookie is used: retire on first
// use, #377); a cookie token matches only the session's token, and its first
// request clears the pending old token.
func Authenticate(r *http.Request, sqlDB *sql.DB) (*Principal, error) {
	token, fromCookie := sessionToken(r)
	// An access token is never looked up as a session (and the reverse:
	// AuthenticateToken refuses anything not shaped like a token).
	if token == "" || strings.HasPrefix(token, TokenPrefix) {
		return nil, nil
	}
	at := nowFunc().UTC()
	var p Principal
	var admin, must int
	var email, verified sql.NullString
	var mustAfter sql.NullInt64
	var lastUsed string
	var pending int
	// ?4: whether the pending old token may match (bearer requests only).
	err := sqlDB.QueryRowContext(r.Context(), `
		SELECT users.id, users.username, users.admin, users.email, users.email_verified_at,
		       users.must_change_password, users.must_change_after, users.created_at,
		       sessions.id, sessions.level, sessions.last_used_at, sessions.old_token_hash IS NOT NULL,
		       `+termsPendingSQL+`
		FROM sessions JOIN users ON users.id = sessions.user_id
		WHERE (sessions.token_hash = ?1 OR (?4 AND sessions.old_token_hash = ?1))
		  AND users.disabled_at IS NULL AND sessions.last_used_at > ?2
		  AND sessions.created_at > ?3`,
		hashToken(token), at.Add(-SessionIdle).Format(time.RFC3339), at.Add(-SessionMaxAge).Format(time.RFC3339), !fromCookie).Scan(
		&p.User.ID, &p.User.Username, &admin, &email, &verified, &must, &mustAfter, &p.User.CreatedAt,
		&p.SessionID, &p.Level, &lastUsed, &pending, &p.TermsPending)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lookup session: %w", err)
	}
	p.User.Admin = admin != 0
	p.User.MustChangePassword = must != 0
	p.User.EmailVerified = verified.Valid
	if email.Valid {
		p.User.Email = &email.String
	}
	p.TemporarySession = p.User.MustChangePassword && mustAfter.Valid && p.SessionID > mustAfter.Int64
	if fromCookie && pending != 0 {
		// The new cookie's first use: the token the move replaced is retired.
		// A clear that cannot write now (a long writer holds the lock) is
		// logged and done by a later cookie request; the session's own end
		// still ends that token.
		if _, err := sqlDB.ExecContext(r.Context(),
			`UPDATE sessions SET old_token_hash = NULL WHERE id = ? AND token_hash = ?`, p.SessionID, hashToken(token)); err != nil {
			log.Printf("auth: session %d: old token not retired yet: %v", p.SessionID, err)
		}
	}
	// A read that sees a recent stamp writes nothing, and a due touch that
	// cannot write (another writer holds the lock, as a pack import does for
	// minutes) is skipped: the stamp only bounds the idle expiry, which a
	// later request moves on.
	cutoff := at.Add(-lastUsedEvery).Format(time.RFC3339)
	if lastUsed >= cutoff {
		return &p, nil
	}
	if _, err := sqlDB.ExecContext(r.Context(),
		`UPDATE sessions SET last_used_at = ? WHERE id = ? AND last_used_at < ?`,
		at.Format(time.RFC3339), p.SessionID, cutoff); err != nil {
		log.Printf("auth: session %d: last use not recorded: %v", p.SessionID, err)
	}
	return &p, nil
}

// RevokeSession deletes one session of userID; false when it does not
// exist or belongs to someone else.
func RevokeSession(ctx context.Context, sqlDB *sql.DB, userID, sessionID int64) (bool, error) {
	res, err := sqlDB.ExecContext(ctx, `DELETE FROM sessions WHERE id = ? AND user_id = ?`, sessionID, userID)
	if err != nil {
		return false, fmt.Errorf("revoke session: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// RevokeSessions deletes every session of userID except exceptSessionID
// (0 deletes them all) and every access token of the user, and returns how
// many sessions went.
func RevokeSessions(ctx context.Context, sqlDB *sql.DB, userID, exceptSessionID int64) (int64, error) {
	n, _, err := revokeCredentials(ctx, sqlDB, userID, exceptSessionID)
	return n, err
}

// revokeCredentials is the one containment helper: it deletes every
// session of userID except exceptSessionID (0: all), every access token and
// every pending sign-in challenge of the user, in the caller's transaction,
// and returns the session and token counts. Every action that signs a user
// out (password change or reset, recovery, MFA reset, disable, session
// revocation) goes through here, so none can forget the tokens; a static
// test refuses per-user session deletes elsewhere.
func revokeCredentials(ctx context.Context, ex dbx.Execer, userID, exceptSessionID int64) (sessions, tokens int64, err error) {
	tokens, err = revokeTokens(ctx, ex, userID)
	if err != nil {
		return 0, 0, err
	}
	sessions, err = revokeSessionsOnly(ctx, ex, userID, exceptSessionID)
	if err != nil {
		return 0, 0, err
	}
	return sessions, tokens, nil
}

// revokeSessionsOnly is revokeCredentials without the access tokens: the
// sessions but exceptSessionID, the sign-ins under way and the in-memory
// passkey state. Only a sign-out that keeps tokens on purpose (#316's bulk
// sign-out without the token option) calls it directly.
func revokeSessionsOnly(ctx context.Context, ex dbx.Execer, userID, exceptSessionID int64) (int64, error) {
	res, err := ex.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND id <> ?`, userID, exceptSessionID)
	if err != nil {
		return 0, fmt.Errorf("revoke sessions: %w", err)
	}
	sessions, _ := res.RowsAffected()
	if err := retireOldTokens(ctx, ex, userID); err != nil {
		return 0, err
	}
	if err := dropSignInChallenges(ctx, ex, userID); err != nil {
		return 0, err
	}
	// Sign-in state kept outside the database (passkey ceremonies and
	// confirmations, #156) goes too; dropped even if the caller's
	// transaction later rolls back, which only costs a restart.
	if hook, ok := ctx.Value(revokeHookKey{}).(func(userID, exceptSessionID int64)); ok && hook != nil {
		hook(userID, exceptSessionID)
	}
	return sessions, nil
}

// retireOldTokens clears the pending old tokens of userID's sessions (the
// tokens moves to the cookie replaced, #377): a revocation or a password change
// that spares a session does not spare a legacy token that may have been
// copied. A client still on that token (its move answer was lost) signs in
// again.
func retireOldTokens(ctx context.Context, ex dbx.Execer, userID int64) error {
	if _, err := ex.ExecContext(ctx, `UPDATE sessions SET old_token_hash = NULL WHERE user_id = ? AND old_token_hash IS NOT NULL`, userID); err != nil {
		return fmt.Errorf("retire old session tokens: %w", err)
	}
	return nil
}

type revokeHookKey struct{}

// WithRevokeHook makes every credential revocation under ctx (containment,
// password change or reset, two-step reset, disable, delete) also call hook
// with the user and the session it spares (0: none).
func WithRevokeHook(ctx context.Context, hook func(userID, exceptSessionID int64)) context.Context {
	return context.WithValue(ctx, revokeHookKey{}, hook)
}

// dropSignInChallenges deletes the user's sign-ins under way (a second step
// whose password was already proven, an emailed sign-in code), so none can
// finish after a containment or a password change (#325).
func dropSignInChallenges(ctx context.Context, ex dbx.Execer, userID int64) error {
	if _, err := ex.ExecContext(ctx, `DELETE FROM auth_challenges WHERE user_id = ? AND kind IN (?, ?)`,
		userID, ChallengeMFA, ChallengeEmailLogin); err != nil {
		return fmt.Errorf("drop sign-in challenges: %w", err)
	}
	// A pending change of the confirmed address ends too (#378): an owner
	// who reacts to a compromise ends the attacker's change.
	return dropEmailChange(ctx, ex, userID, cancelContainment)
}

// ListSessions returns the sessions of userID, most recently used first.
// A device label from before migration 032 (empty) reads "Unknown device".
// Current is left false; the caller marks its own session.
func ListSessions(ctx context.Context, sqlDB *sql.DB, userID int64) ([]SessionInfo, error) {
	rows, err := sqlDB.QueryContext(ctx,
		`SELECT id, device, created_at, last_used_at FROM sessions WHERE user_id = ? ORDER BY last_used_at DESC, id DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()
	out := []SessionInfo{}
	for rows.Next() {
		var s SessionInfo
		if err := rows.Scan(&s.ID, &s.Device, &s.CreatedAt, &s.LastUsedAt); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		if s.Device == "" {
			s.Device = "Unknown device"
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// RevokeSessionAudited is RevokeSession plus its audit row in one
// transaction: either both happen or neither.
func RevokeSessionAudited(ctx context.Context, sqlDB *sql.DB, userID, sessionID int64) (bool, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin revoke: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE id = ? AND user_id = ?`, sessionID, userID)
	if err != nil {
		return false, fmt.Errorf("revoke session: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return false, nil
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "sessions_revoked", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"scope": "one", "revoked": 1}}); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// RevokeOthersAudited deletes every session of userID except exceptSessionID
// (0: all) and writes the audit row (scope names the request: "others" or
// "all"), in one transaction.
func RevokeOthersAudited(ctx context.Context, sqlDB *sql.DB, userID, exceptSessionID int64, scope string) (int64, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin revoke: %w", err)
	}
	defer tx.Rollback()
	n, tokens, err := revokeCredentials(ctx, tx, userID, exceptSessionID)
	if err != nil {
		return 0, err
	}
	if err := dropPendingResets(ctx, tx, userID); err != nil {
		return 0, err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "sessions_revoked", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"scope": scope, "revoked": n, "tokens": tokens}}); err != nil {
		return 0, err
	}
	return n, tx.Commit()
}

// PromoteSession turns an enrolment session into a full one (the user has
// just enrolled a second factor).
func PromoteSession(ctx context.Context, sqlDB *sql.DB, userID, sessionID int64) error {
	if _, err := sqlDB.ExecContext(ctx, `UPDATE sessions SET level = 'full' WHERE id = ? AND user_id = ?`, sessionID, userID); err != nil {
		return fmt.Errorf("promote session: %w", err)
	}
	return nil
}

// RevokeAllExcept deletes every session of every user except one (the
// acting administrator's current session), every access token of every
// user (the administrator's too) and every problem-report reader key, and
// audits it.
func RevokeAllExcept(ctx context.Context, sqlDB *sql.DB, actorID, exceptSessionID int64) (int64, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin revoke all: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE id <> ?`, exceptSessionID)
	if err != nil {
		return 0, fmt.Errorf("revoke all sessions: %w", err)
	}
	n, _ := res.RowsAffected()
	// The spared session's pending old token goes too (#377).
	if _, err := tx.ExecContext(ctx, `UPDATE sessions SET old_token_hash = NULL WHERE old_token_hash IS NOT NULL`); err != nil {
		return 0, fmt.Errorf("retire old session tokens: %w", err)
	}
	res, err = tx.ExecContext(ctx, `DELETE FROM access_tokens`)
	if err != nil {
		return 0, fmt.Errorf("revoke all access tokens: %w", err)
	}
	tokens, _ := res.RowsAffected()
	// The problem reports' reader keys outlive sessions too, so they go with the tokens (#685).
	if _, err := tx.ExecContext(ctx, `DELETE FROM problem_report_keys`); err != nil {
		return 0, fmt.Errorf("revoke all reader keys: %w", err)
	}
	// Every pending sign-in and reset link goes too (#316), and the
	// in-memory passkey state of every user (the actor keeps their session's).
	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_challenges WHERE kind IN (?, ?)`, ChallengeMFA, ChallengeEmailLogin); err != nil {
		return 0, fmt.Errorf("drop all sign-in challenges: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM password_resets WHERE used_at IS NULL`); err != nil {
		return 0, fmt.Errorf("drop all pending resets: %w", err)
	}
	changed, err := queryIDs(ctx, tx, `SELECT user_id FROM email_changes`) // #378
	if err != nil {
		return 0, err
	}
	for _, id := range changed {
		if err := dropEmailChange(ctx, tx, id, cancelContainment); err != nil {
			return 0, err
		}
	}
	if hook, ok := ctx.Value(revokeHookKey{}).(func(userID, exceptSessionID int64)); ok && hook != nil {
		ids, err := queryIDs(ctx, tx, `SELECT id FROM users`)
		if err != nil {
			return 0, err
		}
		for _, id := range ids {
			keep := int64(0)
			if id == actorID {
				keep = exceptSessionID
			}
			hook(id, keep)
		}
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "sessions_revoked", ActorID: actorID, Detail: map[string]any{"scope": "everyone", "count": n, "tokens": tokens}}); err != nil {
		return 0, err
	}
	return n, tx.Commit()
}
