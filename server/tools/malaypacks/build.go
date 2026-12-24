package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/tools/internal/packkit"
)

type buildConfig struct {
	extract, freq, wordnet, wordnetEn, answered, tokens, senseFirst string
	version, out                                                    string
	gapLimit                                                        int
}

// dictLine is one line of a dictionary.json (format json).
type dictLine struct {
	Written  string        `json:"written"`
	Key      string        `json:"key"`
	Kind     string        `json:"kind"`
	POS      []string      `json:"pos,omitempty"`
	Readings []dictReading `json:"readings,omitempty"`
	Glosses  []string      `json:"glosses"`
}

type dictReading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// formRow is one line of ms-forms' forms.tsv: a form, its lemma, the
// lemma's part of speech and the form's grammeme (or none).
type formRow struct {
	form, lemma, pos, tag string
}

type report struct {
	b strings.Builder
}

func (r *report) line(format string, a ...any) { fmt.Fprintf(&r.b, format+"\n", a...) }

// build writes the packs, gaps.tsv and REPORT.md (main.go).
func build(c buildConfig, out io.Writer) error {
	f, err := packkit.Open(c.extract)
	if err != nil {
		return err
	}
	lx, err := readExtract(f)
	f.Close()
	if err != nil {
		return err
	}
	if len(lx.order) == 0 {
		return fmt.Errorf("%s: no Malay entry with a meaning: is this kaikki.org's extract of English Wiktionary's Malay entries?", c.extract)
	}
	ai := map[string]aiWord{}
	if c.answered != "" {
		if ai, err = readAnswers(c.answered); err != nil {
			return err
		}
	}
	listed, err := readList(c.freq)
	if err != nil {
		return err
	}
	var tokens []string
	if c.tokens != "" {
		if tokens, err = readTokens(c.tokens); err != nil {
			return err
		}
	}
	var wn *wordnet
	if c.wordnet != "" {
		if wn, err = readWordnet(c.wordnet, c.wordnetEn); err != nil {
			return err
		}
	}
	var rep report
	rep.line("# Malay packs, %s\n", c.version)
	rep.line("- extract: %d lines (%d unreadable), %d Malay entries, %d words; %d Jawi spellings and %d names, letters and symbols left out; %d Malay phrases listed as meanings dropped",
		lx.st.lines, lx.st.bad, lx.st.entries, len(lx.order), lx.st.jawi, lx.st.skipped, lx.st.phrases)

	first, err := readSenseFirst(c.senseFirst)
	if err != nil {
		return err
	}
	lines, unmatched := dictionary(lx, first)
	rep.line("- %s: %d lines; %d of %d sense-first lines applied", idDictionary, len(lines), len(first)-len(unmatched), len(first))
	if len(unmatched) > 0 {
		rep.line("- sense-first lines that match no meaning (the extract changed: review them): %s", strings.Join(unmatched, ", "))
	}
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	m := dictionaryManifest(c.version)
	if err := packkit.WritePack(filepath.Join(c.out, idDictionary), m, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         bySALicence("the dictionary in this directory (dictionary.json), from English Wiktionary (" + enWiktURL + ") via kaikki.org."),
		"ATTRIBUTION.md":  attribution(m, "Extract: "+kaikkiURL+" ("+filepath.Base(c.extract)+")"),
	}); err != nil {
		return err
	}

	known := func(k string) bool {
		if w := lx.words[k]; w != nil && w.own() {
			return true
		}
		a, ok := ai[k]
		return ok && !a.Skip
	}
	posesOf := func(k string) []string {
		if w := lx.words[k]; w != nil && len(w.pos) > 0 {
			return w.pos
		}
		if a, ok := ai[k]; ok {
			return []string{posName(a.Pos)}
		}
		return nil
	}
	candidates := slices.Clone(tokens)
	for _, l := range listed {
		candidates = append(candidates, l.word)
	}
	rows, fst := forms(lx, known, posesOf, candidates)
	rep.line("- %s: %d rows (%d from Wiktionary, %d from the affix rules; %d words the rules led nowhere)", idForms, len(rows), fst.wikt, fst.rules, fst.none)
	m = formsManifest(c.version)
	if err := packkit.WritePack(filepath.Join(c.out, idForms), m, map[string][]byte{
		"forms.tsv":      formsFile(rows),
		"LICENSE":        bySALicence("the form index in this directory (forms.tsv), from English Wiktionary (" + enWiktURL + ") via kaikki.org, and qinqin's affix rules."),
		"ATTRIBUTION.md": attribution(m),
	}); err != nil {
		return err
	}

	idx := map[string][]string{}
	for _, r := range rows {
		if !slices.Contains(idx[r.form], r.lemma) {
			idx[r.form] = append(idx[r.form], r.lemma)
		}
	}
	counted := func(k string) bool {
		if w := lx.words[k]; w != nil && w.own() {
			return w.malaysian()
		}
		return known(k)
	}
	ranks, qst := frequency(listed, counted, idx)
	rep.line("- %s: %d words ranked; of %d listed words %d counted for themselves, %d through the form index, %d unknown, %d stoplisted or Indonesian only",
		idFrequency, len(ranks), len(listed), qst.own, qst.index, qst.unknown, qst.stopped)
	csvData, err := freqCSV(ranks)
	if err != nil {
		return err
	}
	m = frequencyManifest(c.version)
	if err := packkit.WritePack(filepath.Join(c.out, idFrequency), m, map[string][]byte{
		"freq.csv":       csvData,
		"LICENSE":        bySALicence("the frequency list in this directory (freq.csv), from Hermit Dave's FrequencyWords (" + freqURL + ")."),
		"ATTRIBUTION.md": attribution(m, "List: "+filepath.Base(c.freq)),
	}); err != nil {
		return err
	}

	// Gaps leave the AI's answers out of what is known, so a build given
	// --answered still lists the words those answers fill and aipack, run
	// on its gaps.tsv, finds them.
	wiktKnown := func(k string) bool { w := lx.words[k]; return w != nil && w.own() }
	gaps := findGaps(lx, listed, c.gapLimit, wiktKnown, idx, wn, ai)
	rep.line("- gaps.tsv: %d of the %d most frequent listed words have no meaning in any dictionary and are Malay by Wordnet Bahasa or the affix rules", len(gaps), c.gapLimit)
	if err := writeFile(filepath.Join(c.out, "gaps.tsv"), gapsFile(gaps)); err != nil {
		return err
	}
	rep.line("\n## Coverage of the most frequent listed words\n")
	rep.line("| Top | a headword | + the form index |")
	rep.line("| --- | --- | --- |")
	for _, n := range []int{1000, 3000, 5000, 10000} {
		if n > len(listed) {
			break
		}
		h, x := 0, 0
		for _, l := range listed[:n] {
			switch {
			case known(l.word):
				h++
			case len(idx[l.word]) > 0:
				x++
			}
		}
		rep.line("| %d | %d | %d |", n, h, h+x)
	}
	fmt.Fprint(out, rep.b.String())
	return writeFile(filepath.Join(c.out, "REPORT.md"), []byte(rep.b.String()))
}

