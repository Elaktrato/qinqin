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
	"sort"
	"strings"

	"qinqin/internal/deckpacks"
)

// The Lithuanian theme decks (#206): lt-decks, a deck pack of seven lists the project chose (survival words and
// phrases, numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in
// pairs), reviewed by agents acting as native-speaker teachers (plugins/data/lt-decks/REVIEW.md). theme-decks.json is
// the reviewed source: each deck's id, titles, note and its words as lt-words (or lt-words-ai) keys. The decks command
// writes the pack's decks.json from it, each word's written form and accented spelling taken from the dictionary, and
// with --check compares the committed file with what the dictionary packs give, so the lithuanian-packs workflow
// fails when a rebuilt dictionary drops a deck word or changes its accents.
//
//go:embed theme-decks.json
var themeDecksJSON []byte

const decksUsage = `usage (from server/):
  go run ./tools/lithuanianpacks decks --packs <dir> [--out ../plugins/data/lt-decks/decks.json] [--check]`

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
	packs := fs.String("packs", "", "the directory build wrote (lt-words, and lt-words-ai when present)")
	path := fs.String("out", "../plugins/data/lt-decks/decks.json", "the decks.json to write or, with --check, to compare")
	check := fs.Bool("check", false, "compare the file with what the dictionary packs give instead of writing it")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || *packs == "" || *path == "" {
		return fmt.Errorf("decks needs --packs\n%s", decksUsage)
	}
	heads := map[string]map[string]bool{}
	for _, name := range []string{"lt-words", "lt-words-ai"} {
		file := filepath.Join(*packs, name, "dictionary.json")
		if _, err := os.Stat(file); name == "lt-words-ai" && errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err := readLevelHeadwords(file, heads); err != nil {
			return err
		}
	}
	data, words, err := themeDecksFile(themeDecksJSON, heads)
	if err != nil {
		return err
	}
	if *check {
		got, err := os.ReadFile(*path)
		if err != nil {
			return err
		}
		if !bytes.Equal(got, data) {
			return fmt.Errorf("%s is not what theme-decks.json and the dictionary packs give (rerun the decks command without --check): %s",
				*path, strings.Join(changedLines(got, data, 20), "; "))
		}
		fmt.Fprintf(out, "lt-decks: %d entries, every one a word of the dictionary packs with the same accents\n", words)
		return nil
	}
	fmt.Fprintf(out, "lt-decks: %d entries, %s\n", words, *path)
	return os.WriteFile(*path, data, 0o644)
}

// themeDecksFile is the pack's decks.json for the source src: version 1, the decks in source order, each word as
// {key, form, reading} (reading: its accented spelling, left out when the dictionary has no accent marks for it), one
// word per line; heads holds each dictionary key's "written\taccented" spellings (readLevelHeadwords). A key the
// dictionary does not have, or with two accented spellings, fails. The file must parse as a deck pack.
func themeDecksFile(src []byte, heads map[string]map[string]bool) ([]byte, int, error) {
	var td themeDecks
	if err := json.Unmarshal(src, &td); err != nil {
		return nil, 0, fmt.Errorf("theme-decks.json: %w", err)
	}
	var b strings.Builder
	var bad []string
	words := 0
	b.WriteString("{\n  \"version\": 1,\n  \"language\": \"lt\",\n  \"decks\": [\n")
	for i, d := range td.Decks {
		head := map[string]any{"id": d.ID, "title": d.Title}
		if d.Note != nil {
			head["note"] = d.Note
		}
		hb, err := marshalJSON(head)
		if err != nil {
			return nil, 0, err
		}
		// The deck's members before its entries, then one entry per line.
		b.WriteString("    " + strings.TrimSuffix(strings.TrimSpace(string(hb)), "}") + ",\"entries\":[\n")
		seen := map[string]bool{}
		for j, k := range d.Words {
			words++
			if seen[k] {
				bad = append(bad, fmt.Sprintf("%s: %s twice", d.ID, k))
			}
			seen[k] = true
			spellings := make([]string, 0, len(heads[k]))
			for s := range heads[k] {
				spellings = append(spellings, s)
			}
			sort.Strings(spellings)
			e := deckpacks.Entry{Key: k}
			switch len(spellings) {
			case 0:
				bad = append(bad, fmt.Sprintf("%s: %s is no word of the dictionary packs", d.ID, k))
			case 1:
				written, accented, _ := strings.Cut(spellings[0], "\t")
				e.Form = written
				if accented != written {
					e.Reading = accented
				}
			default:
				bad = append(bad, fmt.Sprintf("%s: %s has %d spellings (%s)", d.ID, k, len(spellings), strings.ReplaceAll(strings.Join(spellings, ", "), "\t", " ")))
			}
			eb, err := marshalJSON(e)
			if err != nil {
				return nil, 0, err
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
	if len(bad) > 0 {
		return nil, 0, fmt.Errorf("theme-decks.json: %d deck words do not resolve: %s", len(bad), strings.Join(bad, "; "))
	}
	data := []byte(b.String())
	if _, err := deckpacks.Parse(data); err != nil {
		return nil, 0, err
	}
	return data, words, nil
}

// marshalJSON is v as one line of JSON, without HTML escaping.
func marshalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// changedLines lists at most limit lines where the committed file and the one the packs give differ, each as its line
// number with both texts (one entry per line, so a line names the deck word that changed).
func changedLines(committed, built []byte, limit int) []string {
	a, b := strings.Split(string(committed), "\n"), strings.Split(string(built), "\n")
	var out []string
	for i := 0; i < max(len(a), len(b)) && len(out) < limit; i++ {
		var x, y string
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			out = append(out, fmt.Sprintf("line %d: committed %s, packs give %s", i+1, strings.TrimSpace(x), strings.TrimSpace(y)))
		}
	}
	return out
}
