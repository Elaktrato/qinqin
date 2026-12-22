package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"qinqin/internal/avatar"
	"qinqin/internal/dbx"
	"qinqin/internal/model"
)

// Users owns every administrative change of the users table. Each guarded
// statement runs under mu (one process): the statement is the real
// guarantee for the last-admin rule, the mutex only removes SQLite busy
// retries between two admins acting at once.
type Users struct {
	DB *sql.DB
	mu sync.Mutex
}

// NewUsers returns the service for sqlDB. One per process.
func NewUsers(sqlDB *sql.DB) *Users { return &Users{DB: sqlDB} }

// WithUserLock runs fn while holding the users mutex, for flows (backup
// restore) that must not interleave with a user deletion. Take it BEFORE
// opening a transaction, never inside one.
func (u *Users) WithUserLock(fn func() error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return fn()
}

// NewUser describes an account to insert. Hash is the argon2id digest the
// caller computed before opening any transaction.
type NewUser struct {
	Username      string
	Hash          string
	Email         *string // display form; nil for none
	EmailNorm     *string
	Admin         bool
	MustChange    bool // admin-created: the temporary password must be changed
	EmailVerified bool // an address an admin entered counts as verified
	// TermsVersion is the version of the terms of use accepted on sign-up
	// (#339), recorded with the account when it is still the current one;
	// 0 for none. TermsAcceptedAt is when (RFC 3339; "": now).
	TermsVersion    int
	TermsAcceptedAt string
}

