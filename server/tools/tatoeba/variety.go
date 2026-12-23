package main

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// The variety filter of the European Portuguese packs (#744, plan P6, ruling
// 8.11). Tatoeba has one code (por) for both varieties and most of its
// Portuguese is Brazilian; a Brazilian example under a European word teaches
// the other norm. The values are in rules.json, decided by the teacher
// review of the rules (REVIEW-pt.md). A sentence is dropped when it shows a
// marker, reported in this order:
//
//   - a Brazilian tag (brazilTags);
//   - a word all of whose lemmas are Brazilian (ônibus, trem, econômico:
//     pt-words' variety BR, or on brazilianWords), or spellings from before
//     1990 (acção, óptimo; recepção, aspecto on pre1990Words), or a word
//     pt-words spells today with an accent it lacks (taxi: táxi);
//     neverMarkers never are (sector, estômago, the trem of trem de
//     aterragem), nor a form in -ámos, nor a month name first in a
//     sentence (Janeiro é o primeiro mês), nor a name by pt-words' labels
//     (nameWord: Van Buren, Oscar Wilde, Antonio);
//   - a progressive with a gerund (estou falando, continua chovendo:
//     European Portuguese says estou a falar), within a few words and no
//     punctuation, unless the search meets a stop word, a form of ir or
//     vir or a + infinitive first;
//   - an object pronoun before the verb at the start of a sentence (Me
//     diga, Eu te amo, As coisas se acalmaram: European Portuguese says
//     Diga-me, Eu amo-te, As coisas acalmaram-se);
//   - a phrase the teachers listed (de fato, todo mundo, café da manhã).
//
// A sentence with a European tag (keepTags) is kept whatever the markers
// say, except a spelling from before 1990 or without its accent; one with
// both kinds of tag goes through the markers. The rankLower phrases (você,
// em um) drop nothing: under each word such a sentence comes after the
// others (filed_build.go). What the filter cannot see is the teacher
// review's to find (skip-pt.tsv).

// The markers, as variety-pt.tsv and the report name them.
const (
	markBrazilTag     = "tagged Brazilian Portuguese"
	markBrazilianWord = "a Brazilian word or spelling"
	markPre1990       = "a spelling from before 1990"
	markAccent        = "a word written without its accent"
	markProgressive   = "the progressive with a gerund"
	markProclisis     = "a pronoun before the verb at the start of a sentence"
	markPhrase        = "a phrase on the teachers' list"
)

// varietyNames are what the filter calls the variety it drops and the
// spellings no longer used, per language: the entry variety values of the
// words pack (pt-words BR and pre1990, es-words LatAm and old), the markers'
// names in report order, the taught variety's tag name for the report, and
// the tags the report lists for checking.
type varietyNames struct {
	other, old         string // the words pack's attr variety values
	tag, word, oldMark string // the markers' names
	marks              []string
	keptTagged         string // "European Portuguese", "Spanish of Spain"
	tagRe              *regexp.Regexp
}

// portugueseVariety are the Portuguese names (#744).
var portugueseVariety = &varietyNames{
	other: "BR", old: "pre1990", tag: markBrazilTag, word: markBrazilianWord, oldMark: markPre1990,
	marks: varietyMarks, keptTagged: "European Portuguese", tagRe: varietyTagRe,
}

// varietyTagRe finds, in a tag compared as the tag lists are (normTag), the
// Tatoeba tags that may name a variety or a check: the report lists them so
// that keepTags and brazilTags can be checked against the real export.
var varietyTagRe = regexp.MustCompile(`portug|brazil|brasil|europe|lusitan|angol|mocambi|mozambi|check|native|^@|\bpt ?(pt|br)\b`)

// varietyTag: the tag may name a variety or a check.
func (n *varietyNames) varietyTag(t string) bool { return n.tagRe.MatchString(normTag(t)) }

// varietyMarks are the markers in report order.
var varietyMarks = []string{markBrazilTag, markBrazilianWord, markPre1990, markAccent, markProgressive, markProclisis, markPhrase}

// notLetter is what bounds a phrase: no letter, combining mark or digit.
const notLetter = `[^\pL\pM\pN]`

// compilePhrase compiles a phrase of the teachers' list: case-insensitive,
// bounded by non-letters on both sides (RE2's \b knows ASCII only), the
// phrase itself group 1.
func compilePhrase(p string) (*regexp.Regexp, error) {
	return regexp.Compile(`(?i)(?:^|` + notLetter + `)(` + p + `)(?:` + notLetter + `|$)`)
}

