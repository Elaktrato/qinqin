package main

// The levels command: lt-levels, estimated A1–B2 word levels for Lithuanian (#203). No openly licensed Lithuanian
// CEFR word list exists (the VDU learner corpus and its CEFR database name no licence that allows reuse), so, as
// de-levels does for German, the levels are qinqin's own: every word of levels-placements.tsv was placed by agents
// acting as native-speaker teachers of Lithuanian, from the most frequent words of lt-frequency that lt-words and
// lt-words-ai have (REVIEW-levels.md). A placement names the word's entry key, so of two words spelt alike (the verb
// and the adverb matýti) only the placed one gets the level. lt-frequency only orders each level, most frequent
// first. The pack is bundled (plugins/data/lt-levels): a Lithuanian workspace then has level decks under Ready-made
// decks.

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/tools/internal/packkit"
)

const (
	idLevels   = "lt-levels"
	levelsName = "Lithuanian levels, estimated (not official)"
	// maxPlacementField bounds a field of levels-placements.tsv.
	maxPlacementField = 200
	projectRepo       = "https://github.com/Elaktrato/qinqin"
)

// levelCodes are the levels in order, easiest first, as the placements name them; levelDeckNames the names the pack
// gives them (≈, as the estimated levels of de-levels and pt-levels).
var (
	levelCodes     = []string{"A1", "A2", "B1", "B2"}
	levelDeckNames = []string{"≈ A1", "≈ A2", "≈ B1", "≈ B2"}
)

type levelsConfig struct {
	packs, placements, version, out string
}

// levelsVersionRe is the committed pack's version: a date.
var levelsVersionRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

const levelsUsage = `usage (from server/):
  go run ./tools/lithuanianpacks levels --packs <dir> --version YYYY-MM-DD --out <dir> [--placements tools/lithuanianpacks/levels-placements.tsv]`

func runLevels(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("levels", flag.ContinueOnError)
	fs.SetOutput(out)
	var c levelsConfig
	fs.StringVar(&c.packs, "packs", "", "the directory build and frequency wrote (lt-words, lt-words-ai, lt-frequency)")
	fs.StringVar(&c.placements, "placements", "tools/lithuanianpacks/levels-placements.tsv", "the teachers' level placements (REVIEW-levels.md)")
	fs.StringVar(&c.version, "version", "", "the pack's version (YYYY-MM-DD)")
	fs.StringVar(&c.out, "out", "", "the directory to write lt-levels into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("levels takes no arguments, only flags\n%s", levelsUsage)
	}
	if c.packs == "" || c.placements == "" || c.out == "" || !levelsVersionRe.MatchString(c.version) {
		return fmt.Errorf("levels needs --packs, --placements, --out and --version YYYY-MM-DD\n%s", levelsUsage)
	}
	return buildLevels(c, out)
}

// placement is a line of levels-placements.tsv: a word as lt-words writes it, its accented spelling (the word itself
// when the dictionary has no accent marks for it), its entry key and its level index.
type placement struct {
	word, accented, key string
	level, line         int
}

// readPlacements reads levels-placements.tsv: tab-separated word, accented spelling, entry key and level (A1–B2); #
// starts a comment; each key once.
func readPlacements(r io.Reader, name string) ([]placement, error) {
	var out []placement
	seen := map[string]int{}
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			return nil, fmt.Errorf("%s:%d: want the word, its accented spelling, its entry key and the level (A1–B2), tab-separated", name, n)
		}
		for i, f := range cols {
			if len(f) > maxPlacementField || !utf8.ValidString(f) {
				return nil, fmt.Errorf("%s:%d: a field over %d bytes or not UTF-8", name, n, maxPlacementField)
			}
			cols[i] = norm.NFC.String(strings.TrimSpace(f))
		}
		if cols[0] == "" || cols[1] == "" || cols[2] == "" {
			return nil, fmt.Errorf("%s:%d: an empty word, accented spelling or key", name, n)
		}
		lv := slices.Index(levelCodes, cols[3])
		if lv < 0 {
			return nil, fmt.Errorf("%s:%d: level %q, want one of %s", name, n, cols[3], strings.Join(levelCodes, ", "))
		}
		if prev, dup := seen[cols[2]]; dup {
			return nil, fmt.Errorf("%s:%d: %s is on line %d too", name, n, cols[2], prev)
		}
		seen[cols[2]] = n
		out = append(out, placement{word: cols[0], accented: cols[1], key: cols[2], level: lv, line: n})
	}
	return out, sc.Err()
}

