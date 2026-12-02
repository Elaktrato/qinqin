// Package journalshare is sharing journal entries with other people of the
// server (#59, docs/contracts/journal-sharing/): a share of one entry with
// chosen people and groups, comments with one level of replies, peer
// corrections in the review's annotation shape that the entry's author
// accepts or dismisses, and the notices that tell people about them.
//
// The store keeps the data and the access rule (who a share reaches); who
// may reach whom (#329's safety.CanInteract, #319's shareJournal key, the
// owner's friends) is the API's decision, made before each call.
package journalshare

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/journal"
	"qinqin/internal/safety"
)

var (
	// ErrNotFound: no such entry, share, comment or group of the caller, or
	// one they may not see (the API answers 404 for all).
	ErrNotFound = errors.New("journalshare: not found")
	// ErrInput: a value out of its range; the message names it.
	ErrInput = errors.New("journalshare: invalid input")
	// ErrChanged: the entry's text changed since the client read it.
	ErrChanged = errors.New("journalshare: the entry changed")
)

// Limits (docs/contracts/journal-sharing/limits.json).
const (
	MaxPeople        = 50
	MaxGroups        = 20
	MaxCommentRunes  = 2000
	MaxFieldRunes    = 1000
	MaxComments      = 500
	ContextRunes     = 8
	contentKindShare = "journalShare"
	contentKindNote  = "journalComment"
)

// Content kinds of #329's report registry.
const (
	KindShare   = contentKindShare
	KindComment = contentKindNote
)

// Statuses of a peer correction.
const (
	StatusOpen      = "open"
	StatusAccepted  = "accepted"
	StatusDismissed = "dismissed"
)

// Notice kinds.
const (
	NoticeShared     = "shared"
	NoticeComment    = "comment"
	NoticeCorrection = "correction"
	NoticeReply      = "reply"
	NoticeAccepted   = "accepted"
	NoticeDismissed  = "dismissed"
)

// Store reads and changes the sharing data of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) stamp() string {
	f := s.Now
	if f == nil {
		f = time.Now
	}
	return f().UTC().Format(time.RFC3339)
}

// Person is someone as a share shows them.
type Person struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
}

// Group is a group a share reaches.
type Group struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Share is one shared entry with its audience.
type Share struct {
	ID          int64    `json:"id"`
	OwnerID     int64    `json:"-"`
	WorkspaceID int64    `json:"-"`
	EntryID     string   `json:"entryId"`
	CreatedAt   string   `json:"createdAt"`
	People      []Person `json:"people"`
	Groups      []Group  `json:"groups"`
}

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func scanIDs(rows *sql.Rows, err error) ([]int64, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// audienceOf is everyone a share reaches now, without its owner, sorted.
func audienceOf(ctx context.Context, q queryer, shareID int64) ([]int64, error) {
	return scanIDs(q.QueryContext(ctx, `
		SELECT target_id FROM journal_share_targets t JOIN journal_shares s ON s.id = t.share_id
			WHERE t.share_id = ?1 AND t.target_id IS NOT NULL AND t.target_id <> s.user_id
		UNION
		SELECT m.user_id FROM journal_share_targets t JOIN journal_shares s ON s.id = t.share_id
			JOIN group_members m ON m.group_id = t.group_id AND m.status = 'active'
			WHERE t.share_id = ?1 AND m.user_id <> s.user_id
		ORDER BY 1`, shareID))
}

// Audience is everyone a share reaches now, without its owner.
func (s *Store) Audience(ctx context.Context, shareID int64) ([]int64, error) {
	return audienceOf(ctx, s.DB, shareID)
}

func (s *Store) load(ctx context.Context, q queryer, where string, args ...any) (*Share, error) {
	var sh Share
	err := q.QueryRowContext(ctx, `SELECT id, user_id, workspace_id, entry_id, created_at FROM journal_shares WHERE `+where, args...).
		Scan(&sh.ID, &sh.OwnerID, &sh.WorkspaceID, &sh.EntryID, &sh.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("journalshare: read share: %w", err)
	}
	sh.People, sh.Groups = []Person{}, []Group{}
	rows, err := q.QueryContext(ctx, `SELECT u.id, u.username FROM journal_share_targets t JOIN users u ON u.id = t.target_id
		WHERE t.share_id = ? ORDER BY u.username COLLATE NOCASE, u.id`, sh.ID)
	if err != nil {
		return nil, fmt.Errorf("journalshare: read people: %w", err)
	}
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.UserID, &p.Username); err != nil {
			rows.Close()
			return nil, err
		}
		sh.People = append(sh.People, p)
	}
	rows.Close()
	rows, err = q.QueryContext(ctx, `SELECT g.id, g.name FROM journal_share_targets t JOIN user_groups g ON g.id = t.group_id
		WHERE t.share_id = ? ORDER BY g.name COLLATE NOCASE, g.id`, sh.ID)
	if err != nil {
		return nil, fmt.Errorf("journalshare: read groups: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		sh.Groups = append(sh.Groups, g)
	}
	return &sh, rows.Err()
}

