package main

// The levels command: de-levels, estimated A1–B2 word levels for German,
// "not the official Goethe levels". No openly licensed German CEFR word
// list exists (the Goethe-Institut's lists are copyrighted; DAFlex and
// GerVLPro name no licence), so, as pt-levels does for Portuguese, the
// levels are qinqin's own: every word of levels-placements.tsv was placed
// by agents acting as native-speaker teachers of German, from the most
// frequent words of de-frequency that the German dictionary packs have
// (REVIEW-levels.md). Unlike pt-levels nothing is filled by frequency:
// the subtitle list's case errors (zeit, hausen) and forms (sind, ging)
// made a blind fill unusable, so the teachers placed all four levels.
// de-frequency only orders each level, most frequent first. The pack is
// bundled (plugins/data/de-levels): a German workspace then has level
// decks under Ready-made decks.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
)

const (
	idLevels    = "de-levels"
	levelsName  = "German levels, estimated (not official Goethe levels)"
	projectRepo = "https://github.com/Elaktrato/qinqin"
)

type levelsConfig struct {
	frequency, placements, version, out string
	dicts                               []string
}

// stringList is a repeatable string flag.
type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }

const levelsUsage = `usage (from server/):
  go run ./tools/germanpacks levels --frequency <de-frequency dir> --dict <dictionary pack dir> [--dict <dir> ...] --version YYYY-MM-DD --out <dir> [--placements <tsv>]`

func runLevels(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("levels", flag.ContinueOnError)
	fs.SetOutput(out)
	var c levelsConfig
	var dicts stringList
	fs.StringVar(&c.frequency, "frequency", "", "the de-frequency pack (a directory with manifest.json and freq.csv)")
	fs.Var(&dicts, "dict", "a German dictionary pack (a directory with dictionary.json): dewiktionary-hr, de-hr-ai; repeat the flag")
	fs.StringVar(&c.placements, "placements", "tools/germanpacks/levels-placements.tsv", "the teachers' level placements (REVIEW-levels.md)")
	fs.StringVar(&c.version, "version", "", "the pack's version (YYYY-MM-DD)")
	fs.StringVar(&c.out, "out", "", "the directory to write de-levels into")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	c.dicts = dicts
	if c.frequency == "" || len(c.dicts) == 0 || c.placements == "" || c.out == "" || !dateRe.MatchString(c.version) {
		return fmt.Errorf("levels needs --frequency, --dict, --placements, --out and --version YYYY-MM-DD\n%s", levelsUsage)
	}
	return buildLevels(c, out)
}

// readHeadwords is the written forms of a German dictionary pack.
func readHeadwords(dir string, into map[string]bool) error {
	var m packkit.Manifest
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	if m.Type != "dictionary" || m.Language != "de" {
		return fmt.Errorf("%s: %s (%s, %s) is not a German dictionary pack", dir, m.ID, m.Type, m.Language)
	}
	b, err = os.ReadFile(filepath.Join(dir, "dictionary.json"))
	if err != nil {
		return err
	}
	var f struct {
		Entries []dictLine `json:"entries"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	for _, e := range f.Entries {
		into[e.Written] = true
	}
	return nil
}

func levelsManifest(version string, freq packkit.Manifest, words int) packkit.Manifest {
	return packkit.Manifest{
		ID: idLevels, Name: levelsName, Version: version, Type: "levels",
		Language: "de", License: "CC BY-SA 4.0", Format: "json",
		Attribution: "qinqin contributors (the level placements, " + projectRepo + "); the order within each level from the de-frequency pack (" +
			freq.Attribution + ")",
		Notice: "Estimated A1–B2 word levels for German, not the official Goethe-Institut levels: qinqin's own estimate, made without the " +
			"Goethe, telc or ÖSD word lists or Profile Deutsch. Every word was placed by hand, from a list of the words of the German dictionary " +
			"ranked by how often they occur in film and TV subtitles ([FrequencyWords](" + freqURL + "), OpenSubtitles 2018, [CC BY-SA 4.0](" +
			packkit.BySA4URI + "), the de-frequency pack), and each level lists its words in that order. The pack holds " + strconv.Itoa(words) +
			" words. A word can be a level off, and a basic word the German dictionary has no entry for has no level. The placements were made " +
			"and reviewed by agents acting as native-speaker teachers of German, not yet by a person.",
	}
}

func buildLevels(c levelsConfig, out io.Writer) error {
	heads := map[string]bool{}
	for _, d := range c.dicts {
		if err := readHeadwords(d, heads); err != nil {
			return err
		}
	}
	freq, ranks, err := packkit.ReadFrequencyRanks(c.frequency, idFrequency, "de")
	if err != nil {
		return err
	}
	pf, err := os.Open(c.placements)
	if err != nil {
		return err
	}
	defer pf.Close()
	ps, err := packkit.ReadPlacements(pf, c.placements)
	if err != nil {
		return err
	}
	var unknown []string
	unranked := 0
	for _, p := range ps {
		if !heads[p.Word] {
			unknown = append(unknown, fmt.Sprintf("%s (line %d)", p.Word, p.Line))
		}
		if _, ok := ranks[p.Word]; !ok {
			unranked++
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("%d placements name no word of the dictionary packs: %s", len(unknown), strings.Join(unknown, ", "))
	}
	if len(ps) == 0 {
		return errors.New("no word got a level")
	}
	data, counts, err := packkit.WordLevelsJSON(ps, ranks)
	if err != nil {
		return err
	}
	summary := fmt.Sprintf("%d words in four levels (≈ A1 %d, ≈ A2 %d, ≈ B1 %d, ≈ B2 %d); %d not in de-frequency (listed last)",
		len(ps), counts[0], counts[1], counts[2], counts[3], unranked)
	fmt.Fprintf(out, "de-levels %s: %s; %d dictionary headwords, de-frequency %s\n", c.version, summary, len(heads), freq.Version)
	m := levelsManifest(c.version, freq, len(ps))
	return packkit.WritePack(filepath.Join(c.out, idLevels), m, map[string][]byte{
		"levels.json": data,
		"LICENSE": []byte(packkit.BySALicence("the word levels in this directory (levels.json): qinqin's placements (server/tools/germanpacks/" +
			"levels-placements.tsv) in the order of the de-frequency pack's ranks, from Hermit Dave's FrequencyWords (" + freqURL + ").")),
		"ATTRIBUTION.md": []byte(attribution(m,
			fmt.Sprintf("Input: de-frequency %s, the dictionary packs %s, server/tools/germanpacks/levels-placements.tsv", freq.Version, strings.Join(dictNames(c.dicts), " and ")),
			summary)),
	})
}

func dictNames(dirs []string) []string {
	out := make([]string, len(dirs))
	for i, d := range dirs {
		out[i] = filepath.Base(filepath.Clean(d))
	}
	return out
}
