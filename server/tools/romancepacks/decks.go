package main

import (
	"embed"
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

// The theme decks of a romance language (<code>-decks, as the Spanish es-decks of #207): theme-decks-<code>.json is the
// reviewed source, each deck's id, titles, note and its words as <code>-words keys ("<word>|<part of speech>[|n]");
// the decks command writes the pack's decks.json from it (packkit.DecksFile) and, with --words, checks every key
// against a <code>-words build. Italian has one (plugins/data/it-decks/REVIEW.md), and French (plugins/data/fr-decks).
//
//go:embed theme-decks-*.json
var themeDecksFS embed.FS

const decksUsage = `usage (from server/):
  go run ./tools/romancepacks decks --language <code> --out <decks.json> [--words <code-words dir>]`

// themeDecksSource is the embedded theme-decks-<code>.json of a language.
func themeDecksSource(code string) ([]byte, error) {
	b, err := themeDecksFS.ReadFile("theme-decks-" + code + ".json")
	if err != nil {
		return nil, fmt.Errorf("no theme decks for %q: %w", code, err)
	}
	return b, nil
}

func runDecks(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("decks", flag.ContinueOnError)
	fs.SetOutput(out)
	var code, words, path string
	fs.StringVar(&code, "language", "", "the language of the decks")
	fs.StringVar(&words, "words", "", "the <code>-words pack (a directory with dictionary.json) of a build: every key must be one of its words")
	fs.StringVar(&path, "out", "", "the decks.json to write (plugins/data/<code>-decks/decks.json)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || path == "" || code == "" {
		return fmt.Errorf("decks needs --language and --out\n%s", decksUsage)
	}
	lg, err := languageOf(code)
	if err != nil {
		return err
	}
	src, err := themeDecksSource(code)
	if err != nil {
		return err
	}
	data, err := themeDecksFile(code, src)
	if err != nil {
		return err
	}
	if words != "" {
		lines, err := packkit.ReadEntries[deckDictLine](filepath.Join(words, "dictionary.json"))
		if err != nil {
			return err
		}
		byKey := map[string]deckWord{}
		for _, l := range lines {
			byKey[l.Key] = deckWord{variety: l.Attrs["variety"], spelling: l.Attrs["spelling"]}
		}
		if err := checkDeckKeys(src, lg.Other, func(k string) (deckWord, bool) {
			w, ok := byKey[k]
			return w, ok
		}); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "%s-decks: %s\n", code, path)
	return os.WriteFile(path, data, 0o644)
}

// deckDictLine is what the decks check reads of a <code>-words line.
type deckDictLine struct {
	Key   string            `json:"key"`
	Attrs map[string]string `json:"attrs,omitempty"`
}

// themeDecksFile is the pack's decks.json for the source src (packkit.DecksFile): each word as {key, form}, with no
// reading (the IPA comes from <code>-words).
func themeDecksFile(code string, src []byte) ([]byte, error) {
	td, err := packkit.ParseThemeDecks(src)
	if err != nil {
		return nil, err
	}
	return packkit.DecksFile(code, td, func(d packkit.ThemeDeck, k string) (deckpacks.Entry, error) {
		form, _, ok := strings.Cut(k, "|")
		if !ok || form == "" {
			return deckpacks.Entry{}, fmt.Errorf("theme-decks-%s.json: deck %s: %q is no %s-words key (<word>|<part of speech>)", code, d.ID, k, code)
		}
		return deckpacks.Entry{Key: k, Form: form}, nil
	})
}

// deckWord is what the check reads of a <code>-words entry: its variety and the headword it is another spelling of.
type deckWord struct{ variety, spelling string }

// checkDeckKeys fails on a deck word that is no word of the build (word: the entry and whether the key is one), on a
// word of the variety other (regional: the decks teach the standard language), on an obsolete word and on another
// spelling (the deck names the headword).
func checkDeckKeys(src []byte, other string, word func(key string) (deckWord, bool)) error {
	td, err := packkit.ParseThemeDecks(src)
	if err != nil {
		return err
	}
	var missing, regional, old, spelling []string
	for _, d := range td.Decks {
		for _, k := range d.Words {
			w, ok := word(k)
			switch {
			case !ok:
				missing = append(missing, d.ID+": "+k)
			case other != "" && w.variety == other:
				regional = append(regional, d.ID+": "+k)
			case w.variety == varietyOld:
				old = append(old, d.ID+": "+k)
			case w.spelling != "":
				spelling = append(spelling, d.ID+": "+k+" (of "+w.spelling+")")
			}
		}
	}
	var errs []error
	if len(missing) > 0 {
		errs = append(errs, errors.New("theme decks: no word of the build: "+strings.Join(missing, ", ")))
	}
	if len(regional) > 0 {
		errs = append(errs, errors.New("theme decks: a "+other+" word: "+strings.Join(regional, ", ")))
	}
	if len(old) > 0 {
		errs = append(errs, errors.New("theme decks: an obsolete word: "+strings.Join(old, ", ")))
	}
	if len(spelling) > 0 {
		errs = append(errs, errors.New("theme decks: another spelling, not the headword: "+strings.Join(spelling, ", ")))
	}
	return errors.Join(errs...)
}
