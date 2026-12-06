package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"qinqin/internal/dbx"
)

// Changing a confirmed address (#378, docs/contracts/auth/README.md): the
// change waits in email_changes until the old address has consented through
// the link mailed to it and the new address has been proven with the code
// mailed to it (a removal needs only the old address). Until then the
// account keeps its old address for everything.

// EmailChangeTTL is how long a pending change waits for both confirmations.
const EmailChangeTTL = 24 * time.Hour

var (
	// ErrNoConfirmedEmail: the account has no confirmed address, so there
	// is nobody to ask; the address changes directly.
	ErrNoConfirmedEmail = errors.New("no confirmed email address")
	// ErrNoEmailChange: no live pending change (or not for that address).
	ErrNoEmailChange = errors.New("no pending email change")
	// ErrEmailNeedsConsent: SetOwnEmail found a confirmed address it may
	// not replace (it was confirmed after the caller looked); the change
	// has to go through StartEmailChange.
	ErrEmailNeedsConsent = errors.New("a confirmed email address changes only with its consent")
)

// EmailChange is a pending change. NewEmail nil: the address is being
// removed (NewConfirmed is then true from the start).
type EmailChange struct {
	NewEmail     *string
	NewNorm      *string
	OldNorm      string
	NewConfirmed bool
	OldConfirmed bool
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

// EmailChangeOutcome is what a confirmation did. Completed: the address is
// now NewEmail; OldEmail is the address it replaced (to notify it).
type EmailChangeOutcome struct {
	UserID    int64
	Completed bool
	OldEmail  string
	NewEmail  *string
}

// Reasons of email_change_cancelled (audit detail "reason").
const (
	cancelSession     = "session"         // the signed-in person cancelled it
	cancelOldAddress  = "old_address"     // the old address's link cancelled it
	cancelReplaced    = "replaced"        // a new request replaced it
	cancelContainment = "containment"     // a password change, sign-out, disable or two-step reset
	cancelAdmin       = "address_set"     // the address was set directly (an administrator, or an unconfirmed one)
	cancelTaken       = "taken"           // another account proved the new address first
	cancelGone        = "address_changed" // the old address was no longer the account's at completion
	cancelPolicy      = "policy"          // a removal the email policy ("required") no longer allows at completion (#448)
)

// StartEmailChange replaces the user's pending change with a new one to
// newEmail (nil: remove the address) and returns the token of the link for
// the old address, shown once (only its SHA-256 is stored), the change and
// the old address. The user's email_verify challenges go too: the caller
// starts the new address's code. ErrNoConfirmedEmail when the current
// address is missing or unconfirmed.
func StartEmailChange(ctx context.Context, sqlDB *sql.DB, userID int64, newEmail, newNorm *string) (token string, ch EmailChange, err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return "", EmailChange{}, fmt.Errorf("begin email change: %w", err)
	}
	defer tx.Rollback()
	var norm, verified sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT email_norm, email_verified_at FROM users WHERE id = ?`, userID).Scan(&norm, &verified)
	if errors.Is(err, sql.ErrNoRows) {
		return "", EmailChange{}, ErrUserNotFound
	}
	if err != nil {
		return "", EmailChange{}, fmt.Errorf("read user: %w", err)
	}
	if !norm.Valid || !verified.Valid {
		return "", EmailChange{}, ErrNoConfirmedEmail
	}
	if err := dropEmailChange(ctx, tx, userID, cancelReplaced); err != nil {
		return "", EmailChange{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_challenges WHERE user_id = ? AND kind = ?`, userID, ChallengeEmailVerify); err != nil {
		return "", EmailChange{}, fmt.Errorf("drop verify challenges: %w", err)
	}
	at := nowFunc().UTC().Truncate(time.Second)
	ch = EmailChange{NewEmail: newEmail, NewNorm: newNorm, OldNorm: norm.String, NewConfirmed: newEmail == nil,
		CreatedAt: at, ExpiresAt: at.Add(EmailChangeTTL)}
	var newConfirmed any
	if ch.NewConfirmed {
		newConfirmed = at.Format(time.RFC3339)
	}
	token = newToken()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO email_changes (user_id, new_email, new_email_norm, old_email_norm, token_hash, new_confirmed_at, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, newEmail, newNorm, norm.String, hashToken(token), newConfirmed, at.Format(time.RFC3339), ch.ExpiresAt.Format(time.RFC3339)); err != nil {
		return "", EmailChange{}, fmt.Errorf("insert email change: %w", err)
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "email_change_requested", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"to": newEmail != nil}}); err != nil {
		return "", EmailChange{}, err
	}
	if err := tx.Commit(); err != nil {
		return "", EmailChange{}, fmt.Errorf("commit email change: %w", err)
	}
	return token, ch, nil
}

