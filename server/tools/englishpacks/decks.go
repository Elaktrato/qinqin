package main

// The decks command checks the committed theme decks (plugins/data/en-decks/decks.json) against an en-words build:
// every entry's key must be an en-words entry and its form that entry's written word. The english-packs workflow runs
// it on each new build, so a rebuilt dictionary that drops a deck word fails before its zips are uploaded.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"qinqin/tools/internal/packkit"
)

const decksUsage = `usage (from server/):
  go run ./tools/englishpacks decks --words <en-words dir> [--decks <decks.json>]`

func runDecks(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("decks", flag.ContinueOnError)
	fs.SetOutput(out)
	words := fs.String("words", "", "the en-words pack (a directory with dictionary.json)")
	decks := fs.String("decks", "../plugins/data/en-decks/decks.json", "the theme decks to check")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *words == "" || *decks == "" || fs.NArg() > 0 {
		return errors.New(decksUsage)
	}
	return checkDecks(*decks, *words, out)
}

// checkDecks fails when a deck entry names no en-words entry, or its form is not that entry's word.
func checkDecks(decksPath, wordsDir string, out io.Writer) error {
	keys, err := readEntryKeys(wordsDir)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(decksPath)
	if err != nil {
		return err
	}
	var f struct {
		Language string `json:"language"`
		Decks    []struct {
			ID      string `json:"id"`
			Entries []struct {
				Key  string `json:"key"`
				Form string `json:"form"`
			} `json:"entries"`
		} `json:"decks"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return fmt.Errorf("%s: %w", decksPath, err)
	}
	if f.Language != "en" {
		return fmt.Errorf("%s: language %q, want en", decksPath, f.Language)
	}
	var bad []string
	n := 0
	for _, d := range f.Decks {
		for _, e := range d.Entries {
			n++
			switch written, ok := keys[e.Key]; {
			case !ok:
				bad = append(bad, fmt.Sprintf("%s: %q is no en-words entry", d.ID, e.Key))
			case written != e.Form:
				bad = append(bad, fmt.Sprintf("%s: %q has the form %q, not %q", d.ID, e.Key, e.Form, written))
			}
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("%d deck entries do not resolve: %s", len(bad), strings.Join(bad, "; "))
	}
	fmt.Fprintf(out, "en-decks: %d decks, %d words, every one an en-words entry\n", len(f.Decks), n)
	return nil
}

// readEntryKeys maps each en-words entry key to its written word.
func readEntryKeys(dir string) (map[string]string, error) {
	m, err := packkit.ReadManifest(dir)
	if err != nil {
		return nil, err
	}
	if m.ID != idWords || m.Language != "en" {
		return nil, fmt.Errorf("%s: %s (%s) is not en-words", dir, m.ID, m.Language)
	}
	b, err := os.ReadFile(filepath.Join(dir, "dictionary.json"))
	if err != nil {
		return nil, err
	}
	var f struct {
		Entries []struct {
			Key     string `json:"key"`
			Written string `json:"written"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	out := make(map[string]string, len(f.Entries))
	for _, e := range f.Entries {
		out[e.Key] = e.Written
	}
	return out, nil
}
