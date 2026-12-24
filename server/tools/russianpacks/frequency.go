package main

// The frequency command (R5a, #715): ru-frequency, a language-only frequency
// pack from Hermit Dave's FrequencyWords list for Russian (OpenSubtitles
// 2018), each listed form's count added to every word of ru-words it is a
// form of. Its rows are a word's written form and stressed form, so the Top
// 500/1000/2000 starter decks (server/internal/freq/top.go) and the lookup
// ranks resolve them to the ru-words entries.

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

const (
	idFrequency = "ru-frequency"
	freqURL     = "https://github.com/hermitdave/FrequencyWords"
)

type freqConfig struct {
	words                                 wordPacks
	list, listPin, stoplist, version, out string
}

// wordPacks is the repeatable --words flag: ru-words, then any other
// language-only word pack of the same format (ru-words-wiktionary, #717).
type wordPacks []string

func (w *wordPacks) String() string     { return strings.Join(*w, ",") }
func (w *wordPacks) Set(v string) error { *w = append(*w, v); return nil }

const frequencyUsage = `usage (from server/):
  go run ./tools/russianpacks frequency --words <ru-words dir> [--words <ru-words-wiktionary dir>] --list <ru_full.txt> --version <version> --out <dir> [--list-pin <json>] [--stoplist <tsv>]`

