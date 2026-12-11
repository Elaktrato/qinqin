package corrections

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbx"
	"qinqin/internal/dict"
	"qinqin/internal/groups"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/safety"
)

// KindCorrection is the reportable content kind of an applied correction (#329).
const KindCorrection = "correction"

func init() {
	safety.RegisterKind(safety.ContentKind{Name: KindCorrection, Lookup: Lookup})
}

// The statuses of a correction.
const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
	StatusReverted = "reverted"
)

// The decisions a reviewer takes.
const (
	ActionApprove = "approve"
	ActionReject  = "reject"
	ActionRevert  = "revert"
)

// Store reads and changes the corrections of one database. Entries are
// read through the request context's #318 viewer.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) stamp() string {
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	return now().UTC().Format(time.RFC3339)
}

// Input is what an author suggests.
type Input struct {
	Kind    string
	GroupID *int64 // nil: the whole server
	Patch   Patch
	Reason  string
	Source  string
}

// Decision is a reviewer's decision. Patch (approve only) replaces the
// suggested value; Allow, when set, is asked about the author (#329's
// block check): false answers ErrNotFound.
type Decision struct {
	Action string                  `json:"action"`
	Patch  *Patch                  `json:"patch"`
	Note   string                  `json:"note"`
	Allow  func(author int64) bool `json:"-"`
}

// EntryRef names the corrected entry.
type EntryRef struct {
	ID       int64  `json:"id"`
	Language string `json:"language"`
	Written  string `json:"written"`
}

// GroupRef is the group of a group correction.
type GroupRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Person is a suggestion's author as reviewers see them.
type Person struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
}

// Item is a correction as its author or a reviewer sees it. Before is the
// value it changes (a waiting one: the pack's current value; a decided one:
// the value it was approved over); Now, on an approved correction a pack
// update changed (Conflict), is the pack's current value.
type Item struct {
	ID        int64     `json:"id"`
	Entry     EntryRef  `json:"entry"`
	Kind      string    `json:"kind"`
	Group     *GroupRef `json:"group"`
	Before    Base      `json:"before"`
	After     Patch     `json:"after"`
	Now       *Base     `json:"now,omitempty"`
	Conflict  bool      `json:"conflict"`
	Reason    string    `json:"reason"`
	Source    string    `json:"source"`
	License   string    `json:"license"`
	Status    string    `json:"status"`
	Note      string    `json:"note"`
	Author    *Person   `json:"author,omitempty"`
	CreatedAt string    `json:"createdAt"`
	DecidedAt *string   `json:"decidedAt"`

	author int64
	base   Base
}

// AuthorID is the item's author, 0 when their account is gone (never sent).
func (it Item) AuthorID() int64 { return it.author }

// licenseFor is the licence of a correction of entry e (docs/contracts/corrections/README.md).
func licenseFor(ctx context.Context, db *sql.DB, e *lexicon.Entry, kind string, p Patch) (string, error) {
	var ids []int64
	if senseKind(kind) {
		ids = []int64{p.Sense.DictionaryID}
	} else {
		for _, sn := range e.Senses {
			ids = append(ids, sn.DictionaryID)
		}
	}
	credits, err := dict.Credits(ctx, db, ids)
	if err != nil {
		return "", err
	}
	for _, id := range ids {
		if shareAlike(credits[id].License) {
			return credits[id].License, nil
		}
	}
	return ProjectLicense, nil
}

