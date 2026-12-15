package search

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"qinqin/internal/lookup"
)

// Answer is the body of GET /api/search/own (docs/contracts/search/README.md).
type Answer struct {
	Query    string      `json:"query"`
	Expanded []Expansion `json:"expanded"`
	Counts   Counts      `json:"counts"`
	Total    int         `json:"total"`
	Results  []Result    `json:"results"`
}

// Counts are the matching pieces per source.
type Counts struct {
	Journal  int `json:"journal"`
	Book     int `json:"book"`
	Note     int `json:"note"`
	Sentence int `json:"sentence"`
}

// Result is one matching piece as a client shows it.
type Result struct {
	Source     string   `json:"source"`
	Ref        string   `json:"ref"`
	Title      string   `json:"title"`
	Subtitle   string   `json:"subtitle"`
	Snippet    string   `json:"snippet"`
	Highlights [][2]int `json:"highlights"`
	Hits       int      `json:"hits"`
	Link       Link     `json:"link"`
}

// Link is where a result opens: Kind journal (JournalID), entry (EntryID)
// or book (BookID, Chapter, Paragraph, Start, End; Paragraph nil opens the
// chapter at its start).
type Link struct {
	Kind       string
	JournalID  string
	EntryID    int64
	BookID     int64
	Chapter    int
	Paragraph  *int
	Start, End int
}

type journalLink struct {
	Kind    string `json:"kind"`
	EntryID string `json:"entryId"`
}

type entryLink struct {
	Kind    string `json:"kind"`
	EntryID int64  `json:"entryId"`
}

