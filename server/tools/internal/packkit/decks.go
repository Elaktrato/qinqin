package packkit

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"qinqin/internal/deckpacks"
)

// ThemeDecks is a theme-decks.json, the reviewed source of a language's theme deck pack (ru-decks #726, pt-decks
// #750, es-decks #207): each deck's id, titles, note and its words as the word pack's entry keys.
type ThemeDecks struct {
	Decks []ThemeDeck `json:"decks"`
}

// ThemeDeck is one deck of a theme-decks.json.
type ThemeDeck struct {
	ID    string            `json:"id"`
	Title map[string]string `json:"title"`
	Note  map[string]string `json:"note,omitempty"`
	Words []string          `json:"words"`
}

// ParseThemeDecks reads a theme-decks.json.
func ParseThemeDecks(src []byte) (ThemeDecks, error) {
	var td ThemeDecks
	if err := json.Unmarshal(src, &td); err != nil {
		return ThemeDecks{}, fmt.Errorf("theme-decks.json: %w", err)
	}
	return td, nil
}

// DecksFile is the decks.json of a deck pack (format decks-json, docs/contracts/deck-packs/) for the language and the
// decks of td: version 1, the decks in source order, each deck's members before its entries and one entry per line, so
// a change shows as a line diff. entry makes a deck word's entry from its key (an error stops the file); a word twice in
// one deck is refused. The file must parse as a deck pack (deckpacks.Parse).
func DecksFile(language string, td ThemeDecks, entry func(d ThemeDeck, key string) (deckpacks.Entry, error)) ([]byte, error) {
	var b strings.Builder
	b.WriteString("{\n  \"version\": 1,\n  \"language\": \"" + language + "\",\n  \"decks\": [\n")
	for i, d := range td.Decks {
		head := map[string]any{"id": d.ID, "title": d.Title}
		if d.Note != nil {
			head["note"] = d.Note
		}
		hb, err := Marshal(head, "")
		if err != nil {
			return nil, err
		}
		b.WriteString("    " + strings.TrimSuffix(strings.TrimSpace(string(hb)), "}") + ",\"entries\":[\n")
		seen := map[string]bool{}
		for j, k := range d.Words {
			e, err := entry(d, k)
			if err != nil {
				return nil, err
			}
			if seen[k] {
				return nil, fmt.Errorf("theme-decks.json: deck %s: %s twice", d.ID, k)
			}
			seen[k] = true
			eb, err := Marshal(e, "")
			if err != nil {
				return nil, err
			}
			b.WriteString("      " + strings.TrimSpace(string(eb)))
			if j < len(d.Words)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString("    ]}")
		if i < len(td.Decks)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("  ]\n}\n")
	data := []byte(b.String())
	if _, err := deckpacks.Parse(data); err != nil {
		return nil, err
	}
	return data, nil
}

// ReadEntries reads a pack file of the shape {"entries": [...]}, such as a dictionary.json or a glosses.json.
func ReadEntries[T any](path string) ([]T, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Entries []T `json:"entries"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f.Entries, nil
}