// normTag is a tag as keepTags and brazilTags are compared: lower case, no
// accents or brackets, hyphen and underscore as a space.
func normTag(t string) string {
	var b strings.Builder
	for _, c := range norm.NFD.String(strings.ToLower(t)) {
		switch {
		case unicode.Is(unicode.Mn, c), strings.ContainsRune("()[]{}", c):
		case c == '-' || c == '_' || unicode.IsSpace(c):
			b.WriteRune(' ')
		default:
			b.WriteRune(c)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func normSet(list []string) map[string]bool {
	m := map[string]bool{}
	for _, s := range list {
		m[normTag(s)] = true
	}
	return m
}

// varietyFilter is the compiled filter.
type varietyFilter struct {
	names                              *varietyNames
	rules                              *VarietyRules
	keepTags, brazilTags               map[string]bool
	proclisis, objects, brazilianWords map[string]bool
	pre1990Words                       map[string]bool
	never                              map[string]bool // one-word neverMarkers
	neverPhrases                       []*regexp.Regexp
	stopWords, stopLemmas, notForms    map[string]bool
	gerundNotAfter, exempt             map[string]bool
	subjects                           [][]string
	nounSubject                        *nounSubject
	phrases, rankLower                 []*regexp.Regexp
	linker                             *wordLinker
}

func newVarietyFilter(v *VarietyRules, n *varietyNames, l *wordLinker) *varietyFilter {
	p := v.Progressive
	f := &varietyFilter{
		names: n, rules: v, keepTags: normSet(v.KeepTags), brazilTags: normSet(v.BrazilTags), proclisis: lowerSet(v.Proclisis),
		objects: lowerSet(v.SubjectProclisis.Objects), brazilianWords: lowerSet(v.BrazilianWords), never: map[string]bool{},
		stopWords: lowerSet(p.StopWords), stopLemmas: lowerSet(p.StopLemmas), notForms: lowerSet(p.NotForms),
		gerundNotAfter: lowerSet(p.GerundNotAfter), exempt: lowerSet(p.Exempt), linker: l,
		pre1990Words: lowerSet(v.Pre1990Words), nounSubject: newNounSubject(v.NounSubjectProclisis),
	}
	for _, s := range v.SubjectProclisis.Subjects {
		f.subjects = append(f.subjects, strings.Fields(strings.ToLower(s)))
	}
	for _, w := range v.NeverMarkers {
		if w = strings.ToLower(strings.TrimSpace(w)); strings.Contains(w, " ") {
			re, _ := compilePhrase(regexp.QuoteMeta(w)) // quoted: always compiles
			f.neverPhrases = append(f.neverPhrases, re)
		} else {
			f.never[w] = true
		}
	}
	for _, ph := range v.Phrases {
		re, _ := compilePhrase(ph.Pattern) // checkPortuguese compiled every one
		f.phrases = append(f.phrases, re)
	}
	for _, ph := range v.RankLower {
		re, _ := compilePhrase(ph.Pattern) // checkPortuguese compiled every one
		f.rankLower = append(f.rankLower, re)
	}
	return f
}

// varietyResult is what the filter found for one sentence: its marker and
// what showed it ("" for a European or neutral sentence), or that a tag
// keeps it; and, for the report, every word the dictionary rule found and
// every phrase that matched.
type varietyResult struct {
	mark, detail string
	keptByTag    bool
	words        []string    // words the dictionary rule found: "word (marker)"
	phrases      []phraseHit // phrases that matched
	lower        []int       // the rankLower phrases that matched (indices): the sentence ranks lower
}

// phraseHit is a phrase that matched a sentence: its index and the text.
type phraseHit struct {
	phrase int
	text   string
}

// check looks at one sentence: its Tatoeba tags, its text and its words.
func (f *varietyFilter) check(tags []string, text string, toks []wordToken) varietyResult {
	var keep, brazil string
	for _, t := range tags {
		switch n := normTag(t); {
		case f.keepTags[n] && keep == "":
			keep = t
		case f.brazilTags[n] && brazil == "":
			brazil = t
		}
	}
	if keep != "" && brazil != "" {
		keep, brazil = "", "" // both kinds: the markers decide
	}
	if brazil != "" {
		return varietyResult{mark: f.names.tag, detail: brazil}
	}
	var res varietyResult
	rows := make([][]formRow, len(toks))
	for i, t := range toks {
		if r, how := f.linker.linkRows(t); how == linkFiled {
			rows[i] = r
		}
	}
	text = norm.NFC.String(text)
	exempt := f.never
	for _, re := range f.neverPhrases {
		if m := re.FindStringSubmatch(text); m != nil {
			exempt = mergeSet(exempt, strings.Fields(strings.ToLower(m[1])))
		}
	}
	found := map[string]string{}
	note := func(mark, detail string) {
		if _, ok := found[mark]; !ok {
			found[mark] = detail
		}
	}
	for i, t := range toks {
		w := strings.ToLower(t.text)
		if !exempt[w] && !strings.HasSuffix(w, "ámos") {
			switch f.wordVariety(w, rows[i], t.capital, nameWord(toks, i)) {
			case varietyAccent:
				note(markAccent, t.text)
				res.words = append(res.words, w+" ("+markAccent+")")
			case varietyBR:
				note(f.names.word, t.text)
				res.words = append(res.words, w+" ("+f.names.word+")")
			case varietyPre1990:
				if t.start && monthNames[w] {
					break // Janeiro é o primeiro mês: a capital for the start (rules round 3)
				}
				note(f.names.oldMark, t.text)
				res.words = append(res.words, w+" ("+f.names.oldMark+")")
			}
		}
		if d := f.progressive(toks, rows, i); d != "" {
			note(markProgressive, d)
		}
		if d := f.proclitic(toks, rows, i); d != "" {
			note(markProclisis, d)
		} else if d := f.nounSubject.proclitic(toks, rows, i); d != "" {
			note(markProclisis, d)
		}
	}
	for _, part := range sentenceParts(text) {
		masked := f.mask(part)
		for k, re := range f.phrases {
			in := part
			if f.rules.Phrases[k].Masked {
				in = masked
			}
			if m := re.FindStringSubmatch(in); m != nil {
				res.phrases = append(res.phrases, phraseHit{k, m[1]})
				note(markPhrase, m[1]+" ("+f.rules.Phrases[k].Why+")")
			}
		}
		for k, re := range f.rankLower {
			if re.MatchString(part) && !slices.Contains(res.lower, k) {
				res.lower = append(res.lower, k)
			}
		}
	}
	slices.Sort(res.lower)
	if keep != "" {
		// A spelling error is one whatever the tag says.
		for _, m := range []string{f.names.oldMark, markAccent} {
			if d, ok := found[m]; ok {
				res.mark, res.detail = m, d
				return res
			}
		}
		res.keptByTag = true
		return res
	}
	for _, m := range f.names.marks {
		if d, ok := found[m]; ok {
			res.mark, res.detail = m, d
			break
		}
	}
	return res
}

func mergeSet(m map[string]bool, words []string) map[string]bool {
	out := make(map[string]bool, len(m)+len(words))
	for k := range m {
		out[k] = true
	}
	for _, w := range words {
		out[w] = true
	}
	return out
}

// mask hides the one-word neverMarkers of a sentence from the masked
// phrases (estômago matches no ê/ô phrase): their letters become
// underscores.
func (f *varietyFilter) mask(part string) string {
	rs := []rune(part)
	isWord := func(c rune) bool { return unicode.IsLetter(c) || unicode.Is(unicode.Mn, c) || unicode.IsDigit(c) }
	for i := 0; i < len(rs); {
		if !isWord(rs[i]) {
			i++
			continue
		}
		j := i
		for j < len(rs) && isWord(rs[j]) {
			j++
		}
		if f.never[strings.ToLower(string(rs[i:j]))] {
			for k := i; k < j; k++ {
				rs[k] = '_'
			}
		}
		i = j
	}
	return string(rs)
}

// sentenceParts splits a text into its sentences for the phrases (^ is a
// sentence's start): after . ! ? … or a colon, or before an opening
// quotation mark, when a capital follows. Each part keeps its final
// punctuation and loses the quotation marks and dashes before its first
// word.
func sentenceParts(text string) []string {
	rs := []rune(text)
	var parts []string
	from := 0
	capitalNext := func(k int) bool {
		for ; k < len(rs); k++ {
			if c := rs[k]; !unicode.IsSpace(c) && !strings.ContainsRune(`"“«„'‘—–-`, c) {
				return unicode.IsUpper(c)
			}
		}
		return false
	}
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case strings.ContainsRune(".!?…:", c):
			j := i + 1
			for j < len(rs) && strings.ContainsRune(".!?…", rs[j]) {
				j++
			}
			if j < len(rs) && capitalNext(j) {
				parts = append(parts, string(rs[from:j]))
				from = j
			}
			i = j - 1
		case strings.ContainsRune(`“«„`, c) || c == '"' && i > 0 && unicode.IsSpace(rs[i-1]):
			if i > from && capitalNext(i+1) {
				parts = append(parts, string(rs[from:i]))
				from = i
			}
		}
	}
	parts = append(parts, string(rs[from:]))
	var out []string
	for _, p := range parts {
		if p = strings.TrimLeft(p, " \t\"“«„'‘—–-"); strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

// monthNames: before 1990 Portugal wrote the months with a capital
// (Janeiro), so pt-words marks the capitalised month pre1990; as the first
// word of a sentence it is written so today too, and is no marker there
// (rules round 3; no rules.json value can say this).
var monthNames = lowerSet([]string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"})

// The entry variety values a marker looks at (pt-words' attr variety), and
// varietyAccent: a pre1990 entry whose spelling of today only adds an
// accent (taxi: táxi) is a missing accent, no spelling from before 1990
// (rules round 4).
const (
	varietyBR      = "BR"
	varietyPre1990 = "pre1990"
	varietyAccent  = "accent"
)

// wordVariety is BR when every lemma the word leads to is Brazilian (on
// brazilianWords, or all of its entries BR), pre1990 when every one is
// Brazilian or a spelling from before 1990 (on pre1990Words, or the
// entry's variety) and one at least the latter, accent when those are all
// a missing accent, else "". A word the index leads nowhere counts when
// it is on brazilianWords or pre1990Words itself (Moscou, a name).
//
// A name is never a marker by pt-words' labels (rules round 4), only by
// the two lists: a word that nameWord finds in a run of names (Van Buren,
// Oscar Wilde), or one written with a capital whose entries are all names
// from before 1990 (Antonio, Magdalena: the old spellings of António,
// Madalena are today foreign names). The award Oscar (Portugal: Óscar),
// alone, stays a marker.
func (f *varietyFilter) wordVariety(w string, rows []formRow, capital, name bool) string {
	if len(rows) == 0 {
		switch {
		case f.brazilianWords[w]:
			return varietyBR
		case f.pre1990Words[w]:
			return varietyPre1990
		}
		return ""
	}
	n, br, old, accent, oldNames := 0, 0, 0, 0, 0
	seen := map[string]bool{}
	for _, r := range rows {
		k := r.lemma + "\t" + r.pos
		if seen[k] {
			continue
		}
		seen[k] = true
		switch lemma := strings.ToLower(r.lemma); {
		case f.brazilianWords[lemma]:
			n, br = n+1, br+1
			continue
		case f.pre1990Words[lemma]:
			n, old = n+1, old+1
			continue
		}
		entries := f.linker.words.byLemma[k]
		if len(entries) == 0 || name {
			n++ // a lemma without an entry, or a name: not known to be Brazilian
			continue
		}
		for _, e := range entries {
			n++
			switch e.variety {
			case f.names.other:
				br++
			case f.names.old:
				old++
				if missingAccent(e.written, e.spelling) {
					accent++
				}
				if e.pos == "name" {
					oldNames++
				}
			}
		}
	}
	switch {
	case br+old < n, capital && oldNames == n:
		return ""
	case old > 0 && accent == old && br == 0:
		return varietyAccent
	case old > 0:
		return varietyPre1990
	}
	return varietyBR
}

// missingAccent: today's spelling is the written one with an accent more
// (taxi: táxi; not idéia: ideia, whose accent went).
func missingAccent(written, spelling string) bool {
	marks := func(s string) (folded string, n int) {
		var b strings.Builder
		for _, c := range norm.NFD.String(strings.ToLower(s)) {
			if unicode.Is(unicode.Mn, c) {
				n++
			} else {
				b.WriteRune(c)
			}
		}
		return b.String(), n
	}
	fw, nw := marks(written)
	fs, ns := marks(spelling)
	return spelling != "" && fw == fs && nw < ns
}

// nameWord: toks[i] is part of a run of names, never a marker by pt-words'
// labels: written with a capital (not an abbreviation in capitals: RG)
// next to another such word with no punctuation between them (Van Buren,
// Oscar Wilde, Lingua Franca Nova, Antonio Guzmán), or a particle between
// two (Vincent van Gogh). The first word of a sentence counts only as the
// first of the run: before a name it is an article or a preposition as
// often (O Havaí, Em Abril).
func nameWord(toks []wordToken, i int) bool {
	capital := func(k int) bool {
		return k >= 0 && k < len(toks) && toks[k].capital && strings.ToUpper(toks[k].text) != toks[k].text
	}
	joined := func(k int) bool { return k > 0 && k < len(toks) && !toks[k].pause } // toks[k-1] and toks[k]
	t := toks[i]
	if !t.capital {
		return nameParticles[strings.ToLower(t.text)] && capital(i-1) && joined(i) && capital(i+1) && joined(i+1)
	}
	if !capital(i) {
		return false
	}
	return capital(i+1) && joined(i+1) || capital(i-1) && joined(i) && !toks[i-1].start
}

// nameParticles join the words of a name (Vincent van Gogh, Ludwig van
// Beethoven).
var nameParticles = lowerSet([]string{"van", "von", "der", "den", "ten", "ter", "de", "da", "das", "do", "dos", "di", "du", "del", "della", "le", "la"})

// progressive finds a progressive with a gerund that starts at toks[i]: a
// form of one of the verbs (not its gerund), then the gerund within the
// window (or next, for ficar, continuar, andar), with no punctuation, stop
// word, form of ir or vir or a + infinitive before it. A gerund written
// with a capital (Orlando) or after an article, a possessive or a
// preposition (o formando) is none; neither is an exempt pair (ficar
// sabendo). It returns what it found, or "".
func (f *varietyFilter) progressive(toks []wordToken, rows [][]formRow, i int) string {
	p := f.rules.Progressive
	w := strings.ToLower(toks[i].text)
	if f.notForms[w] {
		return ""
	}
	var verb *ProgressiveVerb
	for k := range p.Verbs {
		v := &p.Verbs[k]
		if slices.ContainsFunc(rows[i], func(r formRow) bool { return r.lemma == v.Lemma && !gerund(r) }) ||
			slices.Contains(p.ExtraForms[v.Lemma], w) {
			verb = v
			break
		}
	}
	if verb == nil {
		return ""
	}
	if after, ok := p.AfterOnly[w]; ok {
		if i == 0 || toks[i].pause || !slices.ContainsFunc(rows[i-1], func(r formRow) bool { return slices.Contains(after, r.lemma) }) {
			return ""
		}
	}
	for j := i + 1; j < len(toks) && j <= i+p.Window; j++ {
		if toks[j].pause || verb.Next && j > i+1 {
			break
		}
		g := strings.ToLower(toks[j].text)
		if f.stopWords[g] {
			break
		}
		if slices.ContainsFunc(rows[j], gerund) {
			if toks[j].capital || f.gerundNotAfter[strings.ToLower(toks[j-1].text)] || f.exempt[verb.Lemma+" "+g] {
				continue
			}
			return toks[i].text + " … " + toks[j].text
		}
		if slices.ContainsFunc(rows[j], func(r formRow) bool { return r.pos == "verb" && f.stopLemmas[r.lemma] }) {
			break
		}
		if g == "a" && j+1 < len(toks) && !toks[j+1].pause && slices.ContainsFunc(rows[j+1], infinitive) {
			break
		}
	}
	return ""
}

// proclitic finds an object pronoun before the verb at the start of a
// sentence (Me diga), or a subject, an object pronoun and the verb (Eu te
// amo; Ele nos ajudou: nos only before a word that is a verb only and ends
// in -mos or not in -s). It returns what it found, or "".
func (f *varietyFilter) proclitic(toks []wordToken, rows [][]formRow, i int) string {
	if !toks[i].start {
		return ""
	}
	verbAt := func(k int) bool {
		return k < len(toks) && !toks[k].pause && slices.ContainsFunc(rows[k], func(r formRow) bool { return r.pos == "verb" })
	}
	words := func(to int) string {
		var ws []string
		for _, t := range toks[i : to+1] {
			ws = append(ws, t.text)
		}
		return strings.Join(ws, " ")
	}
	if f.proclisis[strings.ToLower(toks[i].text)] && verbAt(i+1) {
		return words(i + 1)
	}
	for _, s := range f.subjects {
		k := i
		for _, sw := range s {
			if k >= len(toks) || k > i && toks[k].pause || strings.ToLower(toks[k].text) != sw {
				k = -1
				break
			}
			k++
		}
		if k < 0 || k+1 >= len(toks) || toks[k].pause || toks[k+1].pause {
			continue
		}
		obj, next := strings.ToLower(toks[k].text), strings.ToLower(toks[k+1].text)
		onlyVerb := len(rows[k+1]) > 0 && !slices.ContainsFunc(rows[k+1], func(r formRow) bool { return r.pos != "verb" })
		if f.objects[obj] && verbAt(k+1) ||
			obj == "nos" && f.rules.SubjectProclisis.Nos && onlyVerb && (strings.HasSuffix(next, "mos") || !strings.HasSuffix(next, "s")) {
			return words(k + 1)
		}
	}
	return ""
}

// gerund: the row is a gerund (pt-forms' grammeme GER).
func gerund(r formRow) bool {
	return slices.Contains(strings.Split(r.tags, ","), "GER")
}
