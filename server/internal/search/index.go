package search

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"qinqin/internal/dbx"
)

// The sources of a piece, in result order.
const (
	SourceJournal  = "journal"
	SourceBook     = "book"
	SourceNote     = "note"
	SourceSentence = "sentence"
)

// Sources are the sources in result order.
var Sources = []string{SourceJournal, SourceBook, SourceNote, SourceSentence}

// Indexer keeps search_docs in step with the content: it rewrites the
// pieces the triggers of migration 065 queued in search_dirty.
type Indexer struct {
	DB *sql.DB
	// BooksDir holds the books' content files, <BooksDir>/<user>/<id>.json.
	BooksDir string
}

// queued is one row of search_dirty.
type queued struct {
	rowid       int64
	userID      int64
	workspaceID sql.NullInt64
	source, ref string
}

// doc is one search_docs row to write.
type doc struct {
	language    string
	part        int
	title, body string
	updatedAt   string
}

// Drain indexes the queued pieces of userID, or of every user when userID
// is 0. Each piece is rewritten in its own write transaction; a book whose
// content file is not there yet stays queued.
func (ix Indexer) Drain(ctx context.Context, userID int64) error {
	var last int64
	for {
		batch, err := ix.queuedAfter(ctx, userID, last)
		if err != nil || len(batch) == 0 {
			return err
		}
		for _, q := range batch {
			if err := ix.index(ctx, q); err != nil {
				return fmt.Errorf("search: index %s %s of user %d: %w", q.source, q.ref, q.userID, err)
			}
			last = q.rowid
		}
	}
}

