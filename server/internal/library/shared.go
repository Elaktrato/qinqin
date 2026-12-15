package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// SourceShared is the source of a linked book (#322,
// docs/contracts/library-sharing/): a member's copy of a book another user
// shared with a group. Its SourceID is the original's id and it has no
// content file: Chapter reads the original's through Store.Linked.
const SourceShared = "shared"

// KindBook is #329's content kind of a shared book (the original's id).
const KindBook = "book"

// SharedWithSQL is the condition that the original book o (a table alias)
// reaches reader (an SQL expression): it is not itself linked, a share of it
// names a group where both reader and o's owner are active members, and no
// moderator hid it. The per-person checks (blocks, permissions) are the
// caller's.
func SharedWithSQL(o, reader string) string {
	return `(` + o + `.source <> '` + SourceShared + `'
	AND EXISTS (SELECT 1 FROM library_shares ls
		JOIN group_members mr ON mr.group_id = ls.group_id AND mr.user_id = ` + reader + ` AND mr.status = 'active'
		JOIN group_members mo ON mo.group_id = ls.group_id AND mo.user_id = ` + o + `.user_id AND mo.status = 'active'
		WHERE ls.book_id = ` + o + `.id AND ls.user_id = ` + o + `.user_id)
	AND NOT EXISTS (SELECT 1 FROM hidden_content hc WHERE hc.content_kind = '` + KindBook + `' AND hc.content_id = ` + o + `.id))`
}

// liveSQL is the condition that book b (a table alias) is the user's own
// text, or a linked book whose original still reaches its user.
func liveSQL(b string) string {
	return `(` + b + `.source <> '` + SourceShared + `' OR EXISTS (SELECT 1 FROM library_books o
		WHERE o.id = CAST(` + b + `.source_id AS INTEGER) AND ` + SharedWithSQL("o", b+".user_id") + `))`
}

// forgetShares removes, inside a delete's transaction, the shares of the
// books the subquery books (?1, ?2) names, the readers' highlight choices
// about them and their reports and hidden marks. The members' linked copies
// stop reading at once (liveSQL); the API prunes them.
func forgetShares(ctx context.Context, tx *sql.Tx, books string, a, b int64) error {
	for _, stmt := range []string{
		`DELETE FROM library_shares WHERE book_id IN (` + books + `)`,
		`DELETE FROM library_share_readers WHERE book_id IN (` + books + `)`,
		`DELETE FROM reports WHERE content_kind = '` + KindBook + `' AND content_id IN (` + books + `)`,
		`DELETE FROM hidden_content WHERE content_kind = '` + KindBook + `' AND content_id IN (` + books + `)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt, a, b); err != nil {
			return fmt.Errorf("forget shares: %w", err)
		}
	}
	return nil
}

// CreateLinked makes userID's linked copy of the original book orig in one
// of userID's workspaces of its language, or returns the copy that
// workspace already has (created false). The copy carries the original's
// metadata and no content file. ErrWorkspaceNotFound and
// *LanguageMismatchError as Create. The caller checked the access rule.
func (s Store) CreateLinked(ctx context.Context, userID, workspaceID int64, orig Book) (Book, bool, error) {
	b := Book{UserID: userID, WorkspaceID: workspaceID, Language: orig.Language, Title: orig.Title, Author: orig.Author,
		Source: SourceShared, SourceID: fmt.Sprint(orig.ID), SourceURL: orig.SourceURL, Attribution: orig.Attribution,
		LicenseNote: orig.LicenseNote, ChapterCount: orig.ChapterCount, Video: orig.Video}
	existing := func() (Book, error) {
		return scan(s.DB.QueryRowContext(ctx, `SELECT `+columns+` FROM library_books
			WHERE user_id = ? AND workspace_id = ? AND source = ? AND source_id = ?`, userID, workspaceID, SourceShared, b.SourceID))
	}
	if got, err := existing(); err == nil {
		return got, false, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return Book{}, false, fmt.Errorf("library: linked copy: %w", err)
	}
	b.CreatedAt = time.Now().UTC().Truncate(time.Second)
	b.UpdatedAt = b.CreatedAt
	// A linked copy of a video text is one too (#470): the reader brings the video file of their own.
	videoName, videoMs := videoColumns(b)
	res, err := s.DB.ExecContext(ctx, `
		INSERT INTO library_books (user_id, workspace_id, language, title, author, source, source_id,
			source_url, attribution, license_note, chapter_count, position, created_at, updated_at, video_name, video_ms)
		SELECT ?1, w.id, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, '', ?12, ?12, ?13, ?14
		FROM workspaces w WHERE w.id = ?2 AND w.user_id = ?1 AND w.language = ?3`,
		b.UserID, b.WorkspaceID, b.Language, b.Title, b.Author, b.Source, b.SourceID,
		b.SourceURL, b.Attribution, b.LicenseNote, b.ChapterCount, b.CreatedAt.Format(time.RFC3339), videoName, videoMs)
	if err != nil {
		if isUniqueViolation(err) {
			got, err := existing()
			return got, false, err
		}
		return Book{}, false, fmt.Errorf("library: linked copy: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		wsLang, err := workspaceLanguage(ctx, s.DB, userID, workspaceID)
		if err != nil {
			return Book{}, false, err
		}
		return Book{}, false, &LanguageMismatchError{Workspace: wsLang, Book: b.Language}
	}
	if b.ID, err = res.LastInsertId(); err != nil {
		return Book{}, false, fmt.Errorf("library: linked copy: %w", err)
	}
	return b, true, nil
}

// LinkedCopies lists every user's linked copies of the original id (user
// and book id), oldest first.
func (s Store) LinkedCopies(ctx context.Context, originalID int64) ([][2]int64, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT user_id, id FROM library_books WHERE source = ? AND source_id = ? ORDER BY id`,
		SourceShared, fmt.Sprint(originalID))
	if err != nil {
		return nil, fmt.Errorf("library: linked copies: %w", err)
	}
	defer rows.Close()
	var out [][2]int64
	for rows.Next() {
		var c [2]int64
		if err := rows.Scan(&c[0], &c[1]); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
