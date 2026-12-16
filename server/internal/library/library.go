// Package library stores books a user keeps for reading. A book's
// metadata and reading position live in the library_books table; its
// content, a JSON array of chapters, lives in one file per book at
// <Dir>/<userID>/<bookID>.json. Only integer database ids ever build a
// file path, so no user-supplied string can reach the filesystem.
package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"qinqin/internal/dbx"
	"qinqin/internal/sentences"
)

// ErrNotFound reports a book (or chapter) that does not exist for the
// asking user; another user's book is indistinguishable from a missing one.
var ErrNotFound = errors.New("library: not found")

// ErrDuplicate reports a book whose (source, source id) the workspace
// already has.
var ErrDuplicate = errors.New("library: duplicate book")

// ErrWorkspaceNotFound reports a workspace that does not exist for the
// asking user; another user's workspace is indistinguishable from a
// missing one.
var ErrWorkspaceNotFound = errors.New("library: workspace not found")

// LanguageMismatchError reports a book whose language differs from its
// workspace's. Its message is meant for the user.
type LanguageMismatchError struct {
	Workspace, Book string
}

// Error names both languages, for the user.
func (e *LanguageMismatchError) Error() string {
	return "workspace language is " + e.Workspace + ", book is " + e.Book
}

// Run is a stretch of text, optionally carrying its ruby annotation.
type Run struct {
	Text string `json:"text"`
	Ruby string `json:"ruby,omitempty"`
}

// Paragraph is a sequence of runs.
type Paragraph []Run

// Chapter is a titled sequence of paragraphs. Vertical is set on every
// chapter of a book that declares Japanese vertical text (#150,
// docs/contracts/reader/vertical.json); it is left out of the JSON when
// false, as in every content file written before it. Page is the page of
// a PDF the chapter was read from (#469, docs/contracts/library/pdf.json),
// from 1; left out (0) for every other book.
//
// Cues are a subtitle import's timings (#470), one per paragraph: the
// paragraph's cue starts and ends at these milliseconds of the video. Only
// chapters read from subtitles have them; left out of the JSON otherwise.
type Chapter struct {
	Title      string      `json:"title"`
	Paragraphs []Paragraph `json:"paragraphs"`
	Vertical   bool        `json:"vertical,omitempty"`
	Page       int         `json:"page,omitempty"`
	Cues       []Cue       `json:"cues,omitempty"`
}

// Cue is one subtitle line's time on the video, in milliseconds.
type Cue struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