// stripLabels drops the labels in front of a meaning: "(polite) you" is
// "you".
func stripLabels(g string) string {
	for strings.HasPrefix(g, "(") {
		i := strings.Index(g, ") ")
		if i < 0 {
			break
		}
		g = g[i+2:]
	}
	return g
}

// meaning is a word's first everyday meaning of its own, without its
// labels: what a line pointing at the word adds ("passive of makan – to
// eat").
func (lx *lexicon) meaning(k string) string {
	w := lx.words[k]
	if w == nil {
		return ""
	}
	for _, pass := range []bool{false, true} {
		for _, s := range w.senses {
			if s.formOf == "" && (pass || (!s.minor && !s.indo)) {
				return strings.TrimSuffix(stripLabels(s.gloss), ".")
			}
		}
	}
	return ""
}

// rank orders a word's meanings: its own everyday Malaysian meanings,
// then pointers to another word, then Indonesian-only, then minor ones.
func rank(s sense) int {
	switch {
	case s.minor:
		return 3
	case s.indo:
		return 2
	case s.formOf != "":
		return 1
	}
	return 0
}

// dictionary makes enwiktionary-ms-en's lines: per word in extract order,
// one line per meaning, at most maxSenses, the meaning sense-first names
// first. It also returns the words of first whose meaning it did not find.
func dictionary(lx *lexicon, first senseFirst) ([]dictLine, []string) {
	var out []dictLine
	applied := map[string]bool{}
	for _, k := range lx.order {
		w := lx.words[k]
		ss := slices.Clone(w.senses)
		if slices.ContainsFunc(ss, func(s sense) bool { return s.formOf == "" && !s.minor && !s.indo }) {
			ss = slices.DeleteFunc(ss, func(s sense) bool { return s.old && !first.named(k, s) })
		}
		slices.SortStableFunc(ss, func(a, b sense) int { return rank(a) - rank(b) })
		applied[k] = first.apply(k, ss)
		var rs []dictReading
		if w.ipa != "" {
			rs = []dictReading{{Type: "ipa", Value: w.ipa}}
		}
		var seen []string
		for _, s := range ss {
			g := s.gloss
			if s.formOf != "" {
				if !strings.Contains(g, s.formOf) {
					g += " of " + s.formOf
				}
				if m := lx.meaning(s.formOf); m != "" && !strings.Contains(g, m) && len(g)+len(m)+5 <= maxFormGloss {
					g += " – " + m
				}
			}
			if slices.Contains(seen, g) || len(seen) == maxSenses {
				continue
			}
			seen = append(seen, g)
			out = append(out, dictLine{Written: k, Key: k, Kind: "word", POS: []string{s.pos}, Readings: rs, Glosses: []string{g}})
		}
	}
	var unmatched []string
	for k := range first {
		if !applied[k] {
			unmatched = append(unmatched, k)
		}
	}
	slices.Sort(unmatched)
	return out, unmatched
}