// ShareOf is the owner's share of an entry, or nil.
func (s *Store) ShareOf(ctx context.Context, owner, workspaceID int64, entryID string) (*Share, error) {
	return s.load(ctx, s.DB, `user_id = ? AND workspace_id = ? AND entry_id = ?`, owner, workspaceID, entryID)
}

// Get is a share by id (no access check), or ErrNotFound.
func (s *Store) Get(ctx context.Context, id int64) (Share, error) {
	sh, err := s.load(ctx, s.DB, `id = ?`, id)
	if err != nil {
		return Share{}, err
	}
	if sh == nil {
		return Share{}, ErrNotFound
	}
	return *sh, nil
}

func dedupe(ids []int64) []int64 {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}

// SetShare shares the owner's entry with exactly these people and groups
// (replacing the audience) and answers the share and the people it reaches
// now that it did not reach before (sorted, never the owner). Empty lists
// end the share (nil). The entry must be the owner's (ErrNotFound) and
// every group one of the owner's active groups (ErrNotFound); whether each
// person may be reached is the caller's decision.
func (s *Store) SetShare(ctx context.Context, owner, workspaceID int64, entryID string, people, groups []int64) (*Share, []int64, error) {
	people, groups = dedupe(people), dedupe(groups)
	switch {
	case len(people) > MaxPeople:
		return nil, nil, fmt.Errorf("%w: at most %d people", ErrInput, MaxPeople)
	case len(groups) > MaxGroups:
		return nil, nil, fmt.Errorf("%w: at most %d groups", ErrInput, MaxGroups)
	case slices.Contains(people, owner):
		return nil, nil, fmt.Errorf("%w: people must not name yourself", ErrInput)
	}
	if _, err := journal.GetEntry(ctx, s.DB, owner, workspaceID, entryID); errors.Is(err, journal.ErrNotFound) {
		return nil, nil, ErrNotFound
	} else if err != nil {
		return nil, nil, err
	}
	if len(people) == 0 && len(groups) == 0 {
		err := s.Unshare(ctx, owner, workspaceID, entryID)
		if errors.Is(err, ErrNotFound) {
			err = nil
		}
		return nil, nil, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()
	for _, g := range groups {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'active'`, g, owner).Scan(&n); err != nil {
			return nil, nil, err
		}
		if n == 0 {
			return nil, nil, ErrNotFound
		}
	}
	for _, p := range people {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ?`, p).Scan(&n); err != nil {
			return nil, nil, err
		}
		if n == 0 {
			return nil, nil, ErrNotFound
		}
	}
	now := s.stamp()
	if _, err := tx.ExecContext(ctx, `INSERT INTO journal_shares (user_id, workspace_id, entry_id, created_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, workspace_id, entry_id) DO NOTHING`, owner, workspaceID, entryID, now); err != nil {
		return nil, nil, fmt.Errorf("journalshare: create: %w", err)
	}
	var id int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM journal_shares WHERE user_id = ? AND workspace_id = ? AND entry_id = ?`, owner, workspaceID, entryID).Scan(&id); err != nil {
		return nil, nil, err
	}
	before, err := audienceOf(ctx, tx, id)
	if err != nil {
		return nil, nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM journal_share_targets WHERE share_id = ?`, id); err != nil {
		return nil, nil, err
	}
	for _, p := range people {
		if _, err := tx.ExecContext(ctx, `INSERT INTO journal_share_targets (share_id, user_id, target_id, created_at) VALUES (?, ?, ?, ?)`, id, owner, p, now); err != nil {
			return nil, nil, err
		}
	}
	for _, g := range groups {
		if _, err := tx.ExecContext(ctx, `INSERT INTO journal_share_targets (share_id, user_id, group_id, created_at) VALUES (?, ?, ?, ?)`, id, owner, g, now); err != nil {
			return nil, nil, err
		}
	}
	after, err := audienceOf(ctx, tx, id)
	if err != nil {
		return nil, nil, err
	}
	added := []int64{}
	for _, u := range after {
		if !slices.Contains(before, u) {
			added = append(added, u)
		}
	}
	sh, err := s.load(ctx, tx, `id = ?`, id)
	if err != nil {
		return nil, nil, err
	}
	return sh, added, tx.Commit()
}