type bookLink struct {
	Kind      string `json:"kind"`
	BookID    int64  `json:"bookId"`
	Chapter   int    `json:"chapter"`
	Paragraph *int   `json:"paragraph"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
}

// MarshalJSON writes the members of the link's kind.
func (l Link) MarshalJSON() ([]byte, error) {
	switch l.Kind {
	case "journal":
		return json.Marshal(journalLink{l.Kind, l.JournalID})
	case "entry":
		return json.Marshal(entryLink{l.Kind, l.EntryID})
	case "book":
		return json.Marshal(bookLink{l.Kind, l.BookID, l.Chapter, l.Paragraph, l.Start, l.End})
	}
	return nil, fmt.Errorf("search: link kind %q", l.Kind)
}

// UnmarshalJSON reads a link of any kind.
func (l *Link) UnmarshalJSON(raw []byte) error {
	var kind struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(raw, &kind); err != nil {
		return err
	}
	switch kind.Kind {
	case "journal":
		var j journalLink
		err := json.Unmarshal(raw, &j)
		*l = Link{Kind: j.Kind, JournalID: j.EntryID}
		return err
	case "entry":
		var e entryLink
		err := json.Unmarshal(raw, &e)
		*l = Link{Kind: e.Kind, EntryID: e.EntryID}
		return err
	case "book":
		var b bookLink
		err := json.Unmarshal(raw, &b)
		*l = Link{Kind: b.Kind, BookID: b.BookID, Chapter: b.Chapter, Paragraph: b.Paragraph, Start: b.Start, End: b.End}
		return err
	}
	return fmt.Errorf("search: link kind %q", kind.Kind)
}

// Request is one search of the caller's own content; Query is normalised
// (NormalizeQuery) and Language is the workspace's.
type Request struct {
	UserID, WorkspaceID int64
	Language            string
	Query               string
	Source              string
	Limit, Offset       int
}

// Run answers a search: the caller's queue is indexed first (a write is
// found by the next request), the query is expanded, the caller's pieces
// are matched and one page of them is turned into results.
func Run(ctx context.Context, sqlDB *sql.DB, svc lookup.Service, booksDir string, req Request) (Answer, error) {
	if err := (Indexer{DB: sqlDB, BooksDir: booksDir}).Drain(ctx, req.UserID); err != nil {
		return Answer{}, err
	}
	expanded, terms, err := Expand(ctx, svc, req.Language, req.Query)
	if err != nil {
		return Answer{}, err
	}
	found, err := Find(ctx, sqlDB, Query{UserID: req.UserID, WorkspaceID: req.WorkspaceID, Language: req.Language,
		Terms: terms, Source: req.Source, Limit: req.Limit, Offset: req.Offset})
	if err != nil {
		return Answer{}, err
	}
	ans := Answer{Query: req.Query, Expanded: expanded, Total: found.Total, Results: []Result{},
		Counts: Counts{Journal: found.Counts[SourceJournal], Book: found.Counts[SourceBook],
			Note: found.Counts[SourceNote], Sentence: found.Counts[SourceSentence]}}
	var entryIDs []int64
	for _, p := range found.Pieces {
		r, entry, err := result(ctx, sqlDB, req.UserID, p, terms)
		if errors.Is(err, sql.ErrNoRows) {
			continue // the content went since it was indexed
		}
		if err != nil {
			return Answer{}, err
		}
		if entry != 0 {
			entryIDs = append(entryIDs, entry)
		}
		ans.Results = append(ans.Results, r)
	}
	if len(entryIDs) > 0 {
		entries, err := svc.Lexicon.GetMany(ctx, entryIDs)
		if err != nil {
			return Answer{}, err
		}
		heads := map[string]string{}
		for _, e := range entries {
			heads[strconv.FormatInt(e.ID, 10)] = e.Headword()
		}
		for i, r := range ans.Results {
			if r.Source == SourceNote || r.Source == SourceSentence {
				id := r.Ref
				if r.Source == SourceSentence {
					id = strconv.FormatInt(r.Link.EntryID, 10)
				}
				ans.Results[i].Title = heads[id]
			}
		}
	}
	return ans, nil
}

// result is a piece as a result and, for a note or a sentence, its entry
// (whose headword is its title).
func result(ctx context.Context, sqlDB *sql.DB, userID int64, p Piece, terms []string) (Result, int64, error) {
	pass, ok := PassageOf(p.Title, p.Body, terms)
	if !ok {
		// Not reached: the index matches exactly what the passage rule does.
		pass = Passage{Snippet: firstLine(p.Body), Highlights: [][2]int{}}
	}
	r := Result{Source: p.Source, Ref: p.Ref, Snippet: pass.Snippet, Highlights: pass.Highlights, Hits: pass.Hits}
	switch p.Source {
	case SourceJournal:
		var date string
		err := sqlDB.QueryRowContext(ctx, `SELECT date, title FROM journal_entries
			WHERE user_id = ? AND id = ? AND workspace_id = (SELECT workspace_id FROM search_docs WHERE id = ?)`,
			userID, p.Ref, p.ID).Scan(&date, &r.Title)
		r.Subtitle = date
		r.Link = Link{Kind: "journal", JournalID: p.Ref}
		return r, 0, err
	case SourceBook:
		id, _ := strconv.ParseInt(p.Ref, 10, 64)
		err := sqlDB.QueryRowContext(ctx, `SELECT title FROM library_books WHERE id = ? AND user_id = ?`, id, userID).Scan(&r.Title)
		r.Subtitle = p.Title
		r.Link = Link{Kind: "book", BookID: id, Chapter: p.Part}
		if pl := pass.Place; pl != nil && pl.Line <= ReaderOffsetMax && pl.End <= ReaderOffsetMax {
			line := pl.Line
			r.Link.Paragraph, r.Link.Start, r.Link.End = &line, pl.Start, pl.End
		}
		return r, 0, err
	case SourceNote:
		id, _ := strconv.ParseInt(p.Ref, 10, 64)
		r.Link = Link{Kind: "entry", EntryID: id}
		return r, id, nil
	case SourceSentence:
		var (
			entry                     int64
			kind                      string
			book                      sql.NullInt64
			chapter, para, start, end int
		)
		err := sqlDB.QueryRowContext(ctx, `SELECT entry_id, source_kind, source_book_id, source_chapter, source_paragraph, source_start, source_end
			FROM sentences WHERE id = ? AND user_id = ?`, p.Ref, userID).Scan(&entry, &kind, &book, &chapter, &para, &start, &end)
		if err != nil {
			return r, 0, err
		}
		r.Link = Link{Kind: "entry", EntryID: entry}
		if kind == "book" && book.Valid && start < end && para <= ReaderOffsetMax && end <= ReaderOffsetMax {
			var mine int
			if err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM library_books WHERE id = ? AND user_id = ?`, book.Int64, userID).Scan(&mine); err == nil && mine == 1 {
				r.Link = Link{Kind: "book", BookID: book.Int64, Chapter: chapter, Paragraph: &para, Start: start, End: end, EntryID: entry}
			}
		}
		return r, entry, nil
	}
	return r, 0, fmt.Errorf("search: source %q", p.Source)
}

// firstLine is a body's first line, cut to twice Context code points.
func firstLine(body string) string {
	line, _, _ := strings.Cut(body, "\n")
	if rs := []rune(line); len(rs) > 2*Context {
		return string(rs[:2*Context]) + "…"
	}
	return line
}
