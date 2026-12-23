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
	"strings"

	"qinqin/internal/deckpacks"
)

// The Korean theme decks (#209, Korean plan K17): ko-decks, a deck pack of
// eight lists the project chose (survival words and phrases, numbers and
// counters, family and forms of address, food and the restaurant, irregular
// verbs, particles, loanwords and Konglish, false friends for English and
// German speakers; plugins/data/ko-decks/REVIEW.md). It uses the deck pack
// type of the Russian theme decks (R17, #726). theme-decks.json is the
// source: each deck's id, titles, note and its words as "<written
// form>|krdict:<id>", the ko-words entry key that tells homographs apart
// (사과 the apple krdict:66371, not the apology krdict:15830). The decks
// command writes the pack's decks.json from it, and with --words checks that
// every key is a word of ko-words written as the source says.
//
//go:embed theme-decks.json
var themeDecksJSON []byte

const decksUsage = `usage (from server/):
  go run ./tools/koreanpacks decks --out <decks.json> [--words <ko-words dir>]`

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
	fs.StringVar(&words, "words", "", "the ko-words pack (a directory with dictionary.json) of a build: every key must be one of its words")
	fs.StringVar(&path, "out", "", "the decks.json to write (plugins/data/ko-decks/decks.json)")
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
		lines, err := readWordPack(words)
		if err != nil {
			return err
		}
		written := make(map[string]string, len(lines))
		for _, l := range lines {
			written[l.Key] = l.Written
		}
		if err := checkDeckKeys(themeDecksJSON, func(k string) (string, bool) {
			w, ok := written[k]
			return w, ok
		}); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "ko-decks: %s\n", path)
	return os.WriteFile(path, data, 0o644)
}

// deckWord splits a source word "<written form>|krdict:<id>" into its form
// and its ko-words key.
func deckWord(w string) (form, key string, err error) {
	form, key, ok := strings.Cut(w, "|")
	if !ok || form == "" || !strings.HasPrefix(key, keyPrefix) || !validID(strings.TrimPrefix(key, keyPrefix)) {
		return "", "", fmt.Errorf("%q is not <written form>|krdict:<id>", w)
	}
	return form, key, nil
}

// themeDecksFile is the pack's decks.json for the source src: version 1, the
// decks in source order, each word as {key, form}, one word per line; it
// must parse as a deck pack (deckpacks.Parse).
func themeDecksFile(src []byte) ([]byte, error) {
	var td themeDecks
	if err := json.Unmarshal(src, &td); err != nil {
		return nil, fmt.Errorf("theme-decks.json: %w", err)
	}
	var b strings.Builder
	b.WriteString("{\n  \"version\": 1,\n  \"language\": \"ko\",\n  \"decks\": [\n")
	for i, d := range td.Decks {
		head := map[string]any{"id": d.ID, "title": d.Title}
		if d.Note != nil {
			head["note"] = d.Note
		}
		hb, err := marshalCompact(head)
		if err != nil {
			return nil, err
		}
		// The deck's members before its entries, then one entry per line.
		b.WriteString("    " + strings.TrimSuffix(hb, "}") + ",\"entries\":[\n")
		seen := map[string]bool{}
		for j, w := range d.Words {
			form, key, err := deckWord(w)
			if err != nil {
				return nil, fmt.Errorf("theme-decks.json: deck %s: %w", d.ID, err)
			}
			if seen[key] {
				return nil, fmt.Errorf("theme-decks.json: deck %s: %s twice", d.ID, key)
			}
			seen[key] = true
			eb, err := marshalCompact(deckpacks.Entry{Key: key, Form: form})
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

// checkDeckKeys fails on a deck word whose key is no word of ko-words
// (written: the written form of a key, and whether it is one), and on one
// whose written form is not the source's: a homograph's key mistyped as
// another word's shows up here.
func checkDeckKeys(src []byte, written func(key string) (string, bool)) error {
	var td themeDecks
	if err := json.Unmarshal(src, &td); err != nil {
		return err
	}
	var missing, other []string
	for _, d := range td.Decks {
		for _, w := range d.Words {
			form, key, err := deckWord(w)
			if err != nil {
				return fmt.Errorf("theme-decks.json: deck %s: %w", d.ID, err)
			}
			got, ok := written(key)
			switch {
			case !ok:
				missing = append(missing, d.ID+": "+w)
			case got != form:
				other = append(other, fmt.Sprintf("%s: %s is %s", d.ID, w, got))
			}
		}
	}
	var errs []error
	if len(missing) > 0 {
		errs = append(errs, errors.New("theme-decks.json: no word of ko-words: "+strings.Join(missing, ", ")))
	}
	if len(other) > 0 {
		errs = append(errs, errors.New("theme-decks.json: a key written otherwise in ko-words: "+strings.Join(other, ", ")))
	}
	return errors.Join(errs...)
}
