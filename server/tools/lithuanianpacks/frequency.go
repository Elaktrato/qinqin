package main

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lemmaforms"
	"qinqin/tools/internal/packkit"
)

// lt-frequency: how often Lithuanian words occur in film and TV subtitles, FrequencyWords' list grouped by lt-words'
// words through their forms (lt-forms).
const (
	idFrequency = "lt-frequency"
	freqURL     = "https://github.com/hermitdave/FrequencyWords"
)

type freqConfig struct {
	packs, list, listPin, version, out string
}

// listPin is frequency-pin.json: where the list comes from and what it must be.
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
	size, sum, err := packkit.FileSHA256(list)
	if err != nil {
		return p, err
	}
	if size != p.Bytes || sum != p.SHA256 {
		return p, fmt.Errorf("%s: %d bytes, sha256 %s; the pin says %d bytes, sha256 %s: download %s at %s", list, size, sum, p.Bytes, p.SHA256, p.Path, p.Commit)
	}
	return p, nil
}

func runFrequency(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("frequency", flag.ContinueOnError)
	fs.SetOutput(out)
	var c freqConfig
	fs.StringVar(&c.packs, "packs", "", "the directory build wrote (lt-words, lt-forms)")
	fs.StringVar(&c.list, "list", "", "FrequencyWords' lt_full.txt")
	fs.StringVar(&c.listPin, "list-pin", "tools/lithuanianpacks/frequency-pin.json", "the list's pin (size and SHA-256)")
	fs.StringVar(&c.version, "version", "", "the pack's version")
	fs.StringVar(&c.out, "out", "", "the directory to write lt-frequency and REPORT-frequency.md into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if c.packs == "" || c.list == "" || c.version == "" || c.out == "" || fs.NArg() > 0 {
		return fmt.Errorf("frequency needs --packs, --list, --version and --out\n%s", usage)
	}
	return frequency(c, out)
}

// freqWord is one row of the list: a written form with its stressed spelling.
type freqWord struct {
	written, stress string
	count           float64
}

// freqIndex maps a form key (NFC, without accent marks) to the words (indexes into words) it is a form of.
type freqIndex struct {
	words []freqWord
	byRow map[string]int   // written + "\t" + stress -> index
	byKey map[string]int   // word|pos -> index (the first homograph's)
	forms map[string][]int // form key -> words
	verb  map[int]bool     // the words that are verbs
	// finite is forms without participles: a negated form is ne + a verb's finite form (nekaltas is no form of
	// kalti, whose participle kaltas is also a word of its own).
	finite map[string][]int
	// number is a form's number for a word ("sing", "plur"; "" when its rows name none or both): evidence is
	// counted per number, so metas' singular (metu) is no evidence for its plural (metų), which metai shares.
	number map[string]map[int]string
	// function is the words with a part of speech other than noun, adjective or verb (kas, tai, jo): their
	// headword's count stays theirs.
	function map[int]bool
	heads    map[string][]int // headword key -> words
	// accented is the first accented spelling of each written word.
	accented map[string]string
}

// formKey is a form as the index keys it: NFC, its letter case kept.
func formKey(s string) string { return norm.NFC.String(s) }

func (ix *freqIndex) addForm(form string, i int) {
	k := formKey(form)
	if !slices.Contains(ix.forms[k], i) {
		ix.forms[k] = append(ix.forms[k], i)
	}
}

// readWords reads lt-words' dictionary.json: one row per written and stressed form; the headword is a form of it.
func (ix *freqIndex) readWords(path string) error {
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
	// A word without accent marks shares the row of an accented homograph of its spelling (taip and taĩp: English
	// Wiktionary's adverb and conjunction, one written word), so one word is not ranked twice.
	// (lt-words-ai's words, read after lt-words, have no accents: they share lt-words' rows.)
	accentedOf := ix.accented
	for _, e := range f.Entries {
		if _, ok := accentedOf[e.Written]; !ok && len(e.Readings) > 0 {
			accentedOf[e.Written] = e.Readings[0].Value
		}
	}
	for _, e := range f.Entries {
		stress := e.Written
		if len(e.Readings) > 0 {
			stress = e.Readings[0].Value
		} else if a, ok := accentedOf[e.Written]; ok {
			stress = a
		}
		row := e.Written + "\t" + stress
		i, ok := ix.byRow[row]
		if !ok {
			i = len(ix.words)
			ix.words = append(ix.words, freqWord{written: e.Written, stress: stress})
			ix.byRow[row] = i
		}
		if len(e.POS) > 0 && e.POS[0] == "verb" {
			ix.verb[i] = true
		}
		if len(e.POS) > 0 && !slices.Contains([]string{"noun", "adjective", "verb"}, e.POS[0]) {
			ix.function[i] = true
		}
		if len(e.POS) > 0 {
			if _, ok := ix.byKey[e.Written+"|"+e.POS[0]]; !ok {
				ix.byKey[e.Written+"|"+e.POS[0]] = i
			}
		}
		ix.addForm(e.Written, i)
		if k := formKey(e.Written); !slices.Contains(ix.heads[k], i) {
			ix.heads[k] = append(ix.heads[k], i)
		}
	}
	return nil
}