const emailChangeColumns = `new_email, new_email_norm, old_email_norm, new_confirmed_at, old_confirmed_at, created_at, expires_at`

func scanEmailChange(row rowScanner) (EmailChange, error) {
	var ch EmailChange
	var newEmail, newNorm, newAt, oldAt sql.NullString
	var created, expires string
	if err := row.Scan(&newEmail, &newNorm, &ch.OldNorm, &newAt, &oldAt, &created, &expires); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EmailChange{}, ErrNoEmailChange
		}
		return EmailChange{}, fmt.Errorf("read email change: %w", err)
	}
	if newEmail.Valid {
		ch.NewEmail, ch.NewNorm = &newEmail.String, &newNorm.String
	}
	ch.NewConfirmed, ch.OldConfirmed = newAt.Valid, oldAt.Valid
	ch.CreatedAt, _ = time.Parse(time.RFC3339, created)
	ch.ExpiresAt, _ = time.Parse(time.RFC3339, expires)
	return ch, nil
}

// LoadEmailChange returns the user's live pending change (ErrNoEmailChange
// when there is none).
func LoadEmailChange(ctx context.Context, ex dbx.Querier, userID int64) (EmailChange, error) {
	return scanEmailChange(ex.QueryRowContext(ctx,
		`SELECT `+emailChangeColumns+` FROM email_changes WHERE user_id = ? AND expires_at > ?`, userID, now()))
}

// ConfirmEmailChangeNew records that the code mailed to norm was entered
// in the user's session. ErrNoEmailChange when the user has no live change
// to that address; ErrEmailTaken (the change is dropped) when another
// account proved it first. When the old address has consented too, the
// change is applied.
func ConfirmEmailChangeNew(ctx context.Context, sqlDB *sql.DB, userID int64, norm string) (EmailChangeOutcome, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return EmailChangeOutcome{}, fmt.Errorf("begin confirm new address: %w", err)
	}
	defer tx.Rollback()
	ch, err := scanEmailChange(tx.QueryRowContext(ctx, `
		UPDATE email_changes SET new_confirmed_at = COALESCE(new_confirmed_at, ?1)
		WHERE user_id = ?2 AND new_email_norm = ?3 AND expires_at > ?1
		RETURNING `+emailChangeColumns, now(), userID, norm))
	if err != nil {
		return EmailChangeOutcome{}, err
	}
	out := EmailChangeOutcome{UserID: userID, NewEmail: ch.NewEmail}
	if taken, err := EmailTaken(ctx, tx, norm, userID); err != nil {
		return out, err
	} else if taken {
		return out, dropTaken(ctx, tx, userID)
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "email_change_new_confirmed", ActorID: userID, TargetID: &userID}); err != nil {
		return out, err
	}
	if ch.OldConfirmed {
		if out, err = completeEmailChange(ctx, tx, userID, ch); err != nil {
			return out, err
		}
	}
	if err := tx.Commit(); err != nil {
		return out, fmt.Errorf("commit confirm new address: %w", err)
	}
	return out, nil
}

