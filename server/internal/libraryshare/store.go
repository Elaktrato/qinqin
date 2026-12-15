// Package libraryshare is the shared reading library (#322,
// docs/contracts/library-sharing/): a learner shares a library book with
// groups they are an active member of; the groups' active members read it
// through a linked copy in their own library (library.SourceShared), so
// their progress, bookmarks and highlights stay their own and the text is
// stored once. Group highlights are off by default twice: the sharer allows
// them per group, and each reader chooses to show their own.
//
// The store keeps the data and the access rule (library.SharedWithSQL); who
// may reach whom (#329's safety.CanInteract, #319's shareTexts key) is the
// API's decision, passed in as keep functions or made before each call.
package libraryshare

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/library"
)

var (
	// ErrNotFound: no such book, share or group of the caller, or one they
	// may not see (the API answers 404 for all).
	ErrNotFound = errors.New("libraryshare: not found")
	// ErrInput: a value out of its range; the message names it.
	ErrInput = errors.New("libraryshare: invalid input")
)

// Limits (docs/contracts/library-sharing/limits.json).
const (
	MaxGroups     = 20
	MaxHighlights = 2000
)

// Store reads and changes the sharing data of one database.
type Store struct {
	DB *sql.DB
	// Books is the library (linked copies are made and deleted through it).
	Books library.Store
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

// Person is someone of this server as sharing shows them.
type Person struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
}

// Group is a group a book is shared with.
type Group struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Highlights bool   `json:"highlights"`
}

// Share is the audience of one of the caller's books.
type Share struct {
	BookID int64   `json:"bookId"`
	Groups []Group `json:"groups"`
}

// Choice is one group of a share as the sharer sets it.
type Choice struct {
	ID         int64 `json:"id"`
	Highlights bool  `json:"highlights"`
}

// ownBook checks that id is one of owner's own texts (not a linked copy).
func (s *Store) ownBook(ctx context.Context, owner, id int64) error {
	var n int
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM library_books WHERE id = ? AND user_id = ? AND source <> ?`,
		id, owner, library.SourceShared).Scan(&n)
	if err != nil {
		return fmt.Errorf("libraryshare: book: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ShareOf is the share of owner's book id, or nil when it is not shared.
func (s *Store) ShareOf(ctx context.Context, owner, id int64) (*Share, error) {
	if err := s.ownBook(ctx, owner, id); err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT g.id, g.name, ls.highlights FROM library_shares ls
		JOIN user_groups g ON g.id = ls.group_id WHERE ls.book_id = ? AND ls.user_id = ? ORDER BY g.name, g.id`, id, owner)
	if err != nil {
		return nil, fmt.Errorf("libraryshare: share: %w", err)
	}
	defer rows.Close()
	sh := &Share{BookID: id, Groups: []Group{}}
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Highlights); err != nil {
			return nil, err
		}
		sh.Groups = append(sh.Groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(sh.Groups) == 0 {
		return nil, nil
	}
	return sh, nil
}