// validForm reports whether s may stand in forms.tsv as a form or a lemma:
// 1–48 letters and marks, NFC, a hyphen only between two of them.
func validForm(s string) bool {
	if s == "" || utf8.RuneCountInString(s) > maxWordRunes || !norm.NFC.IsNormalString(s) {
		return false
	}
	prev := '-'
	for _, r := range s {
		switch {
		case unicode.IsLetter(r), unicode.Is(unicode.Mn, r):
		case r == '-' && prev != '-':
		default:
			return false
		}
		prev = r
	}
	return prev != '-'
}

type formStats struct{ wikt, rules, none int }

// forms makes ms-forms' rows: Wiktionary's forms (a word's passive,
// active and doubled forms) and form-of and spelling pages, then the affix
// rules over the candidate words that are no headword (affix.go).
func forms(lx *lexicon, known func(string) bool, posesOf func(string) []string, candidates []string) ([]formRow, formStats) {
	var st formStats
	var rows []formRow
	seen := map[formRow]bool{}
	add := func(r formRow) bool {
		r.form = strings.ToLower(r.form)
		if seen[r] || !validForm(r.form) || !validForm(r.lemma) || r.form == r.lemma {
			return false
		}
		seen[r] = true
		rows = append(rows, r)
		return true
	}
	for _, k := range lx.order {
		w := lx.words[k]
		if w.own() {
			for _, f := range w.forms {
				if add(formRow{f[0], k, f[2], f[1]}) {
					st.wikt++
				}
			}
		}
		for _, s := range w.senses {
			if s.formOf == "" || !lx.headword(s.formOf) {
				continue
			}
			// The lemma's entry of the form's part of speech, else its first.
			lemmaPos := lx.words[s.formOf].pos
			pos := lemmaPos[0]
			if slices.Contains(lemmaPos, s.pos) {
				pos = s.pos
			}
			if add(formRow{k, s.formOf, pos, s.formTag}) {
				st.wikt++
			}
		}
	}
	done := map[string]bool{}
	for _, c := range candidates {
		c = strings.ToLower(c)
		if done[c] || known(c) || !validForm(c) {
			continue
		}
		done[c] = true
		as := analyse(c, known)
		if len(as) == 0 {
			st.none++
			continue
		}
		for _, a := range as {
			// di- joined to a word that is no verb is the preposition
			// written together (disini, dirumah), not a passive.
			// A doubled word is a plural only of a noun (jalan-jalan is
			// "to stroll").
			poses := posesOf(a.root)
			if len(poses) == 0 {
				continue
			}
			pos := poses[0]
			switch {
			case (a.tag == "pssv" || a.tag == "actv") && slices.Contains(poses, "verb"):
				pos = "verb"
			case a.tag == "plur" && pos == "noun":
			default:
				a.tag = ""
			}
			if add(formRow{c, a.root, pos, a.tag}) {
				st.rules++
			}
		}
	}
	return rows, st
}

