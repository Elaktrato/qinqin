package main

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lemma"
	"qinqin/tools/internal/packkit"
)

// listPin is pin.json: where the list comes from, its licence and its size
// and SHA-256.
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

// word is one pt-words entry a count can go to. noCount says why it takes no count of its own (formentries.go): it is
// a form of another word, whose count the form gives.
type word struct {
	key, written, variety, pos, noCount string
	// spelling is the word's spelling of today when it is an older or other spelling (es-words' attribute spelling).
	spelling string
}

// taught: not a word of the other variety, nor an older spelling (lg.other, lg.old: BR and pre1990 in pt-words, LatAm
// and old in es-words); the rest is taught.
func (w word) taught() bool { return w.variety != lg.other && w.variety != lg.old }

// isLower: a word written in lower case (not a name or an abbreviation).
func (w word) isLower() bool { return strings.ToLower(w.written) == w.written }

// index maps a form, in lower case, to the words it is a form of.
//
// Its forms are pt-words' own: each headword and every form of its tables
// (addWords), and with --forms the pt-forms index (addForms, #741). A
// hyphenated form no word has counts for the verb pt-lemma's clitic rules
// read in it (rules, cliticHosts).
type index struct {
	rules     *lemma.Table
	senses    map[int][]string // word -> its English senses (--glosses)
	formOf    map[int]int      // word -> the word a sense calls it the plural or feminine of (markFormEntries)
	hidden    map[string]bool  // forms an entry that takes no count is a form of (markFormEntries)
	words     []word
	byKey     map[string]int
	byWritten map[string][]int // lower-case headword -> words
	forms     map[string][]int
	nforms    map[int]int // word -> how many forms it has
}

func newIndex() *index {
	return &index{byKey: map[string]int{}, byWritten: map[string][]int{}, forms: map[string][]int{}, nforms: map[int]int{}}
}

func formKey(f string) string { return strings.ToLower(strings.TrimSpace(f)) }

// add records form as a form of the word at i.
func (ix *index) add(form string, i int) {
	k := formKey(form)
	if k == "" || slices.Contains(ix.forms[k], i) {
		return
	}
	ix.forms[k] = append(ix.forms[k], i)
	ix.nforms[i]++
}

// tableAttrs are the attrs of a pt-words entry that hold its forms (the
// inflection contract, docs/contracts/inflection/, extended for
// Portuguese by P2): every string in their JSON is a form, and a value
// that is not JSON is one form. As P2 (#736) built it, pt-words keeps the
// verb tables in conjugation and a noun's or adjective's other forms in
// its grammar attr (grammarForms).
var tableAttrs = []string{"conjugation", "declension", "inflection", "comparison", "plural", "feminine"}

// grammarForms are the members of pt-words' grammar attr that hold forms
// (docs/contracts/inflection/grammar.json, v2, #736): its gender and a
// contraction's parts are not forms of the word.
var grammarForms = []string{"plural", "feminine", "femininePlural"}

// dictLine is a line of pt-words' dictionary.json (format json, as
// ru-words writes it): only the fields the count needs.
type dictLine struct {
	Written string            `json:"written"`
	Key     string            `json:"key"`
	POS     []string          `json:"pos"`
	Attrs   map[string]string `json:"attrs"`
}

// maxWordsFile bounds dictionary.json.
const maxWordsFile = 1 << 30

