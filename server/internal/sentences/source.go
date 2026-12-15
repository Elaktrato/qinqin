package sentences

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"qinqin/internal/dbx"
	"qinqin/internal/model"
	"qinqin/internal/pack"
)

// Sentence sources (#280, docs/contracts/reader/sentence-sources.json): an
// own sentence saved from the reader keeps its book, chapter and the word's
// place, so the entry page can link back to it.

const (
	// SourceKindBook is the kind of a source in a library book.
	SourceKindBook = "book"
	// MaxSourceParagraph caps a source's paragraph index.
	MaxSourceParagraph = 100000
	// MaxSourceOffset caps a source's end offset, in code points of the
	// paragraph's plain text (the highlights' cap).
	MaxSourceOffset = 100000
	// MaxSourceTime caps a video line's time (#470): the longest video,
	// library.MaxVideoMs (library imports this package, so the value is
	// repeated; source_contract_test.go holds the two equal).
	MaxSourceTime = 100*60*60*1000 - 1
)

// ErrBadSource reports a source that is not a place in one of the caller's
// books of the entry's language.
var ErrBadSource = errors.New("sentences: the source is not a place in one of your books")

// SourceRequest is the source a client sends with a new sentence: the book,
// the chapter and paragraph (zero-based) and the word's code-point range
// [Start, End) in the paragraph.
type SourceRequest struct {
	BookID    int64 `json:"bookId"`
	Chapter   int   `json:"chapter"`
	Paragraph int   `json:"paragraph"`
	Start     int   `json:"start"`
	End       int   `json:"end"`
	// Time is the line's time on the video of a video text (#470), in
	// milliseconds; nil elsewhere.
	Time *int64 `json:"time,omitempty"`
}

// SourceBook is what CheckSource needs of the named book; nil when it is not
// one of the caller's (missing and another user's look the same).
type SourceBook struct {
	Language     string
	ChapterCount int
	Title        string
	// Video: the book is a video text (#470), whose lines may carry a time.
	Video bool
}

// CheckSource is the request rule (contract `check`): one of the caller's
// books, of the entry's language, a chapter it has, a paragraph within
// MaxSourceParagraph and 0 <= Start < End <= MaxSourceOffset; a time only
// in a video text, 0 <= Time <= MaxSourceTime. Anything else is ErrBadSource.
func CheckSource(src SourceRequest, book *SourceBook, entryLanguage string) error {
	switch {
	case book == nil,
		!strings.EqualFold(book.Language, entryLanguage),
		src.Chapter < 0 || src.Chapter >= book.ChapterCount,
		src.Paragraph < 0 || src.Paragraph > MaxSourceParagraph,
		src.Start < 0 || src.Start >= src.End || src.End > MaxSourceOffset,
		src.Time != nil && (!book.Video || *src.Time < 0 || *src.Time > MaxSourceTime):
		return ErrBadSource
	}
	return nil
}

// BookSource is the stored source of a checked request, with the book's title.
func BookSource(src SourceRequest, title string) model.SentenceSource {
	id := src.BookID
	out := model.SentenceSource{Kind: SourceKindBook, BookID: &id, Title: title,
		Chapter: src.Chapter, Paragraph: src.Paragraph, Start: src.Start, End: src.End}
	if src.Time != nil {
		t := *src.Time
		out.Time = &t
	}
	return out
}

// sourceColumns are the column values of a source (none: the zero values, a
// NULL book and a NULL time).
func sourceColumns(src *model.SentenceSource) (model.SentenceSource, any, any) {
	if src == nil {
		return model.SentenceSource{}, nil, nil
	}
	var book, tm any
	if src.BookID != nil {
		book = *src.BookID
	}
	if src.Time != nil {
		tm = *src.Time
	}
	return *src, book, tm
}

// ownBook is the stored source_book_id of a source: the book (first
// argument) only while it is still the user's (second argument). The handler
// checks the book first, but a delete can commit between that check and the
// write, after its detach ran; the statement itself then stores no book, as
// that detach would have (contract `detach`), so a sentence never names a
// book that is gone and a backup never holds a source it cannot restore.
const ownBook = `(SELECT id FROM library_books WHERE id = ? AND user_id = ?)`

// AdoptSource gives userID's own sentence sentenceID the source when it has
// none (contract `merge`: the same text saved again from a book); a sentence
// with a source keeps it and a pack or another user's sentence is untouched.
// It reports whether the row changed; a change moves updated_at, so the pull
// ships it.
func AdoptSource(ctx context.Context, sqlDB *sql.DB, userID, sentenceID int64, src model.SentenceSource) (bool, error) {
	cols, book, tm := sourceColumns(&src)
	res, err := sqlDB.ExecContext(ctx, `
		UPDATE sentences SET source_kind = ?, source_book_id = `+ownBook+`, source_title = ?, source_chapter = ?,
			source_paragraph = ?, source_start = ?, source_end = ?, source_time_ms = ?, updated_at = ?
		WHERE id = ? AND user_id = ? AND deleted_at IS NULL AND source_kind = ''`,
		cols.Kind, book, userID, cols.Title, cols.Chapter, cols.Paragraph, cols.Start, cols.End, tm, pack.Now(), sentenceID, userID)
	if err != nil {
		return false, fmt.Errorf("adopt source of sentence %d: %w", sentenceID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("adopt source of sentence %d: %w", sentenceID, err)
	}
	return n > 0, nil
}

// DetachBooks runs inside a book delete (the caller's transaction): userID's
// sentences from the books lose the book and keep their title and place
// (contract `detach`); updated_at moves, so the pull ships the change. Other
// users' sentences are never touched (a book is one user's).
func DetachBooks(ctx context.Context, tx dbx.Execer, userID int64, bookIDs []int64) error {
	const chunk = 500
	stamp := pack.Now()
	for start := 0; start < len(bookIDs); start += chunk {
		part := bookIDs[start:min(start+chunk, len(bookIDs))]
		args := make([]any, 0, len(part)+2)
		args = append(args, stamp, userID)
		marks := make([]string, len(part))
		for i, id := range part {
			marks[i] = "?"
			args = append(args, id)
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE sentences SET source_book_id = NULL, updated_at = ?
			WHERE user_id = ? AND source_book_id IN (`+strings.Join(marks, ",")+`)`, args...); err != nil {
			return fmt.Errorf("detach sentences of deleted books: %w", err)
		}
	}
	return nil
}
