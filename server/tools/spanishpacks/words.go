package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

// varietyOld is the entry variety of a spelling or form the Real Academia no longer uses (zebra for cebra, muger for
// mujer, Iraq for Irak): another spelling, linked to its headword (attr spelling).
const varietyOld = "old"

// Limits: a meaning line's key, the senses of a line, a gloss (the importers').
const (
	maxKeyRunes   = 100
	maxSenses     = 32
	maxGlossRunes = 300
)

// sense is one meaning of a word in one language: its text and its variety label.
type sense struct {
	gloss, variety string
}

// lemma is one Spanish entry of es-words, with its meanings in each language.
type lemma struct {
	word, pos, key string
	etym           int
	ipa            []string
	attrs          map[string]string // grammar and conjugation
	en, de         []sense
	variety        string // ES, LatAm, old or ""
	spelling       string // the headword this entry is another spelling of
	altKind        string // what an other-spelling page says it is, until resolved
	altTarget      string
	altVariety     string // the page's region (a Latin American spelling) or old
	fromGerman     bool
	forms          []formRow // the form index's rows of the entry's own tables (finish)
	entry          kEntry    // the English (or German) page
}

// glossOf is an English sense's text: its raw gloss (with Wiktionary's labels) when given, else its most specific
// gloss; "" for a sense with none.
func glossOf(s kSense) string {
	if slices.Contains(s.Tags, "no-gloss") {
		return ""
	}
	if n := len(s.RawGlosses); n > 0 {
		if g := packkit.CleanText(s.RawGlosses[n-1]); g != "" {
			return g
		}
	}
	if n := len(s.Glosses); n > 0 {
		return packkit.CleanText(s.Glosses[n-1])
	}
	return ""
}

var (
	enLabels = map[string]string{varietyES: "Spain", varietyLatAm: "Latin America"}
	deLabels = map[string]string{varietyES: "Spanien", varietyLatAm: "Lateinamerika"}
)

// regionLabels are the English labels of a sense's variety: the regions its tags name ("Peru", "Mexico, Cuba"), or
// Spain and Latin America.
func regionLabels(tags []string) map[string]string {
	var es, am []string
	for _, t := range tags {
		name := strings.ReplaceAll(t, "-", " ")
		switch {
		case t == "Latin-America" || t == "Latin-American" || t == "Hispanic-America":
		case slices.Contains(spainTags, t) && t != "Spain":
			es = append(es, name)
		case slices.Contains(americasTags, t):
			am = append(am, name)
		}
	}
	out := map[string]string{varietyES: enLabels[varietyES], varietyLatAm: enLabels[varietyLatAm]}
	if len(es) > 0 {
		out[varietyES] = strings.Join(es, ", ")
	}
	if len(am) > 0 && !slices.Contains(tags, "Latin-America") {
		out[varietyLatAm] = strings.Join(am, ", ")
	}
	return out
}

// labelled is a gloss with its variety label in front ("(Latin America) car"), unless the gloss names a region
// already ("(Mexico) truck").
func labelled(gloss, variety string, labels map[string]string) string {
	l, ok := labels[variety]
	if !ok {
		return gloss
	}
	if regionNamed(gloss) {
		return gloss
	}
	return "(" + l + ") " + gloss
}

// wordStats counts the words.
type wordStats struct {
	formPages, formWords, altPages, lemmas int
	alt                                    map[string]int // other-spelling pages by kind
	altResolved, altOwn, misspellings      int
	ipa                                    ipaStats
	senseLabels                            map[string]int // English and German senses by variety label
	keysTooLong                            int
	tables                                 tableStats
	deMatched, deByIPA, deNew, deDropped   int
}

// lexicon is the entries of es-words in order, with an index by written form.
type lexicon struct {
	lemmas []*lemma
	byWord map[string][]*lemma
	st     wordStats
	// deGuesses are the German pages joined to the first of several homographs, their IPA telling none apart.
	deGuesses []deGuess
	// formPages are English Wiktionary's pages of an inflected form (bonita: feminine singular of bonito; dámelo: dar
	// with pronouns joined), which make no entry: es-forms indexes them.
	formPages []formPage
}

// deGuess is a German page joined to the first of several homographs (addGerman).
type deGuess struct {
	word, pos string
	target    *lemma
	senses    []sense
}

