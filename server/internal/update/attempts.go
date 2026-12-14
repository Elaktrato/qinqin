package update

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"qinqin/internal/auth"
)

// Attempt states (update_attempts.state, docs/contracts/updates/apply.json).
const (
	AttemptRequested = "requested"
	AttemptSent      = "sent"
	AttemptRejected  = "rejected"
	AttemptCompleted = "completed"
	AttemptOlder     = "older"
	AttemptTimedOut  = "timed_out"
)

// WaitLimit is how long an update may take before it counts as failed (the
// owner's decision: up to 10 minutes; a first start of a new image seeds).
const WaitLimit = 10 * time.Minute

// KeepAttempts is how many attempts the log keeps.
const KeepAttempts = 50

// NewAttempt is an update about to be sent to the provider.
type NewAttempt struct {
	ActorID       int64
	Provider      string
	From, Target  string
	Image         string
	BackupAt      time.Time // zero: none (then BackupSkipped)
	BackupSkipped bool
	Nonce         string
	Now           time.Time
}

// Attempt is one row of the log, as an administrator sees it.
type Attempt struct {
	ID            int64   `json:"id"`
	RequestedAt   string  `json:"requestedAt"`
	Actor         string  `json:"actor"` // the username; "" once the administrator was deleted
	Provider      string  `json:"provider"`
	From          string  `json:"from"`
	Target        string  `json:"target"`
	Image         string  `json:"image"`
	BackupAt      *string `json:"backupAt"`
	BackupSkipped bool    `json:"backupSkipped"`
	State         string  `json:"state"`
	Error         string  `json:"error,omitempty"`
	FinishedAt    *string `json:"finishedAt"`
	ResultVersion string  `json:"resultVersion,omitempty"`
	Maintenance   string  `json:"maintenance"` // Maint*: what this update did with maintenance (#380)

	nonce string
}

// Nonce pairs the host agent's status with this attempt.
func (a Attempt) Nonce() string { return a.nonce }

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// RecordAttempt stores a new attempt (state requested), audits it as
// update_requested and keeps only the newest KeepAttempts rows, in one
// transaction.
func RecordAttempt(ctx context.Context, db *sql.DB, n NewAttempt) (Attempt, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Attempt{}, err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	var actor, backup any
	if n.ActorID != 0 {
		actor = n.ActorID
	}
	if !n.BackupAt.IsZero() {
		backup = stamp(n.BackupAt)
	}
	skipped := 0
	if n.BackupSkipped {
		skipped = 1
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO update_attempts (requested_at, actor_id, provider, from_version, target_version, image, backup_at, backup_skipped, state, nonce)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, stamp(n.Now), actor, n.Provider, n.From, n.Target, n.Image, backup, skipped, AttemptRequested, n.Nonce)
	if err != nil {
		return Attempt{}, fmt.Errorf("record update attempt: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Attempt{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM update_attempts WHERE id <= (SELECT id FROM update_attempts ORDER BY id DESC LIMIT 1 OFFSET ?)`, KeepAttempts); err != nil {
		return Attempt{}, fmt.Errorf("prune update attempts: %w", err)
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "update_requested", ActorID: n.ActorID,
		Detail: map[string]any{"provider": n.Provider, "to": n.Target, "backupSkipped": n.BackupSkipped}}); err != nil {
		return Attempt{}, err
	}
	if err := tx.Commit(); err != nil {
		return Attempt{}, err
	}
	return getAttempt(ctx, db, id)
}

// MarkSent records that the provider accepted the request (or did not answer
// in time, which counts the same). Only a requested attempt moves.
func MarkSent(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, `UPDATE update_attempts SET state = ? WHERE id = ? AND state = ?`, AttemptSent, id, AttemptRequested)
	return err
}

// MarkRejected records a provider's refusal (kind: a Fail* code). Only a
// requested or sent attempt moves: a late refusal never overwrites an
// attempt that was already settled.
func MarkRejected(ctx context.Context, db *sql.DB, id int64, kind string, now time.Time) error {
	return finish(ctx, db, id, []string{AttemptRequested, AttemptSent}, AttemptRejected, kind, "", now)
}

