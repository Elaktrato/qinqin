package main

// The ai-input command (Korean plan, ko-de-ai): the input batches for the
// AI model that writes ko-de-ai's German meanings (ai.go). It reads the
// krdict export as build does, makes krdict-en's and krdict-es's lines the
// same way (overrides.tsv, then pruneSenses), and writes, for every word
// of the chosen levels that ko-levels would place (no phrase, idiom,
// proverb or grammar expression; a counted part of speech), one JSON line:
// the ko-words key, headword, pronunciation, part of speech, level, Hanja
// or loanword origin, and per sense of krdict-en's line, in its order, the
// English meanings, krdict's English definition, its Korean definition and
// usage note, and the Spanish meanings of the same krdict sense. A word
// krdict-en has no line for gets one sense per krdict sense with a Korean
// definition. The writers answer one German sense per input sense, so the
// German line's senses match krdict-en's. The batches are not committed:
// they are made from the pinned export and handed to the writers.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

const aiInputUsage = `usage (from server/):
  go run ./tools/koreanpacks ai-input --krdict <clone>/krdict --out <dir> [--levels beginner,intermediate] [--order <ko-levels dir>] [--size 400] [--pin tools/koreanpacks/pin.json]`

// aiInputSense is one sense of an input line.
type aiInputSense struct {
	EN           []string `json:"en,omitempty"`
	ENDefinition string   `json:"enDefinition,omitempty"`
	KODefinition string   `json:"koDefinition,omitempty"`
	KONote       string   `json:"koNote,omitempty"`
	ES           []string `json:"es,omitempty"`
}

// aiInputLine is one line of an input batch.
type aiInputLine struct {
	Key     string         `json:"key"`
	Word    string         `json:"word"`
	Reading string         `json:"reading,omitempty"`
	POS     string         `json:"pos"`
	Level   string         `json:"level"`
	Origin  string         `json:"origin,omitempty"`
	Senses  []aiInputSense `json:"senses"`
	rank    int            // its place in ko-levels (--order), for the order of the batches
}

type aiInputConfig struct {
	krdict, out, pin, overrides, order, levels string
	size                                       int
}

func runAIInput(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("ai-input", flag.ContinueOnError)
	fs.SetOutput(out)
	var c aiInputConfig
	fs.StringVar(&c.krdict, "krdict", "", "the export's krdict folder (001.xml ...)")
	fs.StringVar(&c.out, "out", "", "the directory to write the batches into (absent or empty)")
	fs.StringVar(&c.pin, "pin", "tools/koreanpacks/pin.json", "the pin of the export")
	fs.StringVar(&c.overrides, "overrides", "", "a meaning-overrides file instead of the embedded overrides.tsv (tests)")
	fs.StringVar(&c.order, "order", "", "ko-levels: the batches follow its order (most frequent first) within each level")
	fs.StringVar(&c.levels, "levels", "beginner,intermediate", "the krdict levels to include, comma separated")
	fs.IntVar(&c.size, "size", 400, "words per batch")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || c.krdict == "" || c.out == "" || c.size < 1 {
		return errors.New("ai-input needs --krdict and --out\n" + aiInputUsage)
	}
	return buildAIInput(c, out)
}

func buildAIInput(c aiInputConfig, out io.Writer) error {
	if _, err := checkPin(c.pin, c.krdict); err != nil {
		return err
	}
	entries, _, err := readExport(c.krdict)
	if err != nil {
		return err
	}
	ovText := overridesTSV
	if c.overrides != "" {
		b, err := os.ReadFile(c.overrides)
		if err != nil {
			return err
		}
		ovText = string(b)
	}
	ovs, err := readOverrides(ovText)
	if err != nil {
		return err
	}
	st := newWordStats()
	built := dictionary(entries, &st)
	meaningLines := map[string]map[string]glossLine{}
	for _, p := range pairs {
		var ms meaningStats
		gl := meanings(built, p.krdictName, &ms)
		gl, _ = applyOverrides(p.id, gl, ovs)
		pruneSenses(gl, &ms)
		byKey := make(map[string]glossLine, len(gl))
		for _, l := range gl {
			byKey[l.Key] = l
		}
		meaningLines[p.gloss] = byKey
	}
	ranks := map[[2]string]int{}
	if c.order != "" {
		if ranks, err = levelOrder(c.order); err != nil {
			return err
		}
	}
	want := map[string]bool{}
	for _, l := range strings.Split(c.levels, ",") {
		want[strings.TrimSpace(l)] = true
	}
	lines := aiInputLines(built, want, meaningLines["en"], meaningLines["es"], ranks)
	if len(lines) == 0 {
		return errors.New("ai-input: no word of the levels " + c.levels)
	}
	files, err := writeBatches(c.out, lines, c.size)
	if err != nil {
		return err
	}
	perLevel := map[string]int{}
	senses, noEnglish := 0, 0
	for _, l := range lines {
		perLevel[l.Level]++
		senses += len(l.Senses)
		if len(l.Senses) > 0 && l.Senses[0].EN == nil {
			noEnglish++
		}
	}
	fmt.Fprintf(out, "%d words (%s), %d senses, %d words without a krdict-en line; %d batches of at most %d words in %s\n",
		len(lines), counts(perLevel), senses, noEnglish, files, c.size, c.out)
	return nil
}

