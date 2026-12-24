package main

// The levels command (Korean plan K5b): ko-levels, the Basic Korean
// Dictionary's own learner levels (vocabularyLevel: 초급, 중급, 고급) as a
// levels pack. They are krdict's levels, not TOPIK's (ruling 8.6). The
// advanced level holds about 36,000 words, so it is split by ko-frequency
// rank into its 2,000 most frequent words and the rest; every level lists
// its words most frequent first.

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
)

const (
	idLevels = "ko-levels"
	// advancedTop is how many of the advanced words, by frequency, form their own level.
	advancedTop = 2000
)

// The level names, in order (krdict's levels; the advanced one split in two:
// Advanced 1 its advancedTop words most frequent in ko-frequency, Advanced 2
// the rest). Short, as a chip shows them after the scheme's short name.
var levelNames = []string{
	"Beginner",
	"Intermediate",
	"Advanced 1",
	"Advanced 2",
}

type levelsConfig struct {
	words, frequency, version, out, pin string
}

const levelsUsage = `usage (from server/):
  go run ./tools/koreanpacks levels --words <ko-words dir> --frequency <ko-frequency dir> --version <version> --out <dir>`

func runLevels(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("levels", flag.ContinueOnError)
	fs.SetOutput(out)
	var c levelsConfig
	fs.StringVar(&c.words, "words", "", "ko-words as build writes it")
	fs.StringVar(&c.frequency, "frequency", "", "ko-frequency as the frequency command writes it (the order and the split)")
	fs.StringVar(&c.version, "version", "", "the pack's version")
	fs.StringVar(&c.out, "out", "", "the directory to write ko-levels into")
	fs.StringVar(&c.pin, "pin", "tools/koreanpacks/pin.json", "the pin of the krdict export ko-words was built from (for the credit)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || c.words == "" || c.frequency == "" || c.version == "" || c.out == "" {
		return errors.New("levels needs --words, --frequency, --version and --out\n" + levelsUsage)
	}
	return buildLevels(c, out)
}

