package main

import (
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

// The Russian theme decks (R17, #726): ru-decks, a deck pack of eight lists
// the project chose (survival words, numbers, family, food, verbs of motion,
// 100 aspect pairs, false friends for German and for English speakers),
// reviewed by agents acting as native-speaker teachers (REVIEW.md, "ru-decks").
// theme-decks.json is the reviewed source: each deck's id, titles, note and
// its words as ru-words keys. The decks command writes the pack's decks.json
// from it (every word's written and stressed form follow from its key), and
// with --words checks that every key is a word of ru-words.
//
//go:embed theme-decks.json
var themeDecksJSON []byte

const decksUsage = `usage (from server/):
  go run ./tools/russianpacks decks --out <decks.json> [--words <ru-words dir>]`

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
	var words wordPacks
	var path string
	fs.Var(&words, "words", "a word pack (a directory with dictionary.json) as build writes it: every key must be one of its words")
	fs.StringVar(&path, "out", "", "the decks.json to write (plugins/data/ru-decks/decks.json)")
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
	if len(words) > 0 {
		ix := newWordIndex()
		for _, dir := range words {
			if err := ix.addWords(dir); err != nil {
				return err
			}
		}
		has := map[string]bool{}
		for _, keys := range ix.keys {
			for _, k := range keys {
				has[k] = true
			}
		}
		if err := checkDeckKeys(themeDecksJSON, func(k string) bool { return has[k] }); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "ru-decks: %s\n", path)
	return os.WriteFile(path, data, 0o644)
}

// themeDecksFile is the pack's decks.json for the source src: version 1, the
// decks in source order, each word as {key, form, reading}, one word per
// line; it must parse as a deck pack (deckpacks.Parse).
func themeDecksFile(src []byte) ([]byte, error) {
	var td themeDecks
	if err := json.Unmarshal(src, &td); err != nil {
		return nil, fmt.Errorf("theme-decks.json: %w", err)
	}
	var b strings.Builder
	b.WriteString("{\n  \"version\": 1,\n  \"language\": \"ru\",\n  \"decks\": [\n")
	for i, d := range td.Decks {
		head := map[string]any{"id": d.ID, "title": d.Title}
		if d.Note != nil {
			head["note"] = d.Note
		}
		hb, err := marshal(head, "")
		if err != nil {
			return nil, err
		}
		// The deck's members before its entries, then one entry per line.
		b.WriteString("    " + strings.TrimSuffix(strings.TrimSpace(string(hb)), "}") + ",\"entries\":[\n")
		seen := map[string]bool{}
		for j, k := range d.Words {
			stressed, _, ok := strings.Cut(k, "|")
			if !ok || stressed == "" {
				return nil, fmt.Errorf("theme-decks.json: deck %s: %q is no ru-words key (<stressed form>|<part of speech>)", d.ID, k)
			}
			if seen[k] {
				return nil, fmt.Errorf("theme-decks.json: deck %s: %s twice", d.ID, k)
			}
			seen[k] = true
			eb, err := marshal(deckpacks.Entry{Key: k, Form: plain(stressed), Reading: stressed}, "")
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

// checkDeckKeys fails on a deck word that is no word of ru-words (has).
func checkDeckKeys(src []byte, has func(key string) bool) error {
	var td themeDecks
	if err := json.Unmarshal(src, &td); err != nil {
		return err
	}
	var missing []string
	for _, d := range td.Decks {
		for _, k := range d.Words {
			if !has(k) {
				missing = append(missing, d.ID+": "+k)
			}
		}
	}
	if len(missing) > 0 {
		return errors.New("theme-decks.json: no word of ru-words: " + strings.Join(missing, ", "))
	}
	return nil
}