// deleteShares removes the shares a WHERE clause on journal_shares (alias
// s) selects, with everything about them, and forgets their reports.
func deleteShares(ctx context.Context, q queryer, where string, args ...any) error {
	ids, err := scanIDs(q.QueryContext(ctx, `SELECT s.id FROM journal_shares s WHERE `+where, args...))
	if err != nil {
		return err
	}
	for _, id := range ids {
		comments, err := scanIDs(q.QueryContext(ctx, `SELECT id FROM journal_share_comments WHERE share_id = ?`, id))
		if err != nil {
			return err
		}
		for _, c := range comments {
			if err := safety.ForgetContent(ctx, q, KindComment, c); err != nil {
				return err
			}
		}
		if err := safety.ForgetContent(ctx, q, KindShare, id); err != nil {
			return err
		}
		for _, stmt := range []string{
			`DELETE FROM journal_share_notices WHERE share_id = ?`,
			`DELETE FROM journal_share_comments WHERE share_id = ? AND reply_to IS NOT NULL`,
			`DELETE FROM journal_share_comments WHERE share_id = ?`,
			`DELETE FROM journal_share_targets WHERE share_id = ?`,
			`DELETE FROM journal_shares WHERE id = ?`,
		} {
			if _, err := q.ExecContext(ctx, stmt, id); err != nil {
				return fmt.Errorf("journalshare: delete share: %w", err)
			}
		}
	}
	return nil
}

// DeleteWorkspaceTx ends the user's shares of entries in workspace id, in
// the workspace delete's transaction (#59).
func DeleteWorkspaceTx(ctx context.Context, tx *sql.Tx, userID, id int64) error {
	return deleteShares(ctx, tx, `s.user_id = ? AND s.workspace_id = ?`, userID, id)
}

// Unshare ends the owner's share of an entry with its comments, corrections
// and notices; ErrNotFound when the entry is not shared.
func (s *Store) Unshare(ctx context.Context, owner, workspaceID int64, entryID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM journal_shares WHERE user_id = ? AND workspace_id = ? AND entry_id = ?`, owner, workspaceID, entryID).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	if err := deleteShares(ctx, tx, `s.user_id = ? AND s.workspace_id = ? AND s.entry_id = ?`, owner, workspaceID, entryID); err != nil {
		return err
	}
	return tx.Commit()
}

// Prune ends every share whose entry (or workspace) is gone.
func (s *Store) Prune(ctx context.Context) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := deleteShares(ctx, tx, `NOT EXISTS (SELECT 1 FROM journal_entries e
		WHERE e.user_id = s.user_id AND e.workspace_id = s.workspace_id AND e.id = s.entry_id)`); err != nil {
		return err
	}
	return tx.Commit()
}

// viewerSQL is the condition that viewer ?1 sees share s: its owner, a
// chosen person, or an active member of a chosen group (the entry must
// still exist).
const viewerSQL = `EXISTS (SELECT 1 FROM journal_entries e WHERE e.user_id = s.user_id AND e.workspace_id = s.workspace_id AND e.id = s.entry_id)
	AND (s.user_id = ?1
		OR EXISTS (SELECT 1 FROM journal_share_targets t WHERE t.share_id = s.id AND t.target_id = ?1)
		OR EXISTS (SELECT 1 FROM journal_share_targets t JOIN group_members m ON m.group_id = t.group_id
			WHERE t.share_id = s.id AND m.user_id = ?1 AND m.status = 'active'))`

// Access is the share as viewer may see it, and the group through which
// they see it (nil: the owner or a chosen person). ErrNotFound for a share
// they are not in, or one a moderator hid (for everyone but its owner).
func (s *Store) Access(ctx context.Context, viewer, id int64) (Share, *int64, error) {
	var owner int64
	err := s.DB.QueryRowContext(ctx, `SELECT s.user_id FROM journal_shares s WHERE s.id = ?2 AND `+viewerSQL+`
		AND (s.user_id = ?1 OR `+safety.NotHiddenSQL(KindShare, "s.id")+`)`, viewer, id).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return Share{}, nil, ErrNotFound
	}
	if err != nil {
		return Share{}, nil, fmt.Errorf("journalshare: access: %w", err)
	}
	sh, err := s.Get(ctx, id)
	if err != nil {
		return Share{}, nil, err
	}
	if owner == viewer {
		return sh, nil, nil
	}
	var direct int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM journal_share_targets WHERE share_id = ? AND target_id = ?`, id, viewer).Scan(&direct); err != nil {
		return Share{}, nil, err
	}
	if direct > 0 {
		return sh, nil, nil
	}
	var g int64
	err = s.DB.QueryRowContext(ctx, `SELECT t.group_id FROM journal_share_targets t JOIN group_members m ON m.group_id = t.group_id
		WHERE t.share_id = ? AND m.user_id = ? AND m.status = 'active' ORDER BY t.group_id LIMIT 1`, id, viewer).Scan(&g)
	if err != nil {
		return Share{}, nil, err
	}
	return sh, &g, nil
}

