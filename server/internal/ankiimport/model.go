// Package ankiimport reads an Anki export (#60, docs/contracts/anki-import/):
// an Anki package (.apkg, .colpkg: a zip holding a SQLite collection) or a
// text file (Anki's "Notes in Plain Text" export, any CSV or TSV), maps
// each note to a dictionary entry and writes the matched notes as qinqin
// cards with their review history as review events.
//
// Every file is untrusted: the zip passes the intake's archive rules, only
// the collection member is read, the collection is opened read-only from a
// temporary copy, and every count and size is bounded (limits below).
package ankiimport

import (
	"errors"
	"fmt"
)

// Limits of one import (docs/contracts/anki-import/README.md "Limits").
const (
	MaxNotes       = 50_000
	MaxCards       = 100_000
	MaxReviews     = 500_000
	MaxNoteTypes   = 200
	MaxDecks       = 1_000
	MaxColumns     = 64       // fields of a note type, columns of a text file
	MaxFieldsBytes = 64 << 10 // a note's fields together (a text file's cell)
	MaxWordRunes   = 64       // a written form or reading longer than this is not a word
	// MaxCollectionBytes caps the collection as read (after zstd).
	MaxCollectionBytes = 256 << 20
	// maxModelsBytes caps the note types' JSON of a schema 11 collection.
	maxModelsBytes = 16 << 20
)

// Formats of a file.
const (
	FormatAPKG = "apkg"
	FormatCSV  = "csv"
)

// Error codes (docs/contracts/auth/errors.json).
const (
	CodeEmpty      = "anki_import_empty"
	CodeUnreadable = "anki_import_unreadable"
	CodeTooLarge   = "anki_import_too_large"
)

// Error is a file the import refuses; Code is the answer's error code and
// Message a sentence for the learner.
type Error struct {
	Code    string
	Message string
	Err     error
}

// Error names the code and the message, and the cause when there is one.
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("anki import: %s: %s: %v", e.Code, e.Message, e.Err)
	}
	return "anki import: " + e.Code + ": " + e.Message
}

// Unwrap returns the cause, if any.
func (e *Error) Unwrap() error { return e.Err }

func unreadable(msg string, err error) error {
	return &Error{Code: CodeUnreadable, Message: msg, Err: err}
}

func tooLarge(msg string) error { return &Error{Code: CodeTooLarge, Message: msg} }

var errEmpty = &Error{Code: CodeEmpty, Message: "The file holds no notes."}

// IsError reports whether err is a refusal of the file (not a server fault).
func IsError(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}

// Collection is what an import reads of a file.
type Collection struct {
	Format string
	// HTML: the fields hold HTML (every Anki package; a text file says so).
	HTML bool
	// SchedV1: the collection used Anki's v1 scheduler (three learning buttons).
	SchedV1   bool
	NoteTypes []NoteType
	// Decks are the deck names by id; Notes' cards name them.
	Decks map[int64]string
	Notes []Note
	// Media counts the media files the package carries (never read).
	Media int
}

// DeckName is the name of deck id ("" when unknown or none).
func (c *Collection) DeckName(id int64) string { return c.Decks[id] }

// NoteType is an Anki note type (a "model").
type NoteType struct {
	// ID is the Anki note type id as text ("csv" for a text file).
	ID        string
	Name      string
	Cloze     bool
	Fields    []string
	SortField int
}

// Note is one Anki note.
type Note struct {
	// ID is Anki's note id: its creation time in milliseconds (0 for a text file).
	ID   int64
	GUID string
	// Type indexes NoteTypes.
	Type   int
	Fields []string
	Tags   []string
	Cards  []Card
}

// Card is one Anki card of a note.
type Card struct {
	ID     int64
	Ord    int
	DeckID int64
	// New: Anki shows the card as new (type 0).
	New       bool
	Suspended bool
	Revlog    []Revlog
}

// Revlog is one row of Anki's review log.
type Revlog struct {
	ID     int64 `json:"id"`
	Ease   int   `json:"ease"`
	Ivl    int   `json:"ivl"`
	Factor int   `json:"factor"`
	Time   int   `json:"time"`
	Type   int   `json:"type"`
}