func newLexicon() *lexicon {
	return &lexicon{byWord: map[string][]*lemma{}, st: wordStats{alt: map[string]int{}, senseLabels: map[string]int{},
		tables: tableStats{formTags: map[string]int{}}}}
}

func (lx *lexicon) push(l *lemma) {
	lx.lemmas = append(lx.lemmas, l)
	lx.byWord[l.word] = append(lx.byWord[l.word], l)
}

// The kinds of other-spelling page (the start of the sense's gloss): spellings link to their headword; a misspelling
// is left out; every other kind (abbreviations, clippings, apocopic forms, pronunciation spellings) is a word of its
// own with its line.
var (
	spellingKinds = []string{"alternative form", "alternative spelling", "alternative letter-case form", "rare spelling",
		"rare form", "variant form", "variant spelling", "standard spelling", "nonstandard spelling", "nonstandard form"}
	oldKinds = []string{"obsolete spelling", "obsolete form", "archaic spelling", "archaic form", "superseded spelling",
		"dated spelling", "dated form"}
)

// altKindOf is the kind an other-spelling sense names: one of spellingKinds or oldKinds, "misspelling", or "" for
// another kind of form.
func altKindOf(s kSense) string {
	g := strings.ToLower(glossOf(s))
	if m := leadLabel.FindString(g); m != "" {
		g = strings.TrimSpace(g[len(m):])
	}
	if strings.HasPrefix(g, "misspelling of") || slices.Contains(s.Tags, "misspelling") {
		return "misspelling"
	}
	for _, k := range slices.Concat(oldKinds, spellingKinds) {
		if strings.HasPrefix(g, k+" of") {
			return k
		}
	}
	return ""
}

// isAltPage reports whether every sense of an entry links to another spelling (alt_of).
func isAltPage(e kEntry) bool {
	if len(e.Senses) == 0 {
		return false
	}
	for _, s := range e.Senses {
		if len(s.AltOf) == 0 {
			return false
		}
	}
	return true
}

// isFormPage reports whether every sense of an entry is an inflected form of another word (casas: plural of casa).
func isFormPage(e kEntry) bool {
	if len(e.Senses) == 0 {
		return false
	}
	for _, s := range e.Senses {
		if len(s.FormOf) == 0 || len(s.AltOf) > 0 {
			return false
		}
	}
	return true
}

// addEnglish takes one entry of English Wiktionary: a form page goes to the form index, a page that only links to
// another spelling becomes an entry to resolve, any other page an entry with its English senses.
func (lx *lexicon) addEnglish(e kEntry) {
	if isFormPage(e) {
		lx.st.formPages++
		lx.formPages = append(lx.formPages, newFormPage(e))
		if !wordForm(e) {
			return
		}
		lx.st.formWords++
		l := &lemma{word: e.Word, pos: packkit.PosName(e.Pos), etym: int(e.EtymologyNumber), entry: e}
		l.en = lx.senses(e, true)
		lx.push(l)
		return
	}
	if isAltPage(e) {
		lx.st.altPages++
		s := e.Senses[0]
		kind := altKindOf(s)
		lx.st.alt[orNone(kind)]++
		if kind == "misspelling" {
			lx.st.misspellings++
			return
		}
		if kind != "" {
			l := &lemma{word: e.Word, pos: packkit.PosName(e.Pos), etym: int(e.EtymologyNumber), entry: e, altKind: kind,
				altTarget: packkit.CleanText(s.AltOf[0].Word)}
			l.altVariety = tagVariety(s.Tags, nil)
			if v, _ := englishVariety(s, glossOf(s)); v != "" {
				l.altVariety = v
			}
			if slices.Contains(oldKinds, kind) {
				l.altVariety = varietyOld
			}
			l.en = lx.englishSenses(e)
			lx.push(l)
			return
		}
	}
	lx.addLemma(e)
}

// addLemma makes an entry of an English page with its English senses.
func (lx *lexicon) addLemma(e kEntry) {
	l := &lemma{word: e.Word, pos: packkit.PosName(e.Pos), etym: int(e.EtymologyNumber), entry: e}
	lx.st.lemmas++
	l.en = lx.englishSenses(e)
	lx.push(l)
}