// Entry is the shared entry as it is now.
func (s *Store) Entry(ctx context.Context, sh Share) (journal.Entry, error) {
	e, err := journal.GetEntry(ctx, s.DB, sh.OwnerID, sh.WorkspaceID, sh.EntryID)
	if errors.Is(err, journal.ErrNotFound) {
		return journal.Entry{}, ErrNotFound
	}
	return e, err
}

// Listed is a share in a list.
type Listed struct {
	ID        int64  `json:"id"`
	Owner     Person `json:"owner"`
	Title     string `json:"title"`
	Date      string `json:"date"`
	UpdatedAt string `json:"updatedAt"`
	Comments  int    `json:"comments"`
	SharedAt  string `json:"sharedAt"`
}

func (s *Store) list(ctx context.Context, where string, args ...any) ([]Listed, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT s.id, s.user_id, u.username, e.title, e.date, e.updated_at, s.created_at,
		(SELECT COUNT(*) FROM journal_share_comments c WHERE c.share_id = s.id)
		FROM journal_shares s JOIN users u ON u.id = s.user_id
		JOIN journal_entries e ON e.user_id = s.user_id AND e.workspace_id = s.workspace_id AND e.id = s.entry_id
		WHERE `+where+` ORDER BY e.date DESC, e.updated_at DESC, s.id DESC`, args...)
	if err != nil {
		return nil, fmt.Errorf("journalshare: list: %w", err)
	}
	defer rows.Close()
	out := []Listed{}
	for rows.Next() {
		var l Listed
		if err := rows.Scan(&l.ID, &l.Owner.UserID, &l.Owner.Username, &l.Title, &l.Date, &l.UpdatedAt, &l.SharedAt, &l.Comments); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// SharedWith lists the shares viewer sees from other people (hidden ones
// left out); who may reach whom is the caller's filter.
func (s *Store) SharedWith(ctx context.Context, viewer int64) ([]Listed, error) {
	return s.list(ctx, `s.user_id <> ?1 AND `+viewerSQL+` AND `+safety.NotHiddenSQL(KindShare, "s.id"), viewer)
}

// Mine lists the owner's shares.
func (s *Store) Mine(ctx context.Context, owner int64) ([]Listed, error) {
	return s.list(ctx, `s.user_id = ?`, owner)
}

// Annotation is a peer correction in the review's annotation shape.
type Annotation = journal.Annotation

// Comment is a comment, a reply or a peer correction.
type Comment struct {
	ID         int64       `json:"id"`
	Author     Person      `json:"author"`
	Kind       string      `json:"kind"` // comment or correction
	Text       string      `json:"text"`
	ReplyTo    *int64      `json:"replyTo"`
	Annotation *Annotation `json:"annotation,omitempty"`
	Status     string      `json:"status,omitempty"`
	CreatedAt  string      `json:"createdAt"`
	UpdatedAt  string      `json:"updatedAt"`
	Replies    []Comment   `json:"replies,omitempty"`
}

const commentCols = `c.id, c.user_id, u.username, c.kind, c.text, c.reply_to, c.quote, c.prefix, c.suffix, c.correction, c.mark, c.status, c.created_at, c.updated_at`

func scanComment(sc interface{ Scan(...any) error }) (Comment, error) {
	var (
		c                                 Comment
		reply                             sql.NullInt64
		quote, prefix, suffix, corr, mark string
	)
	err := sc.Scan(&c.ID, &c.Author.UserID, &c.Author.Username, &c.Kind, &c.Text, &reply, &quote, &prefix, &suffix, &corr, &mark, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return c, err
	}
	if reply.Valid {
		c.ReplyTo = &reply.Int64
	}
	if c.Kind == "correction" {
		c.Annotation = &Annotation{ID: "p" + strconv.FormatInt(c.ID, 10), Quote: quote, Prefix: prefix, Suffix: suffix,
			Correction: corr, Explanation: c.Text, Category: "", Kind: mark}
	}
	return c, nil
}

func (s *Store) comment(ctx context.Context, shareID, id int64) (Comment, error) {
	c, err := scanComment(s.DB.QueryRowContext(ctx, `SELECT `+commentCols+` FROM journal_share_comments c JOIN users u ON u.id = c.user_id
		WHERE c.share_id = ? AND c.id = ?`, shareID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Comment{}, ErrNotFound
	}
	return c, err
}

// Comments are a share's top-level comments and corrections, oldest first,
// each with its replies. A hidden one is left out for everyone but its
// author; leave(userID) drops people the caller must not see (nil: none).
func (s *Store) Comments(ctx context.Context, shareID, viewer int64) ([]Comment, error) {
	return s.CommentsWithout(ctx, shareID, viewer, nil)
}

// CommentsWithout is Comments leaving out the authors leave answers true for.
func (s *Store) CommentsWithout(ctx context.Context, shareID, viewer int64, leave func(int64) bool) ([]Comment, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+commentCols+` FROM journal_share_comments c JOIN users u ON u.id = c.user_id
		WHERE c.share_id = ?1 AND (c.user_id = ?2 OR `+safety.NotHiddenSQL(KindComment, "c.id")+`)
		ORDER BY c.id`, shareID, viewer)
	if err != nil {
		return nil, fmt.Errorf("journalshare: comments: %w", err)
	}
	defer rows.Close()
	top := []Comment{}
	index := map[int64]int{}
	var replies []Comment
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		if leave != nil && leave(c.Author.UserID) {
			continue
		}
		if c.ReplyTo != nil {
			replies = append(replies, c)
			continue
		}
		index[c.ID] = len(top)
		top = append(top, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, r := range replies {
		if i, ok := index[*r.ReplyTo]; ok {
			top[i].Replies = append(top[i].Replies, r)
		}
	}
	return top, nil
}

// cleanText checks a person's text: trimmed, 1..max code points, plain
// (line breaks and tabs allowed).
func cleanText(field, v string, maxRunes int, required bool) (string, error) {
	v = strings.TrimSpace(strings.ReplaceAll(v, "\r\n", "\n"))
	switch {
	case !utf8.ValidString(v):
		return "", fmt.Errorf("%w: %s is not valid text", ErrInput, field)
	case required && v == "":
		return "", fmt.Errorf("%w: %s is empty", ErrInput, field)
	case utf8.RuneCountInString(v) > maxRunes:
		return "", fmt.Errorf("%w: %s is longer than %d characters", ErrInput, field, maxRunes)
	case strings.ContainsFunc(v, func(r rune) bool {
		return r != '\n' && r != '\t' && (unicode.IsControl(r) || r == ' ' || r == ' ')
	}):
		return "", fmt.Errorf("%w: %s holds a control character", ErrInput, field)
	}
	return v, nil
}

func (s *Store) room(ctx context.Context, shareID int64) error {
	var n int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM journal_share_comments WHERE share_id = ?`, shareID).Scan(&n); err != nil {
		return err
	}
	if n >= MaxComments {
		return fmt.Errorf("%w: the entry has %d comments", ErrInput, MaxComments)
	}
	return nil
}