func runFrequency(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("frequency", flag.ContinueOnError)
	fs.SetOutput(out)
	var c freqConfig
	fs.Var(&c.words, "words", "a word pack (a directory with dictionary.json) as build writes it: ru-words, and again for ru-words-wiktionary")
	fs.StringVar(&c.list, "list", "", "FrequencyWords' ru_full.txt at the pinned commit")
	fs.StringVar(&c.listPin, "list-pin", "tools/russianpacks/frequency-pin.json", "the pin of the list (its commit, size and SHA-256)")
	fs.StringVar(&c.stoplist, "stoplist", "tools/russianpacks/frequency-stoplist.tsv", "the words that take no count (REVIEW.md)")
	fs.StringVar(&c.version, "version", "", "the pack's version")
	fs.StringVar(&c.out, "out", "", "the directory to write ru-frequency and REPORT-frequency.md into")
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

// lemma is one ru-words entry a count can go to.
type lemma struct {
	key, written, stress string
}

// lemmaIndex maps a form, in lower case without stress marks (ё kept), to the
// lemmas it is a form of.
//
// Its forms are ru-words' own: each headword and every form of its
// declension, conjugation and comparison tables (addWords). ru-forms (R3,
// #716) is one more possible source, not wired in yet: its lines name a
// lemma by written form and part of speech, not by ru-words key, so homographs
// (за́мок, замо́к) need resolving first, and OpenCorpora's forms would move the
// ranks of the reviewed Top 2000. When it is wired in: an addForms(dir) that
// calls add(form, lemma) per line, called in frequency() after addWords, with
// a --forms flag; the counting, the ё rule, the stoplist and the pack stay as
// they are.
type lemmaIndex struct {
	lemmas []lemma
	byKey  map[string]int
	forms  map[string][]int
	nforms map[int]int // lemma -> how many forms it has
}

func newLemmaIndex() *lemmaIndex {
	return &lemmaIndex{byKey: map[string]int{}, forms: map[string][]int{}, nforms: map[int]int{}}
}

func formKey(f string) string { return strings.ToLower(plain(f)) }

// add records form as a form of the lemma at i.
func (ix *lemmaIndex) add(form string, i int) {
	k := formKey(form)
	if k == "" || slices.Contains(ix.forms[k], i) {
		return
	}
	ix.forms[k] = append(ix.forms[k], i)
	ix.nforms[i]++
}

// tableAttrs are the attrs of a ru-words entry that hold forms
// (docs/contracts/inflection/tables.json): every string in them is a form.
var tableAttrs = []string{"declension", "conjugation", "comparison"}

// addWords reads ru-words' dictionary.json: each entry a lemma, its headword
// and its tables' forms its forms.
func (ix *lemmaIndex) addWords(dir string) error {
	path := filepath.Join(dir, "dictionary.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f struct{ Entries []dictLine }
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, l := range f.Entries {
		if l.Key == "" || len(l.Readings) == 0 || l.Readings[0].Type != readingStress {
			return fmt.Errorf("%s: %q has no key or stressed form: not a ru-words pack", path, l.Written)
		}
		if _, ok := ix.byKey[l.Key]; ok {
			continue
		}
		i := len(ix.lemmas)
		ix.lemmas = append(ix.lemmas, lemma{key: l.Key, written: l.Written, stress: l.Readings[0].Value})
		ix.byKey[l.Key] = i
		ix.add(l.Written, i)
		ix.add(l.Readings[0].Value, i)
		for _, a := range tableAttrs {
			if l.Attrs[a] == "" {
				continue
			}
			var t any
			if err := json.Unmarshal([]byte(l.Attrs[a]), &t); err != nil {
				return fmt.Errorf("%s: %s: %s: %w", path, l.Key, a, err)
			}
			eachString(t, func(s string) { ix.add(s, i) })
		}
	}
	if len(ix.lemmas) == 0 {
		return fmt.Errorf("%s: no words", path)
	}
	return nil
}

// eachString calls fn with every string in a decoded JSON value.
func eachString(v any, fn func(string)) {
	switch v := v.(type) {
	case string:
		fn(v)
	case []any:
		for _, x := range v {
			eachString(x, fn)
		}
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(v)) {
			eachString(v[k], fn)
		}
	}
}

// isLower: a lemma written in lower case (not a name, a place or an
// abbreviation).
func (l lemma) isLower() bool { return strings.ToLower(l.written) == l.written }

// isHead reports whether form is the headword of the lemma at i.
func (ix *lemmaIndex) isHead(i int, form string) bool { return formKey(ix.lemmas[i].written) == form }

// oneHeadword reports whether the lemmas share one headword (one lemma, or
// homographs such as пра́вило and прави́ло, whose forms are all shared).
func (ix *lemmaIndex) oneHeadword(ls []int) bool {
	for _, i := range ls[1:] {
		if formKey(ix.lemmas[i].written) != formKey(ix.lemmas[ls[0]].written) {
			return false
		}
	}
	return true
}

// formless reports whether the lemma at i has no form but its headword.
func (ix *lemmaIndex) formless(i int) bool { return ix.nforms[i] <= 1 }

// lemmasOf is the lemmas a listed form (lower case) is a form of. The list
// writes every word in lower case, so a form that is a form of a lower-case
// word counts only for it (вера is the noun, not the name Вера); a form of
// capitalised words alone counts for them (москва, Москва́).
func (ix *lemmaIndex) lemmasOf(form string) []int {
	c := ix.forms[form]
	var lower []int
	for _, i := range c {
		if ix.lemmas[i].isLower() {
			lower = append(lower, i)
		}
	}
	if len(lower) > 0 {
		return lower
	}
	return c
}

// yoVariants is form with one е written as ё, for each е in it.
func yoVariants(form string) []string {
	var out []string
	for i, r := range form {
		if r == 'е' {
			out = append(out, form[:i]+"ё"+form[i+len("е"):])
		}
	}
	return out
}

// stoplist is frequency-stoplist.tsv: the words that take no count, by
// ru-words key (стать|noun) or by written form (every word written so), and
// the listed forms that count for no word ("list:" and the form, as the list
// writes it: subtitle junk, or a form written with е that is a word of its
// own ru-words lacks, so that it does not count for its ё spelling: чем is
// not чём), each with its reason.
//
// "family:" lines (#799) name a мат word family by a regular expression over
// the written form in lower case with ё as е: every word it matches takes no
// count, whole lemmas only, unless a "keep:" line names the word's written
// form (рубля, себе, команда: words that only look like one).
type stoplist struct {
	keys, written, forms map[string]string // entry -> reason
	matched              map[string]bool
	families             []family
	keep                 map[string]string // written form (ё as е) -> reason
}

// family is a "family:" line of the stoplist.
type family struct {
	re  *regexp.Regexp
	src string
}

// listPrefix marks a stoplist line that names a listed form; familyPrefix
// and keepPrefix a мат family and a word it never stops.
const (
	listPrefix   = "list:"
	familyPrefix = "family:"
	keepPrefix   = "keep:"
)

// yoFold is a written form in lower case with ё as е, as the families read it.
func yoFold(w string) string { return strings.ReplaceAll(strings.ToLower(w), "ё", "е") }

func readStoplist(path string) (stoplist, error) {
	s := stoplist{keys: map[string]string{}, written: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{},
		keep: map[string]string{}}
	if path == "" {
		return s, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return s, err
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
		if len(cols) != 2 || strings.TrimSpace(cols[0]) == "" || strings.TrimSpace(cols[1]) == "" {
			return s, fmt.Errorf("%s:%d: want a ru-words key or a written form, and the reason, tab-separated", path, n)
		}
		entry := cols[0]
		m := s.written
		if src, ok := strings.CutPrefix(entry, familyPrefix); ok {
			re, err := regexp.Compile(src)
			if err != nil {
				return s, fmt.Errorf("%s:%d: %v", path, n, err)
			}
			s.families = append(s.families, family{re: re, src: src})
			continue
		}
		switch {
		case strings.HasPrefix(entry, keepPrefix):
			m, entry = s.keep, yoFold(strings.TrimPrefix(entry, keepPrefix))
		case strings.HasPrefix(entry, listPrefix):
			m, entry = s.forms, strings.TrimPrefix(entry, listPrefix)
		case strings.Contains(entry, "|"):
			m = s.keys
		}
		if _, dup := m[entry]; dup {
			return s, fmt.Errorf("%s:%d: %s twice", path, n, entry)
		}
		m[entry] = cols[1]
	}
	return s, sc.Err()
}

// stops reports whether the stoplist names l, and remembers the entry that did.
func (s stoplist) stops(l lemma) bool {
	if _, ok := s.keys[l.key]; ok {
		s.matched[l.key] = true
		return true
	}
	if _, ok := s.written[l.written]; ok {
		s.matched[l.written] = true
		return true
	}
	w := yoFold(l.written)
	if _, ok := s.keep[w]; ok {
		s.matched[keepPrefix+w] = true
		return false
	}
	for _, f := range s.families {
		if f.re.MatchString(w) {
			s.matched[familyPrefix+f.src] = true
			return true
		}
	}
	return false
}

// freqRow is one row of freq.csv: a word's written and stressed forms and
// its summed count.
type freqRow struct {
	written, stress string
	count           int64
}

// formCount is a listed form and its count, for the report.
type formCount struct {
	form  string
	count int64
}

type freqStats struct {
	lines, bad          int
	exact, yo, unmapped int
	yoAmbiguous         int
	exactCount, yoCount int64
	unmappedCount, all  int64
	topUnmapped         []formCount // the most frequent forms that found no word
	yoAmbiguousExamples []string
	yoExamples          []string
	stopped             []string // lemmas the stoplist kept out that had a count
	stoppedForms        []string // listed forms the stoplist kept out
	notEstablished      int      // counts not given to a lemma that is not established for the form
	lemmas, rows        int
}

// maxListLine bounds a line of the list (a word and a count).
const maxListLine = 1 << 10

// rank reads the list ("form count" per line, lower case, most frequent
// first) and sums each form's count into the lemmas it is a form of. A form
// of several lemmas counts for the established ones: those whose evidence is
// at least half the best one's, and those with no other form (an adverb, a
// particle, an indeclinable word). A lemma's evidence is the count of the
// forms that are its alone (or its and its homographs' alone), of its
// headword where no other lemma of the form has it as headword, and, for a
// lemma with no other form, of its one form. So уже counts for the adverb уже́
// and not for у́же of у́зкий, мой for мой and not for мыть's imperative, мочь
// for the verb and not the noun мочь, and всё for всё (and весь).
//
// A form that is no form of any word but, with one of its е written as ё, is
// a form of some (идет, еще, ее) counts for those, if exactly one such
// spelling is known; a form that is itself known never moves to its ё
// spelling (все stays весь and все, apart from всё).
func (ix *lemmaIndex) rank(r io.Reader, stop stoplist, st *freqStats) ([]freqRow, error) {
	type listed struct {
		form   string
		count  int64
		lemmas []int
	}
	var mapped []listed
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
		form := strings.ToLower(f[0])
		st.all += n
		if _, ok := stop.forms[form]; ok {
			st.stoppedForms = append(st.stoppedForms, fmt.Sprintf("%s %d", form, n))
			continue
		}
		ls := ix.lemmasOf(form)
		switch {
		case len(ls) > 0:
			st.exact++
			st.exactCount += n
		default:
			var known []string
			for _, v := range yoVariants(form) {
				if len(ix.forms[v]) > 0 {
					known = append(known, v)
				}
			}
			switch len(known) {
			case 1:
				ls = ix.lemmasOf(known[0])
				st.yo++
				st.yoCount += n
				if len(st.yoExamples) < 12 {
					st.yoExamples = append(st.yoExamples, form+" → "+known[0])
				}
			case 0:
				st.unmapped++
				st.unmappedCount += n
				if len(st.topUnmapped) < 40 && isCyrillicWord(form) {
					st.topUnmapped = append(st.topUnmapped, formCount{form, n})
				}
				continue
			default:
				st.yoAmbiguous++
				st.unmapped++
				st.unmappedCount += n
				if len(st.yoAmbiguousExamples) < 12 {
					st.yoAmbiguousExamples = append(st.yoAmbiguousExamples, form+" ("+strings.Join(known, ", ")+")")
				}
				continue
			}
		}
		mapped = append(mapped, listed{form, n, ls})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	evidence := map[int]int64{}
	for _, m := range mapped {
		heads := 0
		for _, i := range m.lemmas {
			if ix.isHead(i, m.form) {
				heads++
			}
		}
		own := ix.oneHeadword(m.lemmas)
		for _, i := range m.lemmas {
			if own || ix.formless(i) || (heads == 1 && ix.isHead(i, m.form)) {
				evidence[i] += m.count
			}
		}
	}
	counts := map[int]int64{}
	for _, m := range mapped {
		top := int64(0)
		for _, i := range m.lemmas {
			top = max(top, evidence[i])
		}
		for _, i := range m.lemmas {
			if 2*evidence[i] >= top || ix.formless(i) {
				counts[i] += m.count
			} else {
				st.notEstablished++
			}
		}
	}
	// One row per written and stressed form: words that share both (the
	// noun and the adverb тут) are one row, with the larger count, since a
	// listed form counted for each.
	best := map[[2]string]int64{}
	for _, i := range slices.Sorted(maps.Keys(counts)) {
		l := ix.lemmas[i]
		if stop.stops(l) {
			st.stopped = append(st.stopped, fmt.Sprintf("%s (%d)", l.key, counts[i]))
			continue
		}
		st.lemmas++
		k := [2]string{l.written, l.stress}
		best[k] = max(best[k], counts[i])
	}
	rows := make([]freqRow, 0, len(best))
	for k, n := range best {
		rows = append(rows, freqRow{k[0], k[1], n})
	}
	slices.SortFunc(rows, func(a, b freqRow) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.written, b.written), cmp.Compare(a.stress, b.stress))
	})
	st.rows = len(rows)
	return rows, nil
}