func (ix Indexer) queuedAfter(ctx context.Context, userID, after int64) ([]queued, error) {
	query := `SELECT rowid, user_id, workspace_id, source, ref FROM search_dirty WHERE rowid > ?1 ORDER BY rowid LIMIT 200`
	if userID != 0 {
		query = `SELECT rowid, user_id, workspace_id, source, ref FROM search_dirty WHERE rowid > ?1 AND user_id = ?2 ORDER BY rowid LIMIT 200`
	}
	rows, err := ix.DB.QueryContext(ctx, query, after, userID)
	if err != nil {
		return nil, fmt.Errorf("search: read the queue: %w", err)
	}
	defer rows.Close()
	var out []queued
	for rows.Next() {
		var q queued
		if err := rows.Scan(&q.rowid, &q.userID, &q.workspaceID, &q.source, &q.ref); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// errNotYet keeps a piece queued (a book file a restore has not moved yet).
var errNotYet = errors.New("search: content not there yet")

// index rewrites one queued piece. A book's file is read before the
// transaction (a book's content never changes after it is created, and ids
// are never reused); everything else is read inside it, so a write that
// queues the piece again after this read cannot be lost.
func (ix Indexer) index(ctx context.Context, q queued) error {
	var chapters []chapter
	if q.source == SourceBook {
		var err error
		chapters, err = ix.chapters(q.userID, q.ref)
		if errors.Is(err, errNotYet) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	tx, err := dbx.BeginWrite(ctx, ix.DB)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var still int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM search_dirty WHERE rowid = ?`, q.rowid).Scan(&still); err != nil {
		return err
	}
	if still == 0 {
		return nil // another drain did it
	}
	docs, wsID, err := read(ctx, tx.Tx, q, chapters)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM search_docs WHERE user_id = ? AND source = ? AND ref = ? AND IFNULL(workspace_id, 0) = ?`,
		q.userID, q.source, q.ref, q.workspaceID.Int64); err != nil {
		return err
	}
	for _, d := range docs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO search_docs (user_id, workspace_id, language, source, ref, part, title, body, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, q.userID, wsID, d.language, q.source, q.ref, d.part, d.title, d.body, d.updatedAt); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM search_dirty WHERE rowid = ?`, q.rowid); err != nil {
		return err
	}
	return tx.Commit()
}

// read is the piece's rows from its content (none when the content is gone
// or not a piece) and the workspace they belong to (NULL for a sentence).
func read(ctx context.Context, tx *sql.Tx, q queued, chapters []chapter) ([]doc, sql.NullInt64, error) {
	ws := q.workspaceID
	var language string
	if ws.Valid {
		err := tx.QueryRowContext(ctx, `SELECT language FROM workspaces WHERE id = ? AND user_id = ?`, ws.Int64, q.userID).Scan(&language)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ws, nil
		}
		if err != nil {
			return nil, ws, err
		}
	}
	none := func(err error) ([]doc, sql.NullInt64, error) {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ws, nil
		}
		return nil, ws, err
	}
	switch q.source {
	case SourceJournal:
		var title, text, updated string
		err := tx.QueryRowContext(ctx, `SELECT title, text, updated_at FROM journal_entries WHERE user_id = ? AND workspace_id = ? AND id = ?`,
			q.userID, ws.Int64, q.ref).Scan(&title, &text, &updated)
		if err != nil {
			return none(err)
		}
		return []doc{{language: language, title: oneLine(title), body: lines(text), updatedAt: updated}}, ws, nil
	case SourceBook:
		var updated string
		err := tx.QueryRowContext(ctx, `SELECT updated_at FROM library_books WHERE user_id = ? AND workspace_id = ? AND id = ?`,
			q.userID, ws.Int64, q.ref).Scan(&updated)
		if err != nil {
			return none(err)
		}
		var out []doc
		for i, c := range chapters {
			body := c.text()
			if strings.TrimSpace(body) == "" && strings.TrimSpace(c.Title) == "" {
				continue
			}
			out = append(out, doc{language: language, part: i, title: oneLine(c.Title), body: body, updatedAt: updated})
		}
		return out, ws, nil
	case SourceNote:
		var data, updated string
		var deleted sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT data, updated_at, deleted_at FROM keyed_rows WHERE user_id = ? AND workspace_id = ? AND key = ?`,
			q.userID, ws.Int64, "note:"+q.ref).Scan(&data, &updated, &deleted)
		if err != nil {
			return none(err)
		}
		_, text, ok := NoteText("note:"+q.ref, data, deleted.Valid)
		if !ok {
			return nil, ws, nil
		}
		return []doc{{language: language, body: lines(text), updatedAt: updated}}, ws, nil
	case SourceSentence:
		var text, translation, updated, lang string
		var deleted sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT s.hanzi, s.translation, s.updated_at, s.deleted_at, e.language
			FROM sentences s JOIN entries e ON e.id = s.entry_id WHERE s.id = ? AND s.user_id = ?`,
			q.ref, q.userID).Scan(&text, &translation, &updated, &deleted, &lang)
		if err != nil {
			return none(err)
		}
		if deleted.Valid {
			return nil, ws, nil
		}
		body := oneLine(text)
		if t := oneLine(translation); t != "" {
			body += "\n" + t
		}
		return []doc{{language: lang, body: body, updatedAt: updated}}, ws, nil
	}
	return nil, ws, nil
}

// Rebuild starts the index over: every piece is removed and queued again,
// then the whole queue is indexed. qinqin doctor (#309) calls it.
func (ix Indexer) Rebuild(ctx context.Context) error {
	tx, err := dbx.BeginWrite(ctx, ix.DB)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, stmt := range []string{
		`DELETE FROM search_docs`,
		`INSERT INTO search_fts (search_fts) VALUES ('rebuild')`,
		`INSERT OR IGNORE INTO search_dirty (user_id, workspace_id, source, ref)
			SELECT user_id, workspace_id, 'journal', id FROM journal_entries`,
		`INSERT OR IGNORE INTO search_dirty (user_id, workspace_id, source, ref)
			SELECT user_id, workspace_id, 'book', CAST(id AS TEXT) FROM library_books`,
		`INSERT OR IGNORE INTO search_dirty (user_id, workspace_id, source, ref)
			SELECT user_id, workspace_id, 'note', substr(key, 6) FROM keyed_rows
			WHERE substr(key, 1, 5) = 'note:' AND workspace_id IS NOT NULL AND deleted_at IS NULL`,
		`INSERT OR IGNORE INTO search_dirty (user_id, workspace_id, source, ref)
			SELECT user_id, NULL, 'sentence', CAST(id AS TEXT) FROM sentences
			WHERE user_id IS NOT NULL AND deleted_at IS NULL`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("search: rebuild: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return ix.Drain(ctx, 0)
}

// chapter is a book chapter as the content file holds it (library.Chapter).
type chapter struct {
	Title      string `json:"title"`
	Paragraphs [][]struct {
		Text string `json:"text"`
	} `json:"paragraphs"`
}

// text is the chapter's paragraphs, one line each: a paragraph's runs
// joined (ruby left out, the reader's plain text), a line break inside a
// paragraph a space, so line n is paragraph n and offsets are the reader's.
func (c chapter) text() string {
	var b strings.Builder
	for i, p := range c.Paragraphs {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, r := range p {
			b.WriteString(oneLine(r.Text))
		}
	}
	return b.String()
}

func (ix Indexer) chapters(userID int64, ref string) ([]chapter, error) {
	id, err := strconv.ParseInt(ref, 10, 64)
	if err != nil || id <= 0 {
		return nil, nil
	}
	raw, err := os.ReadFile(filepath.Join(ix.BooksDir, strconv.FormatInt(userID, 10), strconv.FormatInt(id, 10)+".json"))
	if errors.Is(err, os.ErrNotExist) {
		// A linked copy of a shared book (#322) never has a file: its
		// title is all of it the reader's index holds.
		var linked int
		if qerr := ix.DB.QueryRow(`SELECT COUNT(*) FROM library_books WHERE id = ? AND user_id = ? AND source = 'shared'`, id, userID).Scan(&linked); qerr == nil && linked > 0 {
			return nil, nil
		}
		return nil, errNotYet
	}
	if err != nil {
		return nil, err
	}
	var out []chapter
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, nil // an unreadable file is no text
	}
	return out, nil
}

// oneLine replaces line breaks with spaces (one code point each, so offsets
// stay); lines normalises CR LF and CR to LF.
func oneLine(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' {
			return ' '
		}
		return r
	}, s)
}

func lines(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}