// englishSenses is an English page's senses, labelled, without the senses that are another word's form.
func (lx *lexicon) englishSenses(e kEntry) []sense { return lx.senses(e, false) }

// wordFormRe is a form's sense that makes a word a learner meets as such: a feminine person noun, a comparative.
var wordFormRe = regexp.MustCompile(`^(female equivalent of|comparative degree of)\b`)

// pronounFormRe is a pronoun form's sense that makes a word of its own: the neuter demonstratives (eso, esto, aquello),
// the prepositional forms (ti, mí), the plural subject pronouns (ellos, ellas) and the object and reflexive pronouns
// (lo, la, los, las, les, me, te, nos, os: "accusative of él", "(personal) dative of yo: to me", "reflexive of
// nosotros"), which English Wiktionary writes as forms of the subject pronoun. Not mucha, otras or suya, whose table
// entry is enough.
var pronounFormRe = regexp.MustCompile(`^(\([^()]*\) )?(neuter (singular )?of|prepositional (form )?of|plural of (él|ella)\b|` +
	`(accusative|dative|reflexive)( and (accusative|dative))? of)`)

// ownFormSense reports whether a form's sense of a pronoun or determiner page is a meaning of the word: one that
// pronounFormRe names.
func ownFormSense(e kEntry, s kSense) bool {
	return (e.Pos == "pron" || e.Pos == "det") && pronounFormRe.MatchString(glossOf(s))
}

// wordForm reports whether a page of forms is also an entry of its own, with its form senses as meanings (eso,
// ellos, ti, lo, les, sobrina, enfermera, peor). Its forms still go to the form index.
func wordForm(e kEntry) bool {
	re := wordFormRe
	if e.Pos == "pron" || e.Pos == "det" {
		re = pronounFormRe
	}
	return slices.ContainsFunc(e.Senses, func(s kSense) bool { return re.MatchString(glossOf(s)) })
}

// senses is an English page's senses, labelled; the senses that are another word's form only with keepForms.
func (lx *lexicon) senses(e kEntry, keepForms bool) []sense {
	var out []sense
	for _, s := range withParents(e) {
		if len(s.FormOf) > 0 && len(s.AltOf) == 0 && !keepForms && !ownFormSense(e, s) {
			continue
		}
		g := glossOf(s)
		if g == "" {
			continue
		}
		v, named := englishVariety(s, g)
		lx.st.senseLabels["en "+orNone(v)]++
		if !named {
			g = labelled(g, v, regionLabels(s.Tags))
		}
		out = append(out, sense{g, v})
	}
	return out
}

// withParents is an English page's senses with the parent senses wiktextract leaves out: it writes only the leaves of
// a sense with sub-senses, the parent's gloss first in their glosses, so the word's main meaning would be lost. A
// parent with no sense of its own comes before its first sub-sense, with its own raw gloss and the tags all its
// sub-senses share; a list heading's colon goes. A proper name's parents are list headings and are left out.
func withParents(e kEntry) []kSense {
	if e.Pos == "name" {
		return e.Senses
	}
	path := func(gs []string) string { return strings.Join(gs, "\x00") }
	own := map[string]bool{}
	for _, s := range e.Senses {
		own[path(s.Glosses)] = true
	}
	var out []kSense
	for _, s := range e.Senses {
		for i := 0; i < len(s.Glosses)-1; i++ {
			p := path(s.Glosses[:i+1])
			g := strings.TrimSpace(s.Glosses[i])
			if own[p] || g == "" || strings.Contains(g, "\n") {
				continue
			}
			own[p] = true
			if len(s.FormOf) > 0 || len(s.AltOf) > 0 {
				continue // "inflection of dar:" heads a form's cells, no meaning
			}
			raw := g
			if len(s.RawGlosses) == len(s.Glosses) {
				raw = strings.TrimSpace(s.RawGlosses[i])
			}
			var tags []string
			for _, t := range s.Tags {
				if !slices.ContainsFunc(e.Senses, func(x kSense) bool {
					return len(x.Glosses) > i+1 && path(x.Glosses[:i+1]) == p && !slices.Contains(x.Tags, t)
				}) {
					tags = append(tags, t)
				}
			}
			out = append(out, kSense{Glosses: []string{strings.TrimSuffix(g, ":")},
				RawGlosses: []string{strings.TrimSpace(strings.TrimSuffix(raw, ":"))}, Tags: tags})
		}
		out = append(out, s)
	}
	return out
}

