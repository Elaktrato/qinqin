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

// lemma is one entry of the words pack, with its meanings in each language.
type lemma struct {
	word, pos, key string
	etym           int
	ipa            []string
	attrs          map[string]string // grammar and conjugation
	en, de         []sense
	variety        string // the language's Taught or Other value, old or ""
	spelling       string // the headword this entry is another spelling of
	altKind        string // what an other-spelling page says it is, until resolved
	spellingKind   string // what it said, once resolved (post-1990 spelling)
	altTarget      string
	altVariety     string // the page's region (a regional spelling) or old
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

// regionLabels are the English labels of a sense's variety: the regions its tags name ("Quebec", "Belgium,
// Switzerland"), or the language's labels.
func (lg *language) regionLabels(tags []string) map[string]string {
	var t, o []string
	for _, x := range tags {
		name := strings.ReplaceAll(x, "-", " ")
		switch {
		case slices.Contains(lg.GeneralOther, x):
		case slices.Contains(lg.TaughtTags, x) && !slices.Contains(lg.MainTags, x):
			t = append(t, name)
		case slices.Contains(lg.OtherTags, x):
			o = append(o, name)
		}
	}
	out := map[string]string{lg.Taught: lg.EnLabels[lg.Taught], lg.Other: lg.EnLabels[lg.Other]}
	if len(t) > 0 {
		out[lg.Taught] = strings.Join(t, ", ")
	}
	if len(o) > 0 {
		out[lg.Other] = strings.Join(o, ", ")
	}
	return out
}

// labelled is a gloss with its variety label in front ("(Quebec) car"), unless the gloss names a region already.
func (lg *language) labelled(gloss, variety string, labels map[string]string) string {
	l, ok := labels[variety]
	if !ok {
		return gloss
	}
	if lg.regionNamed(gloss) {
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
	deByGender                             int
}

// lexicon is the entries of the words pack in order, with an index by written form.
type lexicon struct {
	lang   *language
	lemmas []*lemma
	byWord map[string][]*lemma
	st     wordStats
	// deGuesses are the German pages joined to the first of several homographs, their IPA telling none apart.
	deGuesses []deGuess
	// formPages are English Wiktionary's pages of an inflected form (belle: feminine singular of beau), which make no
	// entry: the forms pack indexes them.
	formPages []formPage
}

// deGuess is a German page joined to the first of several homographs (addGerman).
type deGuess struct {
	word, pos string
	target    *lemma
	senses    []sense
}

func newLexicon(lang *language) *lexicon {
	return &lexicon{lang: lang, byWord: map[string][]*lemma{}, st: wordStats{alt: map[string]int{}, senseLabels: map[string]int{},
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
		"rare form", "variant form", "variant spelling", "standard spelling", "nonstandard spelling", "nonstandard form",
		"post-1990 spelling", "pre-1990 spelling"}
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
		if !lx.lang.wordForm(e) {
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
			l.altVariety = lx.lang.tagVariety(s.Tags, nil)
			if v, _ := lx.lang.englishVariety(s, glossOf(s)); v != "" {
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

// wordFormRe is a form's sense that makes a word a learner meets as such: a feminine person noun (actrice), a
// comparative (meilleur).
var wordFormRe = regexp.MustCompile(`^(female equivalent of|comparative degree of)\b`)

// ownFormSense reports whether a form's sense of a pronoun or determiner page is a meaning of the word: one that the
// language's PronounForms names.
func (lg *language) ownFormSense(e kEntry, s kSense) bool {
	return (e.Pos == "pron" || e.Pos == "det") && lg.PronounForms != nil && lg.PronounForms.MatchString(glossOf(s))
}

// wordForm reports whether a page of forms is also an entry of its own, with its form senses as meanings (French:
// eux, actrice, meilleur). Its forms still go to the form index.
func (lg *language) wordForm(e kEntry) bool {
	re := wordFormRe
	if e.Pos == "pron" || e.Pos == "det" {
		if lg.PronounForms == nil {
			return false
		}
		re = lg.PronounForms
	}
	return slices.ContainsFunc(e.Senses, func(s kSense) bool { return re.MatchString(glossOf(s)) })
}

// senses is an English page's senses, labelled; the senses that are another word's form only with keepForms.
func (lx *lexicon) senses(e kEntry, keepForms bool) []sense {
	var out []sense
	for _, s := range withParents(e) {
		if len(s.FormOf) > 0 && len(s.AltOf) == 0 && !keepForms && !lx.lang.ownFormSense(e, s) {
			continue
		}
		g := glossOf(s)
		if g == "" {
			continue
		}
		v, named := lx.lang.englishVariety(s, g)
		lx.st.senseLabels["en "+orNone(v)]++
		if !named {
			g = lx.lang.labelled(g, v, lx.lang.regionLabels(s.Tags))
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
// part of speech (else of any) becomes another spelling of it (attr spelling, with the other variety or old where the
// page says so); a page whose target is not in the extract stays an entry with its own line.
func (lx *lexicon) resolveSpellings() {
	for _, l := range lx.lemmas {
		if l.altKind == "" {
			continue
		}
		var target *lemma
		for _, c := range lx.byWord[l.altTarget] {
			if c.altKind != "" || c.spelling != "" || c == l { // never another spelling: its headword holds the meanings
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
		l.spelling, l.variety, l.spellingKind = target.word, l.altVariety, l.altKind
		l.altKind = ""
	}
}

// readIPA gives every English entry the IPA of the taught variety.
func (lx *lexicon) readIPA() {
	for _, l := range lx.lemmas {
		if !l.fromGerman && l.spelling == "" {
			l.ipa = lx.lang.taughtIPA(l.entry.Sounds, &lx.st.ipa)
		}
	}
}

// sensesVariety is the variety every sense carries, else "".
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
// the label v too: a word whose only kept sense is regional is still common when a form sense is not.
func (lg *language) formSensesAre(e kEntry, v string) bool {
	for _, s := range e.Senses {
		if len(s.FormOf) > 0 && len(s.AltOf) == 0 {
			if sv, _ := lg.englishVariety(s, glossOf(s)); sv != v {
				return false
			}
		}
	}
	return true
}

// finish gives every full entry its variety from its senses, its senses in order (the taught variety's and common ones
// before the other regions') and its tables and form rows from its page.
func (lx *lexicon) finish() {
	for _, l := range lx.lemmas {
		if l.spelling != "" {
			// A spelling as correct as its headword's (the 1990 reform's connaitre, an alternative spelling) keeps its
			// own forms for the form index; its tables are its headword's.
			if l.variety == "" && !l.fromGerman {
				l.forms = nominalForms(l.pos, lx.lang.nominalGrammar(l.pos, l.entry, l.en))
				if l.pos == "verb" {
					l.forms = append(l.forms, lx.lang.verbForms(l.entry.Forms, &tableStats{formTags: map[string]int{}})...)
				}
			}
			continue
		}
		if l.variety == "" {
			l.variety = sensesVariety(append(slices.Clone(l.en), l.de...))
			if !lx.lang.formSensesAre(l.entry, l.variety) {
				l.variety = "" // a form sense common to all beside a regional sense
			}
		}
		l.en = otherLast(l.en, lx.lang.Other)
		l.de = otherLast(l.de, lx.lang.Other)
		senses := l.en
		if l.fromGerman {
			senses = l.de
		}
		g := lx.lang.nominalGrammar(l.pos, l.entry, senses)
		l.attrs = map[string]string{"grammar": encodeTable(g)}
		lx.st.tables.grammars++
		l.forms = append(nominalForms(l.pos, g), beforeVowelForms(l.pos, l.entry)...)
		if l.pos == "verb" && !l.fromGerman {
			if c := lx.lang.conjugation(l.entry.Forms, &lx.st.tables); c != "" {
				l.attrs["conjugation"] = c
			}
			l.forms = append(l.forms, lx.lang.verbForms(l.entry.Forms, &lx.st.tables)...)
		}
	}
}

// otherLast is the senses with the other variety's last, in order otherwise.
func otherLast(ss []sense, other string) []sense {
	out := slices.Clone(ss)
	slices.SortStableFunc(out, func(a, b sense) int {
		al, bl := a.variety == other, b.variety == other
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

// assignKeys gives every entry its words-pack key: the written form and the part of speech ("livre|noun"), and a
// number from the second entry of the same form and part of speech on ("livre|noun|2"). Within one form and part of
// speech the words of the taught variety and of all, then regional words, then other spellings take the keys, each
// group in the extract's order. An entry whose key would pass 100 characters is left out.
func (lx *lexicon) assignKeys() {
	rank := func(l *lemma) int {
		switch {
		case l.spelling != "":
			return 2
		case l.variety == lx.lang.Other:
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
		v := lx.lang.tagVariety(s.Tags, s.RawTags)
		lx.st.senseLabels["de "+orNone(v)]++
		senses = append(senses, sense{lx.lang.germanLabelled(g, v, s.RawTags), v})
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
	if len(cands) == 0 {
		// German Wiktionary names some parts of speech otherwise (le: Artikel, English article; y: Adverb, English
		// pronoun; premier: Numerale, English adjective).
		for _, l := range lx.byWord[e.Word] {
			if slices.Contains(posKin[pos], l.pos) {
				cands = append(cands, l)
			}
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
		// A noun's gender tells homographs apart (le livre "Buch", la livre "Pfund"), else an IPA only one of them has;
		// with several of the page's gender, only they are candidates.
		if g := germanGender(e.Tags); pos == "noun" && g != "" {
			same := slices.DeleteFunc(slices.Clone(cands), func(l *lemma) bool { gl, _ := lx.lang.entryGender(l.entry); return gl != g })
			switch len(same) {
			case 0:
			case 1:
				target, guessed = same[0], false
				lx.st.deByGender++
			default:
				cands, target = same, same[0]
			}
		}
		for _, s := range e.Sounds {
			ipa := bareIPA(s.IPA)
			if !guessed {
				break
			}
			if ipa == "" {
				continue
			}
			if c := lx.only(cands, func(l *lemma) bool {
				return slices.ContainsFunc(l.ipa, func(x string) bool { return bareIPA(x) == ipa })
			}); c != nil {
				target, guessed = c, false
				lx.st.deByIPA++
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
				// German Wiktionary's own spelling line ("reformierte Rechtschreibung (1990) von oignon") says nothing
				// on the headword.
				senses = slices.DeleteFunc(senses, func(s sense) bool { return spellingLineRe.MatchString(s.gloss) })
				break
			}
		}
		if len(senses) == 0 {
			lx.st.deDropped++
			return
		}
	}
	if target == nil {
		lx.st.deNew++
		lx.push(&lemma{word: e.Word, pos: pos, fromGerman: true, entry: e, de: senses, ipa: lx.lang.taughtIPA(e.Sounds, &lx.st.ipa)})
		return
	}
	lx.st.deMatched++
	for _, s := range senses {
		if !slices.ContainsFunc(target.de, func(x sense) bool { return x.gloss == s.gloss }) {
			target.de = append(target.de, s)
		}
	}
}

// spellingLineRe is a German sense that only names another spelling ("Nebenform von", "reformierte Rechtschreibung
// (1990) von").
var spellingLineRe = regexp.MustCompile(`(?i)(schreibung|schreibweise|nebenform|variante)\b[^:]*\bvon\b`)

// only is the one candidate ok holds for, nil for none or several.
func (lx *lexicon) only(cands []*lemma, ok func(*lemma) bool) *lemma {
	var found *lemma
	for _, c := range cands {
		if ok(c) {
			if found != nil {
				return nil
			}
			found = c
		}
	}
	return found
}

// germanGender is a German Wiktionary page's gender tag (m, f), "" for none or both.
func germanGender(tags []string) string {
	m, f := genderTags(tags)
	switch {
	case m && !f:
		return "m"
	case f && !m:
		return "f"
	}
	return ""
}

// germanLabelled is a German sense with its variety label in front and the source's other labels of that sense beside
// it ("(außerhalb Frankreichs, umgangssprachlich) Auto"); a sense without a variety label is left as the source gives
// it.
func (lg *language) germanLabelled(g, variety string, raw []string) string {
	l, ok := lg.DeLabels[variety]
	if !ok {
		return g
	}
	parts := []string{l}
	for _, t := range raw {
		t = packkit.CleanText(t)
		if t == "" || lg.tagVariety(nil, []string{t}) != "" {
			continue
		}
		if !slices.Contains(parts, t) {
			parts = append(parts, t)
		}
	}
	return "(" + strings.Join(parts, ", ") + ") " + g
}

// glossLine is one line of a meaning pack's glosses.json (format glosses-json): the word, its words-pack key and its
// senses in one language.
type glossLine = packkit.GlossLine

// posKin are the parts of speech a German page's part of speech may stand for when the word has no entry of its own
// part of speech.
var posKin = map[string][]string{
	"determiner": {"article", "adjective"}, "article": {"determiner"},
	"adjective": {"determiner", "numeral"}, "numeral": {"adjective", "determiner"},
	"noun": {"name"}, "name": {"noun"}, "adverb": {"pronoun", "interjection", "preposition"},
}

// meaningStats counts one meaning pack.
type meaningStats struct {
	words, senses, spellings, none, long, cut int
}

// spellingGloss is the one line of another spelling's entry: what it is and its headword. The language's
// SpellingNames name it by the kind its page gave (post-1990 spelling, dated spelling), else by its variety, else as
// an alternative spelling.
func (lg *language) spellingGloss(l *lemma, lang string) string {
	names := lg.SpellingNames[lang]
	if n, ok := names[l.spellingKind]; ok && l.spellingKind != "" {
		return n + " " + l.spelling
	}
	if n, ok := names[l.variety]; ok && l.variety != "" {
		return n + " " + l.spelling
	}
	return names[""] + " " + l.spelling
}

// meanings makes a meaning pack's lines in one language: an entry's senses, one gloss each, in order; another
// spelling's one line naming its headword. Senses over 300 characters are left out (not cut), and past 32 senses.
func meanings(lx *lexicon, lang string, st *meaningStats) []glossLine {
	var out []glossLine
	for _, l := range lx.lemmas {
		if l.spelling != "" {
			st.spellings++
			out = append(out, glossLine{Word: l.word, Key: l.key, Senses: [][]string{{lx.lang.spellingGloss(l, lang)}}})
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

// dictLine is one line of the words pack's dictionary.json (format json): the written form, the entry key, the part
// of speech, the taught variety's IPA as readings of type ipa, and the attrs grammar, conjugation, variety and
// spelling.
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

// dictionary makes the words pack's lines, one per entry, in order.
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
