package permissions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbx"
	"qinqin/internal/groups"
	"qinqin/internal/reqmemo"
)

var (
	// ErrUnknownKey: a name that is not a shipped key (reserved ones
	// included).
	ErrUnknownKey = errors.New("unknown permission key")
	// ErrInput: a value out of its set.
	ErrInput = errors.New("invalid permission value")
)

// Store changes the stored permissions of one database; every change is
// audited with who made it.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) now() string {
	f := s.Now
	if f == nil {
		f = time.Now
	}
	return f().UTC().Format(time.RFC3339)
}

// defaultsKey is Defaults' entry in a request's memo, per database.
type defaultsKey struct{ db *sql.DB }

// Defaults returns every key's server default. Read through the database
// handle (not a transaction), it is read once per request (reqmemo): a gated
// list asks it for every item (#586).
func Defaults(ctx context.Context, q dbx.Querier) (map[Key]bool, error) {
	db, ok := q.(*sql.DB)
	if !ok {
		return loadDefaults(ctx, q)
	}
	m, err := reqmemo.Get(ctx, defaultsKey{db}, func() (map[Key]bool, error) { return loadDefaults(ctx, db) })
	return maps.Clone(m), err
}

func loadDefaults(ctx context.Context, q dbx.Querier) (map[Key]bool, error) {
	out := make(map[Key]bool, len(keys))
	for _, k := range keys {
		out[k] = BuiltinDefault(k)
	}
	rows, err := q.QueryContext(ctx, `SELECT perm_key, allowed FROM permission_defaults`)
	if err != nil {
		return nil, fmt.Errorf("read permission defaults: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var allowed bool
		if err := rows.Scan(&k, &allowed); err != nil {
			return nil, err
		}
		if Known(k) {
			out[Key(k)] = allowed
		}
	}
	return out, rows.Err()
}

func checkKeys[V any](m map[Key]V) error {
	for k := range m {
		if !Known(string(k)) {
			return fmt.Errorf("%w: %q", ErrUnknownKey, k)
		}
	}
	return nil
}

// sortedKeys returns m's keys in display order (so audit rows are stable).
func sortedKeys[V any](m map[Key]V) []Key {
	var out []Key
	for _, k := range keys {
		if _, ok := m[k]; ok {
			out = append(out, k)
		}
	}
	return out
}

// SetDefaults changes server defaults (server admin), auditing each change.
func (s *Store) SetDefaults(ctx context.Context, actorID int64, change map[Key]bool) error {
	if err := checkKeys(change); err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin permission defaults: %w", err)
	}
	defer tx.Rollback()
	cur, err := loadDefaults(ctx, tx)
	if err != nil {
		return err
	}
	at := s.now()
	for _, k := range sortedKeys(change) {
		v := change[k]
		if cur[k] == v {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO permission_defaults (perm_key, allowed, updated_at) VALUES (?1, ?2, ?3)
			ON CONFLICT (perm_key) DO UPDATE SET allowed = ?2, updated_at = ?3`, string(k), v, at); err != nil {
			return fmt.Errorf("write permission default: %w", err)
		}
		if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "permission_default_changed", ActorID: actorID,
			Detail: map[string]any{"field": string(k), "enabled": v}}); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	reqmemo.Forget(ctx, defaultsKey{s.DB})
	return nil
}

// GroupSettings returns every key's setting in a group (inherit, not
// narrowed, where nothing is stored). It does not check that the group
// exists.
func GroupSettings(ctx context.Context, q dbx.Querier, groupID int64) (map[Key]GroupValue, error) {
	out := make(map[Key]GroupValue, len(keys))
	for _, k := range keys {
		out[k] = GroupValue{Value: ValueInherit}
	}
	rows, err := q.QueryContext(ctx, `SELECT perm_key, value, narrowed FROM group_permissions WHERE group_id = ?`, groupID)
	if err != nil {
		return nil, fmt.Errorf("read group permissions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var v sql.NullString
		var narrowed bool
		if err := rows.Scan(&k, &v, &narrowed); err != nil {
			return nil, err
		}
		if !Known(k) {
			continue
		}
		gv := GroupValue{Value: ValueInherit, Narrowed: narrowed}
		if v.Valid {
			gv.Value = v.String
		}
		out[Key(k)] = gv
	}
	return out, rows.Err()
}

func groupExists(ctx context.Context, tx *sql.Tx, id int64) error {
	var one int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return groups.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("read group: %w", err)
	}
	return nil
}

// write stores one group key, deleting the row when it holds nothing.
func write(ctx context.Context, tx *sql.Tx, groupID int64, k Key, gv GroupValue, at string) error {
	if gv.Effective() == ValueInherit && !gv.Narrowed {
		_, err := tx.ExecContext(ctx, `DELETE FROM group_permissions WHERE group_id = ? AND perm_key = ?`, groupID, string(k))
		return err
	}
	var v any
	if gv.Value == ValueAllow || gv.Value == ValueDeny {
		v = gv.Value
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO group_permissions (group_id, perm_key, value, narrowed, updated_at) VALUES (?1, ?2, ?3, ?4, ?5)
		ON CONFLICT (group_id, perm_key) DO UPDATE SET value = ?3, narrowed = ?4, updated_at = ?5`, groupID, string(k), v, gv.Narrowed, at)
	return err
}

// change applies edit to each listed key of a group in one transaction;
// edit returns the new setting and the audit event of a change (nil: no
// change).
func (s *Store) change(ctx context.Context, groupID int64, ks []Key, edit func(k Key, cur GroupValue) (GroupValue, *auth.AuditEvent)) error {
	return s.changeMany(ctx, groupID, ks, func(k Key, cur GroupValue) (GroupValue, []auth.AuditEvent) {
		next, ev := edit(k, cur)
		if ev == nil {
			return next, nil
		}
		return next, []auth.AuditEvent{*ev}
	})
}

// changeMany is change with any number of audit events per key (none: no
// change).
func (s *Store) changeMany(ctx context.Context, groupID int64, ks []Key, edit func(k Key, cur GroupValue) (GroupValue, []auth.AuditEvent)) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin group permissions: %w", err)
	}
	defer tx.Rollback()
	if err := groupExists(ctx, tx, groupID); err != nil {
		return err
	}
	cur, err := GroupSettings(ctx, tx, groupID)
	if err != nil {
		return err
	}
	at := s.now()
	for _, k := range ks {
		next, evs := edit(k, cur[k])
		if len(evs) == 0 {
			continue
		}
		if err := write(ctx, tx, groupID, k, next, at); err != nil {
			return fmt.Errorf("write group permission: %w", err)
		}
		for _, ev := range evs {
			ev.Detail["groupId"] = groupID
			ev.Detail["field"] = string(k)
			if err := auth.Audit(ctx, tx, ev); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// SetGroup applies a server admin's values and narrowing changes to a
// group in one transaction (the API's PUT /api/admin/groups/{id}/permissions).
func (s *Store) SetGroup(ctx context.Context, actorID, groupID int64, values map[Key]string, narrowed map[Key]bool) error {
	if err := checkKeys(values); err != nil {
		return err
	}
	if err := checkKeys(narrowed); err != nil {
		return err
	}
	for k, v := range values {
		if !ValidValue(v) {
			return fmt.Errorf("%w: %s must be inherit, allow or deny", ErrInput, k)
		}
	}
	union := map[Key]bool{}
	for k := range values {
		union[k] = true
	}
	for k := range narrowed {
		union[k] = true
	}
	return s.changeMany(ctx, groupID, sortedKeys(union), func(k Key, cur GroupValue) (GroupValue, []auth.AuditEvent) {
		var evs []auth.AuditEvent
		if v, ok := values[k]; ok && cur.Value != v {
			cur.Value = v
			evs = append(evs, auth.AuditEvent{Action: "group_permission_changed", ActorID: actorID, Detail: map[string]any{"to": v}})
		}
		if n, ok := narrowed[k]; ok && cur.Narrowed != n {
			cur.Narrowed = n
			evs = append(evs, auth.AuditEvent{Action: "group_permission_narrowed", ActorID: actorID, Detail: map[string]any{"enabled": n}})
		}
		return cur, evs
	})
}

// SetGroupValues sets the server admin's value of keys in a group
// (inherit, allow or deny); a group admin's narrowing stays.
func (s *Store) SetGroupValues(ctx context.Context, actorID, groupID int64, change map[Key]string) error {
	if err := checkKeys(change); err != nil {
		return err
	}
	for k, v := range change {
		if !ValidValue(v) {
			return fmt.Errorf("%w: %s must be inherit, allow or deny", ErrInput, k)
		}
	}
	return s.change(ctx, groupID, sortedKeys(change), func(k Key, cur GroupValue) (GroupValue, *auth.AuditEvent) {
		v := change[k]
		if cur.Value == v {
			return cur, nil
		}
		cur.Value = v
		return cur, &auth.AuditEvent{Action: "group_permission_changed", ActorID: actorID, Detail: map[string]any{"to": v}}
	})
}

// SetNarrowed sets or lifts group admins' narrowings of keys in a group.
// The API lets a group admin set both and a server admin lift.
func (s *Store) SetNarrowed(ctx context.Context, actorID, groupID int64, change map[Key]bool) error {
	if err := checkKeys(change); err != nil {
		return err
	}
	return s.change(ctx, groupID, sortedKeys(change), func(k Key, cur GroupValue) (GroupValue, *auth.AuditEvent) {
		n := change[k]
		if cur.Narrowed == n {
			return cur, nil
		}
		cur.Narrowed = n
		return cur, &auth.AuditEvent{Action: "group_permission_narrowed", ActorID: actorID, Detail: map[string]any{"enabled": n}}
	})
}

// For returns the user's decision for every key: their active groups (in
// join order, groups.ActiveMemberships), each group's settings and the
// server defaults.
func For(ctx context.Context, q dbx.Querier, userID int64, serverAdmin bool) (map[Key]Decision, error) {
	defs, err := Defaults(ctx, q)
	if err != nil {
		return nil, err
	}
	perKey := make(map[Key][]GroupValue, len(keys))
	if !serverAdmin {
		ms, err := groups.ActiveMemberships(ctx, q, userID)
		if err != nil {
			return nil, err
		}
		if len(ms) > 0 {
			ids := make([]any, len(ms))
			for i, m := range ms {
				ids[i] = m.GroupID
			}
			rows, err := q.QueryContext(ctx, `SELECT perm_key, value, narrowed FROM group_permissions WHERE group_id IN (`+
				strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")+`)`, ids...)
			if err != nil {
				return nil, fmt.Errorf("read the user's group permissions: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				var k string
				var v sql.NullString
				var narrowed bool
				if err := rows.Scan(&k, &v, &narrowed); err != nil {
					return nil, err
				}
				if Known(k) {
					perKey[Key(k)] = append(perKey[Key(k)], GroupValue{Value: v.String, Narrowed: narrowed})
				}
			}
			if err := rows.Err(); err != nil {
				return nil, err
			}
		}
	}
	out := make(map[Key]Decision, len(keys))
	for _, k := range keys {
		out[k] = Resolve(serverAdmin, defs[k], perKey[k])
	}
	return out, nil
}

// Allowed is For for one key: the check every gated route makes.
func Allowed(ctx context.Context, q dbx.Querier, userID int64, serverAdmin bool, k Key) (Decision, error) {
	if !Known(string(k)) {
		return Decision{}, fmt.Errorf("%w: %q", ErrUnknownKey, k)
	}
	all, err := For(ctx, q, userID, serverAdmin)
	if err != nil {
		return Decision{}, err
	}
	return all[k], nil
}

// AllowedUser is Allowed for a user known by id only (a call chain such as
// an AI call): it reads whether the user is a server admin.
func AllowedUser(ctx context.Context, q dbx.Querier, userID int64, k Key) (Decision, error) {
	var admin bool
	if err := q.QueryRowContext(ctx, `SELECT admin FROM users WHERE id = ?`, userID).Scan(&admin); err != nil {
		return Decision{}, fmt.Errorf("read user: %w", err)
	}
	return Allowed(ctx, q, userID, admin, k)
}
