package offsite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Run kinds, triggers and statuses (offsite_backup_runs).
const (
	KindBackup      = "backup"
	KindRestoreTest = "restore_test"

	TriggerSchedule = "schedule"
	TriggerManual   = "manual"

	StatusRunning = "running"
	StatusOK      = "ok"
	StatusFailed  = "failed"
)

// keepRuns is how many runs the log keeps.
const keepRuns = 50

// RunRecord is one row of the run log as a client sees it.
type RunRecord struct {
	ID         int64   `json:"id"`
	Kind       string  `json:"kind"`
	Trigger    string  `json:"trigger"`
	Target     string  `json:"target"`
	Status     string  `json:"status"`
	Error      string  `json:"error"`
	Object     string  `json:"object"`
	Bytes      int64   `json:"bytes"`
	StartedAt  string  `json:"startedAt"`
	FinishedAt *string `json:"finishedAt"`
}

func (s *Store) startRun(ctx context.Context, kind, trigger, target string, by int64) (int64, error) {
	var who any
	if by != 0 {
		who = by
	}
	res, err := s.DB.ExecContext(ctx, `INSERT INTO offsite_backup_runs (kind, trigger, target, status, started_at, created_by) VALUES (?, ?, ?, 'running', ?, ?)`,
		kind, trigger, target, s.now().UTC().Format(time.RFC3339), who)
	if err != nil {
		return 0, fmt.Errorf("offsite: record run: %w", err)
	}
	return res.LastInsertId()
}

// finishRun records the end of a run and trims the log. It runs on a fresh
// context: a cancelled run is still recorded.
func (s *Store) finishRun(id int64, status, code, object string, bytes int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := s.DB.ExecContext(ctx, `UPDATE offsite_backup_runs SET status = ?, error = ?, object = ?, bytes = ?, finished_at = ? WHERE id = ?`,
		status, code, object, bytes, s.now().UTC().Format(time.RFC3339), id); err != nil {
		return fmt.Errorf("offsite: record run: %w", err)
	}
	_, err := s.DB.ExecContext(ctx, `DELETE FROM offsite_backup_runs WHERE id NOT IN (SELECT id FROM offsite_backup_runs ORDER BY id DESC LIMIT ?)`, keepRuns)
	return err
}

// MarkInterrupted fails every run still "running" (a stop or a crash ended
// it); call once at start, before the scheduler.
func (s *Store) MarkInterrupted(ctx context.Context) (int64, error) {
	res, err := s.DB.ExecContext(ctx, `UPDATE offsite_backup_runs SET status = 'failed', error = ?, finished_at = ? WHERE status = 'running'`,
		CodeInterrupted, s.now().UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Runs returns the newest runs first.
func (s *Store) Runs(ctx context.Context, limit int) ([]RunRecord, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, kind, trigger, target, status, error, object, bytes, started_at, finished_at
		FROM offsite_backup_runs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RunRecord{}
	for rows.Next() {
		var r RunRecord
		var fin sql.NullString
		if err := rows.Scan(&r.ID, &r.Kind, &r.Trigger, &r.Target, &r.Status, &r.Error, &r.Object, &r.Bytes, &r.StartedAt, &fin); err != nil {
			return nil, err
		}
		if fin.Valid {
			r.FinishedAt = &fin.String
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Last returns the newest run of kind with status ("" any), nil when none.
func (s *Store) Last(ctx context.Context, kind, status string) (*RunRecord, error) {
	var r RunRecord
	var fin sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT id, kind, trigger, target, status, error, object, bytes, started_at, finished_at
		FROM offsite_backup_runs WHERE kind = ? AND (? = '' OR status = ?) ORDER BY id DESC LIMIT 1`, kind, status, status).
		Scan(&r.ID, &r.Kind, &r.Trigger, &r.Target, &r.Status, &r.Error, &r.Object, &r.Bytes, &r.StartedAt, &fin)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if fin.Valid {
		r.FinishedAt = &fin.String
	}
	return &r, nil
}

// LastSuccess is when the newest successful off-site backup finished (for
// `qinqin doctor`, #309); zero when there is none.
func LastSuccess(ctx context.Context, db *sql.DB) (time.Time, error) {
	var at sql.NullString
	err := db.QueryRowContext(ctx, `SELECT MAX(finished_at) FROM offsite_backup_runs WHERE kind = 'backup' AND status = 'ok'`).Scan(&at)
	if err != nil || !at.Valid {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, at.String)
}

// lastScheduledStart is when the newest scheduled backup started (zero when
// none).
func (s *Store) lastScheduledStart(ctx context.Context) (time.Time, error) {
	var at sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT MAX(started_at) FROM offsite_backup_runs WHERE kind = 'backup' AND trigger = 'schedule'`).Scan(&at)
	if err != nil || !at.Valid {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, at.String)
}
