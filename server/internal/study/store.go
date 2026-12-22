package study

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/study/rows"
)

// now is the store clock (tests swap it).
var now = time.Now

// EditTime is when a pushed edit was made: its updatedAt, or its deletedAt
// when later (a tombstone may set only deletedAt).
func EditTime(updatedAt time.Time, deletedAt *time.Time) time.Time {
	t := updatedAt
	if deletedAt != nil && deletedAt.After(t) {
		t = *deletedAt
	}
	return t.UTC()
}

// Apply writes r for userID under last-write-wins (the keyed-row rule):
// edited, clamped to the server clock, wins unless the stored edit time
// (modified_at, second precision) is after it. A deletion tombstones a live
// row and keeps its data; deleting an absent or deleted row is skipped. A
// live write whose typed members and extra equal the stored live row is not
// written, whatever its stamp (Unchanged: a retry or the same edit twice). An applied write bumps version and stamps
// updated_at with the server clock; a live write revives a tombstone. The
// caller checks that the workspace is the user's. r is validated first
// (rows.ErrInvalid).
func Apply(ctx context.Context, q dbx.Execer, userID int64, r rows.Row, edited time.Time, deleted bool) (bool, error) {
	o, err := ApplyOutcome(ctx, q, userID, r, edited, deleted)
	return o == Applied, err
}

// Outcome is what a write did, for the push counters.
type Outcome int

const (
	// Skipped: not written (a newer stored edit, or a tombstone of an absent
	// or deleted row); counted dataSkipped.
	Skipped Outcome = iota
	// Applied: written (version bumped, updated_at = now); dataAccepted.
	Applied
	// Unchanged: a live write equal to the stored live row, whatever its
	// stamp (a retry, the same edit from another device); nothing written,
	// counted dataAccepted. Contract: docs/contracts/study/lww.json.
	Unchanged
)

// String returns the outcome's lower-case name, for logs and tests.
func (o Outcome) String() string {
	return [...]string{"skipped", "applied", "unchanged"}[o]
}

// ApplyOutcome is Apply reporting what it did.
func ApplyOutcome(ctx context.Context, q dbx.Execer, userID int64, r rows.Row, edited time.Time, deleted bool) (Outcome, error) {
	return ApplyChecked(ctx, q, userID, r, edited, deleted, nil)
}

// Condition is a version-checked write (docs/contracts/sync/push-versions.json, contract 159, #455): the write
// applies only while the stored row is still the one the client based it on. Absent: the client read no row (none
// may be stored); otherwise the stored row, tombstone included, must carry Version.
type Condition struct {
	Absent  bool
	Version int
}

// holds reports whether the stored row (exists, existing) is still the one the condition names.
func (c Condition) holds(existing rows.Row, exists bool) bool {
	if c.Absent {
		return !exists
	}
	return exists && existing.M().Version == c.Version
}

// ApplyChecked is ApplyOutcome with an optional condition (nil: last write wins alone, as before). The condition
// only adds to last write wins: a write it names is Skipped when the stored row is no longer that version (another
// device wrote it since the client's read), and the statement itself is guarded by the version, so a write that
// lands between the check and the statement is not overwritten either. A live write equal to the stored live row is
// still Unchanged whatever the condition: nothing would be lost.
func ApplyChecked(ctx context.Context, q dbx.Execer, userID int64, r rows.Row, edited time.Time, deleted bool, cond *Condition) (Outcome, error) {
	if err := rows.Validate(r); err != nil {
		return Skipped, err
	}
	nowT := now().UTC()
	edited = edited.UTC()
	if edited.After(nowT) {
		edited = nowT
	}
	f := r.Family()
	ws := r.M().WorkspaceID
	existing, exists, err := Load(ctx, q, userID, ws, f, r.Identity())
	if err != nil {
		return Skipped, err
	}
	if !deleted && exists && existing.M().DeletedAt == nil && rows.Equal(existing, r) {
		return Unchanged, nil
	}
	if cond != nil && !cond.holds(existing, exists) {
		return Skipped, nil
	}
	if exists && existing.M().ModifiedAt.After(edited.Truncate(time.Second)) {
		return Skipped, nil
	}
	t := tables[f]
	stampNow, mod := stamp(nowT), stamp(edited)
	if deleted {
		if !exists || existing.M().DeletedAt != nil {
			return Skipped, nil
		}
		where := identityWhere(f) + ` AND deleted_at IS NULL`
		args := append([]any{stampNow, stampNow, mod}, identityArgs(f, userID, ws, r.Identity())...)
		if cond != nil {
			where += ` AND version = ?`
			args = append(args, cond.Version)
		}
		res, err := q.ExecContext(ctx, `UPDATE `+t.name+` SET deleted_at = ?, updated_at = ?, modified_at = ?, version = version + 1
			WHERE `+where, args...)
		if err != nil {
			return Skipped, fmt.Errorf("study: delete %s %q: %w", f, r.Identity(), err)
		}
		return guarded(res, cond, f, r)
	}
	cols := append([]string{"user_id", "workspace_id"}, t.cols...)
	args := append([]any{userID, ws}, typedValues(r)...)
	args = append(args, extraText(rowExtra(r)), stampNow, mod)
	set := make([]string, 0, len(t.cols)+5)
	for _, c := range t.cols {
		set = append(set, c+" = excluded."+c)
	}
	set = append(set, "extra = excluded.extra", "version = "+t.name+".version + 1", "updated_at = excluded.updated_at",
		"modified_at = excluded.modified_at", "deleted_at = NULL")
	conflict := "user_id, workspace_id"
	if t.identity != "" {
		conflict += ", " + t.identity
	}
	onConflict := `DO UPDATE SET ` + strings.Join(set, ", ")
	switch {
	case cond != nil && cond.Absent:
		// The client read no row: a row stored meanwhile is not overwritten.
		onConflict = `DO NOTHING`
	case cond != nil:
		onConflict += ` WHERE ` + t.name + `.version = ?`
		args = append(args, cond.Version)
	}
	query := `INSERT INTO ` + t.name + ` (` + strings.Join(cols, ", ") + `, extra, version, updated_at, modified_at)
		VALUES (` + strings.TrimSuffix(strings.Repeat("?, ", len(cols)+1), ", ") + `, 1, ?, ?)
		ON CONFLICT (` + conflict + `) ` + onConflict
	res, err := q.ExecContext(ctx, query, args...)
	if err != nil {
		return Skipped, fmt.Errorf("study: write %s %q: %w", f, r.Identity(), err)
	}
	return guarded(res, cond, f, r)
}