// readForms reads lt-forms: each form counts for its lemma's first homograph.
func (ix *freqIndex) readForms(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	_, err = lemmaforms.Scan("lt", zr, func(r lemmaforms.Row) error {
		if i, ok := ix.byKey[r.Lemma+"|"+r.POS]; ok {
			ix.addForm(r.Form, i)
			k := formKey(r.Form)
			if !slices.Contains(r.Tags, "PRTF") && !slices.Contains(ix.finite[k], i) {
				ix.finite[k] = append(ix.finite[k], i)
			}
			ix.setNumber(k, i, r.Tags)
		}
		return nil
	})
	return err
}

// setNumber records the number a form's row names for word i; rows naming different numbers leave none.
func (ix *freqIndex) setNumber(k string, i int, tags []string) {
	num := ""
	switch {
	case slices.Contains(tags, "sing") && !slices.Contains(tags, "plur"):
		num = "sing"
	case slices.Contains(tags, "plur") && !slices.Contains(tags, "sing"):
		num = "plur"
	}
	m := ix.number[k]
	if m == nil {
		m = map[int]string{}
		ix.number[k] = m
	}
	if old, seen := m[i]; seen && old != num {
		num = ""
	}
	m[i] = num
}

type freqStats struct {
	lines, bad, matched, unmatched, negated, shared int
	all, matchedCount                               int64
	topUnmatched                                    []string
	unmatchedRows                                   []string // form TAB count, list order, the first maxUnmatchedRows
}

// maxPrior is the evidence each word of a shared form starts from.
const maxPrior = 50

// maxUnmatchedRows is how many forms with no word unmatched.tsv lists: the next AI round's input.
const maxUnmatchedRows = 5000

// negated is the verbs a negated form is a form of: Lithuanian writes ne together with a verb (nežinau: ne + žinau,
// of žinoti; nebuvo: ne + buvo, of būti), so a form in ne- that is no word's counts for the verbs of the form without
// it. Only verbs: nelabai is not ne + labai's word.
func (ix *freqIndex) negated(k string) []int {
	var out []int
	for _, rest := range negatedRests(k) {
		for _, i := range ix.finite[rest] {
			if ix.verb[i] && !slices.Contains(out, i) {
				out = append(out, i)
			}
		}
	}
	return out
}

// negatedRests is what a form in ne- may negate: the rest after ne (nežinau: žinau), and before ė the rest after n
// (nėjo: ėjo, ne and ėjo written as one). Rests under three letters are none.
func negatedRests(k string) []string {
	var out []string
	if rest, ok := strings.CutPrefix(k, "ne"); ok && len([]rune(rest)) >= 3 {
		out = append(out, rest)
	}
	if strings.HasPrefix(k, "nė") && len([]rune(k)) >= 4 {
		out = append(out, k[1:])
	}
	return out
}

