package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// wikt is the Wiktionary part of a build (#717): the extracts read, the
// stress filled into ru-words, the meanings for words with none in a pair,
// the words ru-words lacks (newwords.go), and the lists for the next review
// (gaps.tsv). The rules are the teacher review's (REVIEW.md, round 4, whose
// decisions D1–D29 the comments name).
type wikt struct {
	extracts []*extract // English first
	removed  map[string]bool

	fill       fillStats
	filledRows []string // stress-filled.tsv lines

	newWords []dictLine
	newSt    newWordStats
	lines    map[string][]glossLine // pair -> the Wiktionary meaning pack's lines
	reviewed map[string]bool        // Wiktionary meaning pack id -> gloss-overrides.tsv corrected it
	meanSt   map[string]*wiktMeaningStats
	gaps     []string       // gaps.tsv lines
	gapCount map[string]int // reason -> lines
	gapSeen  map[string]bool
}

type fillStats struct {
	fromEN, fromDE, yo, letterCase        int
	disagree, several, surnames, notAName int
	none                                  int
	disagreeExamples                      []string
	kinds                                 map[string]int
}

type wiktMeaningStats struct {
	ruWords, newWords, senses, ambiguous, cut int
}

// newWikt reads the extracts; nil when the build was given none.
func newWikt(c buildConfig, ov overrides) (*wikt, error) {
	xs, err := readExtracts(c.enWiktionary, c.deWiktionary)
	if err != nil || len(xs) == 0 {
		return nil, err
	}
	wk := &wikt{extracts: xs, removed: map[string]bool{}, lines: map[string][]glossLine{}, meanSt: map[string]*wiktMeaningStats{},
		gapCount: map[string]int{}, gapSeen: map[string]bool{}}
	wk.fill.kinds = map[string]int{}
	// The spellings the teacher review removed (surnames, fragments,
	// inflected forms, organisation names) never come back from Wiktionary.
	for k := range ov.remove {
		_, accented, _ := strings.Cut(k, "\t")
		if clean, ok := cleanForm(accented); ok {
			wk.removed[fold(plain(stressed(clean, &stressStats{})))] = true
		}
	}
	return wk, nil
}

func (wk *wikt) edition(ed string) *extract {
	for _, x := range wk.extracts {
		if x.edition == ed {
			return x
		}
	}
	return nil
}

// decided: the word's stressed form says where the stress is (a mark, ё, or
// one vowel).
func decided(stress string) bool {
	return marks(stress) > 0 || strings.ContainsAny(stress, "ёЁ") || vowelCount(stress) <= 1
}

// spellings counts the ru-words keys of each folded spelling.
func spellings(words []word) map[string]int {
	seen := map[string]bool{}
	n := map[string]int{}
	for _, w := range words {
		if !seen[w.key] {
			seen[w.key] = true
			n[fold(w.written)]++
		}
	}
	return n
}

// match is what an extract offers for one word: its lemmas (stress-compatible
// with the word), whether they are of another part of speech, and whether
// surnames were all it had.
type match struct {
	lemmas      []*wLemma
	otherPos    bool
	onlySurname bool
}

// candidates are the lemmas of an extract that may be word w: those of its
// spelling (letter case aside, е for ё) and part of speech; when none has its
// part of speech and w is the only ru-words word of its spelling, all of its
// spelling (the export files some interjections as nouns: ах). Surnames never
// count (D3), and names only when no Wiktionary has a common word of that
// spelling (D6: ве́ра stays ве́ра). Only lemmas whose stress agrees with w's.
func (wk *wikt) candidates(x *extract, w word, spelled map[string]int) match {
	f := fold(w.written)
	common := false
	for _, y := range wk.extracts {
		for _, l := range y.byFold[f] {
			if !l.name {
				common = true
			}
		}
	}
	var all, same []*wLemma
	surnames := 0
	for _, l := range x.byFold[f] {
		switch {
		case l.surname:
			surnames++
			continue
		case l.name && common:
			continue
		}
		all = append(all, l)
		if l.pos == w.pos {
			same = append(same, l)
		}
	}
	m := match{onlySurname: surnames > 0 && len(all) == 0}
	if len(same) == 0 && spelled[f] == 1 && len(all) > 0 {
		same, m.otherPos = all, true
	}
	for _, l := range same {
		if compatible(w.stress, l) {
			m.lemmas = append(m.lemmas, l)
		}
	}
	return m
}