// AddComment adds a comment by author (replyTo 0) or a reply to a
// top-level comment or correction of the share.
func (s *Store) AddComment(ctx context.Context, sh Share, author int64, text string, replyTo int64) (Comment, error) {
	text, err := cleanText("text", text, MaxCommentRunes, true)
	if err != nil {
		return Comment{}, err
	}
	if err := s.room(ctx, sh.ID); err != nil {
		return Comment{}, err
	}
	var reply any
	if replyTo != 0 {
		parent, err := s.comment(ctx, sh.ID, replyTo)
		if errors.Is(err, ErrNotFound) || (err == nil && parent.ReplyTo != nil) {
			return Comment{}, fmt.Errorf("%w: replyTo must name a top-level comment or correction of this entry", ErrInput)
		}
		if err != nil {
			return Comment{}, err
		}
		reply = replyTo
	}
	now := s.stamp()
	res, err := s.DB.ExecContext(ctx, `INSERT INTO journal_share_comments (share_id, user_id, reply_to, kind, text, created_at, updated_at)
		VALUES (?, ?, ?, 'comment', ?, ?, ?)`, sh.ID, author, reply, text, now, now)
	if err != nil {
		return Comment{}, fmt.Errorf("journalshare: add comment: %w", err)
	}
	id, _ := res.LastInsertId()
	return s.comment(ctx, sh.ID, id)
}