// addWords reads pt-words' dictionary.json: each entry a word, its
// headword and its tables' forms its forms.
func (ix *index) addWords(dir string) error {
	path := filepath.Join(dir, "dictionary.json")
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var d struct{ Entries []dictLine }
	if err := json.NewDecoder(io.LimitReader(f, maxWordsFile)).Decode(&d); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, l := range d.Entries {
		if strings.TrimSpace(l.Written) == "" {
			return fmt.Errorf("%s: an entry with no written form: not a %s pack", path, lg.wordsPack)
		}
		key := l.Key
		if key == "" {
			key = l.Written + "|" + strings.Join(l.POS, ",")
		}
		if _, ok := ix.byKey[key]; ok {
			continue
		}
		i := len(ix.words)
		pos := ""
		if len(l.POS) > 0 {
			pos = l.POS[0]
		}
		ix.words = append(ix.words, word{key: key, written: l.Written, variety: l.Attrs["variety"], pos: pos, spelling: l.Attrs["spelling"]})
		ix.byKey[key] = i
		ix.byWritten[formKey(l.Written)] = append(ix.byWritten[formKey(l.Written)], i)
		ix.add(l.Written, i)
		for _, a := range tableAttrs {
			v := l.Attrs[a]
			if v == "" {
				continue
			}
			var t any
			if err := json.Unmarshal([]byte(v), &t); err != nil {
				ix.add(v, i) // a plain form, not JSON
				continue
			}
			eachString(t, func(s string) { ix.add(s, i) })
		}
		if lg.personalInfinitive && len(l.POS) > 0 && l.POS[0] == "verb" && l.Attrs["conjugation"] != "" {
			for _, f := range personalInfinitive(l.Written) {
				ix.add(f, i)
			}
		}
		if v := l.Attrs["grammar"]; v != "" {
			var g map[string]any
			if err := json.Unmarshal([]byte(v), &g); err != nil {
				return fmt.Errorf("%s: %s: grammar: %w", path, key, err)
			}
			for _, m := range grammarForms {
				eachString(g[m], func(s string) { ix.add(s, i) })
			}
		}
	}
	if len(ix.words) == 0 {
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

// isHead reports whether form is the headword of the word at i.
func (ix *index) isHead(i int, form string) bool { return formKey(ix.words[i].written) == form }

// formless reports whether the word at i has no form but its headword.
func (ix *index) formless(i int) bool { return ix.nforms[i] <= 1 }

// wordsOf is the words a listed form (lower case) is a form of. The list
// writes every word in lower case, so a form of a lower-case word counts
// only for it (rosa is the flower, not the name Rosa); a form of
// capitalised words alone counts for them (lisboa, Lisboa). A word that is a form of another (noCount) takes none.
func (ix *index) wordsOf(form string) []int {
	var c []int
	for _, i := range ix.forms[form] {
		if ix.words[i].noCount == "" {
			c = append(c, i)
		}
	}
	var lower []int
	for _, i := range c {
		if ix.words[i].isLower() {
			lower = append(lower, i)
		}
	}
	if len(lower) > 0 {
		return lower
	}
	return c
}

// taughtOf keeps the taught words of ws.
func (ix *index) taughtOf(ws []int) []int {
	var out []int
	for _, i := range ws {
		if ix.words[i].taught() {
			out = append(out, i)
		}
	}
	return out
}

// spellingsOf is the spellings of today of the older-spelling entries whose headword is form, for a language whose
// words pack names them (lg.respell off: es-words' attribute spelling); none for Portuguese, which respells by rule.
func (ix *index) spellingsOf(form string) []string {
	if lg.respell {
		return nil
	}
	var out []string
	for _, i := range ix.forms[form] {
		if w := ix.words[i]; w.variety == lg.old && w.spelling != "" && formKey(w.written) == form && !slices.Contains(out, w.spelling) {
			out = append(out, w.spelling)
		}
	}
	return out
}

// onlyPre1990 reports whether every word of ws is a spelling from before 1990.
func (ix *index) onlyPre1990(ws []int) bool {
	for _, i := range ws {
		if ix.words[i].variety != lg.old {
			return false
		}
	}
	return len(ws) > 0
}

// reasoned is a file of tab-separated lines: an entry, (a target,) a reason.
// stoplist.tsv: a pt-words key or headword (every word written so) that
// takes no count, or "list:" and a listed form that counts for no word.
// spellings.tsv: a listed form, the pt-words key or headword it counts for,
// the reason.
type stoplist struct {
	words, forms map[string]string // entry -> reason
	matched      map[string]bool
}

// listPrefix marks a stoplist line that names a listed form.
const listPrefix = "list:"

func readTSV(path string, cols int, line func(n int, f []string) error) error {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		l := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		fs := strings.Split(l, "\t")
		if len(fs) != cols || slices.ContainsFunc(fs, func(s string) bool { return strings.TrimSpace(s) == "" }) {
			return fmt.Errorf("%s:%d: want %d tab-separated columns, none empty", path, n, cols)
		}
		if err := line(n, fs); err != nil {
			return fmt.Errorf("%s:%d: %w", path, n, err)
		}
	}
	return sc.Err()
}

func readStoplist(path string) (stoplist, error) {
	s := stoplist{words: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{}}
	err := readTSV(path, 2, func(_ int, f []string) error {
		m, entry := s.words, f[0]
		if strings.HasPrefix(entry, listPrefix) {
			m, entry = s.forms, strings.TrimPrefix(entry, listPrefix)
		}
		if _, dup := m[entry]; dup {
			return fmt.Errorf("%s twice", entry)
		}
		m[entry] = f[1]
		return nil
	})
	return s, err
}

// stops reports whether the stoplist names w, and remembers the entry that did.
func (s stoplist) stops(w word) bool {
	for _, e := range []string{w.key, w.written} {
		if _, ok := s.words[e]; ok {
			s.matched[e] = true
			return true
		}
	}
	return false
}

// spellings maps a listed form to the pt-words key or headword it counts for.
type spellings map[string]string

func readSpellings(path string) (spellings, error) {
	s := spellings{}
	err := readTSV(path, 3, func(_ int, f []string) error {
		if _, dup := s[f[0]]; dup {
			return fmt.Errorf("%s twice", f[0])
		}
		s[f[0]] = f[1]
		return nil
	})
	return s, err
}

// brazilian is brazilian.tsv: headwords the teacher review found Brazilian
// only (every common sense), each with the pt-PT word instead. A word named
// there that pt-words marks BR keeps its rank (the Top decks skip it); one
// pt-words does not mark takes no count, so it never enters a deck until
// P2's variety overrides label it (the report lists it).
type brazilian map[string]string

func readBrazilian(path string) (brazilian, error) {
	b := brazilian{}
	err := readTSV(path, 3, func(_ int, f []string) error {
		if _, dup := b[f[0]]; dup {
			return fmt.Errorf("%s twice", f[0])
		}
		b[f[0]] = f[1]
		return nil
	})
	return b, err
}

// target is the words a spellings.tsv line names: the word of that key, else
// the taught words of that headword, else the taught words the target is a
// form of (dra. → doutora reaches doutor when doutora is only its form).
func (ix *index) target(t string) []int {
	if i, ok := ix.byKey[t]; ok {
		return []int{i}
	}
	if ws := ix.taughtOf(ix.byWritten[formKey(t)]); len(ws) > 0 {
		return ws
	}
	return ix.taughtOf(ix.wordsOf(formKey(t)))
}

// freqRow is one row of freq.csv: a headword and its summed count.
type freqRow struct {
	written string
	count   int64
	taught  bool // the headword is a taught word's (the Top decks may take it)
}

// formCount is a listed form and its count, for the report.
type formCount struct {
	form  string
	count int64
}

type freqStats struct {
	lines, bad                        int
	exact, respelled, listed, clitic  int
	unmapped                          int
	exactCount, respelledCount        int64
	listedCount, cliticCount          int64
	unmappedCount, all                int64
	topUnmapped                       []formCount // the most frequent forms that found no word
	respelledExamples, cliticExamples []string
	unusedSpellings                   []string
	stopped                           []string // words the stoplist kept out that had a count
	stoppedForms                      []string // listed forms the stoplist kept out
	stoppedNames                      []string // listed forms of a stoplisted name (Jack: jack)
	formEntries                       []string // entries that are a form of another word, with their headword's count
	formsOf                           []string // entries a sense calls the plural or feminine of a word (markFormsOf)
	names                             int      // names left out (language.namesUncounted)
	pronominal                        int      // forms of a verb and its pronominal verb, counted for the verb (finalaccent.go)
	finalAccent                       []string // forms counted for the word written with its last accent (finalaccent.go)
	unaccented                        []string // forms counted for the word they are written without its accents (unaccented.go)
	notEstablished                    int      // counts not given to a word that is not established for the form
	words, rows                       int
	brazilian, pre1990                []string // untaught words with a count, the most frequent first
	brazilianUnmarked                 []string // brazilian.tsv words pt-words does not mark BR: no count
}

// capitalTwin: the word is written with a capital and a word in lower case of its part of speech is written alike
// (Suo, the formal suo; Dottor beside dottor): the lower-case word takes the count (language.namesUncounted).
func (ix *index) capitalTwin(i int) bool {
	w := ix.words[i]
	if w.isLower() {
		return false
	}
	lower := strings.ToLower(w.written)
	return slices.ContainsFunc(ix.forms[formKey(lower)], func(j int) bool {
		return ix.words[j].isLower() && ix.words[j].pos == w.pos && ix.words[j].written == lower
	})
}

// maxListLine bounds a line of the list (a word and a count).
const maxListLine = 1 << 10

const maxExamples = 12

// resolve is the words a listed form counts for and how it found them.
func (ix *index) resolve(form string, sp spellings) ([]int, string) {
	if t, ok := sp[form]; ok {
		if ws := ix.target(t); len(ws) > 0 {
			return ws, "listed"
		}
	}
	ws := ix.wordsOf(form)
	if len(ws) > 0 && !ix.onlyPre1990(ws) {
		return ws, "exact"
	}
	// A spelling from before 1990 that is no word, or only the old spelling
	// of one: today's spelling (P1.5: never when the form is a word).
	for _, c := range respellings(form) {
		if t := ix.taughtOf(ix.wordsOf(c)); len(t) > 0 {
			return t, "respelled"
		}
	}
	// A headword es-words calls an older spelling (sólo, "superseded spelling of solo"): its spelling of today.
	for _, c := range ix.spellingsOf(form) {
		if t := ix.taughtOf(ix.wordsOf(c)); len(t) > 0 {
			return t, "respelled"
		}
	}
	if len(ws) > 0 {
		return ws, "exact"
	}
	for _, h := range cliticHosts(ix.rules, form) {
		if hs := ix.wordsOf(h); len(hs) > 0 {
			return hs, "clitic"
		}
	}
	return nil, ""
}

// rank reads the list ("form count" per line, lower case, most frequent
// first) and sums each form's count into the words it is a form of
// (resolve). A form of several words counts for the established ones:
// those whose evidence (evidence.go) is at least half the best one's, the
// words whose headword it is with a fifth of it (rapariga beside rapaz, #743),
// and those that have no other form (an adverb, a preposition), whose
// evidence is their one form's count. So "para" counts for the preposition,
// and the verb parar keeps the counts of its own forms.
func (ix *index) rank(r io.Reader, stop stoplist, sp spellings, br brazilian, st *freqStats) ([]freqRow, error) {
	var mapped []listedForm
	usedSpelling := map[string]bool{}
	names := stop.nameForms()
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
		if name, ok := names[form]; ok {
			stop.matched[name] = true
			st.stoppedNames = append(st.stoppedNames, fmt.Sprintf("%s %d", form, n))
			continue
		}
		ix.noteFormEntries(form, n, st)
		ws, how := ix.resolve(form, sp)
		switch how {
		case "exact":
			st.exact++
			st.exactCount += n
		case "listed":
			st.listed++
			st.listedCount += n
			usedSpelling[form] = true
		case "respelled":
			st.respelled++
			st.respelledCount += n
			if len(st.respelledExamples) < maxExamples {
				st.respelledExamples = append(st.respelledExamples, form+" → "+ix.words[ws[0]].written)
			}
		case "clitic":
			st.clitic++
			st.cliticCount += n
			if len(st.cliticExamples) < maxExamples {
				st.cliticExamples = append(st.cliticExamples, form+" → "+ix.words[ws[0]].written)
			}
		default:
			st.unmapped++
			st.unmappedCount += n
			if len(st.topUnmapped) < 60 && isLatinWord(form) {
				st.topUnmapped = append(st.topUnmapped, formCount{form, n})
			}
			ws = nil // no word: unaccented may still find the word it is written without its accents
		}
		mapped = append(mapped, listedForm{form, n, ws})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	for _, k := range slices.Sorted(maps.Keys(sp)) {
		if !usedSpelling[k] {
			st.unusedSpellings = append(st.unusedSpellings, k)
		}
	}
	mapped, st.unaccented = ix.unaccented(mapped)
	mapped, st.finalAccent = ix.finalAccent(mapped)
	mapped, st.pronominal = ix.pronominalBase(mapped)
	mapped = slices.DeleteFunc(mapped, func(m listedForm) bool { return len(m.words) == 0 })
	evidence := ix.evidence(mapped)
	headCount := map[string]int64{}
	for _, m := range mapped {
		headCount[m.form] += m.count
	}
	st.formsOf = ix.markFormsOf(evidence, headCount)
	counts := map[int]int64{}
	for _, m := range mapped {
		top := int64(0)
		for _, i := range m.words {
			top = max(top, evidence[i])
		}
		for _, i := range m.words {
			if ix.words[i].noCount != "" {
				continue
			}
			if 2*evidence[i] >= top || ix.formless(i) || (ix.isHead(i, m.form) && homographShare*evidence[i] >= top) {
				counts[i] += m.count
			} else {
				st.notEstablished++
			}
		}
	}
	// One row per headword: words written alike (colher the verb and the
	// noun) are one row, with the larger count, since a listed form counted
	// for each. The row is taught when one of its words is.
	type acc struct {
		count  int64
		taught bool
	}
	best := map[string]acc{}
	type untaught struct {
		label string
		count int64
	}
	var brs, olds []untaught
	for _, i := range slices.Sorted(maps.Keys(counts)) {
		w := ix.words[i]
		if stop.stops(w) {
			st.stopped = append(st.stopped, fmt.Sprintf("%s (%d)", w.key, counts[i]))
			continue
		}
		if lg.namesUncounted && (w.pos == "name" || ix.capitalTwin(i)) {
			st.names++
			continue
		}
		if instead, ok := br[w.written]; ok && w.variety != lg.other {
			st.brazilianUnmarked = append(st.brazilianUnmarked, fmt.Sprintf("%s (%d; %s %s)", w.key, counts[i], taughtTag(), instead))
			continue
		}
		st.words++
		a := best[w.written]
		a.count = max(a.count, counts[i])
		a.taught = a.taught || w.taught()
		best[w.written] = a
		switch w.variety {
		case lg.other:
			brs = append(brs, untaught{w.written, counts[i]})
		case lg.old:
			olds = append(olds, untaught{w.written, counts[i]})
		}
	}
	for _, u := range []struct {
		from []untaught
		to   *[]string
	}{{brs, &st.brazilian}, {olds, &st.pre1990}} {
		slices.SortFunc(u.from, func(a, b untaught) int { return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.label, b.label)) })
		for _, x := range u.from {
			*u.to = append(*u.to, fmt.Sprintf("%s %d", x.label, x.count))
		}
	}
	rows := make([]freqRow, 0, len(best))
	for k, a := range best {
		rows = append(rows, freqRow{k, a.count, a.taught})
	}
	slices.SortFunc(rows, func(a, b freqRow) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.written, b.written))
	})
	st.rows = len(rows)
	return rows, nil
}

