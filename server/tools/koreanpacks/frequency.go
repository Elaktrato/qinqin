package main

// The frequency command (Korean plan K5a): ko-frequency, a language-only
// frequency pack from Hermit Dave's FrequencyWords list for Korean
// (OpenSubtitles 2018). The list counts eojeol, the space-separated units
// of Korean text (내가, 갔어요, 학교에서는), so each listed form's count goes
// to the dictionary words the ko-lemma table reads it as (나, 가다, 학교),
// and the particles it takes off (가, 에서, 는) count too. Its rows are a
// word's written form and first pronunciation, so the Top 500/1000/2000
// starter decks (server/internal/freq/top.go) and the lookup ranks resolve
// them to the ko-words entries.

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	lemmarules "qinqin/internal/lemma"
	"qinqin/tools/internal/packkit"
)

const (
	idFrequency = "ko-frequency"
	freqURL     = "https://github.com/hermitdave/FrequencyWords"
	bySA4URI    = "https://creativecommons.org/licenses/by-sa/4.0/"
)

// repeated is a repeatable flag.
type repeated []string

func (r *repeated) String() string     { return strings.Join(*r, ",") }
func (r *repeated) Set(v string) error { *r = append(*r, v); return nil }

type freqConfig struct {
	words, meanings                                     repeated
	list, listPin, stoplist, contractions, version, out string
}

const frequencyUsage = `usage (from server/):
  go run ./tools/koreanpacks frequency --words <ko-words dir> [--words <ko-words-wiktionary dir>] --list <ko_full.txt> --version <version> --out <dir>
      [--list-pin tools/koreanpacks/frequency-pin.json] [--stoplist tools/koreanpacks/frequency-stoplist.tsv]
      [--meanings <krdict-en dir> --meanings <enwiktionary-ko-en dir> --meanings <krdict-es dir>]`

func runFrequency(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("frequency", flag.ContinueOnError)
	fs.SetOutput(out)
	var c freqConfig
	fs.Var(&c.words, "words", "a language-only word pack (a directory with dictionary.json): ko-words, and again for ko-words-wiktionary")
	fs.Var(&c.meanings, "meanings", "a meaning pack (a directory with glosses.json and manifest.json), for gaps.tsv; repeatable")
	fs.StringVar(&c.list, "list", "", "FrequencyWords' ko_full.txt at the pinned commit")
	fs.StringVar(&c.listPin, "list-pin", "tools/koreanpacks/frequency-pin.json", "the pin of the list (its commit, size and SHA-256)")
	fs.StringVar(&c.stoplist, "stoplist", "tools/koreanpacks/frequency-stoplist.tsv", "the words and listed forms that take no count")
	fs.StringVar(&c.contractions, "contractions", "tools/koreanpacks/frequency-contractions.tsv", "contracted forms and the words they count for")
	fs.StringVar(&c.version, "version", "", "the pack's version")
	fs.StringVar(&c.out, "out", "", "the directory to write ko-frequency, gaps.tsv and REPORT-frequency.md into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("frequency takes no arguments, only flags\n%s", frequencyUsage)
	}
	if len(c.words) == 0 || c.list == "" || c.listPin == "" || c.version == "" || c.out == "" {
		return fmt.Errorf("frequency needs --words, --list, --list-pin, --version and --out\n%s", frequencyUsage)
	}
	return frequency(c, out)
}

// listPin is frequency-pin.json: where the list comes from, its licence and
// its size and SHA-256.
type listPin struct {
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
	Path       string `json:"path"`
	Bytes      int64  `json:"bytes"`
	SHA256     string `json:"sha256"`
	Licence    string `json:"licence"`
}

func checkListPin(path, list string) (listPin, error) {
	var p listPin
	b, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, fmt.Errorf("%s: %w", path, err)
	}
	if p.Commit == "" || p.Path == "" || p.Bytes <= 0 || p.SHA256 == "" || p.Licence != "CC BY-SA 4.0" {
		return p, fmt.Errorf("%s: needs the commit, the path, the size, the SHA-256 and the licence CC BY-SA 4.0", path)
	}
	f, err := os.Open(list)
	if err != nil {
		return p, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return p, err
	}
	if got := hex.EncodeToString(h.Sum(nil)); n != p.Bytes || got != p.SHA256 {
		return p, fmt.Errorf("%s: %d bytes, sha256 %s; the pin says %d bytes, sha256 %s: download %s at %s", list, n, got, p.Bytes, p.SHA256, p.Path, p.Commit)
	}
	return p, nil
}

