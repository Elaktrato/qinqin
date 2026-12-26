package main

// The levels command (P5b, #743): pt-levels, estimated A1–B2 word levels for
// European Portuguese, "not the official Camões / CAPLE levels" (owner,
// Portuguese plan §9.2). The teachers' placements (levels-placements.tsv,
// REVIEW.md) are A1 and A2 in full and move words into or out of B1 and B2;
// B1 and B2 are then filled with the most frequent taught words of
// pt-frequency that no line names, up to their sizes. Brazilian words and
// spellings from before 1990 (pt-words' variety BR and pre1990, and the words
// of brazilian.tsv) never get a level: a placement naming one is refused and
// reported. A Portuguese workspace then has level decks under Ready-made
// decks (the server's level import, unchanged), and the course (P15) can
// fill from them. The levels name no reading: a written form is one card.
// A form shared by several words (sumo the adjective "highest" and sumo the
// juice) names the one the list means by its entry key (level-keys.tsv): the
// server would otherwise take the dictionary's first.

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
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

const (
	// removeLevel in levels-placements.tsv keeps a word out of every level.
	removeLevel = "-"
	// maxPlacementField bounds a field of levels-placements.tsv; maxFreqRows
	// and maxFreqField bound pt-frequency's freq.csv.
	maxPlacementField = 200
	maxFreqRows       = 2_000_000
	maxFreqField      = 200
	// defaultB1, defaultB2: the words B1 and B2 hold (placements and the
	// frequency fill together), so that A1–B2 come to about 4,500 words.
	defaultB1 = 1300
	defaultB2 = 2000
)

// levelCodes are the levels in order, easiest first, as the placements name
// them; levelDeckNames the names the pack gives them (≈, as the estimated
// JLPT levels of jlpt-words).
var (
	levelCodes     = []string{"A1", "A2", "B1", "B2"}
	levelDeckNames = []string{"≈ A1", "≈ A2", "≈ B1", "≈ B2"}
)

type levelsConfig struct {
	words, frequency, glosses, placements, brazilian, keys, version, out, language string
	b1, b2                                                                         int
}

const levelsUsage = `usage (from server/):
  go run ./tools/ptfrequency levels [--language pt|es|it] --words <pt-words dir> --frequency <pt-frequency dir> --version <version> --out <dir> [--glosses <enwiktionary-pt-en dir>] [--placements <tsv>] [--brazilian <tsv>] [--keys <tsv>] [--b1 <words>] [--b2 <words>]`

func runLevels(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("levels", flag.ContinueOnError)
	fs.SetOutput(out)
	var c levelsConfig
	fs.StringVar(&c.language, "language", "pt", "the language: pt (European Portuguese) es (the Spanish of Spain, #207), it (standard Italian) or fr (the French of France)")
	fs.StringVar(&c.words, "words", "", "the words pack (pt-words, es-words: a directory with dictionary.json)")
	fs.StringVar(&c.frequency, "frequency", "", "the frequency pack (pt-frequency, es-frequency: a directory with manifest.json and freq.csv), as this tool writes it")
	fs.StringVar(&c.glosses, "glosses", "", "the English meanings pack (a directory with glosses.json): the fill passes over rude words; optional")
	fs.StringVar(&c.placements, "placements", "", "the teachers' level placements (REVIEW.md; default tools/ptfrequency/levels-placements.tsv, es/levels-placements.tsv)")
	fs.StringVar(&c.brazilian, "brazilian", "", "the other variety's words, never given a level (REVIEW.md; default tools/ptfrequency/brazilian.tsv, es/latam.tsv)")
	fs.StringVar(&c.brazilian, "other-words", "", "the same as --brazilian")
	fs.StringVar(&c.keys, "keys", "", "the entry a shared written form means (REVIEW.md; default tools/ptfrequency/level-keys.tsv, es/level-keys.tsv)")
	fs.IntVar(&c.b1, "b1", defaultB1, "the words B1 holds")
	fs.IntVar(&c.b2, "b2", defaultB2, "the words B2 holds")
	fs.StringVar(&c.version, "version", "", "the pack's version")
	fs.StringVar(&c.out, "out", "", "the directory to write the levels pack and REPORT-levels.md into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("levels takes no arguments, only flags\n%s", levelsUsage)
	}
	if err := pickLanguage(fs, c.language, []pathFlag{
		{[]string{"placements"}, &c.placements, func(l language) string { return l.placements }},
		{[]string{"brazilian", "other-words"}, &c.brazilian, func(l language) string { return l.otherList }},
		{[]string{"keys"}, &c.keys, func(l language) string { return l.levelKeys }},
	}); err != nil {
		return err
	}
	if c.words == "" || c.frequency == "" || c.placements == "" || c.version == "" || c.out == "" {
		return fmt.Errorf("levels needs --words, --frequency, --placements, --version and --out\n%s", levelsUsage)
	}
	if c.b1 <= 0 || c.b2 <= 0 {
		return fmt.Errorf("--b1 and --b2 must be positive\n%s", levelsUsage)
	}
	return buildLevels(c, out)
}

