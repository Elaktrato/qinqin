// Package shareddecks holds shared decks (#142, docs/contracts/shared-decks/):
// a deck a learner publishes on the server as a list of words (no dictionary
// text), with its licence, author, source id and version; the deck file
// that moves it to another server; who sees it; and the resolution of its
// words against this server's dictionaries. The copy into a learner's own
// deck is planned by the client (the add-to-deck plan) and pushed through
// sync.
package shareddecks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The deck file's format and limits (deck-file.json "limits").
const (
	Format         = "qinqin-deck"
	FormatVersion  = 1
	MaxWords       = 2000
	MaxName        = 100
	MaxDescription = 2000
	MaxLevel       = 40
	MaxAuthor      = 100
	MaxWritten     = 100
	MaxReading     = 100
	MaxFileBytes   = 1 << 20
)

// Licences are the licences a deck may carry (SPDX ids).
var Licences = []string{"CC-BY-4.0", "CC-BY-SA-4.0", "CC0-1.0"}

// CardTypes are the opt-in card kinds a deck may switch on, in kind order
// (cards/README.md).
var CardTypes = []string{"reverse", "cloze", "listening", "dictation", "speaking"}

// Word is one word of a deck: its written form and, optionally, the reading
// it is pinned to.
type Word struct {
	Written string `json:"written"`
	Reading string `json:"reading"`
}

// File is a deck file (and the deck part of the preview answer).
type File struct {
	Format        string   `json:"format"`
	FormatVersion int      `json:"formatVersion"`
	SourceID      string   `json:"sourceId"`
	Version       int      `json:"version"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Language      string   `json:"language"`
	Level         string   `json:"level"`
	Licence       string   `json:"licence"`
	Author        string   `json:"author"`
	CardTypes     []string `json:"cardTypes"`
	Words         []Word   `json:"words"`
}

// ErrInvalid is a deck file or deck outside the contract; the message says why.
var ErrInvalid = errors.New("shareddecks: invalid deck")

func invalid(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, a...))
}

var (
	sourceIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
	languagePattern = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{1,8})*$`)
)

// ValidSourceID reports whether s is a source id (32 lower-case hex digits).
func ValidSourceID(s string) bool { return sourceIDPattern.MatchString(s) }

// CleanText trims s and checks it: at most max characters, at least one
// when required, no control characters (a line break only when multiline).
func CleanText(s string, max int, required, multiline bool) (string, bool) {
	s = strings.TrimSpace(s)
	if (required && s == "") || utf8.RuneCountInString(s) > max || !utf8.ValidString(s) {
		return "", false
	}
	for _, r := range s {
		if unicode.IsControl(r) && !(multiline && r == '\n') {
			return "", false
		}
	}
	return s, true
}

// CleanCardTypes keeps the known opt-in kinds, once each, in kind order.
func CleanCardTypes(kinds []string) []string {
	out := []string{}
	for _, k := range CardTypes {
		if slices.Contains(kinds, k) {
			out = append(out, k)
		}
	}
	return out
}

