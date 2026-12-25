package main

// The levels command: ms-levels, estimated A1–B2 word levels for Malay.
// No official CEFR word list for Malay exists, so, as de-levels does for
// German, the levels are qinqin's own: every word of levels-placements.tsv
// was placed by agents acting as teachers of Malay to foreign learners,
// from the 7,000 most frequent words of ms-frequency, then evened out in a
// second round (REVIEW-levels.md). ms-frequency only orders each level,
// most frequent first. The pack is bundled (plugins/data/ms-levels, once the
// dictionary packs its words resolve against are pinned): a Malay workspace
// then has level decks under Ready-made decks.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
)

const (
	idLevels    = "ms-levels"
	levelsName  = "Malay levels, estimated (not an official list)"
	projectRepo = "https://github.com/Elaktrato/qinqin"
)

// stringList is a repeatable string flag.
type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }

// readHeadwords adds the written forms of a Malay dictionary pack to into.
func readHeadwords(dir string, into map[string]bool) error {
	m, err := packkit.ReadManifest(dir)
	if err != nil {
		return err
	}
	if m.Type != "dictionary" || m.Language != "ms" {
		return fmt.Errorf("%s: %s (%s, %s) is not a Malay dictionary pack", dir, m.ID, m.Type, m.Language)
	}
	b, err := os.ReadFile(filepath.Join(dir, "dictionary.json"))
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
		Language: "ms", License: licence, Format: "json",
		Attribution: "qinqin contributors (the level placements, " + projectRepo + "); the order within each level from the ms-frequency pack (" +
			freq.Attribution + ")",
		Notice: "Estimated A1–B2 word levels for Malay, not an official list: no official CEFR word list for Malay exists, so these are " +
			"qinqin's own estimate. Every word was placed by hand, from a list of the words of the Malay dictionaries ranked by how often " +
			"they occur in film and TV subtitles ([FrequencyWords](" + freqURL + "), OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI +
			"), the ms-frequency pack), and each level lists its words in that order. The pack holds " + strconv.Itoa(words) + " words of " +
			"Standard Malay as used in Malaysia; Indonesian-only words, names, plain affixed forms and swear words have no level. A word can " +
			"be a level off. The placements were made and reviewed by agents acting as teachers of Malay, not yet by a person.",
	}
}

const levelsUsage = `usage (from server/):
  go run ./tools/malaypacks levels --frequency <ms-frequency dir> --dict <dictionary pack dir> [--dict <dir> ...] --version YYYY-MM-DD --out <dir> [--placements <tsv>]`

type levelsConfig struct {
	frequency, placements, version, out string
	dicts                               []string
}

func buildLevels(c levelsConfig, out io.Writer) error {
	heads := map[string]bool{}
	for _, d := range c.dicts {
		if err := readHeadwords(d, heads); err != nil {
			return err
		}
	}
	freq, ranks, err := packkit.ReadFrequencyRanks(c.frequency, idFrequency, "ms")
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
	summary := fmt.Sprintf("%d words in four levels (≈ A1 %d, ≈ A2 %d, ≈ B1 %d, ≈ B2 %d); %d not in ms-frequency (listed last)",
		len(ps), counts[0], counts[1], counts[2], counts[3], unranked)
	fmt.Fprintf(out, "%s %s: %s; %d dictionary headwords, ms-frequency %s\n", idLevels, c.version, summary, len(heads), freq.Version)
	m := levelsManifest(c.version, freq, len(ps))
	names := make([]string, len(c.dicts))
	for i, d := range c.dicts {
		names[i] = filepath.Base(filepath.Clean(d))
	}
	return packkit.WritePack(filepath.Join(c.out, idLevels), m, map[string][]byte{
		"levels.json": data,
		"LICENSE": bySALicence("the word levels in this directory (levels.json): qinqin's placements (server/tools/malaypacks/" +
			"levels-placements.tsv) in the order of the ms-frequency pack's ranks, from Hermit Dave's FrequencyWords (" + freqURL + ")."),
		"ATTRIBUTION.md": attribution(m,
			fmt.Sprintf("Input: ms-frequency %s, the dictionary packs %s, server/tools/malaypacks/levels-placements.tsv", freq.Version, strings.Join(names, " and ")),
			summary),
	})
}