// readRanks reads a frequency pack's freq.csv: written form and reading -> rank.
func readRanks(dir string) (map[[2]string]int, error) {
	f, err := os.Open(filepath.Join(dir, "freq.csv"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	if len(recs) == 0 || strings.Join(recs[0], ",") != "term,reading,rank" {
		return nil, fmt.Errorf("%s: freq.csv has no term,reading,rank header", dir)
	}
	out := map[[2]string]int{}
	for _, r := range recs[1:] {
		n, err := strconv.Atoi(r[2])
		if err != nil {
			return nil, fmt.Errorf("%s: rank %q: %w", dir, r[2], err)
		}
		k := [2]string{r[0], r[1]}
		if _, ok := out[k]; !ok {
			out[k] = n
		}
	}
	return out, nil
}

// levelEntry is one entry of levels.json.
type levelEntry struct {
	Form    string `json:"form"`
	Reading string `json:"reading"`
	// Key is the krdict entry (krdict:<target_code>): homonyms share the form and the pronunciation (약: anger,
	// medicine, about), so only the key names the word the list means.
	Key string `json:"key"`
}

// levelWord is a word placed in a level, with its rank (0 when unranked).
type levelWord struct {
	levelEntry
	rank int
}

type levelStats struct {
	perLevel           []int
	ranked, collapsed  int
	leftOut            map[string]int
	sampleAdvancedHigh []string
}

// placeLevels places every krdict word with a level: words only (no phrase,
// idiom, proverb or grammar expression), of a counted part of speech, each
// homonym on its own with its entry key (약 the medicine and 약 about are
// both beginner words; a list naming the form and pronunciation alone gets
// one of them, not always the one meant). An entry listed twice keeps its
// most basic level.
func placeLevels(lines []dictLine, ranks map[[2]string]int, st *levelStats) [][]levelWord {
	best := map[[3]string]int{}
	var order [][3]string
	st.leftOut = map[string]int{}
	for _, l := range lines {
		lvl := l.Attrs["level"]
		if lvl == "" {
			continue
		}
		if l.Attrs["unit"] != "" || len(l.POS) == 0 || !countedPOS(l.POS[0]) {
			st.leftOut[cmp.Or(l.Attrs["unit"], l.POS[0])]++
			continue
		}
		pron := ""
		if len(l.Readings) > 0 {
			pron = l.Readings[0].Value
		}
		k := [3]string{l.Written, pron, l.Key}
		r := levelRank(lvl)
		if old, ok := best[k]; ok {
			st.collapsed++
			best[k] = min(old, r)
			continue
		}
		best[k] = r
		order = append(order, k)
	}
	out := make([][]levelWord, len(levelNames))
	var advanced []levelWord
	for _, k := range order {
		w := levelWord{levelEntry{k[0], k[1], k[2]}, ranks[[2]string{k[0], k[1]}]}
		if w.rank > 0 {
			st.ranked++
		}
		if best[k] == 2 {
			advanced = append(advanced, w)
			continue
		}
		out[best[k]] = append(out[best[k]], w)
	}
	byRank := func(a, b levelWord) int {
		switch {
		case a.rank > 0 && b.rank > 0:
			return cmp.Compare(a.rank, b.rank)
		case a.rank > 0:
			return -1
		case b.rank > 0:
			return 1
		}
		return cmp.Or(cmp.Compare(a.Form, b.Form), cmp.Compare(a.Reading, b.Reading), cmp.Compare(a.Key, b.Key))
	}
	slices.SortStableFunc(advanced, byRank)
	// The frequency list counts a form, not a homonym: of the advanced homonyms of one form and pronunciation only
	// the first (ko-words puts the most basic first) can be among the most frequent, and none when a homonym is a
	// beginner or intermediate word (배 the belly is a beginner word: 배 the boat or pear is not frequent for it).
	var top, rest []levelWord
	seenForm := map[[2]string]bool{}
	for _, lv := range out[:2] {
		for _, w := range lv {
			seenForm[[2]string{w.Form, w.Reading}] = true
		}
	}
	for _, w := range advanced {
		fk := [2]string{w.Form, w.Reading}
		if len(top) < advancedTop && w.rank > 0 && !seenForm[fk] {
			top = append(top, w)
		} else {
			rest = append(rest, w)
		}
		seenForm[fk] = true
	}
	out[2], out[3] = top, rest
	for i := range out {
		slices.SortStableFunc(out[i], byRank)
		st.perLevel = append(st.perLevel, len(out[i]))
	}
	for _, w := range out[2][:min(20, len(out[2]))] {
		st.sampleAdvancedHigh = append(st.sampleAdvancedHigh, w.Form)
	}
	return out
}

// levelsJSON writes levels.json in the layout of the other levels packs:
// one entry per line.
func levelsJSON(levels [][]levelWord) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("{\n\t\"unit\": \"word\",\n\t\"levels\": [\n")
	for i, lv := range levels {
		name, err := packkit.Marshal(levelNames[i], "")
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "\t\t{\n\t\t\t\"name\": %s,\n\t\t\t\"entries\": [\n", bytes.TrimSpace(name))
		for j, w := range lv {
			e, err := packkit.Marshal(w.levelEntry, "")
			if err != nil {
				return nil, err
			}
			b.WriteString("\t\t\t\t")
			b.Write(bytes.TrimSpace(e))
			if j < len(lv)-1 {
				b.WriteString(",")
			}
			b.WriteString("\n")
		}
		b.WriteString("\t\t\t]\n\t\t}")
		if i < len(levels)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("\t]\n}\n")
	return b.Bytes(), nil
}

func levelsManifest(version string, src source) packkit.Manifest {
	return packkit.Manifest{
		ID: idLevels, Name: "Korean levels (Basic Korean Dictionary, not TOPIK)", Version: version, Type: "levels",
		Language: "ko", License: licence, Format: "json",
		Attribution: src.credit() + "; the order within each level and the split of the advanced level from the ko-frequency pack " +
			"(FrequencyWords by Hermit Dave, " + freqURL + ", OpenSubtitles 2018)",
		Notice: "The learner levels of the National Institute of Korean Language's [Basic Korean Dictionary](" + krdictURL + ") " +
			"(한국어기초사전, export of " + src.exportDate + "), shared under [CC BY-SA 2.0 KR](" + bySA2KRURI + "): beginner (초급), " +
			"intermediate (중급) and advanced (고급). They are the dictionary's own levels, not TOPIK levels. The advanced level, about " +
			"36,000 words, is split into its 2,000 words most frequent in film and TV subtitles and the rest, and each level lists its " +
			"words most frequent first (the ko-frequency pack, from [FrequencyWords](" + freqURL + "), [CC BY-SA 4.0](" + bySA4URI + ")). " +
			"Words only: the dictionary's phrases, idioms, proverbs, affixes, endings and grammar expressions are left out.",
	}
}

func buildLevels(c levelsConfig, out io.Writer) error {
	lines, err := readWordPack(c.words)
	if err != nil {
		return err
	}
	ranks, err := readRanks(c.frequency)
	if err != nil {
		return err
	}
	src, err := pinSource(c.pin)
	if err != nil {
		return err
	}
	var st levelStats
	lv := placeLevels(lines, ranks, &st)
	if st.perLevel[0] == 0 {
		return errors.New(c.words + ": no beginner word: not a ko-words pack")
	}
	data, err := levelsJSON(lv)
	if err != nil {
		return err
	}
	m := levelsManifest(c.version, src)
	var counts []string
	for i, n := range st.perLevel {
		counts = append(counts, fmt.Sprintf("%s %d", levelNames[i], n))
	}
	if err := packkit.WritePack(filepath.Join(c.out, idLevels), m, map[string][]byte{
		"levels.json":    data,
		"LICENSE":        []byte(licenceText("the Korean word levels in this directory (levels.json), from the Basic Korean Dictionary (" + krdictURL + ").")),
		"ATTRIBUTION.md": []byte(attribution(m, "Input: ko-words and ko-frequency as built by server/tools/koreanpacks", strings.Join(counts, ", "))),
	}); err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# ko-levels %s\n\n", c.version)
	fmt.Fprintf(&b, "- words per level: %s\n", strings.Join(counts, ", "))
	fmt.Fprintf(&b, "- with a frequency rank: %d; an entry listed twice (kept at the most basic level): %d\n", st.ranked, st.collapsed)
	var left []string
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range st.leftOut {
			if !yield(k) {
				return
			}
		}
	}) {
		left = append(left, fmt.Sprintf("%s %d", k, st.leftOut[k]))
	}
	fmt.Fprintf(&b, "- entries with a level left out: %s\n", strings.Join(left, ", "))
	fmt.Fprintf(&b, "- the first advanced words: %s\n", strings.Join(st.sampleAdvancedHigh, ", "))
	fmt.Fprint(out, b.String())
	return os.WriteFile(filepath.Join(c.out, "REPORT-levels.md"), []byte(b.String()), 0o644)
}

// pinSource reads the krdict export's pin (pin.json) for the credit line;
// the files themselves were checked when ko-words was built.
func pinSource(path string) (source, error) {
	var p pinFile
	b, err := os.ReadFile(path)
	if err != nil {
		return source{}, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return source{}, fmt.Errorf("%s: %w", path, err)
	}
	if p.Repository == "" || p.Commit == "" || p.ExportDate == "" {
		return source{}, fmt.Errorf("%s: needs the repository, the commit and the export date", path)
	}
	return source{repository: p.Repository, commit: p.Commit, exportDate: p.ExportDate}, nil
}