// checkDictionary refuses a sense correction of a dictionary outside the
// scope: a server correction corrects server dictionaries, a group one a
// server dictionary or the group's own; a personal dictionary never.
func checkDictionary(ctx context.Context, q dbx.Querier, group *int64, p Patch) error {
	if p.Sense == nil {
		return nil
	}
	var scope string
	var owner sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT scope, owner_group_id FROM dictionaries WHERE id = ? AND deleted_at IS NULL`, p.Sense.DictionaryID).Scan(&scope, &owner)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: no such dictionary", ErrInput)
	}
	if err != nil {
		return fmt.Errorf("read dictionary: %w", err)
	}
	switch {
	case scope == pack.ScopeServer:
		return nil
	case scope == pack.ScopeGroup && group != nil && owner.Valid && owner.Int64 == *group:
		return nil
	}
	return fmt.Errorf("%w: this dictionary cannot be corrected in this scope", ErrInput)
}

// Suggest stores user's suggestion for entry e (loaded with the user's
// viewer, so only dictionaries they see can be corrected).
func (s *Store) Suggest(ctx context.Context, user int64, e *lexicon.Entry, in Input) (Item, error) {
	p, err := ValidPatch(in.Kind, in.Patch)
	if err != nil {
		return Item{}, err
	}
	reason, err := CleanReason(in.Reason)
	if err != nil {
		return Item{}, err
	}
	source, err := CleanSource(in.Source)
	if err != nil {
		return Item{}, err
	}
	if in.GroupID != nil {
		st, err := groups.StandingOf(ctx, s.DB, *in.GroupID, user)
		if err != nil {
			return Item{}, err
		}
		if !st.Active() {
			return Item{}, ErrNotFound
		}
	}
	if err := checkDictionary(ctx, s.DB, in.GroupID, p); err != nil {
		return Item{}, err
	}
	base, ok := BaseOf(*e, in.Kind, p)
	if !ok {
		return Item{}, fmt.Errorf("%w: the entry has no such sense", ErrInput)
	}
	var waiting int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM dictionary_corrections WHERE user_id = ? AND status = 'pending'`, user).Scan(&waiting); err != nil {
		return Item{}, fmt.Errorf("count waiting: %w", err)
	}
	if waiting >= MaxWaiting {
		return Item{}, fmt.Errorf("%w: at most %d suggestions can wait for review", ErrInput, MaxWaiting)
	}
	license, err := licenseFor(ctx, s.DB, e, in.Kind, p)
	if err != nil {
		return Item{}, err
	}
	patch, _ := json.Marshal(p)
	baseJSON, _ := json.Marshal(base)
	var dictID any
	if p.Sense != nil {
		dictID = p.Sense.DictionaryID
	}
	var id int64
	if err := s.DB.QueryRowContext(ctx, `INSERT INTO dictionary_corrections
		(entry_id, group_id, user_id, kind, dictionary_id, patch, base, reason, source, license, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		e.ID, in.GroupID, user, in.Kind, dictID, string(patch), string(baseJSON), reason, source, license, s.stamp()).Scan(&id); err != nil {
		return Item{}, fmt.Errorf("insert correction: %w", err)
	}
	items, err := s.items(ctx, `c.id = ?`, []any{id}, false)
	if err != nil || len(items) == 0 {
		return Item{}, fmt.Errorf("read correction %d: %w", id, err)
	}
	return items[0], nil
}

const itemColumns = `c.id, c.entry_id, c.kind, c.group_id, g.name, c.patch, c.base, c.reason, c.source, c.license, c.status,
	c.review_note, c.user_id, u.username, c.created_at, c.decided_at
	FROM dictionary_corrections c LEFT JOIN user_groups g ON g.id = c.group_id LEFT JOIN users u ON u.id = c.user_id`

// items reads the corrections matching where, newest first, and fills the
// entries (through ctx's viewer), the diff and, for approved ones, the
// conflict flag; withAuthor names the author.
func (s *Store) items(ctx context.Context, where string, args []any, withAuthor bool) ([]Item, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+itemColumns+` WHERE `+where+` ORDER BY c.id DESC LIMIT `+fmt.Sprint(MaxList), args...)
	if err != nil {
		return nil, fmt.Errorf("list corrections: %w", err)
	}
	defer rows.Close()
	out := []Item{}
	var ids []int64
	for rows.Next() {
		var it Item
		var group sql.NullInt64
		var groupName, username, decided sql.NullString
		var author sql.NullInt64
		var patch, base string
		if err := rows.Scan(&it.ID, &it.Entry.ID, &it.Kind, &group, &groupName, &patch, &base, &it.Reason, &it.Source, &it.License,
			&it.Status, &it.Note, &author, &username, &it.CreatedAt, &decided); err != nil {
			return nil, fmt.Errorf("scan correction: %w", err)
		}
		if group.Valid {
			it.Group = &GroupRef{ID: group.Int64, Name: groupName.String}
		}
		if err := json.Unmarshal([]byte(patch), &it.After); err != nil {
			return nil, fmt.Errorf("patch of correction %d: %w", it.ID, err)
		}
		if err := json.Unmarshal([]byte(base), &it.base); err != nil {
			return nil, fmt.Errorf("base of correction %d: %w", it.ID, err)
		}
		if author.Valid {
			it.author = author.Int64
			if withAuthor {
				it.Author = &Person{UserID: author.Int64, Username: username.String}
			}
		}
		if decided.Valid {
			d := decided.String
			it.DecidedAt = &d
		}
		out = append(out, it)
		ids = append(ids, it.Entry.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	es, err := lexicon.Store{DB: s.DB}.GetMany(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := map[int64]lexicon.Entry{}
	for _, e := range es {
		byID[e.ID] = e
	}
	for i := range out {
		it := &out[i]
		it.Before = it.base
		e, ok := byID[it.Entry.ID]
		if !ok {
			continue
		}
		it.Entry.Language, it.Entry.Written = e.Language, e.Headword()
		now, has := BaseOf(e, it.Kind, it.After)
		switch it.Status {
		case StatusPending:
			if has {
				it.Before = now
			}
		case StatusApproved:
			if !Current(e, it.correction()) {
				it.Conflict = true
				if has {
					it.Now = &now
				} else {
					it.Now = &Base{}
				}
			}
		}
	}
	return out, nil
}

func (it Item) correction() Correction {
	c := Correction{ID: it.ID, EntryID: it.Entry.ID, Kind: it.Kind, Patch: it.After, Base: it.base}
	if it.Group != nil {
		g := it.Group.ID
		c.GroupID, c.GroupName = &g, it.Group.Name
	}
	return c
}

// scopeWhere is the SQL condition of a scope: the server's (group nil) or a group's.
func scopeWhere(group *int64) (string, []any) {
	if group == nil {
		return `c.group_id IS NULL`, nil
	}
	return `c.group_id = ?`, []any{*group}
}

// Mine lists user's own suggestions, newest first (the reviewer is never named).
func (s *Store) Mine(ctx context.Context, user int64) ([]Item, error) {
	return s.items(ctx, `c.user_id = ?`, []any{user}, false)
}

// Queue lists a scope's corrections of a status filter: "pending",
// "approved" (with the conflict flag) or "closed" (rejected and reverted);
// keep, when set, leaves out the authors it refuses (blocks).
func (s *Store) Queue(ctx context.Context, group *int64, status string, keep func(int64) bool) ([]Item, error) {
	where, args := scopeWhere(group)
	switch status {
	case "", StatusPending:
		where += ` AND c.status = 'pending'`
	case StatusApproved:
		where += ` AND c.status = 'approved'`
	case "closed":
		where += ` AND c.status IN ('rejected', 'reverted')`
	default:
		return nil, fmt.Errorf("%w: status must be pending, approved or closed", ErrInput)
	}
	all, err := s.items(ctx, where, args, true)
	if err != nil || keep == nil {
		return all, err
	}
	out := []Item{}
	for _, it := range all {
		if it.author == 0 || keep(it.author) {
			out = append(out, it)
		}
	}
	return out, nil
}

// Withdraw deletes user's own waiting suggestion id.
func (s *Store) Withdraw(ctx context.Context, user, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM dictionary_corrections WHERE id = ? AND user_id = ? AND status = 'pending'`, id, user)
	if err != nil {
		return fmt.Errorf("withdraw correction: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := safety.ForgetContent(ctx, tx, KindCorrection, id); err != nil {
		return err
	}
	return tx.Commit()
}

