package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"qinqin/internal/deckpacks"
)

// The Portuguese theme decks (P17, #750): pt-decks, a deck pack of eight lists the project chose (survival words,
// numbers and time, family, food and the café, Portugal and Brazil, forms of address, false friends for English and
// for German speakers), reviewed by agents acting as native European Portuguese teachers (plugins/data/pt-decks/
// REVIEW.md). It uses the deck pack type of the Russian theme decks (R17, #726): theme-decks.json is the reviewed
// source, each deck's id, titles, note and its words as pt-words keys ("<word>|<part of speech>[|n]"); the decks
// command writes the pack's decks.json from it, and with --words checks every key against a pt-words build.
//
//go:embed theme-decks.json
var themeDecksJSON []byte

// ptBrDeck is the one deck that may hold Brazilian words (Portuguese plan, ruling 7): its words are pairs, the word of
// Portugal first and the Brazilian word for the same thing second.
const ptBrDeck = "pt-br"

const decksUsage = `usage (from server/):
  go run ./tools/portuguesepacks decks --out <decks.json> [--words <pt-words dir>]`

// themeDecks is theme-decks.json.
type themeDecks struct {
	Decks []struct {
		ID    string            `json:"id"`
		Title map[string]string `json:"title"`
		Note  map[string]string `json:"note,omitempty"`
		Words []string          `json:"words"`
	} `json:"decks"`
}

func runDecks(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("decks", flag.ContinueOnError)
	fs.SetOutput(out)
	var words, path string
	fs.StringVar(&words, "words", "", "the pt-words pack (a directory with dictionary.json) of a build: every key must be one of its words")
	fs.StringVar(&path, "out", "", "the decks.json to write (plugins/data/pt-decks/decks.json)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || path == "" {
		return fmt.Errorf("decks needs --out\n%s", decksUsage)
	}
	data, err := themeDecksFile(themeDecksJSON)
	if err != nil {
		return err
	}
	if words != "" {
		lines, err := readPackEntries[dictLine](filepath.Join(words, "dictionary.json"))
		if err != nil {
			return err
		}
		variety := map[string]string{}
		for _, l := range lines {
			variety[l.Key] = l.Attrs["variety"]
		}
		if err := checkDeckKeys(themeDecksJSON, func(k string) (string, bool) {
			v, ok := variety[k]
			return v, ok
		}); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "pt-decks: %s\n", path)
	return os.WriteFile(path, data, 0o644)
}

// themeDecksFile is the pack's decks.json for the source src: version 1, the decks in source order, each word as
// {key, form}, one word per line; it must parse as a deck pack (deckpacks.Parse).
func themeDecksFile(src []byte) ([]byte, error) {
	var td themeDecks
	if err := json.Unmarshal(src, &td); err != nil {
		return nil, fmt.Errorf("theme-decks.json: %w", err)
	}
	var b strings.Builder
	b.WriteString("{\n  \"version\": 1,\n  \"language\": \"pt\",\n  \"decks\": [\n")
	for i, d := range td.Decks {
		head := map[string]any{"id": d.ID, "title": d.Title}
		if d.Note != nil {
			head["note"] = d.Note
		}
		hb, err := marshalCompact(head)
		if err != nil {
			return nil, err
		}
		if d.ID == ptBrDeck && len(d.Words)%2 != 0 {
			return nil, fmt.Errorf("theme-decks.json: deck %s: %d words, want pairs", d.ID, len(d.Words))
		}
		// The deck's members before its entries, then one entry per line.
		b.WriteString("    " + strings.TrimSuffix(hb, "}") + ",\"entries\":[\n")
		seen := map[string]bool{}
		for j, k := range d.Words {
			form, _, ok := strings.Cut(k, "|")
			if !ok || form == "" {
				return nil, fmt.Errorf("theme-decks.json: deck %s: %q is no pt-words key (<word>|<part of speech>)", d.ID, k)
			}
			if seen[k] {
				return nil, fmt.Errorf("theme-decks.json: deck %s: %s twice", d.ID, k)
			}
			seen[k] = true
			eb, err := marshalCompact(deckpacks.Entry{Key: k, Form: form})
			if err != nil {
				return nil, err
			}
			b.WriteString("      " + eb)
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

// marshalCompact is v as one line of JSON, with no HTML escaping.
func marshalCompact(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSpace(buf.String()), nil
}

// checkDeckKeys fails on a deck word that is no word of pt-words (variety: the word's variety and whether the key is
// one), on a Brazilian word outside the Portugal and Brazil deck (Portuguese plan, ruling 7), and on a pair of that
// deck whose first word is Brazilian.
func checkDeckKeys(src []byte, variety func(key string) (string, bool)) error {
	var td themeDecks
	if err := json.Unmarshal(src, &td); err != nil {
		return err
	}
	var missing, brazil []string
	for _, d := range td.Decks {
		for i, k := range d.Words {
			v, ok := variety(k)
			switch {
			case !ok:
				missing = append(missing, d.ID+": "+k)
			case v == "BR" && (d.ID != ptBrDeck || i%2 == 0):
				brazil = append(brazil, d.ID+": "+k)
			}
		}
	}
	var errs []error
	if len(missing) > 0 {
		errs = append(errs, errors.New("theme-decks.json: no word of pt-words: "+strings.Join(missing, ", ")))
	}
	if len(brazil) > 0 {
		errs = append(errs, errors.New("theme-decks.json: a Brazilian word where a word of Portugal belongs: "+strings.Join(brazil, ", ")))
	}
	return errors.Join(errs...)
}
