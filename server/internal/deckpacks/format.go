// Package deckpacks stores deck packs (#726): ready-made word lists a
// project writes for one language — themes such as numbers, family or false
// friends — shown under Ready-made decks beside the level and starter decks.
// A deck pack is not a level scheme: its words get no level badge, join no
// character map and may sit in several decks (Russian plan, ruling R17.1).
// The pack's decks.json is stored as imported, like a course; a deck's words
// are resolved against the installed dictionaries when it is asked for
// (Resolve), so the pack may be installed before or after its dictionary.
// Format and routes: docs/contracts/deck-packs/README.md.
package deckpacks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"unicode/utf8"
)

// Limits of decks.json (docs/contracts/deck-packs/README.md, "Limits").
const (
	// MaxFileBytes caps decks.json.
	MaxFileBytes = 1 << 20
	// MaxDecks caps the decks of a pack.
	MaxDecks = 64
	// MaxEntries caps the words of one deck.
	MaxEntries = 1000
	// maxTitleBytes caps a deck title in one language.
	maxTitleBytes = 200
	// maxNoteBytes caps a deck note in one language.
	maxNoteBytes = 600
	// maxFieldBytes caps an entry's form, reading and key.
	maxFieldBytes = 200
)

var (
	deckIDPattern  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)
	languageRe     = regexp.MustCompile(`^[a-z]{2,3}$`)
	titleLanguage  = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$`)
	errNoEnglish   = errors.New("a title without English")
	errEmptyTitle  = errors.New("an empty title")
	errLongTitle   = errors.New("a text too long")
	errTitleLocale = errors.New("a title in an unknown language")
)

// Title is a deck's title per interface language: "en" is required, the
// client shows its own language's and falls back to English.
type Title map[string]string

// Entry is one word of a deck: the dictionary entry key when the language's
// dictionary keys its words (ru-words: "<stressed form>|<part of speech>"),
// and the written form with an optional reading, which resolve the word
// when no live entry has the key.
type Entry struct {
	Key     string `json:"key,omitempty"`
	Form    string `json:"form"`
	Reading string `json:"reading,omitempty"`
}

// Deck is one deck of a pack, its words in study order, with an optional
// note (per interface language, "en" required) that the deck's page shows
// above its words.
type Deck struct {
	ID      string  `json:"id"`
	Title   Title   `json:"title"`
	Note    Title   `json:"note,omitempty"`
	Entries []Entry `json:"entries"`
}

// File is a parsed decks.json.
type File struct {
	Version  int    `json:"version"`
	Language string `json:"language"`
	Decks    []Deck `json:"decks"`
}

// Parse reads and checks decks.json: version 1, a language code, 1 to
// MaxDecks decks with distinct ids, an English title each and 1 to
// MaxEntries words, every word with a form; unknown members are refused.
func Parse(raw []byte) (*File, error) {
	if len(raw) > MaxFileBytes {
		return nil, errors.New("decks: decks.json is larger than 1 MiB")
	}
	if !utf8.Valid(raw) {
		return nil, errors.New("decks: decks.json is not UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var f File
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("decks: %v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("decks: data after the decks")
	}
	if err := f.check(); err != nil {
		return nil, fmt.Errorf("decks: %w", err)
	}
	return &f, nil
}

func (f *File) check() error {
	if f.Version != 1 {
		return fmt.Errorf("version %d, want 1", f.Version)
	}
	if !languageRe.MatchString(f.Language) {
		return fmt.Errorf("language %q", f.Language)
	}
	if len(f.Decks) == 0 || len(f.Decks) > MaxDecks {
		return fmt.Errorf("%d decks, want 1 to %d", len(f.Decks), MaxDecks)
	}
	seen := map[string]bool{}
	for i, d := range f.Decks {
		if !deckIDPattern.MatchString(d.ID) {
			return fmt.Errorf("deck %d: id %q is not 1 to 40 of a-z, 0-9 and -", i+1, d.ID)
		}
		if seen[d.ID] {
			return fmt.Errorf("deck %q twice", d.ID)
		}
		seen[d.ID] = true
		if err := d.Title.check(maxTitleBytes); err != nil {
			return fmt.Errorf("deck %q: %w", d.ID, err)
		}
		if d.Note != nil {
			if err := d.Note.check(maxNoteBytes); err != nil {
				return fmt.Errorf("deck %q: note: %w", d.ID, err)
			}
		}
		if len(d.Entries) == 0 || len(d.Entries) > MaxEntries {
			return fmt.Errorf("deck %q: %d words, want 1 to %d", d.ID, len(d.Entries), MaxEntries)
		}
		for j, e := range d.Entries {
			if e.Form == "" {
				return fmt.Errorf("deck %q, word %d: no form", d.ID, j+1)
			}
			if len(e.Form) > maxFieldBytes || len(e.Reading) > maxFieldBytes || len(e.Key) > maxFieldBytes {
				return fmt.Errorf("deck %q, word %d: a form, reading or key longer than %d bytes", d.ID, j+1, maxFieldBytes)
			}
		}
	}
	return nil
}

func (t Title) check(maxBytes int) error {
	if t["en"] == "" {
		if _, ok := t["en"]; ok {
			return errEmptyTitle
		}
		return errNoEnglish
	}
	for k, v := range t {
		if !titleLanguage.MatchString(k) {
			return errTitleLocale
		}
		if v == "" {
			return errEmptyTitle
		}
		if len(v) > maxBytes {
			return fmt.Errorf("%w (%d bytes at most)", errLongTitle, maxBytes)
		}
	}
	return nil
}