func orNone(v string) string {
	if v == "" {
		return "common"
	}
	return v
}

// resolveSpellings links every other-spelling page to its headword: a page whose target is a full entry of the same
// part of speech (else of any) becomes another spelling of it (attr spelling, with variety LatAm or old where the page
// says so); a page whose target is not in the extract stays an entry with its own line.
func (lx *lexicon) resolveSpellings() {
	for _, l := range lx.lemmas {
		if l.altKind == "" {
			continue
		}
		var target *lemma
		for _, c := range lx.byWord[l.altTarget] {
			if c.altKind != "" || c == l {
				continue
			}
			if c.pos == l.pos {
				target = c
				break
			}
			if target == nil {
				target = c
			}
		}
		if target == nil {
			lx.st.altOwn++
			l.altKind = ""
			continue
		}
		lx.st.altResolved++
		l.spelling, l.variety = target.word, l.altVariety
		l.altKind = ""
	}
}

// readIPA gives every English entry its IPA of Spain.
func (lx *lexicon) readIPA() {
	for _, l := range lx.lemmas {
		if !l.fromGerman && l.spelling == "" {
			l.ipa = spainIPA(l.entry.Sounds, &lx.st.ipa)
		}
	}
}

// sensesVariety is ES or LatAm when every sense carries that label, else "".
func sensesVariety(ss []sense) string {
	if len(ss) == 0 {
		return ""
	}
	v := ss[0].variety
	for _, s := range ss[1:] {
		if s.variety != v {
			return ""
		}
	}
	return v
}

// formSensesAre reports whether every sense of the page that englishSenses leaves out as another word's form carries
// the label v too: a word whose only kept sense is Latin American is still common Spanish when a form sense is not.
func formSensesAre(e kEntry, v string) bool {
	for _, s := range e.Senses {
		if len(s.FormOf) > 0 && len(s.AltOf) == 0 {
			if sv, _ := englishVariety(s, glossOf(s)); sv != v {
				return false
			}
		}
	}
	return true
}

// finish gives every full entry its variety from its senses, its senses in order (Spain and common ones before Latin
// American ones: the Spanish of Spain is taught) and its tables and form rows from its page.
func (lx *lexicon) finish() {
	for _, l := range lx.lemmas {
		if l.spelling != "" {
			continue
		}
		if l.variety == "" {
			l.variety = sensesVariety(append(slices.Clone(l.en), l.de...))
			if !formSensesAre(l.entry, l.variety) {
				l.variety = "" // me: "accusative of yo" is common Spanish beside a Latin American sense
			}
		}
		l.en = latAmLast(l.en)
		l.de = latAmLast(l.de)
		senses := l.en
		if l.fromGerman {
			senses = l.de
		}
		g := nominalGrammar(l.pos, l.entry, senses)
		l.attrs = map[string]string{"grammar": encodeTable(g)}
		lx.st.tables.grammars++
		l.forms = nominalForms(l.pos, g)
		if l.pos == "verb" && !l.fromGerman {
			if c := conjugation(l.entry.Forms, &lx.st.tables); c != "" {
				l.attrs["conjugation"] = c
			}
			l.forms = append(l.forms, verbForms(l.entry.Forms, &lx.st.tables)...)
		}
	}
}

func latAmLast(ss []sense) []sense {
	out := slices.Clone(ss)
	slices.SortStableFunc(out, func(a, b sense) int {
		al, bl := a.variety == varietyLatAm, b.variety == varietyLatAm
		switch {
		case al == bl:
			return 0
		case al:
			return 1
		}
		return -1
	})
	return out
}