// count shares each listed form's count among its words: the words whose headword it is when one of them is no noun,
// adjective or verb (kas counts for the pronoun kas, not for kasti, whose future it also is; tai for tai, not for
// tas), else every word it is a form of, the headwords among them (kelis: kẽlis "knee" and keli "several"), else the
// verbs of its form without ne-. A form of one word gives it the whole count, and that count is the word's evidence;
// a form of several words is shared in proportion to their evidence, each starting from a little (maxPrior) (yra counts for būti, whose other forms are
// common, not for irti, whose present it also is), evenly when none has any. Keys keep their letter case: the list is
// in lower case, so Gana (Ghana) and Jūs (the polite you) take nothing of gana and jūs.
func (ix *freqIndex) count(r io.Reader, st *freqStats) error {
	type listed struct {
		k   string
		ws  []int
		n   int64
		own float64
	}
	var rows []listed
	evidence := make([]float64, len(ix.words))
	byNumber := map[string][]float64{"sing": make([]float64, len(ix.words)), "plur": make([]float64, len(ix.words))}
	add := func(k string, i int, n float64) {
		evidence[i] += n
		if num := ix.number[k][i]; num != "" {
			byNumber[num][i] += n
		}
	}
	// evidenceFor is a word's evidence for form k: of k's number, when k names one for it.
	evidenceFor := func(k string, i int) float64 {
		if num := ix.number[k][i]; num != "" {
			return byNumber[num][i]
		}
		return evidence[i]
	}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		st.lines++
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			st.bad++
			continue
		}
		n, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil || n <= 0 {
			st.bad++
			continue
		}
		st.all += n
		k := formKey(f[0])
		ws := ix.heads[k]
		if len(ws) == 0 || !slices.ContainsFunc(ws, func(i int) bool { return ix.function[i] }) {
			ws = ix.forms[k] // the headwords and every word it is a form of
		}
		if len(ws) == 0 {
			ws = ix.negated(k)
			if len(ws) > 0 {
				st.negated++
			}
		}
		if len(ws) == 0 {
			st.unmatched++
			if len(st.topUnmatched) < 100 {
				st.topUnmatched = append(st.topUnmatched, fmt.Sprintf("%s %d", f[0], n))
			}
			if len(st.unmatchedRows) < maxUnmatchedRows {
				st.unmatchedRows = append(st.unmatchedRows, f[0]+"\t"+f[1])
			}
			continue
		}
		st.matched++
		st.matchedCount += n
		if len(ws) == 1 {
			add(k, ws[0], float64(n))
		} else {
			st.shared++
			// The words whose headword this is count it as their evidence (dovana "gift" against dovanas "free",
			// whose feminine forms are all of dovana's: dovana's own spelling is evidence for dovana).
			// Homographs that all have it as their headword (laĩkas, láikas) learn nothing from it.
			if hs := ix.heads[k]; len(hs) > 0 && len(hs) < len(ws) {
				for _, i := range hs {
					add(k, i, float64(n)/float64(len(hs)))
				}
			}
		}
		own := 0.0 // what this row added to each of its headwords' evidence
		if hs := ix.heads[k]; len(ws) > 1 && len(hs) > 0 && len(hs) < len(ws) {
			own = float64(n) / float64(len(hs))
		}
		rows = append(rows, listed{k, ws, n, own})
	}
	if err := sc.Err(); err != nil {
		return err
	}
	for _, r := range rows {
		// A headword's evidence for its own spelling leaves out that spelling's count: kartùs "bitter" does not win
		// kartus (kar̃tas' "times") by the count of kartus itself.
		ev := func(i int) float64 {
			e := evidenceFor(r.k, i)
			if r.own > 0 && slices.Contains(ix.heads[r.k], i) {
				e = max(e-r.own, 0)
			}
			return e
		}
		total := 0.0
		for _, i := range r.ws {
			total += ev(i)
		}
		// Each word starts from a little evidence (at most maxPrior), so a word with a few counts of evidence cannot
		// take all of a common form (dovana "gift" and dovanas "free" share every form but dovanu), while a word
		// with much (būti) still takes nearly all of yra from irti.
		prior := min(float64(r.n)/float64(len(r.ws)), maxPrior)
		for _, i := range r.ws {
			share := (ev(i) + prior) / (total + prior*float64(len(r.ws)))
			ix.words[i].count += float64(r.n) * share
		}
	}
	return nil
}

// rowsCSV is the pack's freq.csv: term (the written form), reading (the accented form, so homographs rank apart),
// rank; most frequent first.
func rowsCSV(words []freqWord) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"term", "reading", "rank"}); err != nil {
		return nil, err
	}
	for i, r := range words {
		if err := w.Write([]string{r.written, r.stress, strconv.Itoa(i + 1)}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func frequencyManifest(version string, pin listPin, withAI bool) packkit.Manifest {
	m := packkit.Manifest{
		ID: idFrequency, Name: "Lithuanian word frequency (subtitles)", Version: version, Type: "frequency",
		Language: "lt", License: "CC BY-SA 4.0", Format: "freq-csv",
		Attribution: "FrequencyWords by Hermit Dave (" + freqURL + ", commit " + pin.Commit[:7] + "), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); " +
			"word forms grouped by the words and forms of lt-words and lt-forms (" + enCredit + ")",
		Notice: "How often Lithuanian words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for " +
			"Lithuanian (OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + ")). qinqin added the counts of every form of a word to " +
			"its dictionary form, using the words and forms of the lt-words and lt-forms packs (Wiktionary, CC BY-SA 4.0); a form of " +
			"several words counts for each of them. This was done automatically and may contain errors.",
	}
	if withAI {
		m.Attribution += "; words and forms Wiktionary lacks from lt-words-ai and lt-forms-ai (" + aiCredit + ")"
		m.Notice += " Frequent words and forms Wiktionary lacks come from the AI-written lt-words-ai and lt-forms-ai."
	}
	return m
}

