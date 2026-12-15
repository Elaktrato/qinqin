package backup

// The library books of a personal backup: written by Export (moved out of export.go for its size budget, #470).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

// writeBooks writes library/books.json and every book's content file
// (copied byte for byte), and returns the book ids.
func writeBooks(ctx context.Context, tx *sql.Tx, a *archiveWriter, dataDir string, userID int64) ([]int64, error) {
	books := []Book{}
	rs, err := tx.QueryContext(ctx, `SELECT id, workspace_id, language, title, author, source, source_id, source_url,
		attribution, license_note, chapter_count, position, created_at, video_name, video_ms FROM library_books
		WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, fmt.Errorf("backup: books: %w", err)
	}
	for rs.Next() {
		var b Book
		if err := rs.Scan(&b.ID, &b.WorkspaceID, &b.Language, &b.Title, &b.Author, &b.Source, &b.SourceID, &b.SourceURL,
			&b.Attribution, &b.LicenseNote, &b.ChapterCount, &b.Position, &b.CreatedAt, &b.VideoName, &b.VideoMs); err != nil {
			rs.Close()
			return nil, err
		}
		books = append(books, b)
	}
	if err := closeRows(rs); err != nil {
		return nil, err
	}
	if err := a.jsonFile(NameBooks, books); err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(books))
	for _, b := range books {
		ids = append(ids, b.ID)
		// Only integer ids build the path.
		f, err := os.Open(filepath.Join(dataDir, "books", strconv.FormatInt(userID, 10), strconv.FormatInt(b.ID, 10)+".json"))
		if errors.Is(err, os.ErrNotExist) {
			continue // the text is gone on the source too; the metadata still travels
		}
		if err != nil {
			return nil, fmt.Errorf("backup: book %d: %w", b.ID, err)
		}
		if st, serr := f.Stat(); serr == nil && st.Size() > capBook {
			f.Close()
			return nil, ErrTooLargeToRestore
		}
		o, err := a.begin(BookName(b.ID))
		if err != nil {
			f.Close()
			return nil, err
		}
		_, cerr := io.Copy(o.bw, f)
		f.Close()
		if cerr != nil {
			return nil, fmt.Errorf("backup: book %d: %w", b.ID, cerr)
		}
		if err := o.finish(); err != nil {
			return nil, err
		}
	}
	return ids, nil
}