// CleanWords trims the words, checks them and keeps a repeated word (the
// same written form and reading) once.
func CleanWords(words []Word) ([]Word, error) {
	if len(words) == 0 {
		return nil, invalid("a deck needs at least one word")
	}
	if len(words) > MaxWords {
		return nil, invalid("a deck holds at most %d words", MaxWords)
	}
	seen := map[Word]bool{}
	out := make([]Word, 0, len(words))
	for _, w := range words {
		written, ok1 := CleanText(w.Written, MaxWritten, true, false)
		reading, ok2 := CleanText(w.Reading, MaxReading, false, false)
		if !ok1 || !ok2 {
			return nil, invalid("every word needs a written form of 1 to %d characters and a reading of at most %d", MaxWritten, MaxReading)
		}
		k := Word{Written: written, Reading: reading}
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	return out, nil
}

// fileWire is a file as read: pointers tell a missing member from a zero.
type fileWire struct {
	Format        *string          `json:"format"`
	FormatVersion *json.Number     `json:"formatVersion"`
	SourceID      *string          `json:"sourceId"`
	Version       *json.Number     `json:"version"`
	Name          *string          `json:"name"`
	Description   *string          `json:"description"`
	Language      *string          `json:"language"`
	Level         *string          `json:"level"`
	Licence       *string          `json:"licence"`
	Author        *string          `json:"author"`
	CardTypes     *json.RawMessage `json:"cardTypes"`
	Words         *[]struct {
		Written *string `json:"written"`
		Reading *string `json:"reading"`
	} `json:"words"`
}

func positiveInt(n *json.Number) (int, bool) {
	if n == nil {
		return 0, false
	}
	v, err := n.Int64()
	if err != nil || v < 1 || v > 1<<31-1 {
		return 0, false
	}
	return int(v), true
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// ParseFile reads a deck file (deck-file.json): unknown members are
// ignored, everything else is checked and normalised.
func ParseFile(raw []byte) (File, error) {
	if len(raw) > MaxFileBytes {
		return File{}, invalid("a deck file is at most %d bytes", MaxFileBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var w fileWire
	if err := dec.Decode(&w); err != nil {
		return File{}, invalid("not a deck file")
	}
	if str(w.Format) != Format {
		return File{}, invalid("not a qinqin deck file")
	}
	if v, ok := positiveInt(w.FormatVersion); !ok || v != FormatVersion {
		return File{}, invalid("a deck file of a newer version")
	}
	f := File{Format: Format, FormatVersion: FormatVersion, SourceID: str(w.SourceID)}
	if !ValidSourceID(f.SourceID) {
		return File{}, invalid("sourceId must be 32 lower-case hex digits")
	}
	var ok bool
	if f.Version, ok = positiveInt(w.Version); !ok {
		return File{}, invalid("version must be a whole number from 1")
	}
	var cardTypes []string
	if w.CardTypes != nil {
		if err := json.Unmarshal(*w.CardTypes, &cardTypes); err != nil {
			return File{}, invalid("cardTypes must be a list of card kinds")
		}
	}
	f.CardTypes = CleanCardTypes(cardTypes)
	f.Language = str(w.Language)
	if !languagePattern.MatchString(f.Language) {
		return File{}, invalid("language must be a language code")
	}
	f.Licence = str(w.Licence)
	if !slices.Contains(Licences, f.Licence) {
		return File{}, invalid("licence must be one of %s", strings.Join(Licences, ", "))
	}
	if err := f.cleanMeta(w.Name, w.Description, w.Level, w.Author); err != nil {
		return File{}, err
	}
	if w.Words == nil {
		return File{}, invalid("a deck needs words")
	}
	words := make([]Word, 0, len(*w.Words))
	for _, x := range *w.Words {
		if x.Written == nil {
			return File{}, invalid("every word needs a written form")
		}
		words = append(words, Word{Written: *x.Written, Reading: str(x.Reading)})
	}
	var err error
	if f.Words, err = CleanWords(words); err != nil {
		return File{}, err
	}
	return f, nil
}

// cleanMeta sets the name, description, level and author from their wire
// values (nil: missing).
func (f *File) cleanMeta(name, description, level, author *string) error {
	var ok [4]bool
	f.Name, ok[0] = CleanText(str(name), MaxName, true, false)
	f.Description, ok[1] = CleanText(str(description), MaxDescription, false, true)
	f.Level, ok[2] = CleanText(str(level), MaxLevel, false, false)
	f.Author, ok[3] = CleanText(str(author), MaxAuthor, true, false)
	switch {
	case !ok[0]:
		return invalid("name must be 1 to %d characters", MaxName)
	case !ok[1]:
		return invalid("description must be at most %d characters", MaxDescription)
	case !ok[2]:
		return invalid("level must be at most %d characters", MaxLevel)
	case !ok[3]:
		return invalid("author must be 1 to %d characters", MaxAuthor)
	}
	return nil
}