// compatible: lemma l may be the word whose stressed form is stress. A word
// whose stress is not decided takes any lemma of its spelling (also one with
// ё); a decided one only a lemma of the same letters whose stress is the
// same or unknown.
func compatible(stress string, l *wLemma) bool {
	if !decided(stress) {
		return true
	}
	if !strings.EqualFold(plain(stress), plain(l.stress)) {
		return false
	}
	return !l.marked() || strings.EqualFold(stress, l.stress)
}

// stresses: the distinct stressed forms (letter case aside) of the marked
// lemmas among ls, in order.
func stresses(ls []*wLemma) []*wLemma {
	var out []*wLemma
	seen := map[string]bool{}
	for _, l := range ls {
		if !l.marked() {
			continue
		}
		if k := strings.ToLower(l.stress); !seen[k] {
			seen[k] = true
			out = append(out, l)
		}
	}
	return out
}

// pick: among ls, the lemma whose spelling is exactly the word's, else the
// first of the stress s.
func pick(ls []*wLemma, s, written string) *wLemma {
	var first *wLemma
	for _, l := range ls {
		if !strings.EqualFold(l.stress, s) {
			continue
		}
		if plain(l.stress) == written {
			return l
		}
		if first == nil {
			first = l
		}
	}
	return first
}

// fillStress gives the export's words of several vowels without a stress
// mark or ё the stress Wiktionary gives their spelling (D1): every
// Wiktionary that has lemmas of it must give the same one stressed form;
// when one gives several, or the two disagree, the word stays as the export
// has it. Across parts of speech (ах) every lemma must agree (D10). The
// teacher review's corrections are never replaced. The word takes the
// lemma's letters with the stress (ё and a capital the export left out:
// Кишинёв, Варша́ва), and its key changes with them; a name's capital only
// when the export's English meaning is a name too (D6). Every fill is a line
// of stress-filled.tsv, with its kinds and the meanings, for the reading of
// D29.
func (wk *wikt) fillStress(words []word, ov overrides) {
	spelled := spellings(words)
	wk.filledRows = append(wk.filledRows, "pos\texport\tstress\tsource\tkinds\texport en\texport de\twiktionary")
	for i := range words {
		w := &words[i]
		if decided(w.stress) {
			continue
		}
		accented := w.get("accented")
		if accented == "" {
			accented = w.get("bare")
		}
		if _, ok := ov.stress[w.pos+"\t"+accented]; ok {
			continue
		}
		var chosen *wLemma
		var sources, options []string
		verdict, otherPos, surname := "none", false, false
	extracts:
		for _, x := range wk.extracts {
			m := wk.candidates(x, *w, spelled)
			surname = surname || m.onlySurname
			s := stresses(m.lemmas)
			switch {
			case len(s) == 0:
				continue
			case len(s) > 1:
				verdict = "several"
			case chosen == nil:
				chosen = pick(m.lemmas, s[0].stress, w.written)
				options = append(options, chosen.stress)
				sources = append(sources, x.edition)
				otherPos = otherPos || m.otherPos
				verdict = "fill"
				continue
			case !strings.EqualFold(chosen.stress, s[0].stress):
				options = append(options, s[0].stress)
				verdict = "disagree"
			default:
				sources = append(sources, x.edition)
				otherPos = otherPos || m.otherPos
				continue
			}
			break extracts
		}
		switch verdict {
		case "none":
			if surname {
				wk.fill.surnames++
				wk.gap("surname", "-", *w, "a surname in Wiktionary: a removal candidate")
			} else {
				wk.fill.none++
			}
			continue
		case "several":
			wk.fill.several++
			continue
		case "disagree":
			wk.fill.disagree++
			if len(wk.fill.disagreeExamples) < 10 {
				wk.fill.disagreeExamples = append(wk.fill.disagreeExamples, w.written+": "+strings.Join(options, ", "))
			}
			continue
		}
		wk.apply(w, chosen, sources, otherPos)
	}
}