// Decide applies a reviewer's decision to correction id of the scope (group
// nil: the server's): approve a waiting one (optionally edited) or an
// approved one again (re-basing it on the pack's current value), reject a
// waiting one, revert an approved one. The decision is audited.
func (s *Store) Decide(ctx context.Context, reviewer int64, group *int64, id int64, d Decision) (Item, error) {
	where, args := scopeWhere(group)
	items, err := s.items(ctx, `c.id = ? AND `+where, append([]any{id}, args...), false)
	if err != nil {
		return Item{}, err
	}
	if len(items) == 0 {
		return Item{}, ErrNotFound
	}
	it := items[0]
	if d.Allow != nil && d.Action != ActionRevert && it.author != 0 && !d.Allow(it.author) {
		return Item{}, ErrNotFound
	}
	note, err := CleanNote(d.Note)
	if err != nil {
		return Item{}, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Item{}, err
	}
	defer tx.Rollback()
	var action string
	switch d.Action {
	case ActionApprove:
		if it.Status != StatusPending && it.Status != StatusApproved {
			return Item{}, ErrState
		}
		p := it.After
		if d.Patch != nil {
			if p, err = ValidPatch(it.Kind, *d.Patch); err != nil {
				return Item{}, err
			}
		}
		if err := checkDictionary(ctx, tx, group, p); err != nil {
			return Item{}, err
		}
		e, err := lexicon.Store{DB: s.DB}.Get(ctx, it.Entry.ID)
		if errors.Is(err, lexicon.ErrNotFound) {
			return Item{}, fmt.Errorf("%w: the entry is gone", ErrInput)
		}
		if err != nil {
			return Item{}, err
		}
		base, ok := BaseOf(*e, it.Kind, p)
		if !ok {
			return Item{}, fmt.Errorf("%w: the entry has no such sense", ErrInput)
		}
		license, err := licenseFor(ctx, s.DB, e, it.Kind, p)
		if err != nil {
			return Item{}, err
		}
		patch, _ := json.Marshal(p)
		baseJSON, _ := json.Marshal(base)
		var dictID any
		if p.Sense != nil {
			dictID = p.Sense.DictionaryID
		}
		if _, err := tx.ExecContext(ctx, `UPDATE dictionary_corrections SET status = 'approved', patch = ?, base = ?, dictionary_id = ?,
			license = ?, review_note = ?, updated_by = ?, decided_at = ? WHERE id = ?`,
			string(patch), string(baseJSON), dictID, license, note, reviewer, s.stamp(), id); err != nil {
			return Item{}, fmt.Errorf("approve correction: %w", err)
		}
		action = "correction_approved"
	case ActionReject:
		if it.Status != StatusPending {
			return Item{}, ErrState
		}
		if _, err := tx.ExecContext(ctx, `UPDATE dictionary_corrections SET status = 'rejected', review_note = ?, updated_by = ?, decided_at = ? WHERE id = ?`,
			note, reviewer, s.stamp(), id); err != nil {
			return Item{}, fmt.Errorf("reject correction: %w", err)
		}
		action = "correction_rejected"
	case ActionRevert:
		if it.Status != StatusApproved {
			return Item{}, ErrState
		}
		if _, err := tx.ExecContext(ctx, `UPDATE dictionary_corrections SET status = 'reverted', review_note = ?, updated_by = ?, decided_at = ? WHERE id = ?`,
			note, reviewer, s.stamp(), id); err != nil {
			return Item{}, fmt.Errorf("revert correction: %w", err)
		}
		action = "correction_reverted"
	default:
		return Item{}, fmt.Errorf("%w: action must be approve, reject or revert", ErrInput)
	}
	detail := map[string]any{"correctionId": id, "kind": it.Kind}
	if group != nil {
		detail["groupId"] = *group
	}
	var target *int64
	if it.author != 0 {
		a := it.author
		target = &a
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: action, ActorID: reviewer, TargetID: target, Detail: detail}); err != nil {
		return Item{}, err
	}
	if err := tx.Commit(); err != nil {
		return Item{}, fmt.Errorf("commit decision: %w", err)
	}
	items, err = s.items(ctx, `c.id = ?`, []any{id}, false)
	if err != nil || len(items) == 0 {
		return Item{}, fmt.Errorf("read correction %d: %w", id, err)
	}
	return items[0], nil
}