// assignKeys gives every entry its es-words key: the written form and the part of speech ("banco|noun"), and a number
// from the second entry of the same form and part of speech on ("banco|noun|2"). Within one form and part of speech
// the words of Spain and of both, then Latin American words, then other spellings take the keys, each group in the
// extract's order. An entry whose key would pass 100 characters is left out.
func (lx *lexicon) assignKeys() {
	rank := func(l *lemma) int {
		switch {
		case l.spelling != "":
			return 2
		case l.variety == varietyLatAm:
			return 1
		}
		return 0
	}
	groups := map[string][]*lemma{}
	var order []string
	for _, l := range lx.lemmas {
		base := l.word + "|" + l.pos
		if _, ok := groups[base]; !ok {
			order = append(order, base)
		}
		groups[base] = append(groups[base], l)
	}
	for _, base := range order {
		g := groups[base]
		slices.SortStableFunc(g, func(a, b *lemma) int { return rank(a) - rank(b) })
		for i, l := range g {
			l.key = base
			if i > 0 {
				l.key = base + "|" + strconv.Itoa(i+1)
			}
		}
	}
	var kept []*lemma
	for _, l := range lx.lemmas {
		if utf8.RuneCountInString(l.key) > maxKeyRunes {
			lx.st.keysTooLong++
			continue
		}
		kept = append(kept, l)
	}
	lx.lemmas = kept
}

// addGerman takes one entry of German Wiktionary: its German senses join the entry of the same form and part of
// speech (the one whose IPA matches, for homographs; the headword, for another spelling), or make an entry of their
// own for a word English Wiktionary lacks. A form page is counted.
func (lx *lexicon) addGerman(e kEntry) {
	if isFormPage(e) || isAltPage(e) || slices.Contains(e.Tags, "form-of") { // "Konjugierte Form" pages tag the entry
		lx.st.formPages++
		return
	}
	var senses []sense
	for _, s := range e.Senses {
		g := ""
		if n := len(s.Glosses); n > 0 {
			g = packkit.CleanText(strings.Join(s.Glosses, " "))
		}
		if g == "" || slices.Contains(s.Tags, "no-gloss") {
			continue
		}
		v := tagVariety(s.Tags, s.RawTags)
		lx.st.senseLabels["de "+orNone(v)]++
		senses = append(senses, sense{germanLabelled(g, v, s.RawTags), v})
	}
	if len(senses) == 0 {
		lx.st.deDropped++
		return
	}
	pos := packkit.PosName(e.Pos)
	var cands []*lemma
	for _, l := range lx.byWord[e.Word] {
		if l.pos == pos {
			cands = append(cands, l)
		}
	}
	if len(cands) == 0 && len(lx.byWord[e.Word]) == 1 {
		cands = lx.byWord[e.Word]
	}
	var target *lemma
	switch len(cands) {
	case 0:
	case 1:
		target = cands[0]
	default:
		target = cands[0]
		guessed := true
		for _, s := range e.Sounds {
			ipa := bareIPA(s.IPA)
			if c := slices.IndexFunc(cands, func(l *lemma) bool {
				return slices.ContainsFunc(l.ipa, func(x string) bool { return bareIPA(x) == ipa })
			}); ipa != "" && c >= 0 {
				target, guessed = cands[c], false
				lx.st.deByIPA++
				break
			}
		}
		if guessed && target.spelling == "" {
			lx.deGuesses = append(lx.deGuesses, deGuess{word: e.Word, pos: pos, target: target, senses: senses})
		}
	}
	if target != nil && target.spelling != "" {
		for _, h := range lx.byWord[target.spelling] {
			if h.spelling == "" && h.pos == target.pos {
				target = h
				break
			}
		}
	}
	if target == nil {
		lx.st.deNew++
		lx.push(&lemma{word: e.Word, pos: pos, fromGerman: true, entry: e, de: senses, ipa: spainIPA(e.Sounds, &lx.st.ipa)})
		return
	}
	lx.st.deMatched++
	for _, s := range senses {
		if !slices.ContainsFunc(target.de, func(x sense) bool { return x.gloss == s.gloss }) {
			target.de = append(target.de, s)
		}
	}
}

// germanLabelled is a German sense with its variety label in front and the source's other labels of that sense beside
// it ("(Lateinamerika, umgangssprachlich) Auto"); a sense without a variety label is left as the source gives it.
func germanLabelled(g, variety string, raw []string) string {
	l, ok := deLabels[variety]
	if !ok {
		return g
	}
	parts := []string{l}
	for _, t := range raw {
		t = packkit.CleanText(t)
		if t == "" || tagVariety(nil, []string{t}) != "" {
			continue
		}
		if !slices.Contains(parts, t) {
			parts = append(parts, t)
		}
	}
	return "(" + strings.Join(parts, ", ") + ") " + g
}