// placement is a line of levels-placements.tsv: a word as pt-words writes
// it, its level (A1–B2, or removeLevel) and its set (the theme it moves with,
// or the reason).
type placement struct {
	word, level, set string
	line             int
}

// readPlacements reads levels-placements.tsv: tab-separated word, level and
// set; # starts a comment; each word once.
func readPlacements(path string) ([]placement, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []placement
	seen := map[string]int{}
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 3 || slices.ContainsFunc(cols, func(s string) bool { return strings.TrimSpace(s) == "" }) {
			return nil, fmt.Errorf("%s:%d: want the word, the level (A1–B2 or -) and the set, tab-separated", path, n)
		}
		for _, c := range cols {
			if len(c) > maxPlacementField || !utf8.ValidString(c) {
				return nil, fmt.Errorf("%s:%d: a field over %d bytes or not UTF-8", path, n, maxPlacementField)
			}
		}
		p := placement{word: strings.TrimSpace(cols[0]), level: strings.TrimSpace(cols[1]), set: strings.TrimSpace(cols[2]), line: n}
		if p.level != removeLevel && !slices.Contains(levelCodes, p.level) {
			return nil, fmt.Errorf("%s:%d: level %q, want one of %s or %s", path, n, p.level, strings.Join(levelCodes, ", "), removeLevel)
		}
		if prev, dup := seen[p.word]; dup {
			return nil, fmt.Errorf("%s:%d: %s is on line %d too", path, n, p.word, prev)
		}
		seen[p.word] = n
		out = append(out, p)
	}
	return out, sc.Err()
}

// readLevelKeys reads level-keys.tsv: tab-separated written form, the
// entry key of the word the levels mean by it, and the reason; # starts a
// comment; each form once. A key must be a word of the words pack written
// as the form: a key the pack has lost is an error, not a silent fallback.
func readLevelKeys(path string, ix *index) (map[string]string, error) {
	out := map[string]string{}
	if path == "" {
		return out, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 3 || slices.ContainsFunc(cols, func(s string) bool { return strings.TrimSpace(s) == "" }) {
			return nil, fmt.Errorf("%s:%d: want the form, the entry key and the reason, tab-separated", path, n)
		}
		for _, c := range cols {
			if len(c) > maxPlacementField || !utf8.ValidString(c) {
				return nil, fmt.Errorf("%s:%d: a field over %d bytes or not UTF-8", path, n, maxPlacementField)
			}
		}
		form, key := strings.TrimSpace(cols[0]), strings.TrimSpace(cols[1])
		i, ok := ix.byKey[key]
		if !ok {
			return nil, fmt.Errorf("%s:%d: %s: %s is no word of %s", path, n, form, key, lg.wordsPack)
		}
		if ix.words[i].written != form {
			return nil, fmt.Errorf("%s:%d: %s is written %s, not %s", path, n, key, ix.words[i].written, form)
		}
		if _, dup := out[form]; dup {
			return nil, fmt.Errorf("%s:%d: %s is named twice", path, n, form)
		}
		out[form] = key
	}
	return out, sc.Err()
}

