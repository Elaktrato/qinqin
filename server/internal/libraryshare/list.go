package libraryshare

import (
	"context"
	"fmt"
	"strconv"

	"qinqin/internal/library"
)

// ListedGroup is a group through which a listed book is seen.
type ListedGroup struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Highlights bool   `json:"highlights"`
	// Admin: the viewer is a group admin of it (they may remove the book).
	Admin bool `json:"admin"`
}

// Copy is one of the viewer's linked copies of a listed book.
type Copy struct {
	ID          int64 `json:"id"`
	WorkspaceID int64 `json:"workspaceId"`
}

// Listed is a shared book in a list: the original's metadata, never its
// owner's reading state.
type Listed struct {
	BookID       int64         `json:"bookId"`
	Title        string        `json:"title"`
	Author       string        `json:"author"`
	Language     string        `json:"language"`
	ChapterCount int           `json:"chapterCount"`
	Attribution  string        `json:"attribution"`
	LicenseNote  string        `json:"licenseNote"`
	Owner        Person        `json:"owner"`
	Mine         bool          `json:"mine"`
	Groups       []ListedGroup `json:"groups"`
	Copies       []Copy        `json:"copies"`
	SharedAt     string        `json:"sharedAt"`
}

func (s *Store) list(ctx context.Context, viewer int64, where string) ([]Listed, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT o.id, o.title, o.author, o.language, o.chapter_count, o.attribution, o.license_note,
		o.user_id, u.username, (SELECT MIN(created_at) FROM library_shares WHERE book_id = o.id)
		FROM library_books o JOIN users u ON u.id = o.user_id
		WHERE `+where+` ORDER BY 10 DESC, o.id DESC`, viewer)
	if err != nil {
		return nil, fmt.Errorf("libraryshare: list: %w", err)
	}
	out := []Listed{}
	for rows.Next() {
		var l Listed
		if err := rows.Scan(&l.BookID, &l.Title, &l.Author, &l.Language, &l.ChapterCount, &l.Attribution, &l.LicenseNote,
			&l.Owner.UserID, &l.Owner.Username, &l.SharedAt); err != nil {
			rows.Close()
			return nil, err
		}
		l.Mine = l.Owner.UserID == viewer
		out = append(out, l)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := s.fill(ctx, viewer, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// fill adds the groups the viewer sees the book through (the owner: all of
// them) and the viewer's copies.
func (s *Store) fill(ctx context.Context, viewer int64, l *Listed) error {
	q := `SELECT g.id, g.name, ls.highlights, IFNULL(m.role = 'group_admin', 0) FROM library_shares ls JOIN user_groups g ON g.id = ls.group_id
		LEFT JOIN group_members m ON m.group_id = ls.group_id AND m.user_id = ?2 AND m.status = 'active'
		WHERE ls.book_id = ?1 AND (ls.user_id = ?2 OR (m.user_id IS NOT NULL AND EXISTS (SELECT 1 FROM group_members mo
			WHERE mo.group_id = ls.group_id AND mo.user_id = ls.user_id AND mo.status = 'active'))) ORDER BY g.name, g.id`
	rows, err := s.DB.QueryContext(ctx, q, l.BookID, viewer)
	if err != nil {
		return err
	}
	l.Groups = []ListedGroup{}
	for rows.Next() {
		var g ListedGroup
		if err := rows.Scan(&g.ID, &g.Name, &g.Highlights, &g.Admin); err != nil {
			rows.Close()
			return err
		}
		l.Groups = append(l.Groups, g)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	rows, err = s.DB.QueryContext(ctx, `SELECT id, workspace_id FROM library_books WHERE user_id = ? AND source = ? AND source_id = ? ORDER BY id`,
		viewer, library.SourceShared, strconv.FormatInt(l.BookID, 10))
	if err != nil {
		return err
	}
	defer rows.Close()
	l.Copies = []Copy{}
	for rows.Next() {
		var c Copy
		if err := rows.Scan(&c.ID, &c.WorkspaceID); err != nil {
			return err
		}
		l.Copies = append(l.Copies, c)
	}
	return rows.Err()
}

// SharedWith lists the books others share with viewer (hidden ones left
// out); who may reach whom is the caller's filter.
func (s *Store) SharedWith(ctx context.Context, viewer int64) ([]Listed, error) {
	return s.list(ctx, viewer, `o.user_id <> ?1 AND `+library.SharedWithSQL("o", "?1"))
}

// Mine lists viewer's own shared books.
func (s *Store) Mine(ctx context.Context, viewer int64) ([]Listed, error) {
	return s.list(ctx, viewer, `o.user_id = ?1 AND o.source <> '`+library.SourceShared+`'
		AND EXISTS (SELECT 1 FROM library_shares ls WHERE ls.book_id = o.id AND ls.user_id = o.user_id)`)
}

// Authored is a highlight with its author.
type Authored struct {
	Author    Person `json:"author"`
	Chapter   int    `json:"chapter"`
	Paragraph int    `json:"paragraph"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
	Text      string `json:"text"`
	Color     string `json:"color"`
	Note      string `json:"note"`
}