// Book is a library book's metadata.
type Book struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"-"`
	WorkspaceID  int64     `json:"workspaceId"`
	Language     string    `json:"language"`
	Title        string    `json:"title"`
	Author       string    `json:"author"`
	Source       string    `json:"source"`
	SourceID     string    `json:"sourceId"`
	SourceURL    string    `json:"sourceUrl"`
	Attribution  string    `json:"attribution"`
	LicenseNote  string    `json:"licenseNote"`
	ChapterCount int       `json:"chapterCount"`
	Position     string    `json:"position"`
	CreatedAt    time.Time `json:"createdAt"`
	// UpdatedAt is the row's write stamp: creation, then every position
	// write (migration 038; the paged library sync reads it).
	UpdatedAt time.Time `json:"updatedAt"`
	// Video is the video a text made on the video page belongs to (#470);
	// null for every other book.
	Video *Video `json:"video"`
}

// The video link's limits (#470): a name of at most MaxVideoName code
// points and a length below 100 hours (the subtitle import's cue limit).
const (
	MaxVideoName = 255
	MaxVideoMs   = 100*60*60*1000 - 1
)

// Video names the video file a video text was made for: its name and
// length in milliseconds. The file itself stays on the learner's device.
type Video struct {
	Name       string `json:"name"`
	DurationMs int64  `json:"durationMs"`
}

// VideoOf is the Video of stored columns; nil for a book without one.
func VideoOf(name string, durationMs int64) *Video {
	if name == "" && durationMs == 0 {
		return nil
	}
	return &Video{Name: name, DurationMs: durationMs}
}

// videoColumns are the stored name and length of b's video (” and 0: none).
func videoColumns(b Book) (string, int64) {
	if b.Video == nil {
		return "", 0
	}
	return b.Video.Name, b.Video.DurationMs
}

// Store keeps books in DB with their content files under Dir.
type Store struct {
	DB  *sql.DB
	Dir string
	// Linked resolves a linked book of userID (source SourceShared, #322)
	// to the owner and id of the original whose text it reads, after the
	// sharing access rule; ErrNotFound when userID may not read it. Nil:
	// a linked book has no text.
	Linked func(ctx context.Context, userID int64, b Book) (ownerID, bookID int64, err error)
}

const columns = `id, user_id, workspace_id, language, title, author, source, source_id,
	source_url, attribution, license_note, chapter_count, position, created_at, updated_at, video_name, video_ms`

// path is the content file of a book, built from integer ids only.
func (s Store) path(userID, id int64) string {
	return filepath.Join(s.Dir, strconv.FormatInt(userID, 10), strconv.FormatInt(id, 10)+".json")
}

// Create stores a book and its chapters and returns the book with its id,
// chapter count and creation time filled in. The row is inserted in a
// transaction, the content file is written (temp file, then rename)
// before the commit, and the file is removed again if anything fails,
// so a failed Create leaves no orphan file. b.WorkspaceID must be one of
// b.UserID's workspaces (ErrWorkspaceNotFound otherwise) of the book's
// language (*LanguageMismatchError otherwise); both are checked inside
// the transaction. A clash on the workspace's (source, source id)
// returns ErrDuplicate.
func (s Store) Create(ctx context.Context, b Book, chapters []Chapter) (Book, error) {
	b.Title, b.Author = StripBidi(b.Title), StripBidi(b.Author)
	if chapters == nil {
		chapters = []Chapter{}
	}
	content, err := json.Marshal(chapters)
	if err != nil {
		return Book{}, fmt.Errorf("library: encode chapters: %w", err)
	}
	b.ChapterCount = len(chapters)
	b.CreatedAt = time.Now().UTC().Truncate(time.Second)
	b.UpdatedAt = b.CreatedAt

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Book{}, fmt.Errorf("library: create: %w", err)
	}
	defer tx.Rollback()

	// The workspace check is part of the INSERT: one statement takes the
	// write lock before it reads, so the transaction never has to upgrade
	// a read snapshot (which WAL can refuse with SQLITE_BUSY_SNAPSHOT).
	videoName, videoMs := videoColumns(b)
	res, err := tx.ExecContext(ctx, `
		INSERT INTO library_books (user_id, workspace_id, language, title, author, source, source_id,
			source_url, attribution, license_note, chapter_count, position, created_at, updated_at, video_name, video_ms)
		SELECT ?1, w.id, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, ?12, ?13, ?13, ?14, ?15
		FROM workspaces w WHERE w.id = ?2 AND w.user_id = ?1 AND w.language = ?3`,
		b.UserID, b.WorkspaceID, b.Language, b.Title, b.Author, b.Source, b.SourceID,
		b.SourceURL, b.Attribution, b.LicenseNote, b.ChapterCount, b.Position,
		b.CreatedAt.Format(time.RFC3339), videoName, videoMs)
	if err != nil {
		if isUniqueViolation(err) {
			return Book{}, ErrDuplicate
		}
		return Book{}, fmt.Errorf("library: insert book: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return Book{}, fmt.Errorf("library: insert book: %w", err)
	} else if n == 0 {
		// No row: the workspace is not the user's or has another language.
		wsLang, err := workspaceLanguage(ctx, tx, b.UserID, b.WorkspaceID)
		if err != nil {
			return Book{}, err
		}
		return Book{}, &LanguageMismatchError{Workspace: wsLang, Book: b.Language}
	}
	if b.ID, err = res.LastInsertId(); err != nil {
		return Book{}, fmt.Errorf("library: insert book: %w", err)
	}

	path := s.path(b.UserID, b.ID)
	if err := writeFile(path, content); err != nil {
		return Book{}, fmt.Errorf("library: write content: %w", err)
	}
	if err := tx.Commit(); err != nil {
		os.Remove(path)
		return Book{}, fmt.Errorf("library: create: %w", err)
	}
	return b, nil
}

// isUniqueViolation reports whether err is a SQLite UNIQUE constraint error.
func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}

// writeFile writes content to path atomically via a temp file in the
// same directory; no partial file remains on failure.
func writeFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(content)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// scan reads one book row.
func scan(row interface{ Scan(...any) error }) (Book, error) {
	var b Book
	var created, updated, videoName string
	var videoMs int64
	err := row.Scan(&b.ID, &b.UserID, &b.WorkspaceID, &b.Language, &b.Title, &b.Author, &b.Source, &b.SourceID,
		&b.SourceURL, &b.Attribution, &b.LicenseNote, &b.ChapterCount, &b.Position, &created, &updated, &videoName, &videoMs)
	if err != nil {
		return Book{}, err
	}
	b.Video = VideoOf(videoName, videoMs)
	if b.CreatedAt, err = time.Parse(time.RFC3339, created); err != nil {
		return Book{}, fmt.Errorf("library: parse created_at %q: %w", created, err)
	}
	b.UpdatedAt = stampOr(updated, b.CreatedAt)
	return b, nil
}

// workspaceLanguage returns the language of one of the user's
// workspaces, or ErrWorkspaceNotFound.
func workspaceLanguage(ctx context.Context, q dbx.Querier, userID, workspaceID int64) (string, error) {
	var language string
	err := q.QueryRowContext(ctx,
		`SELECT language FROM workspaces WHERE id = ? AND user_id = ?`, workspaceID, userID).Scan(&language)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrWorkspaceNotFound
	}
	if err != nil {
		return "", fmt.Errorf("library: workspace %d: %w", workspaceID, err)
	}
	return language, nil
}

// WorkspaceLanguage returns the language of one of the user's
// workspaces, or ErrWorkspaceNotFound.
func (s Store) WorkspaceLanguage(ctx context.Context, userID, workspaceID int64) (string, error) {
	return workspaceLanguage(ctx, s.DB, userID, workspaceID)
}

// HasSource reports whether one of the user's workspaces already holds
// the work (source, sourceID): one lookup on the dedupe key.
func (s Store) HasSource(ctx context.Context, userID, workspaceID int64, source, sourceID string) (bool, error) {
	var has bool
	err := s.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM library_books
		WHERE workspace_id = ? AND source = ? AND source_id = ? AND source_id <> '' AND user_id = ?)`,
		workspaceID, source, sourceID, userID).Scan(&has)
	if err != nil {
		return false, fmt.Errorf("library: has source: %w", err)
	}
	return has, nil
}