// koWord is one word a count can go to: a written form and its first
// pronunciation (the frequency row; empty for the entries krdict gives
// none, its particles, so the particle 가 ranks apart from the noun 가), the
// most basic level of the entries so written and pronounced, and their
// parts of speech.
type koWord struct {
	written, pron string
	rank          int // levelRank: 0 beginner … 3 no level
	pos           []string
	keys          []string
}

// wordLexicon maps a written form to its words (one per pronunciation).
type wordLexicon struct {
	words  []*koWord
	byForm map[string][]int
}

// countedPOS are the parts of speech whose words a count can go to: the
// affixes, endings and entries of no part of speech are not words of
// running text (an ending is counted through its word).
func countedPOS(pos string) bool {
	switch pos {
	case "affix", "ending", "other", "grammar", "phrase", "idiom", "proverb":
		return false
	}
	return true
}

// readWordPack reads a language-only word pack's dictionary.json.
func readWordPack(dir string) ([]dictLine, error) {
	path := filepath.Join(dir, "dictionary.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct{ Entries []dictLine }
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(f.Entries) == 0 {
		return nil, fmt.Errorf("%s: no entries", path)
	}
	return f.Entries, nil
}

func newWordLexicon() *wordLexicon { return &wordLexicon{byForm: map[string][]int{}} }

// add records the entries of a word pack: words only (no phrase, idiom,
// proverb or grammar expression), of a counted part of speech.
func (lx *wordLexicon) add(lines []dictLine) {
	for _, l := range lines {
		if l.Kind != "word" || l.Attrs["unit"] != "" || len(l.POS) == 0 || !countedPOS(l.POS[0]) {
			continue
		}
		pron := "" // a particle has no pronunciation in krdict: its own word, apart from a noun written alike
		if len(l.Readings) > 0 {
			pron = l.Readings[0].Value
		}
		var w *koWord
		for _, i := range lx.byForm[l.Written] {
			if lx.words[i].pron == pron {
				w = lx.words[i]
			}
		}
		if w == nil {
			w = &koWord{written: l.Written, pron: pron, rank: 3}
			lx.byForm[l.Written] = append(lx.byForm[l.Written], len(lx.words))
			lx.words = append(lx.words, w)
		}
		w.rank = min(w.rank, levelRank(l.Attrs["level"]))
		for _, p := range l.POS {
			if !slices.Contains(w.pos, p) {
				w.pos = append(w.pos, p)
			}
		}
		w.keys = append(w.keys, l.Key)
	}
}

// particleForms are the written forms of the lexicon's particles, longest first.
func (lx *wordLexicon) particleForms() []string {
	var out []string
	for f, is := range lx.byForm {
		for _, i := range is {
			if slices.Contains(lx.words[i].pos, "particle") {
				out = append(out, f)
				break
			}
		}
	}
	slices.SortFunc(out, func(a, b string) int {
		return cmp.Or(cmp.Compare(utf8.RuneCountInString(b), utf8.RuneCountInString(a)), cmp.Compare(a, b))
	})
	return out
}

// reading is one way the table reads a listed form: the word, and the
// particles after it (학교에서는: 학교, then 에서 and 는).
type reading struct {
	word      int
	particles []int
	steps     int // the rules applied: 0 for the form as written
}

type freqStats struct {
	lines, bad, mapped, exact, ambiguous, unmapped int
	contracted                                     int
	all, mappedCount, unmappedCount                int64
	topUnmapped                                    []string
	stopped, stoppedForms                          []string
	words, rows                                    int
}

// stoplist is frequency-stoplist.tsv: written forms whose words take no
// count, and listed forms ("list:" and the form) that count for nothing,
// each with its reason.
type stoplist struct {
	written, forms map[string]string
	matched        map[string]bool
}

const listPrefix = "list:"

func readStoplist(path string) (stoplist, error) {
	s := stoplist{written: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{}}
	if path == "" {
		return s, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	for n, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 2 || strings.TrimSpace(cols[0]) == "" || strings.TrimSpace(cols[1]) == "" {
			return s, fmt.Errorf("%s:%d: want a written form (or list: and a listed form) and the reason, tab-separated", path, n+1)
		}
		m, k := s.written, cols[0]
		if f, ok := strings.CutPrefix(k, listPrefix); ok {
			m, k = s.forms, f
		}
		if _, dup := m[k]; dup {
			return s, fmt.Errorf("%s:%d: %s twice", path, n+1, cols[0])
		}
		m[k] = cols[1]
	}
	return s, nil
}

// readContractions reads frequency-contractions.tsv: a listed form, a tab,
// the word and the particles it counts for (space-separated written forms,
// each a word of the lexicon).
func (lx *wordLexicon) readContractions(path string) (map[string]reading, error) {
	out := map[string]reading{}
	if path == "" {
		return out, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	first := func(w string, particle bool) (int, bool) {
		for _, i := range lx.byForm[w] {
			if !particle || slices.Contains(lx.words[i].pos, "particle") {
				return i, true
			}
		}
		return 0, false
	}
	for n, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 2 || len(strings.Fields(cols[1])) == 0 {
			return nil, fmt.Errorf("%s:%d: want a listed form and its words, tab-separated", path, n+1)
		}
		if _, dup := out[cols[0]]; dup {
			return nil, fmt.Errorf("%s:%d: %s twice", path, n+1, cols[0])
		}
		ws := strings.Fields(cols[1])
		w, ok := first(ws[0], false)
		if !ok {
			return nil, fmt.Errorf("%s:%d: %s is no word of the word packs", path, n+1, ws[0])
		}
		r := reading{word: w}
		for _, p := range ws[1:] {
			i, ok := first(p, false)
			if !ok {
				return nil, fmt.Errorf("%s:%d: %s is no word of the word packs", path, n+1, p)
			}
			if pi, ok := first(p, true); ok {
				i = pi
			}
			r.particles = append(r.particles, i)
		}
		out[cols[0]] = r
	}
	return out, nil
}

// maxListLine bounds a line of the list (a form and a count).
const maxListLine = 1 << 10

// readings is how the table reads a listed form: the form itself when it is
// a word, and every candidate of the ko-lemma table that is a word of the
// candidate's class, each with the particles that make up the rest of the
// form when it is a noun followed by particles.
func (lx *wordLexicon) readings(tb *lemmarules.Table, particles []string, form string) (out []reading, exact bool) {
	seen := map[int]bool{}
	for _, i := range lx.byForm[form] {
		if !seen[i] {
			seen[i] = true
			out = append(out, reading{word: i})
			exact = true
		}
	}
	for _, c := range tb.Deinflect(form) {
		for _, i := range lx.byForm[c.Form] {
			if seen[i] || !tb.ClassMatches(c.Class, lx.words[i].pos) {
				continue
			}
			seen[i] = true
			r := reading{word: i, steps: len(c.Reasons)}
			if c.Class == "n" {
				if rest, ok := strings.CutPrefix(form, c.Form); ok {
					r.particles = lx.splitParticles(rest, particles)
				}
			}
			out = append(out, r)
		}
	}
	return out, exact
}

// splitParticles splits rest into particles of the lexicon, longest first;
// nil when it cannot (a copula or a contraction is not counted as particles).
func (lx *wordLexicon) splitParticles(rest string, particles []string) []int {
	var out []int
	for rest != "" {
		found := false
		for _, p := range particles {
			if after, ok := strings.CutPrefix(rest, p); ok {
				for _, i := range lx.byForm[p] {
					if slices.Contains(lx.words[i].pos, "particle") {
						out = append(out, i)
						break
					}
				}
				rest, found = after, true
				break
			}
		}
		if !found {
			return nil
		}
	}
	return out
}

// rank reads the list ("form count" per line, most frequent first) and
// sums each form's count into its words. A form the table reads several
// ways counts for the readings whose word has the most basic krdict level
// (beginner, then intermediate, advanced, none), and among those for the
// ones the fewest rules lead to (the form as written first), then for a
// noun's or pronoun's reading before a verb's (verbal), shared equally
// when several remain: 가요 counts for 가다 (beginner), not for the popular
// song 가요 (intermediate); 나 for the pronoun 나 as written, not for 나다
// or 날다; 거야 for 거 with the particle 야, not for 걸다. The particles of
// the chosen readings count too.
func (lx *wordLexicon) rank(r io.Reader, tb *lemmarules.Table, stop stoplist, contracted map[string]reading, st *freqStats) (map[int]float64, error) {
	particles := lx.particleForms()
	counts := map[int]float64{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, maxListLine), maxListLine)
	for sc.Scan() {
		st.lines++
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			st.bad++
			continue
		}
		n, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil || n <= 0 || !utf8.ValidString(f[0]) {
			st.bad++
			continue
		}
		form := lemmarules.Compose(f[0])
		st.all += n
		if _, ok := stop.forms[form]; ok {
			stop.matched[listPrefix+form] = true
			st.stoppedForms = append(st.stoppedForms, fmt.Sprintf("%s %d", form, n))
			continue
		}
		if !isHangulWord(form) {
			st.unmapped++
			st.unmappedCount += n
			continue
		}
		if c, ok := contracted[form]; ok {
			st.mapped++
			st.mappedCount += n
			st.contracted++
			counts[c.word] += float64(n)
			for _, p := range c.particles {
				counts[p] += float64(n)
			}
			continue
		}
		rs, exact := lx.readings(tb, particles, form)
		if len(rs) == 0 {
			st.unmapped++
			st.unmappedCount += n
			if len(st.topUnmapped) < 60 {
				st.topUnmapped = append(st.topUnmapped, fmt.Sprintf("%s %d", form, n))
			}
			continue
		}
		st.mapped++
		st.mappedCount += n
		if exact {
			st.exact++
		}
		better := func(a, b reading) int {
			return cmp.Or(cmp.Compare(lx.words[a.word].rank, lx.words[b.word].rank), cmp.Compare(a.steps, b.steps),
				cmp.Compare(lx.verbal(a), lx.verbal(b)))
		}
		best := slices.MinFunc(rs, better)
		var chosen []reading
		for _, r := range rs {
			if better(r, best) == 0 {
				chosen = append(chosen, r)
			}
		}
		if len(chosen) > 1 {
			st.ambiguous++
		}
		share := float64(n) / float64(len(chosen))
		for _, r := range chosen {
			counts[r.word] += share
			for _, p := range r.particles {
				counts[p] += share
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}

// verbal is 1 for a reading of a verb or adjective, 0 otherwise: a short
// form read as a pronoun or noun with a particle (난, 넌, 나는) and as a verb
// form (나다, 날다) counts for the noun, as it mostly is in speech.
func (lx *wordLexicon) verbal(r reading) int {
	for _, p := range lx.words[r.word].pos {
		if p == "verb" || p == "adjective" || strings.HasPrefix(p, "auxiliary") {
			return 1
		}
	}
	return 0
}

// isHangulWord: every rune a Hangul syllable or jamo.
func isHangulWord(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool { return !unicode.Is(unicode.Hangul, r) }) < 0
}

// freqRow is one row of freq.csv: a word's written form, its pronunciation
// and its summed count.
type freqRow struct {
	written, pron string
	count         int64
	word          int
}

func (lx *wordLexicon) rows(counts map[int]float64, stop stoplist, st *freqStats) []freqRow {
	var rows []freqRow
	for _, i := range slices.Sorted(maps.Keys(counts)) {
		w := lx.words[i]
		n := int64(math.Round(counts[i]))
		if n <= 0 {
			continue
		}
		if _, ok := stop.written[w.written]; ok {
			stop.matched[w.written] = true
			st.stopped = append(st.stopped, fmt.Sprintf("%s (%d)", w.written, n))
			continue
		}
		rows = append(rows, freqRow{w.written, w.pron, n, i})
	}
	slices.SortFunc(rows, func(a, b freqRow) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.written, b.written), cmp.Compare(a.pron, b.pron))
	})
	st.words, st.rows = len(counts), len(rows)
	return rows
}