// freqEntry is a row of pt-frequency's freq.csv.
type freqEntry struct {
	term string
	rank int
}

// readFrequencyRows reads freq.csv (term, reading, rank; rows in rank
// order), with limits.
func readFrequencyRows(r io.Reader) ([]freqEntry, error) {
	cr := csv.NewReader(bufio.NewReader(r))
	cr.FieldsPerRecord = 3
	cr.ReuseRecord = true
	head, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("the header: %w", err)
	}
	if strings.Join(head, ",") != "term,reading,rank" {
		return nil, fmt.Errorf("the header is %q, want term,reading,rank", strings.Join(head, ","))
	}
	var out []freqEntry
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := cr.FieldPos(0)
		if len(out) == maxFreqRows {
			return nil, fmt.Errorf("more than %d rows", maxFreqRows)
		}
		for _, f := range rec {
			if len(f) > maxFreqField || !utf8.ValidString(f) {
				return nil, fmt.Errorf("line %d: a field over %d bytes or not UTF-8", line, maxFreqField)
			}
		}
		rank, err := strconv.Atoi(rec[2])
		if err != nil || rank <= 0 {
			return nil, fmt.Errorf("line %d: rank %q", line, rec[2])
		}
		if strings.TrimSpace(rec[0]) == "" {
			return nil, fmt.Errorf("line %d: no term", line)
		}
		if len(out) > 0 && rank < out[len(out)-1].rank {
			return nil, fmt.Errorf("line %d: rank %d is not in rank order", line, rank)
		}
		out = append(out, freqEntry{term: rec[0], rank: rank})
	}
	return out, nil
}

// readFrequencyPack checks that dir is a pt-frequency pack and reads its rows.
func readFrequencyPack(dir string) (packkit.Manifest, []freqEntry, error) {
	var m packkit.Manifest
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return m, nil, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, nil, fmt.Errorf("%s: %w", dir, err)
	}
	if m.ID != lg.freqPack || m.Type != "frequency" || m.Language != lg.code {
		return m, nil, fmt.Errorf("%s: %s (%s, %s) is not a %s pack", dir, m.ID, m.Type, m.Language, lg.freqPack)
	}
	f, err := os.Open(filepath.Join(dir, "freq.csv"))
	if err != nil {
		return m, nil, err
	}
	defer f.Close()
	rows, err := readFrequencyRows(f)
	if err != nil {
		return m, nil, fmt.Errorf("%s: %w", filepath.Join(dir, "freq.csv"), err)
	}
	if len(rows) == 0 {
		return m, nil, fmt.Errorf("%s: no rows", dir)
	}
	return m, rows, nil
}

// spelling is what pt-words says of a written form: whether it has a word,
// and whether one of its words is taught (not BR, not pre1990).
func (ix *index) spelling(written string) (known, taught bool) {
	for _, i := range ix.byWritten[formKey(written)] {
		w := ix.words[i]
		if w.written != written {
			continue
		}
		known = true
		taught = taught || w.taught()
	}
	return known, taught
}

// leveled is a word with a level: its level index and its pt-frequency rank
// (math.MaxInt32: none).
type leveled struct {
	level, rank int
}

type levelsStats struct {
	keyed             int      // entries naming their word's key (level-keys.tsv)
	unusedKeys        []string // level-keys.tsv forms that got no level
	byHand            [4]int
	kept              []string // "-" lines
	refusedVariety    []string // placements of a BR or pre1990 word
	refusedBrazilian  []string // placements of a brazilian.tsv word
	unknown           []string // placements naming no word
	filled            [4]int
	firstRank         [4]int
	lastRank          [4]int
	firstFilled       [4][]string
	passedOver        []string // untaught rows the fill passed over
	rude              []string // rude rows the fill passed over (formentries.go, rude)
	sets              map[string]*[4]int
	setOrder          []string
	final             [4]int
	frequencyVersion  string
	freqRows, wordsIn int
}