// CorrectionInput is a proposed peer correction: the span in code points
// of the text whose hash the client read.
type CorrectionInput struct {
	Start       int    `json:"start"`
	End         int    `json:"end"`
	TextHash    string `json:"textHash"`
	Correction  string `json:"correction"`
	Explanation string `json:"explanation"`
	Kind        string `json:"kind"`
}

// AddCorrection adds a peer correction by author (never the entry's own
// author): quote, prefix and suffix come from the entry's current text.
func (s *Store) AddCorrection(ctx context.Context, sh Share, author int64, in CorrectionInput) (Comment, error) {
	if author == sh.OwnerID {
		return Comment{}, fmt.Errorf("%w: you cannot correct your own entry", ErrInput)
	}
	e, err := s.Entry(ctx, sh)
	if err != nil {
		return Comment{}, err
	}
	if in.TextHash != journal.TextHash(e.Text) {
		return Comment{}, ErrChanged
	}
	runes := []rune(e.Text)
	if in.Start < 0 || in.End <= in.Start || in.End > len(runes) || in.End-in.Start > MaxFieldRunes {
		return Comment{}, fmt.Errorf("%w: start and end must mark a span of the text", ErrInput)
	}
	quote := string(runes[in.Start:in.End])
	if strings.TrimSpace(quote) == "" {
		return Comment{}, fmt.Errorf("%w: the span is blank", ErrInput)
	}
	corr, err := cleanText("correction", in.Correction, MaxFieldRunes, true)
	if err != nil {
		return Comment{}, err
	}
	if corr == strings.TrimSpace(quote) {
		return Comment{}, fmt.Errorf("%w: the correction changes nothing", ErrInput)
	}
	expl, err := cleanText("explanation", in.Explanation, MaxFieldRunes, false)
	if err != nil {
		return Comment{}, err
	}
	mark := "mistake"
	if strings.EqualFold(strings.TrimSpace(in.Kind), "suggestion") {
		mark = "suggestion"
	}
	if err := s.room(ctx, sh.ID); err != nil {
		return Comment{}, err
	}
	now := s.stamp()
	res, err := s.DB.ExecContext(ctx, `INSERT INTO journal_share_comments
		(share_id, user_id, kind, text, quote, prefix, suffix, correction, mark, status, created_at, updated_at)
		VALUES (?, ?, 'correction', ?, ?, ?, ?, ?, ?, 'open', ?, ?)`,
		sh.ID, author, expl, quote, string(runes[max(0, in.Start-ContextRunes):in.Start]),
		string(runes[in.End:min(len(runes), in.End+ContextRunes)]), corr, mark, now, now)
	if err != nil {
		return Comment{}, fmt.Errorf("journalshare: add correction: %w", err)
	}
	id, _ := res.LastInsertId()
	return s.comment(ctx, sh.ID, id)
}