// finish moves an attempt in one of from to state, with its audit record.
func finish(ctx context.Context, db *sql.DB, id int64, from []string, state, errKind, result string, now time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	var actor sql.NullInt64
	var cur string
	if err := tx.QueryRowContext(ctx, `SELECT actor_id, state FROM update_attempts WHERE id = ?`, id).Scan(&actor, &cur); err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	moves := false
	for _, f := range from {
		moves = moves || cur == f
	}
	if !moves {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE update_attempts SET state = ?, error = ?, result_version = ?, finished_at = ? WHERE id = ?`,
		state, errKind, result, stamp(now), id); err != nil {
		return err
	}
	ev := auth.AuditEvent{Action: "update_failed", ActorID: actor.Int64, Detail: map[string]any{"reason": errKind}}
	if state == AttemptCompleted {
		ev = auth.AuditEvent{Action: "update_completed", ActorID: actor.Int64, Detail: map[string]any{"to": result}}
	}
	if err := auth.Audit(ctx, tx, ev); err != nil {
		return err
	}
	return tx.Commit()
}

// SettleAttempts decides the attempts still under way against the version
// that runs now: a newer (or unreadable but different) version completes
// them, an older one fails them as older, and the same version after
// WaitLimit fails them as timed out. It runs at start and on every read.
func SettleAttempts(ctx context.Context, db *sql.DB, running string, now time.Time) error {
	rows, err := db.QueryContext(ctx, `SELECT id, requested_at, from_version FROM update_attempts WHERE state IN (?, ?)`, AttemptRequested, AttemptSent)
	if err != nil {
		return err
	}
	type open struct {
		id   int64
		at   time.Time
		from string
	}
	var list []open
	for rows.Next() {
		var o open
		var at string
		if err := rows.Scan(&o.id, &at, &o.from); err != nil {
			rows.Close()
			return err
		}
		o.at, _ = time.Parse(time.RFC3339, at)
		list = append(list, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	pending := []string{AttemptRequested, AttemptSent}
	for _, o := range list {
		var err error
		switch {
		case running != o.from && Relation(o.from, running) == RelAhead:
			err = finish(ctx, db, o.id, pending, AttemptOlder, AttemptOlder, running, now)
		case running != o.from && Relation(o.from, running) != RelCurrent:
			err = finish(ctx, db, o.id, pending, AttemptCompleted, "", running, now)
		case now.Sub(o.at) > WaitLimit:
			err = finish(ctx, db, o.id, pending, AttemptTimedOut, AttemptTimedOut, "", now)
		}
		if err != nil {
			return err
		}
	}
	return settleLateArrival(ctx, db, running, now)
}

// settleLateArrival completes the newest held attempt when it timed out and held
// maintenance but its new version came up after all (a slow provider): the
// attempt is completed, and its maintenance goes back to "on" so that
// SettleMaintenance ends it while it is still the update's own (#380
// review). Before, nothing ended it and every learner's change waited.
func settleLateArrival(ctx context.Context, db *sql.DB, running string, now time.Time) error {
	var id int64
	var from, state string
	// The newest held one with no completed attempt after it: a later
	// refused retry changed nothing and does not stand in its way.
	err := db.QueryRowContext(ctx, `SELECT id, from_version, state FROM update_attempts a
		WHERE state IN (?, ?) AND maintenance = ?
			AND NOT EXISTS (SELECT 1 FROM update_attempts l WHERE l.id > a.id AND l.state = ?)
		ORDER BY id DESC LIMIT 1`,
		AttemptTimedOut, AttemptCompleted, MaintHeld, AttemptCompleted).Scan(&id, &from, &state)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	// completed and held: a settle stopped between the two writes below
	// (only this function completes a held attempt).
	if state == AttemptTimedOut {
		if running == from || Relation(from, running) == RelAhead || Relation(from, running) == RelCurrent {
			return nil
		}
		if err := finish(ctx, db, id, []string{AttemptTimedOut}, AttemptCompleted, "", running, now); err != nil {
			return err
		}
	}
	_, err = db.ExecContext(ctx, `UPDATE update_attempts SET maintenance = ? WHERE id = ? AND maintenance = ? AND state = ?`,
		MaintOn, id, MaintHeld, AttemptCompleted)
	return err
}

// RunningAttempt is the newest attempt still under way within WaitLimit, or
// nil.
func RunningAttempt(ctx context.Context, db *sql.DB, now time.Time) (*Attempt, error) {
	var id int64
	err := db.QueryRowContext(ctx, `SELECT id FROM update_attempts WHERE state IN (?, ?) AND requested_at > ? ORDER BY id DESC LIMIT 1`,
		AttemptRequested, AttemptSent, stamp(now.Add(-WaitLimit))).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a, err := getAttempt(ctx, db, id)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

const attemptColumns = `a.id, a.requested_at, COALESCE(u.username, ''), a.provider, a.from_version, a.target_version, a.image,
	a.backup_at, a.backup_skipped, a.state, a.error, a.finished_at, a.result_version, a.nonce, a.maintenance`

func scanAttempt(sc interface{ Scan(...any) error }) (Attempt, error) {
	var a Attempt
	var backup, finished sql.NullString
	var skipped int
	if err := sc.Scan(&a.ID, &a.RequestedAt, &a.Actor, &a.Provider, &a.From, &a.Target, &a.Image, &backup, &skipped, &a.State, &a.Error,
		&finished, &a.ResultVersion, &a.nonce, &a.Maintenance); err != nil {
		return Attempt{}, err
	}
	if backup.Valid {
		a.BackupAt = &backup.String
	}
	if finished.Valid {
		a.FinishedAt = &finished.String
	}
	a.BackupSkipped = skipped != 0
	return a, nil
}

func getAttempt(ctx context.Context, db *sql.DB, id int64) (Attempt, error) {
	return scanAttempt(db.QueryRowContext(ctx, `SELECT `+attemptColumns+` FROM update_attempts a LEFT JOIN users u ON u.id = a.actor_id WHERE a.id = ?`, id))
}

// ListAttempts returns the newest limit attempts, newest first.
func ListAttempts(ctx context.Context, db *sql.DB, limit int) ([]Attempt, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+attemptColumns+` FROM update_attempts a LEFT JOIN users u ON u.id = a.actor_id ORDER BY a.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Attempt{}
	for rows.Next() {
		a, err := scanAttempt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// LastServerBackup is when the newest server backup that held the database
// was made, from the audit log's server_backup_created records (zero: none).
// Records from before their db key count: those backups held the database
// unless the administrator narrowed them, which was not recorded.
func LastServerBackup(ctx context.Context, db *sql.DB) (time.Time, error) {
	var at sql.NullString
	err := db.QueryRowContext(ctx, `SELECT MAX(at) FROM auth_audit WHERE action = 'server_backup_created'
		AND COALESCE(json_extract(detail, '$.db'), 1) = 1`).Scan(&at)
	if err != nil || !at.Valid {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, at.String)
}
