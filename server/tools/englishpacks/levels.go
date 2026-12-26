package main

// The levels command: en-levels, estimated A1–B2 word levels for English, "not an official CEFR list". No openly
// licensed English CEFR word list exists (the English Vocabulary Profile, the Oxford 3000/5000 and Cambridge's
// lists are copyrighted), so, as de-levels does for German, the levels are qinqin's own: every word of
// levels-placements.tsv was placed by agents acting as teachers of English as a foreign language (British English),
// from en-frequency's most frequent words that en-words has, and each level's list was reviewed once. en-frequency
// only orders each level, most frequent first. The pack is bundled (plugins/data/en-levels): an English workspace
// then has level decks under Ready-made decks.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
)

const (
	idLevels    = "en-levels"
	levelsName  = "English levels, estimated (not an official CEFR list)"
	projectRepo = "https://github.com/Elaktrato/qinqin"
)

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

type levelsConfig struct {
	frequency, words, placements, version, out string
}

const levelsUsage = `usage (from server/):
  go run ./tools/englishpacks levels --frequency <en-frequency dir> --words <en-words dir> --version YYYY-MM-DD --out <dir> [--placements <tsv>]`

func runLevels(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("levels", flag.ContinueOnError)
	fs.SetOutput(out)
	var c levelsConfig
	fs.StringVar(&c.frequency, "frequency", "", "the en-frequency pack (a directory with manifest.json and freq.csv)")
	fs.StringVar(&c.words, "words", "", "the en-words pack (a directory with dictionary.json)")
	fs.StringVar(&c.placements, "placements", "tools/englishpacks/levels-placements.tsv", "the teachers' level placements")
	fs.StringVar(&c.version, "version", "", "the pack's version (YYYY-MM-DD)")
	fs.StringVar(&c.out, "out", "", "the directory to write en-levels into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || c.frequency == "" || c.words == "" || c.placements == "" || c.out == "" || !dateRe.MatchString(c.version) {
		return fmt.Errorf("levels needs --frequency, --words, --placements, --out and --version YYYY-MM-DD, and no arguments\n%s", levelsUsage)
	}
	return buildLevels(c, out)
}

// readHeadwords is the written forms of en-words.
func readHeadwords(dir string) (map[string]bool, error) {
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
			Written string `json:"written"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	out := map[string]bool{}
	for _, e := range f.Entries {
		out[e.Written] = true
	}
	return out, nil
}

func levelsManifest(version string, freq packkit.Manifest, words int) packkit.Manifest {
	return packkit.Manifest{
		ID: idLevels, Name: levelsName, Version: version, Type: "levels",
		Language: "en", License: "CC BY-SA 4.0", Format: "json",
		Attribution: "qinqin contributors (the level placements, " + projectRepo + "); the order within each level from the en-frequency pack (" +
			freq.Attribution + ")",
		Notice: "Estimated A1–B2 word levels for English, not an official CEFR list: qinqin's own estimate, made without the English " +
			"Vocabulary Profile, the Oxford 3000/5000 or Cambridge's word lists. Every word was placed by hand, from a list of the words of " +
			"en-words ranked by how often they occur in film and TV subtitles ([FrequencyWords](" + freqURL + "), OpenSubtitles 2018, [CC BY-SA 4.0](" +
			packkit.BySA4URI + "), the en-frequency pack), and each level lists its words in that order. The pack holds " + strconv.Itoa(words) +
			" words. A word can be a level off. The placements were made and reviewed by agents acting as teachers of English as a foreign " +
			"language (British English), not yet by a person.",
	}
}

func buildLevels(c levelsConfig, out io.Writer) error {
	heads, err := readHeadwords(c.words)
	if err != nil {
		return err
	}
	freq, ranks, err := packkit.ReadFrequencyRanks(c.frequency, idFrequency, "en")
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
	// FrequencyWords writes every word in lower case, so en-frequency gave greek's count to the lower-case entry: a
	// capitalised word (Greek, Indian, Ms) takes its lower-case form's rank when that ranks it higher and the lower-case
	// form has no level of its own: may and March's march are words with their own level, so May, March and Miss keep
	// their own small counts and come last in their level.
	placed := map[string]bool{}
	for _, p := range ps {
		placed[p.Word] = true
	}
	for _, p := range ps {
		lower := strings.ToLower(p.Word)
		if r, ok := ranks[lower]; ok && lower != p.Word && !placed[lower] {
			if own, ok := ranks[p.Word]; !ok || r < own {
				ranks[p.Word] = r
			}
		}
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
		return fmt.Errorf("%d placements name no word of en-words: %s", len(unknown), strings.Join(unknown, ", "))
	}
	if len(ps) == 0 {
		return errors.New("no word got a level")
	}
	data, counts, err := packkit.WordLevelsJSON(ps, ranks)
	if err != nil {
		return err
	}
	summary := fmt.Sprintf("%d words in four levels (≈ A1 %d, ≈ A2 %d, ≈ B1 %d, ≈ B2 %d); %d not in en-frequency (listed last)",
		len(ps), counts[0], counts[1], counts[2], counts[3], unranked)
	fmt.Fprintf(out, "en-levels %s: %s; %d en-words headwords, en-frequency %s\n", c.version, summary, len(heads), freq.Version)
	m := levelsManifest(c.version, freq, len(ps))
	return packkit.WritePack(filepath.Join(c.out, idLevels), m, map[string][]byte{
		"levels.json": data,
		"LICENSE": []byte(packkit.BySALicence("the word levels in this directory (levels.json): qinqin's placements (server/tools/englishpacks/" +
			"levels-placements.tsv) in the order of the en-frequency pack's ranks, from Hermit Dave's FrequencyWords (" + freqURL + ").")),
		"ATTRIBUTION.md": []byte(attribution(m,
			fmt.Sprintf("Input: en-frequency %s, en-words, server/tools/englishpacks/levels-placements.tsv", freq.Version), summary)),
	})
}
