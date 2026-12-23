package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"qinqin/internal/deckpacks"
	"qinqin/tools/internal/packkit"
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
		lines, err := packkit.ReadEntries[dictLine](filepath.Join(words, "dictionary.json"))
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

// themeDecksFile is the pack's decks.json for the source src (packkit.DecksFile): each word as {key, form}; the
// Portugal and Brazil deck must be pairs.
func themeDecksFile(src []byte) ([]byte, error) {
	td, err := packkit.ParseThemeDecks(src)
	if err != nil {
		return nil, err
	}
	for _, d := range td.Decks {
		if d.ID == ptBrDeck && len(d.Words)%2 != 0 {
			return nil, fmt.Errorf("theme-decks.json: deck %s: %d words, want pairs", d.ID, len(d.Words))
		}
	}
	return packkit.DecksFile("pt", td, func(d packkit.ThemeDeck, k string) (deckpacks.Entry, error) {
		form, _, ok := strings.Cut(k, "|")
		if !ok || form == "" {
			return deckpacks.Entry{}, fmt.Errorf("theme-decks.json: deck %s: %q is no pt-words key (<word>|<part of speech>)", d.ID, k)
		}
		return deckpacks.Entry{Key: k, Form: form}, nil
	})
}

// checkDeckKeys fails on a deck word that is no word of pt-words (variety: the word's variety and whether the key is
// one), on a Brazilian word outside the Portugal and Brazil deck (Portuguese plan, ruling 7), and on a pair of that
// deck whose first word is Brazilian.
func checkDeckKeys(src []byte, variety func(key string) (string, bool)) error {
	td, err := packkit.ParseThemeDecks(src)
	if err != nil {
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