// glossLine is one line of a meaning pack's glosses.json (format glosses-json): the word, its es-words key and its
// senses in one language.
type glossLine = packkit.GlossLine

// meaningStats counts one meaning pack.
type meaningStats struct {
	words, senses, spellings, none, long, cut int
}

// spellingGloss is the one line of another spelling's entry: what it is and its headword.
func spellingGloss(l *lemma, lang string) string {
	if lang == "de" {
		switch l.variety {
		case varietyOld:
			return "veraltete Schreibung von " + l.spelling
		case varietyLatAm:
			return "lateinamerikanische Schreibung von " + l.spelling
		}
		return "andere Schreibung von " + l.spelling
	}
	switch l.variety {
	case varietyOld:
		return "obsolete spelling of " + l.spelling
	case varietyLatAm:
		return "Latin American spelling of " + l.spelling
	}
	return "alternative spelling of " + l.spelling
}

// meanings makes a meaning pack's lines in one language: an entry's senses, one gloss each, in order; another
// spelling's one line naming its headword. Senses over 300 characters are left out (not cut), and past 32 senses.
func meanings(lx *lexicon, lang string, st *meaningStats) []glossLine {
	var out []glossLine
	for _, l := range lx.lemmas {
		if l.spelling != "" {
			st.spellings++
			out = append(out, glossLine{Word: l.word, Key: l.key, Senses: [][]string{{spellingGloss(l, lang)}}})
			continue
		}
		src := l.en
		if lang == "de" {
			src = l.de
		}
		var senses [][]string
		for _, s := range src {
			switch {
			case utf8.RuneCountInString(s.gloss) > maxGlossRunes:
				st.long++
				continue
			case len(senses) == maxSenses:
				st.cut++
				continue
			}
			if !slices.ContainsFunc(senses, func(x []string) bool { return x[0] == s.gloss }) {
				senses = append(senses, []string{s.gloss})
			}
		}
		if len(senses) == 0 {
			st.none++
			continue
		}
		st.words++
		st.senses += len(senses)
		out = append(out, glossLine{Word: l.word, Key: l.key, Senses: senses})
	}
	return out
}

// dictLine is one line of es-words' dictionary.json (format json): the written form, the entry key, the part of
// speech, the IPA of Spain as readings of type ipa, and the attrs grammar, conjugation, variety and spelling.
type dictLine struct {
	Written  string            `json:"written"`
	Key      string            `json:"key"`
	Kind     string            `json:"kind"`
	POS      []string          `json:"pos"`
	Readings []dictReading     `json:"readings,omitempty"`
	Attrs    map[string]string `json:"attrs,omitempty"`
}

type dictReading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

const readingIPA = "ipa"

// dictionary makes es-words' lines, one per entry, in order.
func dictionary(lx *lexicon) []dictLine {
	out := make([]dictLine, 0, len(lx.lemmas))
	for _, l := range lx.lemmas {
		attrs := maps.Clone(l.attrs)
		if attrs == nil {
			attrs = map[string]string{}
		}
		if l.variety != "" {
			attrs["variety"] = l.variety
		}
		if l.spelling != "" {
			attrs["spelling"] = l.spelling
			attrs["grammar"] = encodeTable(grammar{POS: grammarPos(l.pos)})
		}
		var rs []dictReading
		for _, ipa := range l.ipa {
			rs = append(rs, dictReading{readingIPA, ipa})
		}
		if len(attrs) == 0 {
			attrs = nil
		}
		out = append(out, dictLine{Written: l.word, Key: l.key, Kind: "word", POS: []string{l.pos}, Readings: rs, Attrs: attrs})
	}
	return out
}

// varietyCounts counts the entries by variety, for the report.
func varietyCounts(lx *lexicon) string {
	c := map[string]int{}
	for _, l := range lx.lemmas {
		k := orNone(l.variety)
		if l.spelling != "" {
			k += " (a spelling)"
		}
		c[k]++
	}
	var parts []string
	for _, k := range slices.Sorted(maps.Keys(c)) {
		parts = append(parts, fmt.Sprintf("%s %d", k, c[k]))
	}
	return strings.Join(parts, ", ")
}