// SetShare shares owner's book id with exactly these groups (an empty list
// stops sharing: nil). Every group must be one owner is an active member of
// (ErrNotFound otherwise). It answers the share and the groups added.
func (s *Store) SetShare(ctx context.Context, owner, id int64, choices []Choice) (*Share, []int64, error) {
	if len(choices) > MaxGroups {
		return nil, nil, fmt.Errorf("%w: at most %d groups", ErrInput, MaxGroups)
	}
	if err := s.ownBook(ctx, owner, id); err != nil {
		return nil, nil, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	var before []int64
	rows, err := tx.QueryContext(ctx, `SELECT group_id FROM library_shares WHERE book_id = ? AND user_id = ?`, id, owner)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var g int64
		if err := rows.Scan(&g); err != nil {
			rows.Close()
			return nil, nil, err
		}
		before = append(before, g)
	}
	if err := rows.Close(); err != nil {
		return nil, nil, err
	}
	keep := []int64{}
	var added []int64
	now := s.stamp()
	for _, c := range choices {
		if slices.Contains(keep, c.ID) {
			continue
		}
		var member int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'active'`,
			c.ID, owner).Scan(&member); err != nil {
			return nil, nil, err
		}
		if member == 0 {
			return nil, nil, ErrNotFound
		}
		keep = append(keep, c.ID)
		if !slices.Contains(before, c.ID) {
			added = append(added, c.ID)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO library_shares (user_id, book_id, group_id, highlights, created_at) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (book_id, group_id) DO UPDATE SET highlights = excluded.highlights`, owner, id, c.ID, c.Highlights, now); err != nil {
			return nil, nil, err
		}
	}
	for _, g := range before {
		if !slices.Contains(keep, g) {
			if _, err := tx.ExecContext(ctx, `DELETE FROM library_shares WHERE book_id = ? AND group_id = ?`, id, g); err != nil {
				return nil, nil, err
			}
		}
	}
	if len(keep) == 0 {
		if err := forget(ctx, tx, id); err != nil {
			return nil, nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	sh, err := s.ShareOf(ctx, owner, id)
	return sh, added, err
}

// forget removes the reports and hidden marks of a book no longer shared.
func forget(ctx context.Context, tx *sql.Tx, id int64) error {
	for _, stmt := range []string{
		`DELETE FROM reports WHERE content_kind = '` + library.KindBook + `' AND content_id = ?`,
		`DELETE FROM hidden_content WHERE content_kind = '` + library.KindBook + `' AND content_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, stmt, id); err != nil {
			return err
		}
	}
	return nil
}

// Unshare stops sharing owner's book id with anyone.
func (s *Store) Unshare(ctx context.Context, owner, id int64) error {
	_, _, err := s.SetShare(ctx, owner, id, nil)
	return err
}

// RemoveFromGroup is a group admin's removal of book id from group (the
// caller checked the role); ErrNotFound when it is not shared there.
func (s *Store) RemoveFromGroup(ctx context.Context, actorID, group, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM library_shares WHERE book_id = ? AND group_id = ?`, id, group)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	// Audited in the same transaction (#583): the group admin, the book's
	// owner as the target, the group and the book by id (never the title).
	var owner int64
	if err := tx.QueryRowContext(ctx, `SELECT user_id FROM library_books WHERE id = ?`, id).Scan(&owner); err != nil {
		return err
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "group_book_removed", ActorID: actorID, TargetID: &owner,
		Detail: map[string]any{"groupId": group, "bookId": id}}); err != nil {
		return err
	}
	var left int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM library_shares WHERE book_id = ?`, id).Scan(&left); err != nil {
		return err
	}
	if left == 0 {
		if err := forget(ctx, tx, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// original reads book id as viewer may see it: viewer's own text, or one
// shared with them (SharedWithSQL).
func (s *Store) original(ctx context.Context, viewer, id int64) (owner int64, err error) {
	err = s.DB.QueryRowContext(ctx, `SELECT o.user_id FROM library_books o WHERE o.id = ?2 AND o.source <> '`+library.SourceShared+`'
		AND (o.user_id = ?1 OR `+library.SharedWithSQL("o", "?1")+`)`, viewer, id).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return owner, err
}

// Resolve is library.Store.Linked's rule: viewer's linked copy b reads the
// original's text while the original is shared with viewer.
func (s *Store) Resolve(ctx context.Context, viewer int64, b library.Book) (owner, id int64, err error) {
	id, perr := strconv.ParseInt(b.SourceID, 10, 64)
	if b.Source != library.SourceShared || b.UserID != viewer || perr != nil {
		return 0, 0, library.ErrNotFound
	}
	owner, err = s.original(ctx, viewer, id)
	if errors.Is(err, ErrNotFound) || (err == nil && owner == viewer) {
		return 0, 0, library.ErrNotFound
	}
	return owner, id, err
}

// OriginalOf is the original behind viewer's own book id: the book itself
// or, for a linked copy, the original it reads (ErrNotFound when it no
// longer may).
func (s *Store) OriginalOf(ctx context.Context, viewer, id int64) (orig, owner int64, err error) {
	b, err := s.Books.Get(ctx, viewer, id)
	if errors.Is(err, library.ErrNotFound) {
		return 0, 0, ErrNotFound
	}
	if err != nil {
		return 0, 0, err
	}
	if b.Source != library.SourceShared {
		return b.ID, viewer, nil
	}
	owner, orig, err = s.Resolve(ctx, viewer, b)
	if errors.Is(err, library.ErrNotFound) {
		return 0, 0, ErrNotFound
	}
	return orig, owner, err
}

// Open makes (or finds) viewer's linked copy of the shared book id in
// workspace; ErrNotFound when it is not shared with viewer (or is theirs).
func (s *Store) Open(ctx context.Context, viewer, id, workspace int64) (library.Book, bool, error) {
	owner, err := s.original(ctx, viewer, id)
	if err != nil {
		return library.Book{}, false, err
	}
	if owner == viewer {
		return library.Book{}, false, ErrNotFound
	}
	orig, err := s.Books.Get(ctx, owner, id)
	if err != nil {
		return library.Book{}, false, err
	}
	return s.Books.CreateLinked(ctx, viewer, workspace, orig)
}

// Prune deletes the linked copies of original id whose user no longer
// reaches it (SharedWithSQL) or whom keep (the API's reach rule; nil: all)
// leaves out, with their bookmarks and highlights; it answers how many went.
func (s *Store) Prune(ctx context.Context, id int64, keep func(user, owner int64) bool) (int, error) {
	copies, err := s.Books.LinkedCopies(ctx, id)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, c := range copies {
		owner, err := s.original(ctx, c[0], id)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return n, err
		}
		if err == nil && owner != c[0] && (keep == nil || keep(c[0], owner)) {
			continue
		}
		if err := s.Books.Delete(ctx, c[0], c[1]); err != nil && !errors.Is(err, library.ErrNotFound) {
			return n, err
		}
		n++
	}
	return n, nil
}

// PruneMine deletes viewer's linked copies that no longer reach their
// original (or whose owner keep leaves out).
func (s *Store) PruneMine(ctx context.Context, viewer int64, keep func(owner int64) bool) error {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, source_id FROM library_books WHERE user_id = ? AND source = ?`, viewer, library.SourceShared)
	if err != nil {
		return err
	}
	type cp struct {
		id  int64
		src string
	}
	var copies []cp
	for rows.Next() {
		var c cp
		if err := rows.Scan(&c.id, &c.src); err != nil {
			rows.Close()
			return err
		}
		copies = append(copies, c)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, c := range copies {
		owner, _, err := s.Resolve(ctx, viewer, library.Book{UserID: viewer, Source: library.SourceShared, SourceID: c.src})
		if err != nil && !errors.Is(err, library.ErrNotFound) {
			return err
		}
		if err == nil && (keep == nil || keep(owner)) {
			continue
		}
		if err := s.Books.Delete(ctx, viewer, c.id); err != nil && !errors.Is(err, library.ErrNotFound) {
			return err
		}
	}
	return nil
}

// OwnerOf is the owner of the original book id (ErrNotFound for a linked
// copy or no book); the API checks reach before Open.
func (s *Store) OwnerOf(ctx context.Context, id int64) (int64, error) {
	var owner int64
	err := s.DB.QueryRowContext(ctx, `SELECT user_id FROM library_books WHERE id = ? AND source <> ?`, id, library.SourceShared).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return owner, err
}