// readLevelHeadwords adds a dictionary pack's entries to heads by key: the written form and accented spellings (the
// written form when the entry has none), each as "written\taccented".
func readLevelHeadwords(path string, heads map[string]map[string]bool) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f struct {
		Entries []dictLine `json:"entries"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, e := range f.Entries {
		if heads[e.Key] == nil {
			heads[e.Key] = map[string]bool{}
		}
		if len(e.Readings) == 0 {
			heads[e.Key][e.Written+"\t"+e.Written] = true
		}
		for _, r := range e.Readings {
			heads[e.Key][e.Written+"\t"+r.Value] = true
		}
	}
	return nil
}

// freqRanks is lt-frequency's ranks: by written and accented form, and by written form alone (its best rank).
type freqRanks struct {
	m        packkit.Manifest
	byRow    map[string]int
	byWord   map[string]int
	unranked int
}

func (fr *freqRanks) rank(p placement) int {
	if r, ok := fr.byRow[p.word+"\t"+p.accented]; ok {
		return r
	}
	if r, ok := fr.byWord[p.word]; ok {
		return r
	}
	return math.MaxInt32
}

// readLevelRanks checks that dir is an lt-frequency pack and reads its ranks.
func readLevelRanks(dir string) (*freqRanks, error) {
	fr := &freqRanks{byRow: map[string]int{}, byWord: map[string]int{}}
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &fr.m); err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	if fr.m.ID != idFrequency || fr.m.Type != "frequency" || fr.m.Language != "lt" {
		return nil, fmt.Errorf("%s: %s (%s, %s) is not an lt-frequency pack", dir, fr.m.ID, fr.m.Type, fr.m.Language)
	}
	f, err := os.Open(filepath.Join(dir, "freq.csv"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cr := csv.NewReader(bufio.NewReader(f))
	cr.FieldsPerRecord = 3
	head, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("freq.csv header: %w", err)
	}
	if strings.Join(head, ",") != "term,reading,rank" {
		return nil, fmt.Errorf("freq.csv header is %q, want term,reading,rank", strings.Join(head, ","))
	}
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("freq.csv: %w", err)
		}
		rank, err := strconv.Atoi(rec[2])
		if err != nil || rank <= 0 {
			line, _ := cr.FieldPos(0)
			return nil, fmt.Errorf("freq.csv line %d: rank %q", line, rec[2])
		}
		row := rec[0] + "\t" + rec[1]
		if _, ok := fr.byRow[row]; !ok {
			fr.byRow[row] = rank
		}
		if _, ok := fr.byWord[rec[0]]; !ok {
			fr.byWord[rec[0]] = rank
		}
	}
	return fr, nil
}

// levelsEntry is an entry of levels.json: the written form, its accented spelling and the entry key, which picks the
// placed word of two spelt alike; without a word of that key (lt-words not installed as built) the form and reading
// resolve (levels.Import).
type levelsEntry struct {
	Form    string `json:"form"`
	Reading string `json:"reading"`
	Key     string `json:"key"`
}

// levelsJSON writes each level's words by frequency rank (unranked words last), then written and accented form, one
// entry per line.
func levelsJSON(ps []placement, fr *freqRanks) ([]byte, [4]int, error) {
	var counts [4]int
	byLevel := make([][]placement, len(levelCodes))
	for _, p := range ps {
		byLevel[p.level] = append(byLevel[p.level], p)
	}
	var b bytes.Buffer
	b.WriteString("{\n\t\"unit\": \"word\",\n\t\"levels\": [\n")
	for i, name := range levelDeckNames {
		ws := byLevel[i]
		slices.SortFunc(ws, func(a, c placement) int {
			return cmp.Or(cmp.Compare(fr.rank(a), fr.rank(c)), cmp.Compare(a.word, c.word), cmp.Compare(a.key, c.key))
		})
		counts[i] = len(ws)
		fmt.Fprintf(&b, "\t\t{\n\t\t\t\"name\": %q,\n\t\t\t\"entries\": [\n", name)
		for j, w := range ws {
			e, err := packkit.Marshal(levelsEntry{Form: w.word, Reading: w.accented, Key: w.key}, "")
			if err != nil {
				return nil, counts, err
			}
			b.WriteString("\t\t\t\t")
			b.Write(bytes.TrimSuffix(e, []byte("\n")))
			if j < len(ws)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString("\t\t\t]\n\t\t}")
		if i < len(levelDeckNames)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("\t]\n}\n")
	return b.Bytes(), counts, nil
}

func levelsManifest(version string, freq packkit.Manifest, entries, words int) packkit.Manifest {
	return packkit.Manifest{
		ID: idLevels, Name: levelsName, Version: version, Type: "levels",
		Language: "lt", License: "CC BY-SA 4.0", Format: "json",
		Attribution: "qinqin contributors (the level placements, " + projectRepo + "); the order within each level from the lt-frequency pack (" +
			freq.Attribution + ")",
		Notice: "Estimated A1–B2 word levels for Lithuanian, not official levels: qinqin's own estimate, made without any " +
			"examination's word list. Every word was placed by hand, from a list of the words of the Lithuanian dictionary ranked " +
			"by how often they occur in film and TV subtitles ([FrequencyWords](" + freqURL + "), OpenSubtitles 2018, [CC BY-SA 4.0](" +
			packkit.BySA4URI + "), the lt-frequency pack), and each level lists its words in that order. The pack holds " +
			strconv.Itoa(entries) + " entries of " + strconv.Itoa(words) + " words (a word spelt alike under two parts of speech " +
			"with different meanings, such as ir, conjunction and particle, is listed under each). A word can be a level off, and a basic word the Lithuanian dictionary has no entry for " +
			"has no level. The placements were made and reviewed by agents acting as native-speaker teachers of Lithuanian, not " +
			"yet by a person.",
	}
}

func buildLevels(c levelsConfig, out io.Writer) error {
	heads := map[string]map[string]bool{}
	dicts := []string{idWords}
	if err := readLevelHeadwords(filepath.Join(c.packs, idWords, "dictionary.json"), heads); err != nil {
		return err
	}
	aiPath := filepath.Join(c.packs, idWordsAI, "dictionary.json")
	if _, err := os.Stat(aiPath); err == nil {
		if err := readLevelHeadwords(aiPath, heads); err != nil {
			return err
		}
		dicts = append(dicts, idWordsAI)
	}
	fr, err := readLevelRanks(filepath.Join(c.packs, idFrequency))
	if err != nil {
		return err
	}
	pf, err := os.Open(c.placements)
	if err != nil {
		return err
	}
	defer pf.Close()
	ps, err := readPlacements(pf, c.placements)
	if err != nil {
		return err
	}
	var unknown []string
	for _, p := range ps {
		if !heads[p.key][p.word+"\t"+p.accented] {
			unknown = append(unknown, fmt.Sprintf("%s %s %s (line %d)", p.word, p.accented, p.key, p.line))
		}
		if fr.rank(p) == math.MaxInt32 {
			fr.unranked++
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("%d placements name no entry of %s with that key, word and accented spelling: %s", len(unknown), strings.Join(dicts, " or "), strings.Join(unknown, ", "))
	}
	if len(ps) == 0 {
		return errors.New("no word got a level")
	}
	data, counts, err := levelsJSON(ps, fr)
	if err != nil {
		return err
	}
	words := map[string]bool{}
	for _, p := range ps {
		words[p.word+"\t"+p.accented] = true
	}
	summary := fmt.Sprintf("%d entries of %d words in four levels (≈ A1 %d, ≈ A2 %d, ≈ B1 %d, ≈ B2 %d); %d not in lt-frequency (listed last)",
		len(ps), len(words), counts[0], counts[1], counts[2], counts[3], fr.unranked)
	fmt.Fprintf(out, "%s %s: %s; lt-frequency %s\n", idLevels, c.version, summary, fr.m.Version)
	m := levelsManifest(c.version, fr.m, len(ps), len(words))
	return packkit.WritePack(filepath.Join(c.out, idLevels), m, map[string][]byte{
		"levels.json": data,
		"LICENSE": []byte(packkit.BySALicence("the word levels in this directory (levels.json): qinqin's placements (server/tools/lithuanianpacks/" +
			"levels-placements.tsv) in the order of the lt-frequency pack's ranks, from Hermit Dave's FrequencyWords (" + freqURL + ").")),
		"ATTRIBUTION.md": []byte(attribution(m,
			fmt.Sprintf("Input: lt-frequency %s, the dictionary packs %s, server/tools/lithuanianpacks/levels-placements.tsv", fr.m.Version, strings.Join(dicts, " and ")),
			summary)),
	})
}