// Highlights is the group highlights answer of one book.
type Highlights struct {
	// Enabled: the sharer allows group highlights in a group of the viewer.
	Enabled bool `json:"enabled"`
	// Show: the viewer shows their own highlights on the book.
	Show       bool       `json:"show"`
	Highlights []Authored `json:"highlights"`
}

// groupHighlightsSQL: a group where the share of original ?1 allows
// highlights and both ?2 and the person (alias column who) are active
// members, with the owner still active there.
func groupHighlightsSQL(who string) string {
	return `EXISTS (SELECT 1 FROM library_shares ls
		JOIN group_members a ON a.group_id = ls.group_id AND a.user_id = ?2 AND a.status = 'active'
		JOIN group_members b ON b.group_id = ls.group_id AND b.user_id = ` + who + ` AND b.status = 'active'
		JOIN group_members c ON c.group_id = ls.group_id AND c.user_id = ls.user_id AND c.status = 'active'
		WHERE ls.book_id = ?1 AND ls.highlights = 1)`
}

// Highlights is what viewer sees of the group highlights on their own book
// id (their text, or a linked copy): the readers in a group with them where
// the sharer allows highlights, who chose to show theirs, never viewer's
// own. ErrNotFound when id is not viewer's (or no longer reads).
func (s *Store) Highlights(ctx context.Context, viewer, id int64) (Highlights, error) {
	orig, _, err := s.OriginalOf(ctx, viewer, id)
	if err != nil {
		return Highlights{}, err
	}
	h := Highlights{Highlights: []Authored{}}
	if err := s.DB.QueryRowContext(ctx, `SELECT `+groupHighlightsSQL("?2")+`,
		EXISTS (SELECT 1 FROM library_share_readers WHERE user_id = ?2 AND book_id = ?1 AND highlights = 1)`, orig, viewer).Scan(&h.Enabled, &h.Show); err != nil {
		return Highlights{}, err
	}
	if !h.Enabled {
		return h, nil
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT h.user_id, u.username, h.chapter, h.paragraph, h.start_cp, h.end_cp, h.text, h.color, h.note
		FROM library_highlights h JOIN library_books b ON b.id = h.book_id AND b.user_id = h.user_id JOIN users u ON u.id = h.user_id
		JOIN library_share_readers r ON r.user_id = h.user_id AND r.book_id = ?1 AND r.highlights = 1
		WHERE h.user_id <> ?2 AND (b.id = ?1 OR (b.source = '`+library.SourceShared+`' AND b.source_id = ?3))
		AND `+groupHighlightsSQL("h.user_id")+`
		ORDER BY h.chapter, h.paragraph, h.start_cp, h.id LIMIT ?4`, orig, viewer, strconv.FormatInt(orig, 10), MaxHighlights)
	if err != nil {
		return Highlights{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var a Authored
		if err := rows.Scan(&a.Author.UserID, &a.Author.Username, &a.Chapter, &a.Paragraph, &a.Start, &a.End, &a.Text, &a.Color, &a.Note); err != nil {
			return Highlights{}, err
		}
		h.Highlights = append(h.Highlights, a)
	}
	return h, rows.Err()
}

// SetShow keeps whether viewer shows their highlights on their own book id
// (their text or a linked copy) to the groups it is shared with.
func (s *Store) SetShow(ctx context.Context, viewer, id int64, show bool) error {
	orig, _, err := s.OriginalOf(ctx, viewer, id)
	if err != nil {
		return err
	}
	if !show {
		_, err = s.DB.ExecContext(ctx, `DELETE FROM library_share_readers WHERE user_id = ? AND book_id = ?`, viewer, orig)
		return err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO library_share_readers (user_id, book_id, highlights, updated_at) VALUES (?, ?, 1, ?)
		ON CONFLICT (user_id, book_id) DO UPDATE SET highlights = 1, updated_at = excluded.updated_at`, viewer, orig, s.stamp())
	return err
}