// firstFilledShown is how many of each level's frequency words the report
// lists, for the review of a B1/B2 sample.
const firstFilledShown = 150

// maxListed is how many words a report line lists before it cuts the list
// (the kept-out lines are mostly names; the refused and unmatched ones are
// what the pin-time review reads, so they are listed in full).
const maxListed = 60

// placeWords applies the placements, then fills B1 and B2 by rank.
func placeWords(ix *index, rows []freqEntry, ps []placement, br brazilian, c levelsConfig, st *levelsStats) map[string]leveled {
	rankOf := map[string]int{}
	for _, r := range rows {
		if _, ok := rankOf[r.term]; !ok {
			rankOf[r.term] = r.rank
		}
	}
	out := map[string]leveled{}
	named := map[string]bool{}
	st.sets = map[string]*[4]int{}
	for _, p := range ps {
		named[p.word] = true
		if p.level == removeLevel {
			st.kept = append(st.kept, p.word)
			continue
		}
		tag := p.word + " " + p.level
		known, taught := ix.spelling(p.word)
		switch {
		case !known:
			st.unknown = append(st.unknown, tag)
			continue
		case !taught:
			st.refusedVariety = append(st.refusedVariety, tag)
			continue
		}
		if _, ok := br[p.word]; ok {
			st.refusedBrazilian = append(st.refusedBrazilian, tag)
			continue
		}
		lv := slices.Index(levelCodes, p.level)
		rank, ok := rankOf[p.word]
		if !ok {
			rank = math.MaxInt32
		}
		out[p.word] = leveled{level: lv, rank: rank}
		st.byHand[lv]++
		s, ok := st.sets[p.set]
		if !ok {
			s = &[4]int{}
			st.sets[p.set] = s
			st.setOrder = append(st.setOrder, p.set)
		}
		s[lv]++
	}
	sizes := [4]int{0, 0, c.b1, c.b2}
	lv := 2
	have := st.byHand
	for _, r := range rows {
		for lv < len(levelCodes) && have[lv] >= sizes[lv] {
			lv++
		}
		if lv == len(levelCodes) {
			break
		}
		if named[r.term] || strings.ToLower(r.term) != r.term || !isLatinWord(r.term) {
			continue
		}
		known, taught := ix.spelling(r.term)
		if !known {
			continue
		}
		if !taught {
			st.passedOver = append(st.passedOver, r.term)
			continue
		}
		if _, ok := br[r.term]; ok {
			continue
		}
		if ix.rude(r.term) {
			st.rude = append(st.rude, r.term)
			continue
		}
		if _, done := out[r.term]; done {
			continue
		}
		out[r.term] = leveled{level: lv, rank: r.rank}
		have[lv]++
		if st.filled[lv] == 0 {
			st.firstRank[lv] = r.rank
		}
		st.lastRank[lv] = r.rank
		st.filled[lv]++
		if len(st.firstFilled[lv]) < firstFilledShown {
			st.firstFilled[lv] = append(st.firstFilled[lv], r.term)
		}
	}
	return out
}

// levelsEntry is an entry of levels.json: the written form, and no reading
// (pt-words' readings are IPA; the server takes the form's first word).
type levelsEntry struct {
	Form    string `json:"form"`
	Reading string `json:"reading"`
	Key     string `json:"key,omitempty"`
}

