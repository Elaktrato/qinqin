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

// The Spanish theme decks (#207, Spanish plan): es-decks, a deck pack of eight lists the project chose (survival
// words, numbers and time, family, food and the bar, Spain and Latin America, forms of address, false friends for
// English and for German speakers), the Spanish of Spain taught (plugins/data/es-decks/REVIEW.md). It follows the
// Portuguese theme decks (pt-decks, #750): theme-decks.json is the source, each deck's id, titles, note and its words as
// es-words keys ("<word>|<part of speech>[|n]"); the decks command writes the pack's decks.json from it
// (packkit.DecksFile), and with --words checks every key against an es-words build.
//
//go:embed theme-decks.json
var themeDecksJSON []byte

// esLatamDeck is the one deck that may hold Latin American words: its words are pairs, the word of Spain first and a
// Latin American word for the same thing second, to be recognised.
const esLatamDeck = "es-latam"

const decksUsage = `usage (from server/):
  go run ./tools/spanishpacks decks --out <decks.json> [--words <es-words dir>]`

func runDecks(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("decks", flag.ContinueOnError)
	fs.SetOutput(out)
	var words, path string
	fs.StringVar(&words, "words", "", "the es-words pack (a directory with dictionary.json) of a build: every key must be one of its words")
	fs.StringVar(&path, "out", "", "the decks.json to write (plugins/data/es-decks/decks.json)")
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
		byKey := map[string]deckWord{}
		for _, l := range lines {
			byKey[l.Key] = deckWord{variety: l.Attrs["variety"], spelling: l.Attrs["spelling"]}
		}
		if err := checkDeckKeys(themeDecksJSON, func(k string) (deckWord, bool) {
			w, ok := byKey[k]
			return w, ok
		}); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "es-decks: %s\n", path)
	return os.WriteFile(path, data, 0o644)
}

// themeDecksFile is the pack's decks.json for the source src (packkit.DecksFile): each word as {key, form}, with no
// reading (the IPA comes from es-words); the Spain and Latin America deck must be pairs.
func themeDecksFile(src []byte) ([]byte, error) {
	td, err := packkit.ParseThemeDecks(src)
	if err != nil {
		return nil, err
	}
	for _, d := range td.Decks {
		if d.ID == esLatamDeck && len(d.Words)%2 != 0 {
			return nil, fmt.Errorf("theme-decks.json: deck %s: %d words, want pairs", d.ID, len(d.Words))
		}
	}
	return packkit.DecksFile("es", td, func(d packkit.ThemeDeck, k string) (deckpacks.Entry, error) {
		form, _, ok := strings.Cut(k, "|")
		if !ok || form == "" {
			return deckpacks.Entry{}, fmt.Errorf("theme-decks.json: deck %s: %q is no es-words key (<word>|<part of speech>)", d.ID, k)
		}
		return deckpacks.Entry{Key: k, Form: form}, nil
	})
}

// deckWord is what the check reads of an es-words entry: its variety (ES, LatAm, old) and the headword it is another
// spelling of.
type deckWord struct{ variety, spelling string }

// checkDeckKeys fails on a deck word that is no word of es-words (word: the entry and whether the key is one), on a
// Latin American word outside the second place of a pair of the Spain and Latin America deck, on an obsolete word and
// on another spelling (the deck names the headword).
func checkDeckKeys(src []byte, word func(key string) (deckWord, bool)) error {
	td, err := packkit.ParseThemeDecks(src)
	if err != nil {
		return err
	}
	var missing, latam, old, spelling []string
	for _, d := range td.Decks {
		for i, k := range d.Words {
			w, ok := word(k)
			switch {
			case !ok:
				missing = append(missing, d.ID+": "+k)
			case w.variety == varietyLatAm && (d.ID != esLatamDeck || i%2 == 0):
				latam = append(latam, d.ID+": "+k)
			case w.variety == varietyOld:
				old = append(old, d.ID+": "+k)
			case w.spelling != "":
				spelling = append(spelling, d.ID+": "+k+" (of "+w.spelling+")")
			}
		}
	}
	var errs []error
	if len(missing) > 0 {
		errs = append(errs, errors.New("theme-decks.json: no word of es-words: "+strings.Join(missing, ", ")))
	}
	if len(latam) > 0 {
		errs = append(errs, errors.New("theme-decks.json: a Latin American word where a word of Spain belongs: "+strings.Join(latam, ", ")))
	}
	if len(old) > 0 {
		errs = append(errs, errors.New("theme-decks.json: an obsolete word: "+strings.Join(old, ", ")))
	}
	if len(spelling) > 0 {
		errs = append(errs, errors.New("theme-decks.json: another spelling, not the headword: "+strings.Join(spelling, ", ")))
	}
	return errors.Join(errs...)
}