func frequency(c freqConfig, out io.Writer) error {
	pin, err := checkListPin(c.listPin, c.list)
	if err != nil {
		return err
	}
	ix := &freqIndex{byRow: map[string]int{}, byKey: map[string]int{}, forms: map[string][]int{}, verb: map[int]bool{}, finite: map[string][]int{}, number: map[string]map[int]string{}, function: map[int]bool{}, heads: map[string][]int{}, accented: map[string]string{}}
	if err := ix.readWords(filepath.Join(c.packs, idWords, "dictionary.json")); err != nil {
		return err
	}
	// The AI-written words and forms (ai.go) count too when the build wrote them: na, ei, pamiršti are among the most
	// frequent words and Wiktionary has none of them.
	withAI := false
	if _, err := os.Stat(filepath.Join(c.packs, idWordsAI, "dictionary.json")); err == nil {
		withAI = true
		if err := ix.readWords(filepath.Join(c.packs, idWordsAI, "dictionary.json")); err != nil {
			return err
		}
	}
	if err := ix.readForms(filepath.Join(c.packs, idForms, lemmaforms.FileGz)); err != nil {
		return err
	}
	if withAI {
		if err := ix.readForms(filepath.Join(c.packs, idFormsAI, lemmaforms.FileGz)); err != nil {
			return err
		}
	}
	f, err := os.Open(c.list)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	var st freqStats
	if err := ix.count(f, &st); err != nil {
		return fmt.Errorf("%s: %w", c.list, err)
	}
	var ranked []freqWord
	for _, w := range ix.words {
		if w.count > 0 {
			ranked = append(ranked, w)
		}
	}
	if len(ranked) == 0 {
		return fmt.Errorf("%s: no form matched a word", c.list)
	}
	slices.SortStableFunc(ranked, func(a, b freqWord) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.written, b.written), cmp.Compare(a.stress, b.stress))
	})
	data, err := rowsCSV(ranked)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	m := frequencyManifest(c.version, pin, withAI)
	inputs := fmt.Sprintf("Input: %s at commit %s, %s (%d bytes, SHA-256 %s; server/tools/lithuanianpacks/frequency-pin.json), lt-words and lt-forms",
		pin.Repository, pin.Commit, pin.Path, pin.Bytes, pin.SHA256)
	if withAI {
		inputs += ", lt-words-ai and lt-forms-ai"
	}
	if err := packkit.WritePack(filepath.Join(c.out, idFrequency), m, map[string][]byte{
		"freq.csv": data,
		"LICENSE": []byte(packkit.BySALicence("the frequency list in this directory (freq.csv), from Hermit Dave's FrequencyWords (" + freqURL +
			"), grouped by the words and forms of lt-words and lt-forms (Wiktionary via kaikki.org).")),
		"ATTRIBUTION.md": []byte(attribution(m, inputs, fmt.Sprintf("%d words ranked", len(ranked)))),
	}); err != nil {
		return err
	}
	pct := func(n int64) string { return strconv.FormatFloat(100*float64(n)/float64(max(st.all, 1)), 'f', 1, 64) }
	var top []string
	for _, w := range ranked[:min(30, len(ranked))] {
		top = append(top, w.stress)
	}
	report := fmt.Sprintf("# %s %s\n\n- list lines: %d (malformed %d); forms of a word: %d (%s%% of the running words; negated verb forms %d; shared among several words %d); no word: %d\n"+
		"- words ranked: %d\n- the first %d: %s\n- the most frequent forms with no word: %s\n",
		idFrequency, c.version, st.lines, st.bad, st.matched, pct(st.matchedCount), st.negated, st.shared, st.unmatched, len(ranked), len(top),
		strings.Join(top, ", "), strings.Join(st.topUnmatched, ", "))
	fmt.Fprint(out, report)
	if err := os.WriteFile(filepath.Join(c.out, "unmatched.tsv"), []byte(strings.Join(st.unmatchedRows, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT-frequency.md"), []byte(report), 0o644)
}