// ConfirmEmailChangeOld spends the old address's consent: the link
// confirms once (ErrTokenInvalid for an unknown, expired, already used or
// replaced token). When the new address is proven too (or the address is
// being removed), the change is applied.
func ConfirmEmailChangeOld(ctx context.Context, sqlDB *sql.DB, token string) (EmailChangeOutcome, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return EmailChangeOutcome{}, fmt.Errorf("begin confirm old address: %w", err)
	}
	defer tx.Rollback()
	var userID int64
	var newEmail, newNorm, newAt, oldAt sql.NullString
	var created, expires string
	var ch EmailChange
	err = tx.QueryRowContext(ctx, `
		UPDATE email_changes SET old_confirmed_at = ?1
		WHERE token_hash = ?2 AND expires_at > ?1 AND old_confirmed_at IS NULL
		RETURNING user_id, `+emailChangeColumns, now(), hashToken(token)).
		Scan(&userID, &newEmail, &newNorm, &ch.OldNorm, &newAt, &oldAt, &created, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return EmailChangeOutcome{}, ErrTokenInvalid
	}
	if err != nil {
		return EmailChangeOutcome{}, fmt.Errorf("confirm old address: %w", err)
	}
	if newEmail.Valid {
		ch.NewEmail, ch.NewNorm = &newEmail.String, &newNorm.String
	}
	ch.NewConfirmed, ch.OldConfirmed = newAt.Valid, true
	out := EmailChangeOutcome{UserID: userID, NewEmail: ch.NewEmail}
	if err := Audit(ctx, tx, AuditEvent{Action: "email_change_old_confirmed", ActorID: userID, TargetID: &userID}); err != nil {
		return out, err
	}
	if ch.NewConfirmed {
		if ch.NewNorm != nil {
			if taken, err := EmailTaken(ctx, tx, *ch.NewNorm, userID); err != nil {
				return out, err
			} else if taken {
				return out, dropTaken(ctx, tx, userID)
			}
		}
		if out, err = completeEmailChange(ctx, tx, userID, ch); err != nil {
			return out, err
		}
	}
	if err := tx.Commit(); err != nil {
		return out, fmt.Errorf("commit confirm old address: %w", err)
	}
	return out, nil
}

// dropTaken drops a change whose new address another account proved first
// and commits that; it returns ErrEmailTaken (or the commit's error).
func dropTaken(ctx context.Context, tx *sql.Tx, userID int64) error {
	if err := dropEmailChange(ctx, tx, userID, cancelTaken); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit dropped email change: %w", err)
	}
	return ErrEmailTaken
}

// completeEmailChange applies a change both sides confirmed, in tx: the
// account must still have the confirmed address the change started from,
// and a removal must still be allowed by the email policy (an administrator
// may have made addresses required since it was asked for, #448: the
// change is dropped and ErrEmailRequired returned); the new address is
// stored as confirmed (or the address removed), pending reset links and
// verification codes go, and the row is deleted.
func completeEmailChange(ctx context.Context, tx *sql.Tx, userID int64, ch EmailChange) (EmailChangeOutcome, error) {
	out := EmailChangeOutcome{UserID: userID, NewEmail: ch.NewEmail}
	if ch.NewEmail == nil {
		set, err := LoadSettings(ctx, tx)
		if err != nil {
			return out, err
		}
		if _, _, err := ApplyEmailPolicy(set.EmailPolicy, nil); errors.Is(err, ErrEmailRequired) {
			if err := dropEmailChange(ctx, tx, userID, cancelPolicy); err != nil {
				return out, err
			}
			if err := tx.Commit(); err != nil {
				return out, fmt.Errorf("commit dropped email change: %w", err)
			}
			return out, ErrEmailRequired
		}
	}
	var old sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT email FROM users WHERE id = ?`, userID).Scan(&old); err != nil {
		return out, fmt.Errorf("read user: %w", err)
	}
	at := now()
	var verified any
	if ch.NewEmail != nil {
		verified = at
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE users SET email = ?, email_norm = ?, email_verified_at = ?, updated_at = ?
		WHERE id = ? AND email_norm = ? AND email_verified_at IS NOT NULL`,
		ch.NewEmail, ch.NewNorm, verified, at, userID, ch.OldNorm)
	if err != nil {
		if isUniqueViolation(err) { // EmailTaken ran in this transaction; kept for safety
			return out, dropTaken(ctx, tx, userID)
		}
		return out, fmt.Errorf("apply email change: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if err := dropEmailChange(ctx, tx, userID, cancelGone); err != nil {
			return out, err
		}
		if err := tx.Commit(); err != nil {
			return out, fmt.Errorf("commit dropped email change: %w", err)
		}
		return out, ErrNoEmailChange
	}
	if err := dropPendingResets(ctx, tx, userID); err != nil {
		return out, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_challenges WHERE user_id = ? AND kind = ?`, userID, ChallengeEmailVerify); err != nil {
		return out, fmt.Errorf("drop verify challenges: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM email_changes WHERE user_id = ?`, userID); err != nil {
		return out, fmt.Errorf("delete email change: %w", err)
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "email_changed", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"to": ch.NewEmail != nil}}); err != nil {
		return out, err
	}
	out.Completed, out.OldEmail = true, old.String
	return out, nil
}