// CreateUserWith inserts nu through ex (a *sql.Tx so the insert can share a
// transaction with an invite use) and returns the user. ErrUsernameTaken /
// ErrEmailTaken mark the collisions. A forced change records the
// session-id watermark in the insert, like ForcePasswordChange does for an
// existing user (a new user has no sessions to revoke).
func CreateUserWith(ctx context.Context, ex dbx.Execer, nu NewUser) (model.User, error) {
	created := now()
	var verified any
	if nu.EmailVerified && nu.Email != nil {
		verified = created
	}
	var watermark any
	if nu.MustChange {
		watermark = int64(0)
	}
	res, err := ex.ExecContext(ctx, `
		INSERT INTO users (username, hash, admin, updated_at, created_at, username_key,
		                   email, email_norm, email_verified_at, must_change_password, must_change_after)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		        CASE WHEN ? THEN COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'sessions'), 0) END)`,
		nu.Username, nu.Hash, nu.Admin, created, created, model.UsernameKey(nu.Username),
		nu.Email, nu.EmailNorm, verified, nu.MustChange, watermark != nil)
	if err != nil {
		if isUniqueViolation(err) {
			if strings.Contains(err.Error(), "email_norm") {
				return model.User{}, ErrEmailTaken
			}
			return model.User{}, ErrUsernameTaken
		}
		return model.User{}, fmt.Errorf("insert user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.User{}, fmt.Errorf("insert user: last insert id: %w", err)
	}
	if nu.TermsVersion > 0 {
		at := nu.TermsAcceptedAt
		if at == "" {
			at = created
		}
		// Only the current version is recorded: terms published since the
		// person read them are asked for at the first sign-in instead.
		if _, err := ex.ExecContext(ctx, `
			INSERT INTO terms_acceptances (user_id, version, accepted_at)
			SELECT ?1, ?2, ?3 WHERE EXISTS (SELECT 1 FROM branding WHERE id = 1 AND terms_version = ?2)`,
			id, nu.TermsVersion, at); err != nil {
			return model.User{}, fmt.Errorf("record terms acceptance: %w", err)
		}
	}
	return model.User{ID: id, Username: nu.Username, Admin: nu.Admin, Email: nu.Email,
		EmailVerified: verified != nil, MustChangePassword: nu.MustChange, CreatedAt: created}, nil
}

// EmailTaken reports whether another user owns the address (has verified it;
// norm is the lower-cased form), ignoring user exceptID (0: none). An address
// another account only typed in is not taken (#325): it belongs to whoever
// proves it.
func EmailTaken(ctx context.Context, ex dbx.Execer, norm string, exceptID int64) (bool, error) {
	var one int
	err := ex.QueryRowContext(ctx, `SELECT 1 FROM users WHERE email_norm = ? AND email_verified_at IS NOT NULL AND id <> ?`, norm, exceptID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check email: %w", err)
	}
	return true, nil
}

// Errors of the admin user operations.
var (
	ErrLastAdmin    = errors.New("last administrator")
	ErrUserNotFound = errors.New("user not found")
)

// AdminUser is a user as an administrator sees it.
type AdminUser struct {
	ID                 int64    `json:"id"`
	Username           string   `json:"username"`
	Email              *string  `json:"email"`
	EmailVerified      bool     `json:"emailVerified"`
	Admin              bool     `json:"admin"`
	Disabled           bool     `json:"disabled"`
	MustChangePassword bool     `json:"mustChangePassword"`
	CreatedAt          string   `json:"createdAt"`
	LastSeenAt         *string  `json:"lastSeenAt"`
	MFA                AdminMFA `json:"mfa"`
	// AvatarURL is the profile picture (#189, auth/avatar.json), nil for none.
	AvatarURL *string `json:"avatarUrl"`
}

// AdminMFA tells an administrator which second factors a user has (never a
// secret).
type AdminMFA struct {
	TOTP  bool `json:"totp"`
	Email bool `json:"email"`
	// Passkeys counts the user's passkeys (#156); the two-step reset removes them all.
	Passkeys int `json:"passkeys"`
}

const adminUserSelect = `
	SELECT u.id, u.username, u.email, u.email_verified_at, u.admin, u.disabled_at, u.must_change_password, u.created_at,
	       (SELECT MAX(s.last_used_at) FROM sessions s WHERE s.user_id = u.id),
	       EXISTS (SELECT 1 FROM mfa_totp t WHERE t.user_id = u.id AND t.confirmed_at IS NOT NULL), u.mfa_email,
	       (SELECT COUNT(*) FROM passkeys p WHERE p.user_id = u.id),
	       COALESCE((SELECT a.hash FROM user_avatars a WHERE a.user_id = u.id), '')
	FROM users u`

type rowScanner interface{ Scan(dest ...any) error }

func scanAdminUser(r rowScanner) (AdminUser, error) {
	var a AdminUser
	var email, verified, disabled, seen sql.NullString
	var admin, must, totp, mfaEmail, passkeys int
	var avatarHash string
	if err := r.Scan(&a.ID, &a.Username, &email, &verified, &admin, &disabled, &must, &a.CreatedAt, &seen, &totp, &mfaEmail, &passkeys, &avatarHash); err != nil {
		return AdminUser{}, err
	}
	a.AvatarURL = avatar.URLOf(a.ID, avatarHash)
	a.MFA = AdminMFA{TOTP: totp != 0, Email: mfaEmail != 0, Passkeys: passkeys}
	a.Admin, a.MustChangePassword = admin != 0, must != 0
	a.Disabled, a.EmailVerified = disabled.Valid, verified.Valid
	if email.Valid {
		a.Email = &email.String
	}
	if seen.Valid {
		a.LastSeenAt = &seen.String
	}
	return a, nil
}

// ListUsers returns every user ordered by username. hideEmail blanks the
// stored addresses (the email policy is off).
func (u *Users) ListUsers(ctx context.Context, hideEmail bool) ([]AdminUser, error) {
	rows, err := u.DB.QueryContext(ctx, adminUserSelect+` ORDER BY u.username COLLATE NOCASE, u.id`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	out := []AdminUser{}
	for rows.Next() {
		a, err := scanAdminUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		if hideEmail {
			a.Email, a.EmailVerified = nil, false
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// GetUser returns one user (ErrUserNotFound when there is none).
func (u *Users) GetUser(ctx context.Context, id int64, hideEmail bool) (AdminUser, error) {
	a, err := scanAdminUser(u.DB.QueryRowContext(ctx, adminUserSelect+` WHERE u.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return AdminUser{}, ErrUserNotFound
	}
	if err != nil {
		return AdminUser{}, fmt.Errorf("get user: %w", err)
	}
	if hideEmail {
		a.Email, a.EmailVerified = nil, false
	}
	return a, nil
}

// Create inserts an admin-created user and audits it, in one transaction.
func (u *Users) Create(ctx context.Context, actorID int64, nu NewUser) (model.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, fmt.Errorf("begin create user: %w", err)
	}
	defer tx.Rollback()
	created, err := CreateUserWith(ctx, tx, nu)
	if err != nil {
		return model.User{}, err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "user_created", ActorID: actorID, TargetID: &created.ID,
		Detail: map[string]any{"forced": nu.MustChange}}); err != nil {
		return model.User{}, err
	}
	return created, tx.Commit()
}

// setAdminTx grants or removes the admin bit. Removing it is one guarded
// statement that refuses to leave the instance without an active admin
// (ErrLastAdmin); granting or removing nothing is a no-op.
func setAdminTx(ctx context.Context, tx *sql.Tx, actorID, id int64, admin bool) error {
	var err error
	var res sql.Result
	if admin {
		res, err = tx.ExecContext(ctx, `UPDATE users SET admin = 1, updated_at = ?2 WHERE id = ?1 AND admin = 0`, id, now())
	} else {
		// A disabled admin is not counted as one, so removing their bit
		// never endangers the rule.
		res, err = tx.ExecContext(ctx, `
			UPDATE users SET admin = 0, updated_at = ?2 WHERE id = ?1 AND admin = 1
			AND (disabled_at IS NOT NULL OR EXISTS (SELECT 1 FROM users WHERE id <> ?1 AND admin = 1 AND disabled_at IS NULL))`, id, now())
	}
	if err != nil {
		return fmt.Errorf("set admin: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var isAdmin int
		switch err := tx.QueryRowContext(ctx, `SELECT admin FROM users WHERE id = ?`, id).Scan(&isAdmin); {
		case errors.Is(err, sql.ErrNoRows):
			return ErrUserNotFound
		case err != nil:
			return fmt.Errorf("read admin: %w", err)
		case !admin && isAdmin != 0:
			return ErrLastAdmin
		}
		return nil // already in the requested state
	}
	action := "admin_revoked"
	if admin {
		action = "admin_granted"
	}
	if err := Audit(ctx, tx, AuditEvent{Action: action, ActorID: actorID, TargetID: &id}); err != nil {
		return err
	}
	return nil
}

// SetAdmin runs setAdminTx in its own transaction.
func (u *Users) SetAdmin(ctx context.Context, actorID, id int64, admin bool) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin SetAdmin: %w", err)
	}
	defer tx.Rollback()
	if err := setAdminTx(ctx, tx, actorID, id, admin); err != nil {
		return err
	}
	return tx.Commit()
}

// setDisabledTx disables or re-enables an account. Disabling deletes ALL the
// user's sessions in the same transaction as disabled_at (a disabled user
// never authenticates, and a re-enabled one starts with no session, so an
// old token can never come back). Disabling the last active admin is
// refused with ErrLastAdmin by the guarded statement.
func setDisabledTx(ctx context.Context, tx *sql.Tx, actorID, id int64, disabled bool) error {
	return setDisabledTxAs(ctx, tx, AuditEvent{ActorID: actorID}, id, disabled)
}

// setDisabledTxAs is setDisabledTx with the audit row's actor (and, when
// set, its action) taken from who.
func setDisabledTxAs(ctx context.Context, tx *sql.Tx, who AuditEvent, id int64, disabled bool) error {
	var err error
	var res sql.Result
	if disabled {
		res, err = tx.ExecContext(ctx, `
			UPDATE users SET disabled_at = ?2, updated_at = ?2 WHERE id = ?1 AND disabled_at IS NULL
			AND (admin = 0 OR EXISTS (SELECT 1 FROM users WHERE id <> ?1 AND admin = 1 AND disabled_at IS NULL))`, id, now())
	} else {
		res, err = tx.ExecContext(ctx, `UPDATE users SET disabled_at = NULL, updated_at = ?2 WHERE id = ?1 AND disabled_at IS NOT NULL`, id, now())
	}
	if err != nil {
		return fmt.Errorf("set disabled: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var off sql.NullString
		switch err := tx.QueryRowContext(ctx, `SELECT disabled_at FROM users WHERE id = ?`, id).Scan(&off); {
		case errors.Is(err, sql.ErrNoRows):
			return ErrUserNotFound
		case err != nil:
			return fmt.Errorf("read disabled: %w", err)
		case disabled && !off.Valid:
			return ErrLastAdmin
		}
		return nil
	}
	revoked, tokens, err := revokeCredentials(ctx, tx, id, 0)
	if err != nil {
		return err
	}
	if err := dropPendingResets(ctx, tx, id); err != nil {
		return err
	}
	action := "user_enabled"
	if disabled {
		action = "user_disabled"
	} else if err := restartInactivityClock(ctx, tx, id); err != nil {
		return err
	}
	if who.Action != "" {
		action = who.Action
	}
	if err := Audit(ctx, tx, AuditEvent{Action: action, ActorID: who.ActorID, ActorName: who.ActorName, TargetID: &id, Detail: map[string]any{"revoked": revoked, "tokens": tokens}}); err != nil {
		return err
	}
	return nil
}

// DisableOptions are a system actor's disable (the inactive account policy,
// #341): the audit action and actor label, a guard that runs first in the
// transaction (an error rolls back and is returned) and a step that runs
// after the disable in the same transaction.
type DisableOptions struct {
	Action, ActorName string
	Guard, Then       func(ctx context.Context, tx *sql.Tx) error
}

// DisableWith disables an account like SetDisabled (sessions, tokens and
// pending resets end; the last active administrator is refused), for a
// system actor (ActorID 0).
func (u *Users) DisableWith(ctx context.Context, id int64, o DisableOptions) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin DisableWith: %w", err)
	}
	defer tx.Rollback()
	if o.Guard != nil {
		if err := o.Guard(ctx, tx); err != nil {
			return err
		}
	}
	if err := setDisabledTxAs(ctx, tx, AuditEvent{Action: o.Action, ActorName: o.ActorName}, id, true); err != nil {
		return err
	}
	if o.Then != nil {
		if err := o.Then(ctx, tx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// restartInactivityClock starts the inactive account policy's clock (#341)
// again when an administrator re-enables an account: whatever the policy had
// warned or done is forgotten, so the account is not disabled again at once.
func restartInactivityClock(ctx context.Context, tx *sql.Tx, id int64) error {
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inactivity_marks (user_id, clock_from) VALUES (?1, ?2)
		ON CONFLICT (user_id) DO UPDATE SET clock_from = excluded.clock_from,
			warned_at = NULL, disable_due_at = NULL, delete_due_at = NULL, disabled_at = NULL`, id, now()); err != nil {
		return fmt.Errorf("restart inactivity clock: %w", err)
	}
	return nil
}

// SetDisabled runs setDisabledTx in its own transaction, for an
// administrator's action.
func (u *Users) SetDisabled(ctx context.Context, actorID, id int64, disabled bool) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin SetDisabled: %w", err)
	}
	defer tx.Rollback()
	if err := setDisabledTx(ctx, tx, actorID, id, disabled); err != nil {
		return err
	}
	return tx.Commit()
}

// setEmailTx stores an address an administrator entered (verified) or clears
// it (norm nil). ErrEmailTaken when another account has it.
func setEmailTx(ctx context.Context, tx *sql.Tx, actorID, id int64, email, norm *string) error {
	var err error
	var verified any
	if email != nil {
		verified = now()
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE users SET email = ?, email_norm = ?, email_verified_at = ?, updated_at = ? WHERE id = ?`,
		email, norm, verified, now(), id)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrEmailTaken
		}
		return fmt.Errorf("set email: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrUserNotFound
	}
	if err := dropEmailChange(ctx, tx, id, cancelAdmin); err != nil { // #378
		return err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "settings_changed", ActorID: actorID, TargetID: &id,
		Detail: map[string]any{"field": "email", "to": email != nil}}); err != nil {
		return err
	}
	return nil
}

// SetEmail runs setEmailTx in its own transaction; a pending change of the
// address is cancelled with it (#378).
func (u *Users) SetEmail(ctx context.Context, actorID, id int64, email, norm *string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin SetEmail: %w", err)
	}
	defer tx.Rollback()
	if err := setEmailTx(ctx, tx, actorID, id, email, norm); err != nil {
		return err
	}
	return tx.Commit()
}

// ForcePasswordChange forces a new password at the next sign-in
// (flag, watermark, every session deleted, one transaction).
func (u *Users) ForcePasswordChange(ctx context.Context, actorID, id int64) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	err := ForcePasswordChange(ctx, u.DB, id, actorID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}
	return err
}

// RevokeAllSessions signs the user out everywhere, audited with the
// administrator as the actor.
func (u *Users) RevokeAllSessions(ctx context.Context, actorID, id int64) (int64, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin revoke: %w", err)
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, id).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return 0, ErrUserNotFound
	} else if err != nil {
		return 0, fmt.Errorf("read user: %w", err)
	}
	n, tokens, err := revokeCredentials(ctx, tx, id, 0)
	if err != nil {
		return 0, err
	}
	if err := dropPendingResets(ctx, tx, id); err != nil {
		return 0, err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "sessions_revoked", ActorID: actorID, TargetID: &id,
		Detail: map[string]any{"scope": "all", "revoked": n, "tokens": tokens}}); err != nil {
		return 0, err
	}
	return n, tx.Commit()
}

// IssueReset issues an admin reset link (see IssueReset), under the users
// mutex like every administrative change.
func (u *Users) IssueReset(ctx context.Context, actorID, id int64, ttl time.Duration) (string, time.Time, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return IssueReset(ctx, u.DB, actorID, id, ttl)
}

// SetOwnEmail stores (or, with nil, clears) the user's own address. A
// self-entered address is unverified; re-saving the same address (any
// letter case) keeps its verification. ErrEmailTaken when another account
// has it; ErrEmailNeedsConsent when the stored address is confirmed and
// this is not the same address (#378: that change waits for both
// addresses, StartEmailChange).
func SetOwnEmail(ctx context.Context, sqlDB *sql.DB, userID int64, email, norm *string) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin set email: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `
		UPDATE users SET
		  email_verified_at = CASE WHEN ?2 IS NOT NULL AND email_norm IS ?2 THEN email_verified_at ELSE NULL END,
		  email = ?1, email_norm = ?2, updated_at = ?3
		WHERE id = ?4 AND (email_verified_at IS NULL OR (?2 IS NOT NULL AND email_norm IS ?2))`, email, norm, now(), userID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrEmailTaken
		}
		return fmt.Errorf("set email: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var one int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, userID).Scan(&one); errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		} else if err != nil {
			return fmt.Errorf("read user: %w", err)
		}
		return ErrEmailNeedsConsent // #378: a confirmed address is replaced only through StartEmailChange
	}
	if err := dropEmailChange(ctx, tx, userID, cancelAdmin); err != nil { // #378: a stale change of an older address
		return err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "settings_changed", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"field": "email", "to": email != nil}}); err != nil {
		return err
	}
	return tx.Commit()
}

// RevokePendingResets deletes the user's unused reset links (an admin
// taking back a link they issued) and audits it.
func (u *Users) RevokePendingResets(ctx context.Context, actorID, id int64) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin revoke resets: %w", err)
	}
	defer tx.Rollback()
	var one int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, id).Scan(&one); errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	} else if err != nil {
		return fmt.Errorf("read user: %w", err)
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM password_resets WHERE user_id = ? AND used_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("revoke resets: %w", err)
	}
	n, _ := res.RowsAffected()
	if err := Audit(ctx, tx, AuditEvent{Action: "reset_link_revoked", ActorID: actorID, TargetID: &id, Detail: map[string]any{"revoked": n}}); err != nil {
		return err
	}
	return tx.Commit()
}

// UserPatch is a set of changes to one user, applied together.
type UserPatch struct {
	Admin      *bool
	Disabled   *bool
	SetEmail   bool // Email/EmailNorm are written (nil clears)
	Email      *string
	EmailNorm  *string
	ForceReset bool // require a password change
}

// Patch applies every change of p in ONE transaction: a refusal (the
// last-admin guard, a taken address) leaves the user exactly as it was.
func (u *Users) Patch(ctx context.Context, actorID, id int64, p UserPatch) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin patch: %w", err)
	}
	defer tx.Rollback()
	if p.Admin != nil {
		if err := setAdminTx(ctx, tx, actorID, id, *p.Admin); err != nil {
			return err
		}
	}
	if p.Disabled != nil {
		if err := setDisabledTx(ctx, tx, actorID, id, *p.Disabled); err != nil {
			return err
		}
	}
	if p.SetEmail {
		if err := setEmailTx(ctx, tx, actorID, id, p.Email, p.EmailNorm); err != nil {
			return err
		}
	}
	if p.ForceReset {
		if err := forceChangeTx(ctx, tx, id, actorID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}
			return err
		}
	}
	return tx.Commit()
}

// MarkEmailVerified records that the user proved they can read mail sent to
// norm. It is a no-op when the address changed in the meantime, and
// ErrEmailTaken when another account has verified the address first (only
// verified addresses are unique, #325).
func MarkEmailVerified(ctx context.Context, sqlDB *sql.DB, userID int64, norm string) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin verify email: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE users SET email_verified_at = ?1, updated_at = ?1 WHERE id = ?2 AND email_norm = ?3 AND email_verified_at IS NULL`, now(), userID, norm)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrEmailTaken
		}
		return fmt.Errorf("mark email verified: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		if err := Audit(ctx, tx, AuditEvent{Action: "email_verified", ActorID: userID, TargetID: &userID}); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// MailTarget is who a login identifier (username, or an address when it
// holds "@") points at, for the mails that go out without a session. UserID
// 0: nobody. Eligible: enabled and the address is verified.
type MailTarget struct {
	UserID   int64
	Email    string
	Eligible bool
}

// FindMailTarget looks the identifier up in exactly one query, found or not.
func FindMailTarget(ctx context.Context, sqlDB *sql.DB, login string) (MailTarget, error) {
	where, arg := `username = ?`, login
	if strings.Contains(login, "@") {
		// Only the account that proved the address (#325): another account
		// may hold the same address unverified.
		where, arg = `email_norm = ? AND email_verified_at IS NOT NULL`, strings.ToLower(login)
	}
	var t MailTarget
	var email, verified, disabled sql.NullString
	err := sqlDB.QueryRowContext(ctx, `SELECT id, email, email_verified_at, disabled_at FROM users WHERE `+where, arg).
		Scan(&t.UserID, &email, &verified, &disabled)
	if errors.Is(err, sql.ErrNoRows) {
		return MailTarget{}, nil
	}
	if err != nil {
		return MailTarget{}, fmt.Errorf("find mail target: %w", err)
	}
	t.Email = email.String
	t.Eligible = email.Valid && verified.Valid && !disabled.Valid
	return t, nil
}

// ResetUserMFA removes every second factor of user id and signs them out
// everywhere (so a stolen session cannot outlive the reset), audited with the
// administrator as actor. The user then signs in with the password alone, or
// is sent to enrolment again when the instance requires two-step sign-in.
func (u *Users) ResetUserMFA(ctx context.Context, actorID, id int64) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin reset mfa: %w", err)
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, id).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	} else if err != nil {
		return fmt.Errorf("read user: %w", err)
	}
	passkeys, err := CountPasskeys(ctx, tx, id)
	if err != nil {
		return fmt.Errorf("count passkeys: %w", err)
	}
	sessions, tokens, err := ResetMFA(ctx, tx, id)
	if err != nil {
		return err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "mfa_reset", ActorID: actorID, TargetID: &id,
		Detail: map[string]any{"revoked": sessions, "tokens": tokens, "passkeys": passkeys}}); err != nil {
		return err
	}
	return tx.Commit()
}

// ErrNoAvatar: the user has no profile picture to remove.
var ErrNoAvatar = errors.New("user has no profile picture")

// RemoveAvatar removes user id's profile picture for an administrator
// (#189): the row and the audit row (avatar_removed, no detail) in one
// transaction, the files after the commit. ErrUserNotFound, ErrNoAvatar:
// nothing changed and nothing is audited.
func (u *Users) RemoveAvatar(ctx context.Context, actorID, id int64, dataDir string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin remove avatar: %w", err)
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, id).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	} else if err != nil {
		return fmt.Errorf("read user: %w", err)
	}
	had, err := avatar.DeleteTx(ctx, tx, id)
	if err != nil {
		return err
	}
	if !had {
		return ErrNoAvatar
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "avatar_removed", ActorID: actorID, TargetID: &id}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit remove avatar: %w", err)
	}
	if err := avatar.RemoveFiles(avatar.Dir(dataDir), id); err != nil {
		log.Printf("remove avatar of user %d: %v", id, err)
	}
	return nil
}
