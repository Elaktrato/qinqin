package defaults

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"qinqin/internal/auth"
	"qinqin/internal/dbx"
	"qinqin/internal/permissions"
	"qinqin/internal/workspaces"
)

// LoadState reads what Plan needs of a user.
func LoadState(ctx context.Context, q dbx.Querier, userID int64) (State, error) {
	st := State{Features: map[string]bool{}, Marks: map[string]json.RawMessage{}}
	if err := q.QueryRowContext(ctx, `SELECT interface_language FROM users WHERE id = ?`, userID).Scan(&st.InterfaceLanguage); err != nil {
		return State{}, fmt.Errorf("defaults: read user %d: %w", userID, err)
	}
	rows, err := q.QueryContext(ctx, `SELECT workspace_id, key, data, deleted_at IS NOT NULL FROM keyed_rows
		WHERE user_id = ? AND key IN ('appearance', ?, ?)`, userID, RowStudySetup, RowGoal)
	if err != nil {
		return State{}, fmt.Errorf("defaults: read rows: %w", err)
	}
	type wsRow struct {
		ws  int64
		key string
		row *RowState
	}
	var wsRows []wsRow
	for rows.Next() {
		var ws sql.NullInt64
		var key, data string
		var deleted bool
		if err := rows.Scan(&ws, &key, &data, &deleted); err != nil {
			rows.Close()
			return State{}, err
		}
		r := &RowState{Data: json.RawMessage(data), Deleted: deleted, Raw: data}
		switch {
		case !ws.Valid && key == "appearance":
			st.Appearance = r
		case ws.Valid && key != "appearance":
			wsRows = append(wsRows, wsRow{ws.Int64, key, r})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return State{}, err
	}
	rows, err = q.QueryContext(ctx, `SELECT feature, enabled FROM feature_switches WHERE user_id = ?`, userID)
	if err != nil {
		return State{}, fmt.Errorf("defaults: read features: %w", err)
	}
	for rows.Next() {
		var id string
		var on bool
		if err := rows.Scan(&id, &on); err != nil {
			rows.Close()
			return State{}, err
		}
		st.Features[id] = on
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return State{}, err
	}
	rows, err = q.QueryContext(ctx, `SELECT id, language, name, settings FROM workspaces WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return State{}, fmt.Errorf("defaults: read workspaces: %w", err)
	}
	for rows.Next() {
		var w WorkspaceState
		var settings string
		if err := rows.Scan(&w.ID, &w.Language, &w.Name, &settings); err != nil {
			rows.Close()
			return State{}, err
		}
		w.Settings = map[string]json.RawMessage{}
		_ = json.Unmarshal([]byte(settings), &w.Settings) // not an object: no key is set
		w.Rows = map[string]*RowState{}
		st.Workspaces = append(st.Workspaces, w)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return State{}, err
	}
	for _, r := range wsRows {
		for i := range st.Workspaces {
			if st.Workspaces[i].ID == r.ws {
				st.Workspaces[i].Rows[r.key] = r.row
			}
		}
	}
	rows, err = q.QueryContext(ctx, `SELECT target, value FROM default_marks WHERE user_id = ?`, userID)
	if err != nil {
		return State{}, fmt.Errorf("defaults: read marks: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var target, value string
		if err := rows.Scan(&target, &value); err != nil {
			return State{}, err
		}
		st.Marks[target] = json.RawMessage(value)
	}
	return st, rows.Err()
}

// Options say what an apply covers.
type Options struct {
	// Fields to write (nil: all).
	Fields []string
	// Shape: write only what this profile sets, at its effective value
	// (Mask). Nil: the whole effective profile.
	Shape *Profile
	// Preview: plan only, write nothing.
	Preview bool
}

// Apply applies a user's effective default to their open values and
// answers how many values it wrote (or, previewing, would write; a
// workspace to create counts once).
func (s *Store) Apply(ctx context.Context, userID int64, o Options) (int, error) {
	eff, err := Effective(ctx, s.DB, userID)
	if err != nil {
		return 0, err
	}
	if o.Shape != nil {
		eff = Mask(eff, *o.Shape)
	}
	today := s.now().Format("2006-01-02")
	st, err := LoadState(ctx, s.DB, userID)
	if err != nil {
		return 0, err
	}
	plan := Plan(eff, st, o.Fields, today)
	if o.Preview {
		return len(plan), nil
	}
	created := 0
	for _, w := range plan {
		if w.Kind != KindWorkspace {
			continue
		}
		_, err := workspaces.Create(ctx, s.DB, workspaces.NewWorkspace{UserID: userID, Language: w.Language, Name: w.Name})
		switch {
		case err == nil:
			created++
		case errors.Is(err, workspaces.ErrExists), errors.Is(err, workspaces.ErrUnknownLanguage), errors.Is(err, workspaces.ErrInvalidLanguage):
			// Made meanwhile, or a language this server does not offer: skipped.
		default:
			return created, err
		}
	}
	n, err := s.write(ctx, userID, eff, o.Fields, today)
	return created + n, err
}

// write plans again inside one write transaction (its first statement
// takes the write lock, so nothing changes between the read and the
// writes) and writes every open target with its mark.
func (s *Store) write(ctx context.Context, userID int64, eff Profile, fields []string, today string) (int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("defaults: begin: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM default_marks WHERE 0`); err != nil {
		return 0, fmt.Errorf("defaults: lock: %w", err)
	}
	st, err := LoadState(ctx, tx, userID)
	if err != nil {
		return 0, err
	}
	at := stamp(s.now())
	n := 0
	for _, w := range Plan(eff, st, fields, today) {
		ok, err := execute(ctx, tx, userID, w, at)
		if err != nil {
			return 0, err
		}
		if !ok {
			continue
		}
		var ws any
		if w.WorkspaceID != 0 {
			ws = w.WorkspaceID
		}
		pending := 0
		if w.Kind == KindDeck {
			pending = 1
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO default_marks (user_id, workspace_id, target, value, pending, applied_at)
			VALUES (?1, ?2, ?3, ?4, ?5, ?6)
			ON CONFLICT (user_id, target) DO UPDATE SET value = ?4, pending = ?5, applied_at = ?6`,
			userID, ws, w.Target, Canonical(w.Value), pending, at); err != nil {
			return 0, fmt.Errorf("defaults: mark %s: %w", w.Target, err)
		}
		n++
	}
	return n, tx.Commit()
}

// execute performs one write; false when its guard no longer held.
func execute(ctx context.Context, tx *sql.Tx, userID int64, w Write, at string) (bool, error) {
	var res sql.Result
	var err error
	switch w.Kind {
	case KindInterfaceLanguage:
		var tag string
		if err := json.Unmarshal(w.Value, &tag); err != nil {
			return false, err
		}
		res, err = tx.ExecContext(ctx, `UPDATE users SET interface_language = ? WHERE id = ? AND interface_language = ?`, tag, userID, w.Expect)
	case KindAppearance:
		res, err = putRow(ctx, tx, userID, nil, "appearance", w, at)
	case KindRow:
		ws := w.WorkspaceID
		res, err = putRow(ctx, tx, userID, &ws, w.Key, w, at)
	case KindFeature:
		var on bool
		if err := json.Unmarshal(w.Value, &on); err != nil {
			return false, err
		}
		if w.Replace {
			var was bool
			if err := json.Unmarshal([]byte(w.Expect), &was); err != nil {
				return false, err
			}
			res, err = tx.ExecContext(ctx, `UPDATE feature_switches SET enabled = ?, updated_at = ? WHERE user_id = ? AND feature = ? AND enabled = ?`,
				on, at, userID, w.Key, was)
		} else {
			res, err = tx.ExecContext(ctx, `INSERT INTO feature_switches (user_id, feature, enabled, updated_at) VALUES (?, ?, ?, ?)
				ON CONFLICT (user_id, feature) DO NOTHING`, userID, w.Key, on, at)
		}
	case KindSetting:
		// Inside the transaction the plan read the settings; the key is one
		// of SettingsKeys (letters only), so the path is safe.
		res, err = tx.ExecContext(ctx, `UPDATE workspaces SET settings = json_set(settings, ?, json(?)), updated_at = ?
			WHERE id = ? AND user_id = ?`, "$."+w.Key, string(w.Value), at, w.WorkspaceID, userID)
	case KindDeck:
		return true, nil // the mark is the grant
	default:
		return false, fmt.Errorf("defaults: unknown write %q", w.Kind)
	}
	if err != nil {
		return false, fmt.Errorf("defaults: write %s: %w", w.Target, err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// putRow writes a keyed row a default sets: a new row (none existed, not
// even a tombstone) or the replacement of a default's value still stored.
// modified_at is Epoch, so any edit a device pushes wins.
func putRow(ctx context.Context, tx *sql.Tx, userID int64, workspace *int64, key string, w Write, at string) (sql.Result, error) {
	var ws any
	wsKey := int64(0)
	if workspace != nil {
		ws, wsKey = *workspace, *workspace
	}
	if w.Replace {
		return tx.ExecContext(ctx, `UPDATE keyed_rows SET data = ?, version = version + 1, updated_at = ?
			WHERE user_id = ? AND IFNULL(workspace_id, 0) = ? AND key = ? AND deleted_at IS NULL AND data = ?`,
			string(w.Value), at, userID, wsKey, key, w.Expect)
	}
	return tx.ExecContext(ctx, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at)
		VALUES (?, ?, ?, ?, 1, ?, ?) ON CONFLICT (user_id, IFNULL(workspace_id, 0), key) DO NOTHING`,
		userID, ws, key, string(w.Value), at, Epoch)
}

// ApplyNewAccount applies everything to an account just created (its
// groups, an invite's included, then the server).
func (s *Store) ApplyNewAccount(ctx context.Context, userID int64) error {
	_, err := s.Apply(ctx, userID, Options{})
	return err
}

// ApplyJoined applies what a group's profile names to a user who just
// became an active member, at its effective value.
func (s *Store) ApplyJoined(ctx context.Context, userID, groupID int64) error {
	p, err := Group(ctx, s.DB, groupID)
	if err != nil || p.Empty() {
		return err
	}
	_, err = s.Apply(ctx, userID, Options{Shape: &p})
	return err
}

// ExistingResult is what applying to existing members did (or would do).
type ExistingResult struct {
	// Users is the number of members it changes.
	Users int `json:"users"`
	// Applied: written (false: a preview).
	Applied bool `json:"applied"`
}

// ApplyExisting applies the server profile (groupID nil: every active
// account) or a group's (its active members) to existing users, for the
// chosen fields; preview counts only. Applying is audited.
func (s *Store) ApplyExisting(ctx context.Context, actorID int64, groupID *int64, fields []string, preview bool) (ExistingResult, error) {
	var shape Profile
	var ids []int64
	var err error
	if groupID == nil {
		if shape, err = Server(ctx, s.DB); err != nil {
			return ExistingResult{}, err
		}
		ids, err = userIDs(ctx, s.DB, `SELECT id FROM users WHERE disabled_at IS NULL ORDER BY id`)
	} else {
		if err := groupExists(ctx, s.DB, *groupID); err != nil {
			return ExistingResult{}, err
		}
		if shape, err = Group(ctx, s.DB, *groupID); err != nil {
			return ExistingResult{}, err
		}
		ids, err = userIDs(ctx, s.DB, `SELECT user_id FROM group_members WHERE group_id = ? AND status = 'active' ORDER BY user_id`, *groupID)
	}
	if err != nil {
		return ExistingResult{}, err
	}
	out := ExistingResult{Applied: !preview}
	for _, id := range ids {
		f := fields
		if groupID != nil && id == actorID {
			// A group admin's own theme and language stay behind the keys
			// that gate changing them directly (#319): their group's
			// defaults are not a way around a denial.
			if f, err = ownFields(ctx, s.DB, actorID, fields); err != nil {
				return out, err
			}
			if len(f) == 0 {
				continue
			}
		}
		n, err := s.Apply(ctx, id, Options{Fields: f, Shape: &shape, Preview: preview})
		if err != nil {
			return out, err
		}
		if n > 0 {
			out.Users++
		}
	}
	if preview {
		return out, nil
	}
	// One row per field (the detail vocabulary has no lists): the field
	// and how many members the whole apply changed.
	if fields == nil {
		fields = Fields
	}
	for _, f := range fields {
		detail := map[string]any{"field": f, "count": out.Users}
		if groupID != nil {
			detail["groupId"] = *groupID
		}
		if err := auth.Audit(ctx, s.DB, auth.AuditEvent{Action: "defaults_applied", ActorID: actorID, Detail: detail}); err != nil {
			return out, err
		}
	}
	return out, nil
}

// fieldKeys are the fields whose direct change a permission key gates.
var fieldKeys = map[string]permissions.Key{
	"appearance":        permissions.ChangeTheme,
	"interfaceLanguage": permissions.ChangeLanguage,
}

// ownFields drops from fields (nil: all) those whose key userID is denied.
func ownFields(ctx context.Context, q dbx.Querier, userID int64, fields []string) ([]string, error) {
	if fields == nil {
		fields = Fields
	}
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if k, ok := fieldKeys[f]; ok {
			d, err := permissions.AllowedUser(ctx, q, userID, k)
			if err != nil {
				return nil, err
			}
			if !d.Allowed {
				continue
			}
		}
		out = append(out, f)
	}
	return out, nil
}

func userIDs(ctx context.Context, q dbx.Querier, query string, args ...any) ([]int64, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("defaults: list users: %w", err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// PendingDeck is a deck a default granted that the web client has not
// copied yet.
type PendingDeck struct {
	WorkspaceID int64  `json:"workspaceId"`
	Key         string `json:"key"`
	Deck        Deck   `json:"deck"`
}

// PendingDecks lists a user's pending deck grants, oldest first.
func PendingDecks(ctx context.Context, q dbx.Querier, userID int64) ([]PendingDeck, error) {
	rows, err := q.QueryContext(ctx, `SELECT workspace_id, value FROM default_marks
		WHERE user_id = ? AND pending = 1 AND workspace_id IS NOT NULL ORDER BY applied_at, target`, userID)
	if err != nil {
		return nil, fmt.Errorf("defaults: pending decks: %w", err)
	}
	defer rows.Close()
	out := []PendingDeck{}
	for rows.Next() {
		var p PendingDeck
		var value string
		if err := rows.Scan(&p.WorkspaceID, &value); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(value), &p.Deck) != nil {
			continue
		}
		p.Key = p.Deck.Key()
		out = append(out, p)
	}
	return out, rows.Err()
}

// ErrNoGrant: no pending deck of that workspace and key for the user.
var ErrNoGrant = errors.New("defaults: no such pending deck")

// DeckDone marks a pending deck grant as copied (or given up on).
func DeckDone(ctx context.Context, db *sql.DB, userID, workspaceID int64, key string) error {
	res, err := db.ExecContext(ctx, `UPDATE default_marks SET pending = 0 WHERE user_id = ? AND target = ? AND pending = 1`,
		userID, "ws:"+strconv.FormatInt(workspaceID, 10)+":deck:"+key)
	if err != nil {
		return fmt.Errorf("defaults: deck done: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoGrant
	}
	return nil
}