func isCyrillicWord(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return !unicode.Is(unicode.Cyrillic, r) && r != '-' }) < 0
}

// rowsCSV is the pack's freq.csv: term (the written form), reading (the
// stressed form, so homographs such as за́мок and замо́к rank apart), rank.
func rowsCSV(rows []freqRow) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"term", "reading", "rank"}); err != nil {
		return nil, err
	}
	for i, r := range rows {
		if err := w.Write([]string{r.written, r.stress, strconv.Itoa(i + 1)}); err != nil {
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
		ID: idFrequency, Name: "Russian word frequency (subtitles)", Version: version, Type: "frequency",
		Language: "ru", License: "CC BY-SA 4.0", Format: "freq-csv",
		Attribution: "FrequencyWords by Hermit Dave (" + freqURL + ", commit " + short(pin.Commit) + "), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); " +
			"word forms grouped by the words and tables of OpenRussian.org's export (" + exportURL + ")",
		Notice: "How often Russian words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for Russian " +
			"(OpenSubtitles 2018, [CC BY-SA 4.0](" + bySA4URI + ")). qinqin added the counts of every form of a word to its dictionary form, " +
			"using the words and inflection tables of [OpenRussian](" + openRussianURL + ") (CC BY-SA 4.0, the ru-words pack); a form that may " +
			"belong to several words counts for those its other forms show to be in use, and a form written with е for ё counts for the ё word only when that is the one " +
			"reading. A reviewed list of words (names, мат, and words whose count belongs to another word) takes no count. The words of the " +
			"Top 2000 were reviewed by agents acting as native-speaker teachers of Russian, not yet by a person.",
	}
}

