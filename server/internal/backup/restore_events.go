package backup

import (
	"context"
	crand "crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"qinqin/internal/grammar"
)

// The events of a restore, and the legacy grammar rows that become events.

// events restores the events in chunks and relinks the replacements of re-identified ones.
func (st *restoreTx) events() error {
	ctx, tx, userID, a, m, res := st.ctx, st.tx, st.userID, st.a, st.m, st.res
	batch := make([]Event, 0, eventChunk)
	reidentified := map[string]string{}
	flush := func() error {
		for len(batch) > 0 {
			n := min(eventStmtRows, len(batch))
			if err := insertEvents(ctx, tx, userID, batch[:n], res, reidentified); err != nil {
				return err
			}
			batch = batch[n:]
		}
		batch = make([]Event, 0, eventChunk)
		return ctx.Err()
	}
	if err := a.Events(func(e Event) error {
		ne, drop := m.Event(e)
		if drop {
			res.DroppedRows++
			return nil
		}
		ts, err := time.Parse(time.RFC3339, ne.TS)
		if err != nil {
			return fmt.Errorf("backup: event %s: bad timestamp", ne.ID)
		}
		ne.TS = ts.UTC().Format(time.RFC3339)
		batch = append(batch, ne)
		if len(batch) >= eventChunk {
			return flush()
		}
		return nil
	}); err != nil {
		return err
	}
	if err := flush(); err != nil {
		return err
	}
	if err := relinkReplacements(ctx, tx, userID, reidentified); err != nil {
		return err
	}
	return nil
}

// restoreLegacyGrammar writes an old backup's lesson progress row as a
// grammar event of workspace ws with a fresh id of its instant; ok is false
// for a row the conversion refuses.
func restoreLegacyGrammar(ctx context.Context, tx *sql.Tx, userID, ws int64, r Row, now string) (bool, error) {
	at, payload, ok := grammar.LegacyEvent(r.Key, r.Data, r.UpdatedAt)
	if !ok {
		return false, nil
	}
	id, err := ulid.New(ulid.Timestamp(at), crand.Reader)
	if err != nil {
		return false, nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at)
		VALUES (?, ?, ?, 'restore', ?, ?, ?, ?)`, id.String(), userID, ws, at.Format(time.RFC3339), grammar.EventType, string(payload), now); err != nil {
		return false, err
	}
	return true, nil
}

// Chunk sizes of the event inserts (variables so tests can shrink them).
var (
	eventChunk    = 5000 // events gathered before they are written
	eventStmtRows = 400  // rows of one multi-row INSERT (8 variables each)
)

// insertEvents writes up to eventStmtRows events with one statement. Rows whose
// id is taken are looked up: the user's own duplicate is skipped, another
// user's id is re-identified.
func insertEvents(ctx context.Context, tx *sql.Tx, userID int64, evs []Event, res *Result, reidentified map[string]string) error {
	if len(evs) == 0 {
		return nil
	}
	var q strings.Builder
	q.WriteString(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES `)
	args := make([]any, 0, len(evs)*8)
	for i, e := range evs {
		if i > 0 {
			q.WriteByte(',')
		}
		q.WriteString("(?,?,?,?,?,?,?,?)")
		args = append(args, e.ID, userID, e.WorkspaceID, e.Device, e.TS, e.Type, string(e.Payload), e.UpdatedAt)
	}
	q.WriteString(` ON CONFLICT (id) DO NOTHING`)
	r, err := tx.ExecContext(ctx, q.String(), args...)
	if err != nil {
		return fmt.Errorf("backup: events: %w", err)
	}
	n, _ := r.RowsAffected()
	res.Restored.Events += int(n)
	if int(n) == len(evs) {
		return nil
	}
	// Some ids were taken: by another user (re-identify) or twice in the archive (skip).
	for _, e := range evs {
		var owner int64
		if err := tx.QueryRowContext(ctx, `SELECT user_id FROM study_events WHERE id = ?`, e.ID).Scan(&owner); err != nil {
			return err
		}
		if owner == userID {
			continue
		}
		parsed, perr := ulid.ParseStrict(e.ID)
		if perr != nil {
			return perr
		}
		newID, merr := ulid.New(parsed.Time(), crand.Reader)
		if merr != nil {
			return merr
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
			newID.String(), userID, e.WorkspaceID, e.Device, e.TS, e.Type, string(e.Payload), e.UpdatedAt); err != nil {
			return fmt.Errorf("backup: event: %w", err)
		}
		res.Restored.Events++
		res.ReidentifiedEvents++
		reidentified[e.ID] = newID.String()
	}
	return nil
}

// relinkReplacements points every restored review whose "replaces" names a
// re-identified event id at that event's new id (a changed grade, #131:
// docs/contracts/events/review-replace.json), other members byte for byte.
// Only the restoring user's rows are read and written.
func relinkReplacements(ctx context.Context, tx *sql.Tx, userID int64, reidentified map[string]string) error {
	if len(reidentified) == 0 {
		return nil
	}
	old := make([]string, 0, len(reidentified))
	for id := range reidentified {
		old = append(old, id)
	}
	ids, _ := json.Marshal(old)
	rs, err := tx.QueryContext(ctx, `SELECT id, payload FROM study_events WHERE user_id = ? AND type = 'review'
		AND json_valid(payload) AND json_type(payload, '$.replaces') = 'text'
		AND payload->>'replaces' IN (SELECT value FROM json_each(?))`, userID, string(ids))
	if err != nil {
		return fmt.Errorf("backup: replacement links: %w", err)
	}
	type row struct{ id, payload string }
	var list []row
	for rs.Next() {
		var r row
		if err := rs.Scan(&r.id, &r.payload); err != nil {
			rs.Close()
			return fmt.Errorf("backup: replacement links: %w", err)
		}
		list = append(list, r)
	}
	if err := closeRows(rs); err != nil {
		return err
	}
	for _, r := range list {
		v, ok := member(json.RawMessage(r.payload), "replaces")
		if !ok {
			continue
		}
		var target string
		if json.Unmarshal(v, &target) != nil {
			continue
		}
		to, ok := reidentified[target]
		if !ok {
			continue
		}
		b, _ := json.Marshal(to)
		next := rewriteObject(json.RawMessage(r.payload), map[string]json.RawMessage{"replaces": b})
		if _, err := tx.ExecContext(ctx, `UPDATE study_events SET payload = ? WHERE user_id = ? AND id = ?`, string(next), userID, r.id); err != nil {
			return fmt.Errorf("backup: replacement link: %w", err)
		}
	}
	return nil
}