func formsFile(rows []formRow) []byte {
	var b bytes.Buffer
	for _, r := range rows {
		b.WriteString(r.form + "\t" + r.lemma + "\t" + r.pos + "\t" + r.tag + "\n")
	}
	return b.Bytes()
}

// listedWord is a word of the frequency list with its count.
type listedWord struct {
	word  string
	count int64
}

// readList reads a FrequencyWords list ("word count" per line, most
// frequent first).
func readList(path string) ([]listedWord, error) {
	f, err := packkit.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []listedWord
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) != 2 {
			continue
		}
		n, err := strconv.ParseInt(fs[1], 10, 64)
		if err != nil || n <= 0 {
			continue
		}
		out = append(out, listedWord{strings.ToLower(packkit.CleanText(fs[0])), n})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no \"word count\" line", path)
	}
	return out, nil
}

// readTokens reads Tatoeba's Malay sentences (sentences_detailed: id,
// lang, text, ...) and returns their words in first-seen order.
func readTokens(path string) ([]string, error) {
	f, err := packkit.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []string
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	for sc.Scan() {
		fs := strings.Split(sc.Text(), "\t")
		if len(fs) < 3 || fs[1] != "zsm" {
			continue
		}
		for _, t := range strings.FieldsFunc(fs[2], func(r rune) bool { return !unicode.IsLetter(r) && r != '-' }) {
			t = strings.ToLower(strings.Trim(t, "-"))
			if t != "" && !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
	}
	return out, sc.Err()
}

type freqStats struct{ own, index, unknown, stopped int }

// ranked is a word with its summed count.
type ranked struct {
	word  string
	count int64
}

// frequency adds each listed word's count to the word it is (counted),
// else to every word the form index leads it to.
func frequency(listed []listedWord, counted func(string) bool, idx map[string][]string) ([]ranked, freqStats) {
	var st freqStats
	counts := map[string]int64{}
	for _, l := range listed {
		switch {
		case stoplist[l.word]:
			st.stopped++
		case counted(l.word):
			counts[l.word] += l.count
			st.own++
		case len(idx[l.word]) > 0:
			n := 0
			for _, w := range idx[l.word] {
				if counted(w) {
					counts[w] += l.count
					n++
				}
			}
			if n > 0 {
				st.index++
			} else {
				st.stopped++
			}
		default:
			st.unknown++
		}
	}
	out := make([]ranked, 0, len(counts))
	for _, w := range slices.Sorted(maps.Keys(counts)) {
		out = append(out, ranked{w, counts[w]})
	}
	slices.SortStableFunc(out, func(a, b ranked) int { return cmp.Compare(b.count, a.count) })
	return out, st
}

// stoplist are listed words that are Malay headwords by spelling but in
// subtitles stand for something else: English words and subtitle markup.
var stoplist = map[string]bool{"font": true, "color": true, "the": true, "to": true, "of": true, "and": true, "it": true, "me": true, "my": true, "in": true, "on": true, "is": true, "be": true, "so": true, "go": true, "up": true, "no": true, "i": true, "a": true}

// freqCSV is the frequency pack's freq.csv: term,reading,rank with an empty
// reading (it matches any).
func freqCSV(rs []ranked) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"term", "reading", "rank"}); err != nil {
		return nil, err
	}
	for i, r := range rs {
		if err := w.Write([]string{r.word, "", strconv.Itoa(i + 1)}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