// List returns the user's books of one workspace, or of all the user's
// workspaces when workspaceID is 0, oldest first. Another user's
// workspace lists nothing.
func (s Store) List(ctx context.Context, userID, workspaceID int64) ([]Book, error) {
	query, args := `SELECT `+columns+` FROM library_books b WHERE user_id = ? AND `+liveSQL("b")+` ORDER BY id`, []any{userID}
	if workspaceID != 0 {
		query = `SELECT ` + columns + ` FROM library_books b WHERE user_id = ? AND workspace_id = ? AND ` + liveSQL("b") + ` ORDER BY id`
		args = append(args, workspaceID)
	}
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("library: list: %w", err)
	}
	defer rows.Close()
	books := []Book{}
	for rows.Next() {
		b, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("library: list: %w", err)
		}
		books = append(books, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("library: list: %w", err)
	}
	return books, nil
}

// Get returns one of the user's books, or ErrNotFound.
func (s Store) Get(ctx context.Context, userID, id int64) (Book, error) {
	b, err := scan(s.DB.QueryRowContext(ctx,
		`SELECT `+columns+` FROM library_books b WHERE user_id = ? AND id = ? AND `+liveSQL("b"), userID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Book{}, ErrNotFound
	}
	if err != nil {
		return Book{}, fmt.Errorf("library: get %d: %w", id, err)
	}
	return b, nil
}

// Chapter returns chapter n (zero-based) of one of the user's books;
// a missing book or an n out of range is ErrNotFound.
func (s Store) Chapter(ctx context.Context, userID, id int64, n int) (Chapter, error) {
	b, err := s.Get(ctx, userID, id)
	if err != nil {
		return Chapter{}, err
	}
	if n < 0 || n >= b.ChapterCount {
		return Chapter{}, ErrNotFound
	}
	owner, content := userID, id
	if b.Source == SourceShared {
		if s.Linked == nil {
			return Chapter{}, ErrNotFound
		}
		if owner, content, err = s.Linked(ctx, userID, b); err != nil {
			return Chapter{}, err
		}
	}
	data, err := os.ReadFile(s.path(owner, content))
	if err != nil {
		return Chapter{}, fmt.Errorf("library: read book %d: %w", id, err)
	}
	var chapters []Chapter
	if err := json.Unmarshal(data, &chapters); err != nil {
		return Chapter{}, fmt.Errorf("library: decode book %d: %w", id, err)
	}
	if n >= len(chapters) {
		return Chapter{}, ErrNotFound
	}
	return chapters[n], nil
}

// SetPosition stores the reader's position in one of the user's books;
// a position over MaxPositionLen bytes is ErrPositionTooLong.
func (s Store) SetPosition(ctx context.Context, userID, id int64, position string) error {
	if err := checkPosition(position); err != nil {
		return err
	}
	res, err := s.DB.ExecContext(ctx,
		`UPDATE library_books SET position = ?, updated_at = ? WHERE user_id = ? AND id = ?`,
		position, nowStamp(), userID, id)
	if err != nil {
		return fmt.Errorf("library: set position %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("library: set position %d: %w", id, err)
	} else if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes one of the user's books: its row, its bookmarks and
// highlights (in the same transaction), its content file and its derived files. The user's
// sentences saved from it keep their title and place without the book
// (#280, sentences.DetachBooks, same transaction).
func (s Store) Delete(ctx context.Context, userID, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("library: delete %d: %w", id, err)
	}
	defer tx.Rollback()
	// Children first (logged with the book's workspace), then the book.
	const book = `SELECT id FROM library_books WHERE user_id = ?1 AND id = ?2`
	for _, c := range childCollections {
		if err := logDeletions(ctx, tx, c.name, `SELECT ?1, b.workspace_id, x.id FROM `+c.table+` x
			JOIN library_books b ON b.id = x.book_id WHERE b.user_id = ?1 AND b.id = ?2`, userID, id); err != nil {
			return fmt.Errorf("library: delete %d: %w", id, err)
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM `+c.table+` WHERE book_id IN (`+book+`)`, userID, id); err != nil {
			return fmt.Errorf("library: delete %s %d: %w", c.name, id, err)
		}
	}
	if err := forgetShares(ctx, tx, book, userID, id); err != nil {
		return fmt.Errorf("library: delete %d: %w", id, err)
	}
	if err := logDeletions(ctx, tx, "books", `SELECT user_id, workspace_id, id FROM library_books WHERE user_id = ?1 AND id = ?2`, userID, id); err != nil {
		return fmt.Errorf("library: delete %d: %w", id, err)
	}
	res, err := tx.ExecContext(ctx,
		`DELETE FROM library_books WHERE user_id = ? AND id = ?`, userID, id)
	if err != nil {
		return fmt.Errorf("library: delete %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("library: delete %d: %w", id, err)
	} else if n == 0 {
		return ErrNotFound
	}
	if err := sentences.DetachBooks(ctx, tx, userID, []int64{id}); err != nil {
		return fmt.Errorf("library: delete %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("library: delete %d: %w", id, err)
	}
	// A failed file removal after the row delete can leave an orphan file;
	// a reused id overwrites it.
	if err := os.Remove(s.path(userID, id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("library: delete content %d: %w", id, err)
	}
	return s.removeDerived(userID, id)
}

// DeleteWorkspaceBooks deletes, inside the caller's transaction, every
// book of one of userID's workspaces with its bookmarks and highlights,
// detaches the user's sentences saved from them (#280), and returns the deleted book ids in id order. The content files stay:
// the caller removes them with RemoveContent once the transaction has
// committed, so a rollback never loses a book's text. Another user's
// workspace deletes nothing.
func DeleteWorkspaceBooks(ctx context.Context, tx *sql.Tx, userID, workspaceID int64) ([]int64, error) {
	// Children first, while the book rows still say which books they are;
	// every removed row is logged in library_deletions on the same tx.
	const books = `SELECT id FROM library_books WHERE user_id = ?1 AND workspace_id = ?2`
	for _, c := range childCollections {
		if err := logDeletions(ctx, tx, c.name, `SELECT ?1, ?2, id FROM `+c.table+` WHERE book_id IN (`+books+`)`, userID, workspaceID); err != nil {
			return nil, fmt.Errorf("library: delete workspace %d %s: %w", workspaceID, c.table, err)
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM `+c.table+` WHERE book_id IN (`+books+`)`, userID, workspaceID); err != nil {
			return nil, fmt.Errorf("library: delete workspace %d %s: %w", workspaceID, c.table, err)
		}
	}
	if err := forgetShares(ctx, tx, books, userID, workspaceID); err != nil {
		return nil, fmt.Errorf("library: delete workspace %d shares: %w", workspaceID, err)
	}
	if err := logDeletions(ctx, tx, "books", `SELECT ?1, ?2, id FROM library_books WHERE user_id = ?1 AND workspace_id = ?2`, userID, workspaceID); err != nil {
		return nil, fmt.Errorf("library: delete workspace %d books: %w", workspaceID, err)
	}
	rows, err := tx.QueryContext(ctx,
		`DELETE FROM library_books WHERE user_id = ?1 AND workspace_id = ?2 RETURNING id`, userID, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("library: delete workspace %d books: %w", workspaceID, err)
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("library: delete workspace %d books: %w", workspaceID, err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("library: delete workspace %d books: %w", workspaceID, err)
	}
	slices.Sort(ids)
	if err := sentences.DetachBooks(ctx, tx, userID, ids); err != nil {
		return nil, fmt.Errorf("library: delete workspace %d books: %w", workspaceID, err)
	}
	return ids, nil
}

// RemoveContent removes the content files (and derived files) of the user's books ids, the
// second half of DeleteWorkspaceBooks. A missing file is not an error;
// every other failure is reported, joined, after trying all of them.
func (s Store) RemoveContent(userID int64, ids []int64) error {
	var errs []error
	for _, id := range ids {
		if err := os.Remove(s.path(userID, id)); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("library: remove content %d: %w", id, err))
		}
		if err := s.removeDerived(userID, id); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// childCollections are the rows that hang off a book, by deletion-log
// collection name and table.
var childCollections = []struct{ name, table string }{
	{"bookmarks", "library_bookmarks"},
	{"highlights", "library_highlights"},
}

// logDeletions records, in the caller's transaction, one library_deletions
// row per (user_id, workspace_id, row id) that rowsQuery selects, before
// the caller deletes those rows. The live tables keep hard deletes; the
// log is what a delta sync pages for tombstones (migration 038). Ids are
// never reused (AUTOINCREMENT), so (collection, row_id) is unique; a
// conflict (an id restored verbatim, then deleted again) refreshes the row.
func logDeletions(ctx context.Context, q dbx.Execer, collection, rowsQuery string, args ...any) error {
	_, err := q.ExecContext(ctx, `INSERT INTO library_deletions (user_id, workspace_id, row_id, collection, deleted_at)
		SELECT d.*, '`+collection+`', '`+nowStamp()+`' FROM (`+rowsQuery+`) d WHERE true
		ON CONFLICT (collection, row_id) DO UPDATE SET user_id = excluded.user_id,
			workspace_id = excluded.workspace_id, deleted_at = excluded.deleted_at`, args...)
	if err != nil {
		return fmt.Errorf("log %s deletions: %w", collection, err)
	}
	return nil
}

// nowStamp is the write stamp of a library row: RFC 3339 UTC seconds.
func nowStamp() string { return time.Now().UTC().Format(time.RFC3339) }

// stampOr parses a stored stamp; an empty or unreadable one (a row from
// before migration 038 backfilled nothing) falls back to fallback.
func stampOr(s string, fallback time.Time) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return fallback
	}
	return t
}

// StripBidi drops the bidirectional formatting characters (marks,
// embeddings, overrides, isolates) from a title or an author (#324): text
// a parser read from an upload never reorders the interface around it.
func StripBidi(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\u061C' || r == '\u200E' || r == '\u200F' || (r >= '\u202A' && r <= '\u202E') || (r >= '\u2066' && r <= '\u2069') {
			return -1
		}
		return r
	}, s)
}