func frequency(c freqConfig, out io.Writer) error {
	pin, err := checkListPin(c.listPin, c.list)
	if err != nil {
		return err
	}
	ix := newLemmaIndex()
	for _, w := range c.words {
		if err := ix.addWords(w); err != nil {
			return err
		}
	}
	// R3 (#716): read ru-forms here (ix.addForms) once it exists.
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
	rows, err := ix.rank(f, stop, &st)
	if err != nil {
		return fmt.Errorf("%s: %w", c.list, err)
	}
	if len(rows) == 0 {
		return fmt.Errorf("%s: no form matched a word", c.list)
	}
	data, err := rowsCSV(rows)
	if err != nil {
		return err
	}
	report := frequencyReport(c, pin, ix, stop, st, rows)
	fmt.Fprint(out, report)
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	m := frequencyManifest(c.version, pin)
	inputs := fmt.Sprintf("Input: %s at commit %s, %s (%d bytes, SHA-256 %s; server/tools/russianpacks/frequency-pin.json), and ru-words",
		pin.Repository, pin.Commit, pin.Path, pin.Bytes, pin.SHA256)
	if err := packkit.WritePack(filepath.Join(c.out, idFrequency), m, map[string][]byte{
		"freq.csv": data,
		"LICENSE": []byte(bySALicence("the frequency list in this directory (freq.csv), from Hermit Dave's FrequencyWords (" + freqURL +
			"), grouped by the words and tables of OpenRussian's export (" + exportURL + ").")),
		"ATTRIBUTION.md": []byte(attribution(m, inputs, fmt.Sprintf("%d words ranked; words kept out by server/tools/russianpacks/frequency-stoplist.tsv: %d", st.rows, len(st.stopped)))),
	}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT-frequency.md"), []byte(report), 0o644)
}

func frequencyReport(c freqConfig, pin listPin, ix *lemmaIndex, stop stoplist, st freqStats, rows []freqRow) string {
	var b strings.Builder
	pct := func(n int64) string {
		if st.all == 0 {
			return "0"
		}
		return strconv.FormatFloat(100*float64(n)/float64(st.all), 'f', 1, 64)
	}
	fmt.Fprintf(&b, "# ru-frequency %s\n\n", c.version)
	fmt.Fprintf(&b, "FrequencyWords %s at %s, %s; %d ru-words entries with %d forms.\n\n", pin.Repository, short(pin.Commit), pin.Path, len(ix.lemmas), len(ix.forms))
	b.WriteString("## The list\n\n")
	fmt.Fprintf(&b, "- lines: %d (malformed: %d)\n", st.lines, st.bad)
	fmt.Fprintf(&b, "- forms of a word: %d (%s%% of the running words)\n", st.exact, pct(st.exactCount))
	fmt.Fprintf(&b, "- written with е for ё, one ё spelling known: %d (%s%%): %s\n", st.yo, pct(st.yoCount), strings.Join(st.yoExamples, ", "))
	fmt.Fprintf(&b, "- written with е, several ё spellings known (no count): %d: %s\n", st.yoAmbiguous, strings.Join(st.yoAmbiguousExamples, ", "))
	fmt.Fprintf(&b, "- listed forms kept out by the stoplist: %d (%s)\n", len(st.stoppedForms), strings.Join(st.stoppedForms, ", "))
	fmt.Fprintf(&b, "- no word: %d (%s%%)\n", st.unmapped, pct(st.unmappedCount))
	fmt.Fprintf(&b, "- counts not given to a word of the form that is not established (under half the best one's evidence): %d\n", st.notEstablished)
	b.WriteString("\n## ru-frequency\n\n")
	fmt.Fprintf(&b, "- words with a count: %d, in %d rows (words of one written and stressed form share a row)\n", st.lemmas, st.rows)
	fmt.Fprintf(&b, "- kept out by the stoplist: %d: %s\n", len(st.stopped), strings.Join(st.stopped, ", "))
	var unused []string
	for _, e := range slices.Sorted(maps.Keys(stop.keys)) {
		if !stop.matched[e] {
			unused = append(unused, e)
		}
	}
	for _, e := range slices.Sorted(maps.Keys(stop.written)) {
		if !stop.matched[e] {
			unused = append(unused, e)
		}
	}
	for _, e := range slices.Sorted(maps.Keys(stop.keep)) {
		if !stop.matched[keepPrefix+e] {
			unused = append(unused, keepPrefix+e)
		}
	}
	for _, f := range stop.families {
		if !stop.matched[familyPrefix+f.src] {
			unused = append(unused, familyPrefix+f.src)
		}
	}
	listed := map[string]bool{}
	for _, f := range st.stoppedForms {
		listed[strings.Fields(f)[0]] = true
	}
	for _, e := range slices.Sorted(maps.Keys(stop.forms)) {
		if !listed[e] {
			unused = append(unused, listPrefix+e)
		}
	}
	fmt.Fprintf(&b, "- stoplist lines that matched no counted word: %d %s\n", len(unused), strings.Join(unused, ", "))
	top := rows[:min(20, len(rows))]
	var words []string
	for _, r := range top {
		words = append(words, r.stress)
	}
	fmt.Fprintf(&b, "- the first %d: %s\n", len(top), strings.Join(words, ", "))
	b.WriteString("\n## The most frequent forms with no word\n\n")
	b.WriteString("Forms ru-words has no word or table form for (pronoun and other forms ru-forms, #716, will lead to their words):\n\n")
	var un []string
	for _, u := range st.topUnmapped {
		un = append(un, fmt.Sprintf("%s %d", u.form, u.count))
	}
	b.WriteString(strings.Join(un, ", ") + "\n")
	return b.String()
}