func marks(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// Approved loads the approved, not hidden corrections of the entries that a
// viewer in the given groups sees (the server's and those groups'), keyed
// by entry id, for Apply.
func (s *Store) Approved(ctx context.Context, entryIDs, groupIDs []int64) (map[int64][]Correction, error) {
	out := map[int64][]Correction{}
	if len(entryIDs) == 0 {
		return out, nil
	}
	args := []any{}
	for _, id := range entryIDs {
		args = append(args, id)
	}
	list, err := s.approved(ctx, `c.entry_id IN (`+marks(len(entryIDs))+`)`, args, groupIDs)
	for _, c := range list {
		out[c.EntryID] = append(out[c.EntryID], c)
	}
	return out, err
}

// ApprovedForLanguage loads the approved, not hidden corrections of the live
// entries of a language that a viewer in the given groups sees (the
// offline overlay, #455), by entry id and then layer order.
func (s *Store) ApprovedForLanguage(ctx context.Context, language string, groupIDs []int64) ([]Correction, error) {
	list, err := s.approved(ctx, `c.entry_id IN (SELECT id FROM entries WHERE language = ? AND deleted_at IS NULL)`, []any{language}, groupIDs)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(list, func(a, b Correction) int { return cmp.Compare(a.EntryID, b.EntryID) })
	return list, nil
}

// approved loads the approved, not hidden corrections matching where (its
// args first) in the scope of a viewer in groupIDs.
func (s *Store) approved(ctx context.Context, where string, args []any, groupIDs []int64) ([]Correction, error) {
	scope := `c.group_id IS NULL`
	if len(groupIDs) > 0 {
		scope = `(c.group_id IS NULL OR c.group_id IN (` + marks(len(groupIDs)) + `))`
		for _, g := range groupIDs {
			args = append(args, g)
		}
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT c.id, c.entry_id, c.kind, c.group_id, COALESCE(g.name, ''), c.patch, c.base, COALESCE(c.decided_at, '')
		FROM dictionary_corrections c LEFT JOIN user_groups g ON g.id = c.group_id
		WHERE c.status = 'approved' AND `+where+` AND `+scope+`
		AND `+safety.NotHiddenSQL(KindCorrection, "c.id")+` ORDER BY c.entry_id, c.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("load corrections: %w", err)
	}
	defer rows.Close()
	var out []Correction
	for rows.Next() {
		var c Correction
		var group sql.NullInt64
		var patch, base string
		if err := rows.Scan(&c.ID, &c.EntryID, &c.Kind, &group, &c.GroupName, &patch, &base, &c.DecidedAt); err != nil {
			return nil, fmt.Errorf("scan correction: %w", err)
		}
		if group.Valid {
			g := group.Int64
			c.GroupID = &g
		}
		if err := json.Unmarshal([]byte(patch), &c.Patch); err != nil {
			return nil, fmt.Errorf("patch of correction %d: %w", c.ID, err)
		}
		if err := json.Unmarshal([]byte(base), &c.Base); err != nil {
			return nil, fmt.Errorf("base of correction %d: %w", c.ID, err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ExportEntry names the corrected entry in an export.
type ExportEntry struct {
	ID       int64  `json:"id"`
	Language string `json:"language"`
	Key      string `json:"key"`
	Written  string `json:"written"`
}

// ExportDictionary names the corrected dictionary of a sense correction.
type ExportDictionary struct {
	PackID string `json:"packId"`
	Name   string `json:"name"`
}

// ExportItem is one approved correction in an export: no person is named.
type ExportItem struct {
	ID         int64             `json:"id"`
	Entry      ExportEntry       `json:"entry"`
	Kind       string            `json:"kind"`
	Dictionary *ExportDictionary `json:"dictionary"`
	Before     Base              `json:"before"`
	After      Patch             `json:"after"`
	Reason     string            `json:"reason"`
	Source     string            `json:"source"`
	License    string            `json:"license"`
	ApprovedAt string            `json:"approvedAt"`
}

// Export lists a scope's approved corrections, oldest first.
func (s *Store) Export(ctx context.Context, group *int64) ([]ExportItem, error) {
	where, args := scopeWhere(group)
	rows, err := s.DB.QueryContext(ctx, `SELECT c.id, c.entry_id, c.kind, d.pack_id, d.name, c.base, c.patch, c.reason, c.source, c.license, COALESCE(c.decided_at, '')
		FROM dictionary_corrections c LEFT JOIN dictionaries d ON d.id = c.dictionary_id
		WHERE c.status = 'approved' AND `+where+` ORDER BY c.decided_at, c.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("export corrections: %w", err)
	}
	defer rows.Close()
	out := []ExportItem{}
	var ids []int64
	for rows.Next() {
		var it ExportItem
		var packID, name sql.NullString
		var base, patch string
		if err := rows.Scan(&it.ID, &it.Entry.ID, &it.Kind, &packID, &name, &base, &patch, &it.Reason, &it.Source, &it.License, &it.ApprovedAt); err != nil {
			return nil, fmt.Errorf("scan export: %w", err)
		}
		if packID.Valid {
			it.Dictionary = &ExportDictionary{PackID: packID.String, Name: name.String}
		}
		if err := json.Unmarshal([]byte(base), &it.Before); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(patch), &it.After); err != nil {
			return nil, err
		}
		out = append(out, it)
		ids = append(ids, it.Entry.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	es, err := lexicon.Store{DB: s.DB}.GetMany(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := map[int64]lexicon.Entry{}
	for _, e := range es {
		byID[e.ID] = e
	}
	for i := range out {
		if e, ok := byID[out[i].Entry.ID]; ok {
			out[i].Entry.Language, out[i].Entry.Key, out[i].Entry.Written = e.Language, e.Key, e.Headword()
		}
	}
	return out, nil
}

// Lookup is the content kind's description of correction id for viewer
// (#329): an approved correction the viewer's layer holds (the server's, or
// a group's the viewer is an active member of); the subject is its author,
// the group's admins moderate a group correction. A correction whose author
// is gone is not reportable.
func Lookup(ctx context.Context, q dbx.Querier, viewer, id int64) (safety.Content, error) {
	var owner, group sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT c.user_id, c.group_id FROM dictionary_corrections c WHERE c.id = ?2 AND c.status = 'approved'
		AND (c.group_id IS NULL OR EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = c.group_id AND m.user_id = ?1 AND m.status = 'active'))`,
		viewer, id).Scan(&owner, &group)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !owner.Valid) {
		return safety.Content{}, safety.ErrNotFound
	}
	if err != nil {
		return safety.Content{}, err
	}
	c := safety.Content{Owner: owner.Int64, Visible: true}
	if group.Valid {
		g := group.Int64
		c.GroupID = &g
	}
	return c, nil
}