// CancelEmailChangeByToken cancels the change the old address's link
// belongs to (also after that link confirmed it, until the change is
// applied). ErrTokenInvalid for an unknown, expired or replaced token.
func CancelEmailChangeByToken(ctx context.Context, sqlDB *sql.DB, token string) (int64, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin cancel email change: %w", err)
	}
	defer tx.Rollback()
	var userID int64
	err = tx.QueryRowContext(ctx, `DELETE FROM email_changes WHERE token_hash = ? AND expires_at > ? RETURNING user_id`,
		hashToken(token), now()).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrTokenInvalid
	}
	if err != nil {
		return 0, fmt.Errorf("cancel email change: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_challenges WHERE user_id = ? AND kind = ?`, userID, ChallengeEmailVerify); err != nil {
		return 0, fmt.Errorf("drop verify challenges: %w", err)
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "email_change_cancelled", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"reason": cancelOldAddress}}); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit cancel email change: %w", err)
	}
	return userID, nil
}

// CancelEmailChange cancels the user's pending change from their session;
// false when there was none.
func CancelEmailChange(ctx context.Context, sqlDB *sql.DB, userID int64) (bool, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin cancel email change: %w", err)
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM email_changes WHERE user_id = ? AND expires_at > ?`, userID, now()).Scan(&n); err != nil {
		return false, fmt.Errorf("read email change: %w", err)
	}
	if n == 0 {
		return false, nil
	}
	if err := dropEmailChange(ctx, tx, userID, cancelSession); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// dropEmailChange deletes the user's pending change, if any, and audits
// why. Every containment action runs it (dropSignInChallenges), and so does
// setting the address directly.
func dropEmailChange(ctx context.Context, ex dbx.Execer, userID int64, reason string) error {
	res, err := ex.ExecContext(ctx, `DELETE FROM email_changes WHERE user_id = ?`, userID)
	if err != nil {
		return fmt.Errorf("drop email change: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}
	// The code mailed to the new address goes with it (a confirmed address
	// has no other verification under way).
	if _, err := ex.ExecContext(ctx, `DELETE FROM auth_challenges WHERE user_id = ? AND kind = ?`, userID, ChallengeEmailVerify); err != nil {
		return fmt.Errorf("drop verify challenges: %w", err)
	}
	return Audit(ctx, ex, AuditEvent{Action: "email_change_cancelled", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"reason": reason}})
}

// pruneEmailChanges deletes expired pending changes, one audit row each.
func pruneEmailChanges(ctx context.Context, sqlDB *sql.DB, at time.Time) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin prune email changes: %w", err)
	}
	defer tx.Rollback()
	ids, err := queryIDs(ctx, tx, `DELETE FROM email_changes WHERE expires_at <= ? RETURNING user_id`, at.UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("prune email changes: %w", err)
	}
	for _, id := range ids {
		if err := Audit(ctx, tx, AuditEvent{Action: "email_change_expired", ActorName: "system", TargetID: &id}); err != nil {
			return err
		}
	}
	return tx.Commit()
}