func isLatinWord(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return !unicode.Is(unicode.Latin, r) && r != '-' }) < 0
}

// rowsCSV is the pack's freq.csv: term (the headword), an empty reading (it
// matches any), rank.
func rowsCSV(rows []freqRow) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"term", "reading", "rank"}); err != nil {
		return nil, err
	}
	for i, r := range rows {
		if err := w.Write([]string{r.written, "", strconv.Itoa(i + 1)}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("freq.csv: %w", err)
	}
	return buf.Bytes(), nil
}

func build(c config, out io.Writer) error {
	pin, err := checkListPin(c.listPin, c.list)
	if err != nil {
		return err
	}
	ix := newIndex()
	if err := ix.addWords(c.words); err != nil {
		return err
	}
	if c.forms != "" {
		if err := ix.addForms(c.forms); err != nil {
			return err
		}
	}
	if c.glosses != "" {
		if err := ix.addGlosses(c.glosses); err != nil {
			return err
		}
	}
	if ix.rules, err = readRules(c.rules); err != nil {
		return err
	}
	ix.markFormEntries()
	stop, err := readStoplist(c.stoplist)
	if err != nil {
		return err
	}
	sp, err := readSpellings(c.spellings)
	if err != nil {
		return err
	}
	br, err := readBrazilian(c.brazilian)
	if err != nil {
		return err
	}
	f, err := os.Open(c.list)
	if err != nil {
		return err
	}
	defer f.Close()
	var st freqStats
	rows, err := ix.rank(f, stop, sp, br, &st)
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
	inputs := fmt.Sprintf("Input: %s at commit %s, %s (%d bytes, SHA-256 %s; server/%s), and %s",
		pin.Repository, pin.Commit, pin.Path, pin.Bytes, pin.SHA256, lg.listPin, lg.wordsPack)
	if err := packkit.WritePack(filepath.Join(c.out, lg.freqPack), m, map[string][]byte{
		"freq.csv": data,
		"LICENSE": []byte(packkit.BySALicence("the frequency list in this directory (freq.csv), from Hermit Dave's FrequencyWords (" + freqURL +
			"), grouped by the words and tables of the " + lg.wordsPack + " pack (English and German Wiktionary).")),
		"ATTRIBUTION.md": []byte(attribution(m, inputs, fmt.Sprintf("%d words ranked; words kept out by server/%s: %d", st.rows, lg.stoplist, len(st.stopped)))),
	}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT-frequency.md"), []byte(report), 0o644)
}

// topShown is how many taught rows the report lists: the Top 500 as the
// decks will show it, for the teacher review at pin time (REVIEW.md).
const topShown = 500

func frequencyReport(c config, pin listPin, ix *index, stop stoplist, st freqStats, rows []freqRow) string {
	var b strings.Builder
	pct := func(n int64) string {
		if st.all == 0 {
			return "0"
		}
		return strconv.FormatFloat(100*float64(n)/float64(st.all), 'f', 1, 64)
	}
	first := func(xs []string, n int) string { return strings.Join(xs[:min(n, len(xs))], ", ") }
	fmt.Fprintf(&b, "# %s %s\n\n", lg.freqPack, c.version)
	fmt.Fprintf(&b, "FrequencyWords %s at %s, %s; %d %s entries with %d forms.\n\n", pin.Repository, short(pin.Commit), pin.Path, len(ix.words), lg.wordsPack, len(ix.forms))
	b.WriteString("## The list\n\n")
	fmt.Fprintf(&b, "- lines: %d (malformed: %d)\n", st.lines, st.bad)
	fmt.Fprintf(&b, "- forms of a word: %d (%s%% of the running words)\n", st.exact, pct(st.exactCount))
	fmt.Fprintf(&b, "- %s counted for today's word: %d (%s%%): %s\n", lg.oldWords, st.respelled, pct(st.respelledCount), strings.Join(st.respelledExamples, ", "))
	fmt.Fprintf(&b, "- forms spellings.tsv leads to a word: %d (%s%%)\n", st.listed, pct(st.listedCount))
	fmt.Fprintf(&b, "- verbs with clitic pronouns counted for the verb: %d (%s%%): %s\n", st.clitic, pct(st.cliticCount), strings.Join(st.cliticExamples, ", "))
	fmt.Fprintf(&b, "- listed forms kept out by the stoplist: %d (%s)\n", len(st.stoppedForms), strings.Join(st.stoppedForms, ", "))
	fmt.Fprintf(&b, "- listed forms of a stoplisted name, kept out (a lower-case word written alike takes no name's count): %d (%s)\n", len(st.stoppedNames), first(st.stoppedNames, 40))
	fmt.Fprintf(&b, "- entries that are a form of another word and take no count of their own (formentries.go; their form counts for that word): %s; the most frequent: %s\n", ix.formEntryCounts(), first(st.formEntries, 80))
	fmt.Fprintf(&b, "- entries a sense calls the plural or feminine of a word with at least half their headword's count as evidence, no count of their own: %d: %s\n", len(st.formsOf), first(st.formsOf, 80))
	fmt.Fprintf(&b, "- forms counted for the word they are written without its accents (unaccented.go: historia for história, not historiar): %d: %s\n", len(st.unaccented), strings.Join(st.unaccented, ", "))
	if lg.finalAccent {
		fmt.Fprintf(&b, "- names left out (it-words keeps them as words, part of speech name; the Top decks are no place for John or Londra), and words in capitals beside a lower-case word of their part of speech (Suo, suo): %d\n", st.names)
		fmt.Fprintf(&b, "- forms of a verb and of a pronominal verb made from it, counted only for the verb (sono: essere, not esserci): %d\n", st.pronominal)
		fmt.Fprintf(&b, "- forms counted for the word written with its last accent (finalaccent.go: piu for più, perchè for perché): %d: %s\n", len(st.finalAccent), first(st.finalAccent, 60))
	}
	fmt.Fprintf(&b, "- no word: %d (%s%%)\n", st.unmapped, pct(st.unmappedCount))
	fmt.Fprintf(&b, "- counts not given to a word of the form that is not established (under half the best one's evidence): %d\n", st.notEstablished)
	fmt.Fprintf(&b, "- spellings.tsv lines that matched no listed form or no word: %d %s\n", len(st.unusedSpellings), strings.Join(st.unusedSpellings, ", "))
	b.WriteString("\n## " + lg.freqPack + "\n\n")
	fmt.Fprintf(&b, "- words with a count: %d, in %d rows (words of one headword share a row)\n", st.words, st.rows)
	fmt.Fprintf(&b, "- %s words with a count (variety %s; ranked, never in the Top decks): %d; the most frequent: %s\n", lg.otherWords, lg.other, len(st.brazilian), first(st.brazilian, 40))
	fmt.Fprintf(&b, "- %s that kept a count (variety %s; no spelling of today found, never in the Top decks; spellings.tsv may lead them): %d; the most frequent: %s\n", lg.oldWords, lg.old, len(st.pre1990), first(st.pre1990, 40))
	fmt.Fprintf(&b, "- %s by %s but not marked %s in %s (no count; %s): %d: %s\n", lg.otherWords, filepath.Base(c.brazilian), lg.other, lg.wordsPack, lg.overridesHint, len(st.brazilianUnmarked), strings.Join(st.brazilianUnmarked, ", "))
	fmt.Fprintf(&b, "- kept out by the stoplist: %d: %s\n", len(st.stopped), strings.Join(st.stopped, ", "))
	var unused []string
	for _, e := range slices.Sorted(maps.Keys(stop.words)) {
		if !stop.matched[e] {
			unused = append(unused, e)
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
	fmt.Fprintf(&b, "- stoplist lines that matched no counted word or listed form: %d %s\n", len(unused), strings.Join(unused, ", "))
	var top []string
	for _, r := range rows {
		if len(top) == topShown {
			break
		}
		if r.taught {
			top = append(top, r.written)
		}
	}
	fmt.Fprintf(&b, "\n## The Top %d as the decks take it\n\nThe first %d rows of a taught word, for the teacher review of REVIEW.md:\n\n%s\n", topShown, len(top), strings.Join(top, ", "))
	b.WriteString("\n## The most frequent forms with no word\n\n")
	b.WriteString("Forms " + lg.wordsPack + " has no word or table form for (" + lg.unmappedHint + "):\n\n")
	var un []string
	for _, u := range st.topUnmapped {
		un = append(un, fmt.Sprintf("%s %d", u.form, u.count))
	}
	b.WriteString(strings.Join(un, ", ") + "\n")
	return b.String()
}
