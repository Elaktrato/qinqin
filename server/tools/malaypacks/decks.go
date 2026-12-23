package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// checkDecks reads the committed theme decks (plugins/data/ms-decks/decks.json)
// and fails when a deck names a word no dictionary pack has: each entry's key
// is a Malay headword of enwiktionary-ms-en or ms-en-ai, its form the same
// word. The malay-packs workflow runs it against every new build, so a word a
// rebuilt dictionary drops shows up before the packs are uploaded.
func checkDecks(decksPath string, dicts []string, out io.Writer) error {
	heads := map[string]bool{}
	for _, d := range dicts {
		if err := readHeadwords(d, heads); err != nil {
			return err
		}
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
	if f.Language != "ms" {
		return fmt.Errorf("%s: language %q, want ms", decksPath, f.Language)
	}
	var bad []string
	words := 0
	for _, d := range f.Decks {
		for _, e := range d.Entries {
			words++
			switch {
			case e.Key != e.Form:
				bad = append(bad, fmt.Sprintf("%s: key %q is not its form %q", d.ID, e.Key, e.Form))
			case !heads[e.Key]:
				bad = append(bad, fmt.Sprintf("%s: %q is no word of the dictionary packs", d.ID, e.Key))
			}
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("%d deck entries do not resolve: %s", len(bad), strings.Join(bad, "; "))
	}
	fmt.Fprintf(out, "ms-decks: %d decks, %d words, every one a word of the dictionary packs\n", len(f.Decks), words)
	return nil
}