// rowsCSV is the pack's freq.csv: term (the written form), reading (the
// first pronunciation, so homographs pronounced apart rank apart; empty for
// a particle, which then resolves to the first entry so written: ko-words
// puts the particles first, basicFirst), rank.
func rowsCSV(rows []freqRow) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"term", "reading", "rank"}); err != nil {
		return nil, err
	}
	for i, r := range rows {
		if err := w.Write([]string{r.written, r.pron, strconv.Itoa(i + 1)}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("freq.csv: %w", err)
	}
	return buf.Bytes(), nil
}

func frequencyManifest(version string, pin listPin) packkit.Manifest {
	return packkit.Manifest{
		ID: idFrequency, Name: "Korean word frequency (subtitles)", Version: version, Type: "frequency",
		Language: "ko", License: "CC BY-SA 4.0", Format: "freq-csv",
		Attribution: "FrequencyWords by Hermit Dave (" + freqURL + ", commit " + short(pin.Commit) + "), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); " +
			"word forms led to their dictionary words by qinqin's ko-lemma rules and the Basic Korean Dictionary's headwords",
		Notice: "How often Korean words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for Korean " +
			"(OpenSubtitles 2018, [CC BY-SA 4.0](" + bySA4URI + ")). The list counts words as written between spaces (내가, 갔어요, " +
			"학교에서는); qinqin added each one's count to the dictionary words its particles and endings lead back to (나, 가다, 학교) " +
			"and to the particles themselves, using its own word-form rules (the ko-lemma pack) and the headwords of the Basic Korean " +
			"Dictionary (ko-words). A form that can be read several ways counts for the most basic word by the dictionary's learner " +
			"level. The ranks are not yet reviewed by a person.",
	}
}