// Decide sets a correction's status; only the entry's author (else
// ErrNotFound).
func (s *Store) Decide(ctx context.Context, sh Share, owner, commentID int64, status string) (Comment, error) {
	if owner != sh.OwnerID {
		return Comment{}, ErrNotFound
	}
	if status != StatusOpen && status != StatusAccepted && status != StatusDismissed {
		return Comment{}, fmt.Errorf("%w: status must be open, accepted or dismissed", ErrInput)
	}
	res, err := s.DB.ExecContext(ctx, `UPDATE journal_share_comments SET status = ?, updated_at = ? WHERE share_id = ? AND id = ? AND kind = 'correction'`,
		status, s.stamp(), sh.ID, commentID)
	if err != nil {
		return Comment{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Comment{}, ErrNotFound
	}
	return s.comment(ctx, sh.ID, commentID)
}

// DeleteComment removes a comment, reply or correction (with its replies):
// its author's or anything on the caller's own share; else ErrNotFound.
func (s *Store) DeleteComment(ctx context.Context, sh Share, caller, commentID int64) error {
	c, err := s.comment(ctx, sh.ID, commentID)
	if err != nil {
		return err
	}
	if c.Author.UserID != caller && sh.OwnerID != caller {
		return ErrNotFound
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	ids, err := scanIDs(tx.QueryContext(ctx, `SELECT id FROM journal_share_comments WHERE id = ?1 OR reply_to = ?1`, commentID))
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := safety.ForgetContent(ctx, tx, KindComment, id); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM journal_share_comments WHERE reply_to = ?`, commentID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM journal_share_comments WHERE id = ?`, commentID); err != nil {
		return err
	}
	return tx.Commit()
}

// Comment is one comment of a share (no access check).
func (s *Store) Comment(ctx context.Context, shareID, id int64) (Comment, error) {
	return s.comment(ctx, shareID, id)
}

// Notice is one unseen notice.
type Notice struct {
	ID        int64  `json:"id"`
	ShareID   int64  `json:"shareId"`
	What      string `json:"what"`
	ActorID   int64  `json:"-"`
	Username  string `json:"username"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
}

// Notify adds a notice for each recipient (the actor never notifies
// themselves) and answers those for whom it is the only unseen notice: the
// people the push and email channels tell now (later ones wait until the
// notices are seen).
func (s *Store) Notify(ctx context.Context, recipients []int64, actor, shareID int64, what string) ([]int64, error) {
	first := []int64{}
	now := s.stamp()
	for _, u := range dedupe(recipients) {
		if u == actor {
			continue
		}
		var unseen int
		if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM journal_share_notices WHERE user_id = ? AND seen_at IS NULL`, u).Scan(&unseen); err != nil {
			return nil, err
		}
		if _, err := s.DB.ExecContext(ctx, `INSERT INTO journal_share_notices (user_id, actor_id, share_id, what, created_at) VALUES (?, ?, ?, ?, ?)`,
			u, actor, shareID, what, now); err != nil {
			return nil, fmt.Errorf("journalshare: notify: %w", err)
		}
		if unseen == 0 {
			first = append(first, u)
		}
	}
	return first, nil
}

// Notices are the user's unseen notices, newest first (at most 50), for
// shares they still see.
func (s *Store) Notices(ctx context.Context, userID int64) ([]Notice, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT n.id, n.share_id, n.what, n.actor_id, u.username, e.title, n.created_at
		FROM journal_share_notices n JOIN users u ON u.id = n.actor_id
		JOIN journal_shares s ON s.id = n.share_id
		JOIN journal_entries e ON e.user_id = s.user_id AND e.workspace_id = s.workspace_id AND e.id = s.entry_id
		WHERE n.user_id = ?1 AND n.seen_at IS NULL AND `+viewerSQL+`
		ORDER BY n.id DESC LIMIT 50`, userID)
	if err != nil {
		return nil, fmt.Errorf("journalshare: notices: %w", err)
	}
	defer rows.Close()
	out := []Notice{}
	for rows.Next() {
		var n Notice
		if err := rows.Scan(&n.ID, &n.ShareID, &n.What, &n.ActorID, &n.Username, &n.Title, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// SeeNotices marks the user's notices seen: the listed ids, or all (none
// listed).
func (s *Store) SeeNotices(ctx context.Context, userID int64, ids []int64) error {
	now := s.stamp()
	if len(ids) == 0 {
		_, err := s.DB.ExecContext(ctx, `UPDATE journal_share_notices SET seen_at = ? WHERE user_id = ? AND seen_at IS NULL`, now, userID)
		return err
	}
	for _, id := range ids {
		if _, err := s.DB.ExecContext(ctx, `UPDATE journal_share_notices SET seen_at = ? WHERE user_id = ? AND id = ? AND seen_at IS NULL`, now, userID, id); err != nil {
			return err
		}
	}
	return nil
}

// VerifiedEmail is an active account's confirmed email address, or "" (the
// email channel of a notice needs one).
func (s *Store) VerifiedEmail(ctx context.Context, userID int64) (string, error) {
	var email string
	err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(email, '') FROM users
		WHERE id = ? AND disabled_at IS NULL AND email_verified_at IS NOT NULL`, userID).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return email, err
}