// levelOrder reads ko-levels' levels.json: written form and pronunciation -> place (from 1).
func levelOrder(dir string) (map[[2]string]int, error) {
	path := filepath.Join(dir, "levels.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Levels []struct {
			Entries []levelEntry `json:"entries"`
		} `json:"levels"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := map[[2]string]int{}
	for _, l := range f.Levels {
		for _, e := range l.Entries {
			k := [2]string{e.Form, e.Reading}
			if _, ok := out[k]; !ok {
				out[k] = len(out) + 1
			}
		}
	}
	return out, nil
}

// aiInputLines selects and describes the words (the file comment has the rules), ordered by level, then by their
// place in ko-levels (unplaced last), then as the export lists them.
func aiInputLines(built []built, levels map[string]bool, en, es map[string]glossLine, ranks map[[2]string]int) []aiInputLine {
	var out []aiInputLine
	for _, b := range built {
		l, e := b.line, b.src
		if !levels[l.Attrs["level"]] || l.Attrs["unit"] != "" || len(l.POS) == 0 || !countedPOS(l.POS[0]) {
			continue
		}
		in := aiInputLine{Key: l.Key, Word: l.Written, POS: l.POS[0], Level: l.Attrs["level"], Origin: l.Attrs["origin"]}
		if len(l.Readings) > 0 {
			in.Reading = l.Readings[0].Value
		}
		in.rank = ranks[[2]string{in.Word, in.Reading}]
		esBy := map[int][]string{}
		if g, ok := es[l.Key]; ok {
			for i, o := range g.origin {
				esBy[o] = g.Senses[i]
			}
		}
		describe := func(o int, glosses []string) aiInputSense {
			s := e.Senses[o]
			out := aiInputSense{EN: glosses, ES: esBy[o],
				KODefinition: html.UnescapeString(s.Feats.get("definition")), KONote: html.UnescapeString(s.Feats.get("annotation"))}
			for _, q := range s.Equivalents {
				if q.Feats.get("language") == "영어" {
					out.ENDefinition = html.UnescapeString(q.Feats.get("definition"))
					break
				}
			}
			return out
		}
		if g, ok := en[l.Key]; ok {
			for i, o := range g.origin {
				in.Senses = append(in.Senses, describe(o, g.Senses[i]))
			}
		} else {
			for o, s := range e.Senses {
				if s.Feats.get("definition") != "" && len(in.Senses) < maxSenses {
					in.Senses = append(in.Senses, describe(o, nil))
				}
			}
		}
		if len(in.Senses) > 0 {
			out = append(out, in)
		}
	}
	slices.SortStableFunc(out, func(a, b aiInputLine) int {
		if c := cmp.Compare(levelRank(a.Level), levelRank(b.Level)); c != 0 {
			return c
		}
		ra, rb := a.rank, b.rank
		if ra == 0 {
			ra = 1 << 30
		}
		if rb == 0 {
			rb = 1 << 30
		}
		return cmp.Compare(ra, rb)
	})
	return out
}

// writeBatches writes the lines into dir (absent or empty) as batch-01.jsonl ..., size lines each; it returns how
// many files it wrote.
func writeBatches(dir string, lines []aiInputLine, size int) (int, error) {
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return 0, fmt.Errorf("%s is not empty; remove it first", dir)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	n := (len(lines) + size - 1) / size
	width := max(2, len(fmt.Sprint(n)))
	for i := 0; i < n; i++ {
		var buf bytes.Buffer
		for _, l := range lines[i*size : min((i+1)*size, len(lines))] {
			b, err := packkit.Marshal(l, "")
			if err != nil {
				return 0, err
			}
			buf.Write(b)
		}
		name := fmt.Sprintf("batch-%0*d.jsonl", width, i+1)
		if err := os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644); err != nil {
			return 0, err
		}
	}
	return n, nil
}