// guarded is the outcome of a write statement: Applied, or Skipped when a condition's guard matched no row (the row
// changed between the check and the statement). Without a condition the statement's count is not read, as before.
func guarded(res sql.Result, cond *Condition, f rows.Family, r rows.Row) (Outcome, error) {
	if cond == nil {
		return Applied, nil
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Skipped, fmt.Errorf("study: write %s %q: %w", f, r.Identity(), err)
	}
	if n == 0 {
		return Skipped, nil
	}
	return Applied, nil
}

// orderBy is the stable replay order of a pull: write stamp, workspace, identity.
func orderBy(f rows.Family) string {
	o := "updated_at, workspace_id"
	if id := tables[f].identity; id != "" {
		o += ", " + id
	}
	return o
}

// ForEach streams the user's live rows of family f (every workspace) in
// pull order to fn, without holding them all (the backup export).
func ForEach(ctx context.Context, q dbx.Execer, userID int64, f rows.Family, fn func(rows.Row) error) error {
	t, ok := tables[f]
	if !ok {
		return fmt.Errorf("study: unknown family %q", f)
	}
	rs, err := q.QueryContext(ctx, `SELECT `+selectCols(f)+` FROM `+t.name+` WHERE user_id = ? AND deleted_at IS NULL ORDER BY workspace_id, `+orderBy(f), userID)
	if err != nil {
		return fmt.Errorf("study: read %s: %w", f, err)
	}
	defer rs.Close()
	for rs.Next() {
		r, err := scanRow(f, rs)
		if err != nil {
			return fmt.Errorf("study: read %s: %w", f, err)
		}
		if err := fn(r); err != nil {
			return err
		}
	}
	return rs.Err()
}

// Get returns one live row of the user; false when absent or tombstoned.
func Get(ctx context.Context, q dbx.Execer, userID, workspaceID int64, f rows.Family, identity string) (rows.Row, bool, error) {
	r, ok, err := Load(ctx, q, userID, workspaceID, f, identity)
	if err != nil || !ok || r.M().DeletedAt != nil {
		return nil, false, err
	}
	return r, true, nil
}

// ListCards returns the user's live cards of one workspace, by id.
func ListCards(ctx context.Context, q dbx.Execer, userID, workspaceID int64) ([]rows.Card, error) {
	rs, err := q.QueryContext(ctx, `SELECT `+selectCols(rows.Cards)+` FROM study_cards
		WHERE user_id = ? AND workspace_id = ? AND deleted_at IS NULL ORDER BY id`, userID, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("study: list cards: %w", err)
	}
	defer rs.Close()
	out := []rows.Card{}
	for rs.Next() {
		r, err := scanRow(rows.Cards, rs)
		if errors.Is(err, ErrUnreadableStored) {
			LogUnreadable("study: list cards", err)
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("study: list cards: %w", err)
		}
		out = append(out, *r.(*rows.Card))
	}
	return out, rs.Err()
}