// levelsJSON writes levels.json: the four levels in order, each by rank
// (unranked words last), then written form; one entry per line.
func levelsJSON(words map[string]leveled, keys map[string]string, st *levelsStats) ([]byte, error) {
	for form := range keys {
		if _, ok := words[form]; !ok {
			st.unusedKeys = append(st.unusedKeys, form)
		}
	}
	slices.Sort(st.unusedKeys)
	byLevel := make([][]string, len(levelCodes))
	for w, l := range words {
		byLevel[l.level] = append(byLevel[l.level], w)
	}
	var b bytes.Buffer
	b.WriteString("{\n\t\"unit\": \"word\",\n\t\"levels\": [\n")
	for i, name := range levelDeckNames {
		ws := byLevel[i]
		slices.SortFunc(ws, func(a, c string) int { return cmp.Or(cmp.Compare(words[a].rank, words[c].rank), cmp.Compare(a, c)) })
		st.final[i] = len(ws)
		fmt.Fprintf(&b, "\t\t{\n\t\t\t\"name\": %q,\n\t\t\t\"entries\": [\n", name)
		for j, w := range ws {
			if keys[w] != "" {
				st.keyed++
			}
			e, err := json.Marshal(levelsEntry{Form: w, Key: keys[w]})
			if err != nil {
				return nil, err
			}
			b.WriteString("\t\t\t\t")
			b.Write(e)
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
	return b.Bytes(), nil
}

func levelsManifest(version string, freq packkit.Manifest, words, byHand int) packkit.Manifest {
	return packkit.Manifest{
		ID: lg.levelsPack, Name: lg.levelsName, Version: version, Type: "levels",
		Language: lg.code, License: "CC BY-SA 4.0", Format: "json",
		Attribution: "qinqin contributors (the level placements, " + projectRepo + "); the frequency ranks of the " + lg.freqPack + " pack (" +
			freq.Attribution + ")",
		Notice: fmt.Sprintf(lg.levelsNotice, words, byHand),
	}
}

// projectRepo is the project the placements are credited to.
const projectRepo = "https://github.com/Elaktrato/qinqin"

func buildLevels(c levelsConfig, out io.Writer) error {
	ix := newIndex()
	if err := ix.addWords(c.words); err != nil {
		return err
	}
	if c.glosses != "" {
		if err := ix.addGlosses(c.glosses); err != nil {
			return err
		}
	}
	freq, rows, err := readFrequencyPack(c.frequency)
	if err != nil {
		return err
	}
	ps, err := readPlacements(c.placements)
	if err != nil {
		return err
	}
	br, err := readBrazilian(c.brazilian)
	if err != nil {
		return err
	}
	keys, err := readLevelKeys(c.keys, ix)
	if err != nil {
		return err
	}
	st := levelsStats{frequencyVersion: freq.Version, freqRows: len(rows), wordsIn: len(ix.words)}
	words := placeWords(ix, rows, ps, br, c, &st)
	if len(words) == 0 {
		return errors.New("no word got a level")
	}
	data, err := levelsJSON(words, keys, &st)
	if err != nil {
		return err
	}
	byHand := 0
	for _, n := range st.byHand {
		byHand += n
	}
	report := levelsReport(c, ps, st)
	fmt.Fprint(out, report)
	m := levelsManifest(c.version, freq, len(words), byHand)
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	if err := packkit.WritePack(filepath.Join(c.out, lg.levelsPack), m, map[string][]byte{
		"levels.json": data,
		"LICENSE": []byte(packkit.BySALicence("the word levels in this directory (levels.json): qinqin's placements (server/" + lg.placements +
			") and the ranks of the " + lg.freqPack + " pack, from Hermit Dave's FrequencyWords (" + freqURL + ").")),
		"ATTRIBUTION.md": []byte(attribution(m,
			fmt.Sprintf("Input: %s %s (%d rows), %s, server/%s (%d lines) and %s", lg.freqPack, freq.Version, len(rows), lg.wordsPack, lg.placements, len(ps), filepath.Base(lg.otherList)),
			fmt.Sprintf("%d words in four levels (≈ A1 %d, ≈ A2 %d, ≈ B1 %d, ≈ B2 %d); placed by hand: %d", len(words), st.final[0], st.final[1], st.final[2], st.final[3], byHand))),
	}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT-levels.md"), []byte(report), 0o644)
}

func levelsReport(c levelsConfig, ps []placement, st levelsStats) string {
	var b strings.Builder
	list := func(xs []string) string {
		if len(xs) == 0 {
			return "0"
		}
		if len(xs) > maxListed {
			return fmt.Sprintf("%d (%s, …)", len(xs), strings.Join(xs[:maxListed], ", "))
		}
		return fmt.Sprintf("%d (%s)", len(xs), strings.Join(xs, ", "))
	}
	all := func(xs []string) string {
		if len(xs) == 0 {
			return "0"
		}
		return fmt.Sprintf("%d (%s)", len(xs), strings.Join(xs, ", "))
	}
	fmt.Fprintf(&b, "# %s %s\n\n", lg.levelsPack, c.version)
	fmt.Fprintf(&b, "%s %s: %d rows; %d %s entries; %d placement lines. B1 holds %d words, B2 %d.\n\n",
		lg.freqPack, st.frequencyVersion, st.freqRows, st.wordsIn, lg.wordsPack, len(ps), c.b1, c.b2)
	b.WriteString("## Placements (levels-placements.tsv)\n\n")
	fmt.Fprintf(&b, "- placed by hand: %d (A1 %d, A2 %d, B1 %d, B2 %d); kept out of every level: %s\n",
		st.byHand[0]+st.byHand[1]+st.byHand[2]+st.byHand[3], st.byHand[0], st.byHand[1], st.byHand[2], st.byHand[3], list(st.kept))
	fmt.Fprintf(&b, "- refused, %s in %s: %s\n", lg.untaughtWord, lg.wordsPack, all(st.refusedVariety))
	if c.brazilian != "" { // Italian names no list of the other variety's words
		fmt.Fprintf(&b, "- refused, a %s word of %s: %s\n", lg.otherWords, filepath.Base(c.brazilian), all(st.refusedBrazilian))
	}
	fmt.Fprintf(&b, "- no word of %s: %s\n", lg.wordsPack, all(st.unknown))
	fmt.Fprintf(&b, "- entries naming their word by key (%s): %d; its forms with no level: %s\n", filepath.Base(c.keys), st.keyed, all(st.unusedKeys))
	b.WriteString("\n## Sets (the levels of each set's placed words)\n\n")
	for _, s := range st.setOrder {
		var parts []string
		for i, n := range st.sets[s] {
			if n > 0 {
				parts = append(parts, fmt.Sprintf("%s %d", levelCodes[i], n))
			}
		}
		fmt.Fprintf(&b, "- %s: %s\n", s, strings.Join(parts, ", "))
	}
	b.WriteString("\n## The frequency fill\n\n")
	for i := 2; i < len(levelCodes); i++ {
		if st.filled[i] == 0 {
			fmt.Fprintf(&b, "- %s: 0 by frequency\n", levelCodes[i])
			continue
		}
		fmt.Fprintf(&b, "- %s: %d by frequency (ranks %d–%d)\n", levelCodes[i], st.filled[i], st.firstRank[i], st.lastRank[i])
	}
	fmt.Fprintf(&b, "- not taught (%s in %s), passed over: %s\n", lg.notTaught, lg.wordsPack, all(st.passedOver))
	fmt.Fprintf(&b, "- rude (the card leads with a sense labelled vulgar, offensive or a slur, or every entry's first sense is; only a placement line gives one a level), passed over: %s\n", all(st.rude))
	for i := 2; i < len(levelCodes); i++ {
		fmt.Fprintf(&b, "\nThe first %d %s words by frequency, for the teachers' B1/B2 sample (REVIEW.md):\n\n%s\n",
			len(st.firstFilled[i]), levelCodes[i], strings.Join(st.firstFilled[i], ", "))
	}
	b.WriteString("\n## " + lg.levelsPack + "\n\n")
	for i, name := range levelDeckNames {
		fmt.Fprintf(&b, "- %s: %d\n", name, st.final[i])
	}
	return b.String()
}