// apply fills word w from lemma chosen and writes its stress-filled.tsv line.
func (wk *wikt) apply(w *word, chosen *wLemma, sources []string, otherPos bool) {
	var kinds []string
	if chosen.name {
		if en := w.get("translations_en"); en != "" && !capitalised(en) {
			wk.fill.notAName++
			return
		}
		kinds = append(kinds, "proper")
	}
	k := key(chosen.stress, w.pos)
	if utf8.RuneCountInString(k) > maxKeyRunes {
		return
	}
	newWritten := plain(chosen.stress)
	if !strings.EqualFold(newWritten, w.written) {
		wk.fill.yo++
		kinds = append(kinds, "ё")
	}
	if fold(newWritten) == fold(w.written) && yoAsE(newWritten) != yoAsE(w.written) {
		wk.fill.letterCase++
	}
	if marks(chosen.stress) > 1 {
		kinds = append(kinds, "two-marks")
	}
	if chosen.edition == "de" {
		wk.fill.fromDE++
		kinds = append(kinds, "de")
	} else {
		wk.fill.fromEN++
	}
	if otherPos {
		kinds = append(kinds, "other-pos")
	}
	exportMeaning := map[string]string{"en": w.get("translations_en"), "de": w.get("translations_de")}
	mismatch := false
	if em := exportMeaning[chosen.edition]; em != "" && !shareContentWord(em, chosen.senses) {
		kinds = append(kinds, "mismatch")
		mismatch = true
	}
	for _, kd := range kinds {
		wk.fill.kinds[kd]++
	}
	wk.filledRows = append(wk.filledRows, strings.Join([]string{w.pos, w.written, chosen.stress, strings.Join(sources, "+"),
		strings.Join(kinds, ","), tsvField(exportMeaning["en"]), tsvField(exportMeaning["de"]), tsvField(joinSenses(chosen.senses, 3))}, "\t"))
	w.written, w.stress, w.key = newWritten, chosen.stress, k
	if otherPos {
		wk.gap("other-pos", "-", *w, "Wiktionary files it as another part of speech")
	}
	if mismatch {
		wk.gap("mismatch", chosen.edition, *w, chosen.stress+": "+joinSenses(chosen.senses, 3))
	}
}

func yoAsE(s string) string { return strings.NewReplacer("ё", "е", "Ё", "Е").Replace(s) }

// capitalised: some meaning of the export's starts with a capital (Warsaw).
func capitalised(meanings string) bool {
	for _, m := range strings.FieldsFunc(meanings, func(r rune) bool { return r == ',' || r == ';' }) {
		m = strings.TrimSpace(m)
		if r, _ := utf8.DecodeRuneInString(m); unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

// stopWords are left out when meanings are compared (D4).
var stopWords = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "someone": true, "something": true, "der": true, "die": true,
	"das": true, "ein": true, "eine": true, "und": true, "oder": true, "sich": true, "etwas": true, "jemand": true,
	"von": true, "mit": true, "für": true,
}

// shareContentWord: the export's meanings and Wiktionary's senses have a word
// of three letters or more in common, stop words aside; else the fill is a
// mismatch, read in full (D4).
func shareContentWord(export string, senses [][]string) bool {
	words := func(s string) map[string]bool {
		out := map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
			if utf8.RuneCountInString(w) >= 3 && !stopWords[w] {
				out[w] = true
			}
		}
		return out
	}
	have := words(export)
	for w := range words(joinSenses(senses, maxSenses)) {
		if have[w] {
			return true
		}
	}
	return false
}

func joinSenses(senses [][]string, n int) string {
	var out []string
	for i, s := range senses {
		if i == n {
			break
		}
		out = append(out, strings.Join(s, ", "))
	}
	return strings.Join(out, "; ")
}

func tsvField(s string) string {
	return strings.NewReplacer("\t", " ", "\n", " ", "\r", " ").Replace(s)
}

// pairs are the meaning languages, the extract that gives each, and the
// packs.
var pairs = []struct{ gloss, openRussian, wikt string }{
	{"en", idMeaningEN, idWiktEN},
	{"de", idMeaningDE, idWiktDE},
}

// prepare makes the Wiktionary packs' lines once the export's are made:
// meanings for the words with none in a pair, the words ru-words lacks with
// their meanings, and the gaps.
func (wk *wikt) prepare(words []word, openRussian map[string][]glossLine) error {
	spelled := spellings(words)
	have := map[string]map[string][][]string{}
	for _, p := range pairs {
		have[p.gloss] = map[string][][]string{}
		for _, l := range openRussian[p.gloss] {
			have[p.gloss][l.Key] = l.Senses
		}
		wk.meanSt[p.gloss] = &wiktMeaningStats{}
	}
	for _, p := range pairs {
		if x := wk.edition(p.gloss); x != nil {
			wk.meanings(x, p.gloss, words, spelled, have[p.gloss])
		}
	}
	if err := wk.addNewWords(words); err != nil {
		return err
	}
	wk.noMeaningGaps(words, have)
	return nil
}