func frequency(c freqConfig, out io.Writer) error {
	pin, err := checkListPin(c.listPin, c.list)
	if err != nil {
		return err
	}
	lx := newWordLexicon()
	for _, w := range c.words {
		lines, err := readWordPack(w)
		if err != nil {
			return err
		}
		lx.add(lines)
	}
	b, err := lemmaRulesJSON()
	if err != nil {
		return err
	}
	tb, err := lemmarules.Parse(b)
	if err != nil {
		return err
	}
	stop, err := readStoplist(c.stoplist)
	if err != nil {
		return err
	}
	f, err := os.Open(c.list)
	if err != nil {
		return err
	}
	defer f.Close()
	var st freqStats
	contracted, err := lx.readContractions(c.contractions)
	if err != nil {
		return err
	}
	counts, err := lx.rank(f, tb, stop, contracted, &st)
	if err != nil {
		return fmt.Errorf("%s: %w", c.list, err)
	}
	rows := lx.rows(counts, stop, &st)
	if len(rows) == 0 {
		return errors.New(c.list + ": no form matched a word")
	}
	data, err := rowsCSV(rows)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	report := frequencyReport(c, pin, lx, stop, st, rows)
	if len(c.meanings) > 0 {
		gaps, gapReport, err := gapsFile(rows, lx, c.meanings)
		if err != nil {
			return err
		}
		report += gapReport
		if err := os.WriteFile(filepath.Join(c.out, "gaps.tsv"), gaps, 0o644); err != nil {
			return err
		}
	}
	fmt.Fprint(out, report)
	m := frequencyManifest(c.version, pin)
	inputs := fmt.Sprintf("Input: %s at commit %s, %s (%d bytes, SHA-256 %s; server/tools/koreanpacks/frequency-pin.json), ko-words and ko-lemma",
		pin.Repository, pin.Commit, pin.Path, pin.Bytes, pin.SHA256)
	if err := packkit.WritePack(filepath.Join(c.out, idFrequency), m, map[string][]byte{
		"freq.csv":       data,
		"LICENSE":        []byte(bySA4Licence("the frequency list in this directory (freq.csv), from Hermit Dave's FrequencyWords (" + freqURL + ").")),
		"ATTRIBUTION.md": []byte(attribution(m, inputs, fmt.Sprintf("%d words ranked; words kept out by server/tools/koreanpacks/frequency-stoplist.tsv: %d", st.rows, len(st.stopped)))),
	}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT-frequency.md"), []byte(report), 0o644)
}

func frequencyReport(c freqConfig, pin listPin, lx *wordLexicon, stop stoplist, st freqStats, rows []freqRow) string {
	var b strings.Builder
	pct := func(n int64) string {
		if st.all == 0 {
			return "0"
		}
		return strconv.FormatFloat(100*float64(n)/float64(st.all), 'f', 1, 64)
	}
	fmt.Fprintf(&b, "# ko-frequency %s\n\n", c.version)
	fmt.Fprintf(&b, "FrequencyWords %s at %s, %s; %d words (written form and pronunciation) from %d word packs.\n\n", pin.Repository, short(pin.Commit), pin.Path, len(lx.words), len(c.words))
	b.WriteString("## The list\n\n")
	fmt.Fprintf(&b, "- lines: %d (malformed: %d)\n", st.lines, st.bad)
	fmt.Fprintf(&b, "- forms led to a word: %d (%s%% of the running words); a word as written: %d\n", st.mapped, pct(st.mappedCount), st.exact)
	fmt.Fprintf(&b, "- contracted forms counted by frequency-contractions.tsv: %d\n", st.contracted)
	fmt.Fprintf(&b, "- forms read several equally good ways (count shared): %d\n", st.ambiguous)
	fmt.Fprintf(&b, "- listed forms kept out by the stoplist: %d (%s)\n", len(st.stoppedForms), strings.Join(st.stoppedForms, ", "))
	fmt.Fprintf(&b, "- no word: %d (%s%%; Latin, digits and forms the rules do not lead to a word)\n", st.unmapped, pct(st.unmappedCount))
	b.WriteString("\nThe rule for a form read several ways: its count goes to the readings whose word has the most basic krdict level ")
	b.WriteString("(beginner, intermediate, advanced, none), then to those the fewest word-form rules lead to (the form as written first), ")
	b.WriteString("then to a noun's or pronoun's reading before a verb's (난 is 나는), shared equally among the rest; the particles of a noun's reading count too. ")
	b.WriteString("A contracted form of frequency-contractions.tsv counts for the words that line names.\n")
	b.WriteString("\n## ko-frequency\n\n")
	fmt.Fprintf(&b, "- words with a count: %d, rows: %d\n", st.words, st.rows)
	fmt.Fprintf(&b, "- kept out by the stoplist: %d: %s\n", len(st.stopped), strings.Join(st.stopped, ", "))
	var unused []string
	for _, k := range slices.Sorted(maps.Keys(stop.written)) {
		if !stop.matched[k] {
			unused = append(unused, k)
		}
	}
	for _, k := range slices.Sorted(maps.Keys(stop.forms)) {
		if !stop.matched[listPrefix+k] {
			unused = append(unused, listPrefix+k)
		}
	}
	fmt.Fprintf(&b, "- stoplist lines that matched nothing: %d %s\n", len(unused), strings.Join(unused, ", "))
	var top []string
	for _, r := range rows[:min(100, len(rows))] {
		top = append(top, r.written)
	}
	fmt.Fprintf(&b, "- the first %d: %s\n", len(top), strings.Join(top, ", "))
	b.WriteString("\n## The most frequent Hangul forms with no word\n\n")
	b.WriteString(strings.Join(st.topUnmapped, ", ") + "\n")
	return b.String()
}

// gapsTop is how many ranked words gaps.tsv looks at.
const gapsTop = 5000

// gapsFile lists the ranked words of the first gapsTop rows that have no
// meaning in a meaning language: rank, word, pronunciation, the languages
// missing (one meaning pack per language pair; the packs given with
// --meanings, read by their manifests' glossLanguage).
func gapsFile(rows []freqRow, lx *wordLexicon, dirs []string) ([]byte, string, error) {
	have := map[string]map[string]bool{} // language -> keys with a meaning
	var langs []string
	for _, d := range dirs {
		var m struct {
			ID            string `json:"id"`
			GlossLanguage string `json:"glossLanguage"`
		}
		b, err := os.ReadFile(filepath.Join(d, "manifest.json"))
		if err != nil {
			return nil, "", err
		}
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, "", fmt.Errorf("%s: %w", d, err)
		}
		lang := cmp.Or(m.GlossLanguage, "en")
		if have[lang] == nil {
			have[lang] = map[string]bool{}
			langs = append(langs, lang)
		}
		b, err = os.ReadFile(filepath.Join(d, "glosses.json"))
		if err != nil {
			return nil, "", err
		}
		var g struct{ Entries []glossLine }
		if err := json.Unmarshal(b, &g); err != nil {
			return nil, "", fmt.Errorf("%s: %w", d, err)
		}
		for _, l := range g.Entries {
			have[lang][l.Key] = true
		}
	}
	slices.Sort(langs)
	var buf bytes.Buffer
	buf.WriteString("rank\tword\tpronunciation\tmissing\n")
	missing := map[string]int{}
	for i, r := range rows[:min(gapsTop, len(rows))] {
		var miss []string
		for _, lang := range langs {
			if !slices.ContainsFunc(lx.words[r.word].keys, func(k string) bool { return have[lang][k] }) {
				miss = append(miss, lang)
				missing[lang]++
			}
		}
		if len(miss) > 0 {
			fmt.Fprintf(&buf, "%d\t%s\t%s\t%s\n", i+1, r.written, r.pron, strings.Join(miss, ","))
		}
	}
	var rep strings.Builder
	fmt.Fprintf(&rep, "\n## gaps.tsv\n\nOf the first %d ranked words, without a meaning in:", min(gapsTop, len(rows)))
	for _, lang := range langs {
		fmt.Fprintf(&rep, " %s %d", lang, missing[lang])
	}
	rep.WriteString("\n")
	return buf.Bytes(), rep.String(), nil
}