// meanings gives ru-words' words without a meaning in the pair Wiktionary's
// (never repeating one the export gives).
func (wk *wikt) meanings(x *extract, gloss string, words []word, spelled map[string]int, have map[string][][]string) {
	st := wk.meanSt[gloss]
	seen := map[string]bool{}
	for _, w := range words {
		if seen[w.key] || have[w.key] != nil {
			continue
		}
		seen[w.key] = true
		if forms, reason := wk.homographs(w, spelled); len(forms) > 1 {
			// No meanings for a word whose stress is unknown and that the
			// Wiktionaries give several stresses for (separate lemmas, or
			// the two editions disagreeing): a learner could not tell which
			// goes with which (D15).
			st.ambiguous++
			wk.gap(reason, "-", w, strings.Join(forms, ", "))
			continue
		}
		m := wk.candidates(x, w, spelled)
		if s := stresses(m.lemmas); len(s) > 1 {
			// No meanings for a word Wiktionary gives several stresses for:
			// a learner could not tell which goes with which (D15).
			st.ambiguous++
			var forms []string
			for _, l := range s {
				forms = append(forms, l.stress)
			}
			wk.gap("homographs", gloss, w, strings.Join(forms, ", "))
			continue
		}
		senses := wk.mergeSenses(m.lemmas, st)
		if len(senses) == 0 {
			switch f := fold(w.written); {
			case x.alts[f] != "":
				wk.gap("alternative-form", gloss, w, "alternative form of "+x.alts[f])
			case x.definitions[f]:
				wk.gap("definition", gloss, w, "German Wiktionary describes it rather than translating it")
			}
			continue
		}
		if m.otherPos {
			wk.gap("other-pos", "-", w, "Wiktionary files it as another part of speech")
		}
		for _, l := range m.lemmas {
			if l.dimOnly {
				wk.gap("diminutive-only", gloss, w, joinSenses(l.senses, 3))
			}
		}
		st.ruWords++
		wk.lines[gloss] = append(wk.lines[gloss], glossLine{Word: w.written, Reading: w.stress, Key: w.key, Senses: senses})
	}
}

// homographs: for a word whose stress is unknown, the distinct stressed
// forms all extracts give its spelling (a variant stress inside one lemma
// is one form), and the gaps.tsv reason: homographs when one Wiktionary
// gives several, stress-conflict when each gives one and they differ (the
// senses then probably match: сыскно́й, сы́скной).
func (wk *wikt) homographs(w word, spelled map[string]int) ([]string, string) {
	if decided(w.stress) {
		return nil, ""
	}
	var all []*wLemma
	reason := "stress-conflict"
	for _, x := range wk.extracts {
		ls := wk.candidates(x, w, spelled).lemmas
		if len(stresses(ls)) > 1 {
			reason = "homographs"
		}
		all = append(all, ls...)
	}
	var forms []string
	for _, l := range stresses(all) {
		forms = append(forms, l.stress)
	}
	return forms, reason
}

// mergeSenses joins the senses of lemmas, in order, each once, at most 32:
// first every lemma's other senses, then the vulgar, obscene, derogatory and
// offensive ones (D17; slang counts as a normal meaning), so none comes first
// when another lemma has a plain meaning.
func (wk *wikt) mergeSenses(ls []*wLemma, st *wiktMeaningStats) [][]string {
	var out [][]string
	for _, rough := range []bool{false, true} {
		for _, l := range ls {
			for i, s := range l.senses {
				if (i < len(l.coarse) && l.coarse[i]) != rough || containsSense(out, s) {
					continue
				}
				if len(out) == maxSenses {
					st.cut++
					continue
				}
				out = append(out, s)
			}
		}
	}
	st.senses += len(out)
	return out
}

func containsSense(list [][]string, s []string) bool {
	for _, o := range list {
		if strings.Join(o, "\x00") == strings.Join(s, "\x00") {
			return true
		}
	}
	return false
}
