package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

// The values of the entry attr variety (Portuguese plan §4): a word of Portugal only, of Brazil only, or a spelling
// from before the 1990 agreement (with the current one in the attr spelling). No attr: common to both.
const (
	varietyPT      = "PT"
	varietyBR      = "BR"
	varietyPre1990 = "pre1990"
)

// Limits: a dictionary word, a meaning line's word and key, a gloss (the importers').
const (
	maxWordBytes  = 200
	maxKeyRunes   = 100
	maxSenses     = 32
	maxGlossRunes = 300
)

// sense is one meaning of a word in one language: its text and its variety label.
type sense struct {
	gloss, variety string
}

// lemma is one Portuguese entry of pt-words, with its meanings in each language.
type lemma struct {
	word, pos, key string
	etym           int
	ipa            []string
	attrs          map[string]string // grammar and tables
	en, de         []sense
	variety        string // PT, BR, pre1990 or ""
	spelling       string // the pt-PT headword this entry is another spelling of
	altKind        string // what an alternative-spelling page says it is, until resolved
	altTarget      string
	altExtra       string
	obsolete       bool   // the alternative page's gloss says obsolete or names a reform before 1990 (pharmacia)
	brazilFormer   bool   // a Brazilian pre-reform spelling of 1990 (traquéia), never Portugal's (D7)
	obsoleteForm   bool   // every sense is an obsolete form of another word (araçás), D3
	formOf         string // the Brazilian form whose meanings a European form took (planear: planejar), until an override joins them
	varietyFixed   bool   // set by variety-overrides.tsv: finish leaves it
	fromGerman     bool
	entry          kEntry // the English entry, for a page that gives its data to its pt-PT spelling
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

// labelled is a gloss with its variety label in front ("(Brazil) prostitute"), unless the gloss names it already.
func labelled(gloss, variety string, labels map[string]string, names []string) string {
	l, ok := labels[variety]
	if !ok {
		return gloss
	}
	head := strings.ToLower(gloss)
	if i := strings.Index(head, ")"); strings.HasPrefix(head, "(") && i > 0 {
		for _, n := range names {
			if strings.Contains(head[:i], n) {
				return gloss
			}
		}
	}
	return "(" + l + ") " + gloss
}

var (
	enLabels = map[string]string{varietyBR: "Brazil", varietyPT: "Portugal"}
	deLabels = map[string]string{varietyBR: "Brasilien", varietyPT: "Portugal"}
	// labelNames are what a gloss's own leading label says when it names the variety.
	labelNames = []string{"brazil", "brasil", "portugal", "europ"}
)

// wordStats counts the words.
type wordStats struct {
	formPages, altPages, lemmas                        int
	alt                                                map[string]int // alternative-spelling pages by kind
	inverted, altResolved, altUnresolved               int
	formsCopied                                        int      // European forms given the Brazilian form's meanings
	ptFormsOwn                                         int      // "(Portugal) alternative form" pages of another word, kept with their line
	formSpellings                                      []string // obsolete spellings left out as forms of another word
	ownForms                                           []string // form pages read as words of their own (ownforms.go)
	pointers                                           int      // senses read as a spelling link from their gloss alone
	variantPages                                       int      // pages of variant forms, read as words of their own
	overrides, overrideMissing, overrideAmbiguous      int
	overrideExamples                                   []string
	ipa                                                ipaStats
	senseLabels                                        map[string]int // English and German senses by variety label
	keysTooLong                                        int
	tables                                             tableStats
	deMatched, deByIPA, deNew, deRedirected, deDropped int
}

// lexicon is the entries of pt-words in order, with an index by written form.
type lexicon struct {
	lemmas []*lemma
	byWord map[string][]*lemma
	st     wordStats
	// deGuesses are the German pages joined to the first of several homographs, their IPA telling none apart.
	deGuesses []deGuess
	// formPages are English Wiktionary's pages of an inflected form (minha: feminine singular of meu; casinha:
	// diminutive of casa), which make no entry: pt-forms indexes them (#741).
	formPages []formPage
	// detForms are the form pages of determiners, read as words of their own once every page is in (addOwnDeterminers).
	detForms []kEntry
}

// deGuess is a German page joined to the first of several homographs (addGerman): its word, part of speech, entry
// and senses.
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

// addEnglish takes one entry of English Wiktionary: a form page is counted, an alternative-spelling page becomes an
// entry to resolve, any other page an entry with its English senses (Portugal and common ones first).
func (lx *lexicon) addEnglish(e kEntry) {
	if isFormPage(e) {
		lx.st.formPages++
		lx.formPages = append(lx.formPages, newFormPage(e))
		switch {
		case isComparativePage(e):
			lx.st.ownForms = append(lx.st.ownForms, e.Word+"|"+packkit.PosName(e.Pos))
			lx.addLemma(e)
		case e.Pos == "det":
			lx.detForms = append(lx.detForms, e)
		}
		return
	}
	l := &lemma{word: e.Word, pos: packkit.PosName(e.Pos), etym: int(e.EtymologyNumber), entry: e}
	if isAltPage(e) {
		lx.st.altPages++
		s := e.Senses[0]
		link := linkOf(s)
		if _, ok := pointerOf(s); ok {
			lx.st.pointers++
		}
		l.altKind, l.altTarget, l.altExtra = altKindOf(s, glossOf(s)), packkit.CleanText(link.Word), packkit.CleanText(link.Extra)
		// Only a dated page's date makes it obsolete: an override's pre1990 on another page is a former spelling (D2).
		l.obsolete = l.altKind == altPre1990 && isObsolete(glossOf(s))
		if brazilFormerRe.MatchString(glossOf(s)) && !l.obsolete {
			l.brazilFormer = true
		}
		lx.st.alt[l.altKind]++
		lx.push(l)
		return
	}
	lx.addLemma(e)
}

// addLemma makes an entry of an English page with its English senses.
func (lx *lexicon) addLemma(e kEntry) {
	l := &lemma{word: e.Word, pos: packkit.PosName(e.Pos), etym: int(e.EtymologyNumber), entry: e}
	if len(e.Senses) > 0 && !slices.ContainsFunc(e.Senses, func(s kSense) bool { return !pointsElsewhere(s) }) {
		lx.st.variantPages++ // every sense points at another word, and one is a variant form (tar, SE, ao)
	}
	lx.st.lemmas++
	l.obsoleteForm = len(e.Senses) > 0 && !slices.ContainsFunc(e.Senses, func(s kSense) bool {
		return !pointsElsewhere(s) || !ageForm(s) || !slices.Contains(s.Tags, "obsolete")
	})
	l.en = lx.englishSenses(e, len(e.Senses) > 1)
	lx.push(l)
}

// englishSenses is an English page's senses, labelled; with skipSpelling, a spelling note beside real senses ("also
// spelled …") is left out: the senses are the word.
func (lx *lexicon) englishSenses(e kEntry, skipSpelling bool) []sense {
	var out []sense
	for _, s := range withParents(e) {
		if skipSpelling && isSpellingSense(s) {
			continue
		}
		g := glossOf(s)
		if g == "" {
			continue
		}
		v, named := englishVariety(s, g)
		lx.st.senseLabels["en "+orNone(v)]++
		if !named {
			g = labelled(g, v, enLabels, labelNames)
		}
		out = append(out, sense{g, v})
	}
	return out
}

// withParents is an English page's senses with the parent senses wiktextract leaves out: it writes only the leaves of
// a sense with sub-senses, the parent's gloss first in their glosses (médico: "doctor, physician" › "consulting room,
// clinic"), so the word's main meaning would be lost. A parent with no sense of its own comes before its first
// sub-sense, with its own raw gloss (its labels) and the tags all its sub-senses share; a list heading's colon goes
// ("grape:"). A proper name's parents are list headings ("a number of places in Australia:"), and a parent that points
// at another word is no meaning: both are left out.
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
			ps := kSense{Glosses: []string{strings.TrimSuffix(g, ":")}, RawGlosses: []string{strings.TrimSpace(strings.TrimSuffix(raw, ":"))}, Tags: tags}
			if pointsElsewhere(ps) || slices.Contains(tags, "form-of") || slices.Contains(tags, "alt-of") {
				continue
			}
			out = append(out, ps)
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

// sameWord is the full entries (not spelling pages) of a written form and part of speech.
func (lx *lexicon) sameWord(word, pos string) []*lemma {
	var out []*lemma
	for _, l := range lx.byWord[word] {
		if l.pos == pos && l.altKind == "" && l.spelling == "" {
			out = append(out, l)
		}
	}
	return out
}

// pickTarget chooses, among the full entries of the word an alternative page names, the one it means: the one whose
// glosses hold the page's "extra" (the sense it names), else one whose senses are all Brazilian (for a European
// spelling), else the first.
func pickTarget(cands []*lemma, extra string, preferBR bool) *lemma {
	if len(cands) == 0 {
		return nil
	}
	if extra != "" {
		for _, c := range cands {
			for _, s := range c.en {
				if strings.Contains(strings.ToLower(s.gloss), strings.ToLower(extra)) {
					return c
				}
			}
		}
	}
	if preferBR {
		for _, c := range cands {
			if sensesVariety(c.en) == varietyBR {
				return c
			}
		}
	}
	return cands[0]
}

// sensesVariety is BR or PT when every sense carries that label, else "".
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

// readIPA gives every English entry its IPA of Portugal.
func (lx *lexicon) readIPA() {
	for _, l := range lx.lemmas {
		if !l.fromGerman {
			l.ipa = portugalIPA(l.entry.Sounds, &lx.st.ipa)
		}
	}
}

// finish gives every full entry its variety from its senses (unless an override set it), its senses in order
// (Portugal and common ones before Brazil-only ones, ruling 8.7) and its tables from its English page.
func (lx *lexicon) finish() {
	for _, l := range lx.lemmas {
		if l.spelling == "" && l.variety == "" && !l.varietyFixed {
			senses := append(slices.Clone(l.en), l.de...)
			l.variety = sensesVariety(senses)
		}
		l.en = brazilLast(l.en)
		l.de = brazilLast(l.de)
		if l.spelling != "" || l.fromGerman {
			if l.fromGerman {
				// German Wiktionary's own forms table (Singular, Plural) gives the plural.
				g := nominalGrammar(l.pos, l.entry, l.de, &lx.st.tables)
				l.attrs = map[string]string{"grammar": encodeGrammar(g)}
				lx.st.tables.grammars++
			}
			continue
		}
		l.attrs = map[string]string{"grammar": encodeGrammar(nominalGrammar(l.pos, l.entry, l.en, &lx.st.tables))}
		lx.st.tables.grammars++
		switch l.pos {
		case "verb":
			if c := conjugation(l.entry.Forms, &lx.st.tables); c != "" {
				l.attrs["conjugation"] = c
			}
		case "adjective":
			if c := comparison(l.entry.Forms, &lx.st.tables); c != "" {
				l.attrs["comparison"] = c
			}
		}
	}
}

func brazilLast(ss []sense) []sense {
	out := slices.Clone(ss)
	slices.SortStableFunc(out, func(a, b sense) int {
		ab, bb := a.variety == varietyBR, b.variety == varietyBR
		switch {
		case ab == bb:
			return 0
		case ab:
			return 1
		}
		return -1
	})
	return out
}

// assignKeys gives every entry its pt-words key: the written form and the part of speech ("sede|noun"), and a
// number from the second entry of the same form and part of speech on ("sede|noun|2": a homograph). Within one form
// and part of speech the words of Portugal and of both countries take the first keys, then Brazilian words, then other
// spellings (fato "suit" is fato|noun, the Brazilian spelling of facto fato|noun|2: teacher review), each group in the
// extract's order. An entry whose key would pass 100 characters is left out.
func (lx *lexicon) assignKeys() {
	rank := func(l *lemma) int {
		switch {
		case l.spelling != "":
			return 2
		case l.variety == varietyBR:
			return 1
		}
		return 0
	}
	groups := map[string][]*lemma{}
	for _, l := range lx.lemmas {
		base := l.word + "|" + l.pos
		groups[base] = append(groups[base], l)
	}
	for base, g := range groups {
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
// speech (the one whose IPA matches, for homographs; the headword, for a page of another spelling), or make an entry
// of their own for a word English Wiktionary lacks. A form page is counted.
func (lx *lexicon) addGerman(e kEntry) {
	if isFormPage(e) || isAltPage(e) {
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
		v := senseVariety(s.Tags, s.RawTags)
		lx.st.senseLabels["de "+orNone(v)]++
		senses = append(senses, sense{germanLabelled(g, v, s.RawTags), v})
	}
	if len(senses) == 0 {
		lx.st.deDropped++
		return
	}
	pos := packkit.PosName(e.Pos)
	var target *lemma
	var cands []*lemma
	for _, l := range lx.byWord[e.Word] {
		if l.pos == pos {
			cands = append(cands, l)
		}
	}
	if len(cands) == 0 && len(lx.byWord[e.Word]) == 1 {
		cands = lx.byWord[e.Word]
	}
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
				target = cands[c]
				guessed = false
				lx.st.deByIPA++
				break
			}
		}
		if guessed && target.spelling == "" {
			// The fill's German tables may tell the homographs apart (fill.go, rejoin).
			lx.deGuesses = append(lx.deGuesses, deGuess{word: e.Word, pos: pos, target: target, senses: senses})
		}
	}
	if target != nil && target.spelling != "" {
		if hs := lx.sameWord(target.spelling, target.pos); len(hs) > 0 {
			// The page of another spelling: its Brazil label named the spelling (econômico "brasilianisch").
			target = hs[0]
			senses = unlabelBrazil(senses)
			lx.st.deRedirected++
		}
	}
	if target == nil {
		lx.st.deNew++
		l := &lemma{word: e.Word, pos: pos, fromGerman: true, entry: e, de: senses}
		lx.push(l)
		return
	}
	lx.st.deMatched++
	for _, s := range senses {
		if !slices.ContainsFunc(target.de, func(x sense) bool { return x.gloss == s.gloss }) {
			target.de = append(target.de, s)
		}
	}
}

// germanLabelled is a German sense with its variety label in front and, beside it, the source's other labels of
// that sense (register: "(Brasilien, abwertend) Prostituierte"; teacher review); a sense without a variety label is
// left as the source gives it.
func germanLabelled(g, variety string, raw []string) string {
	l, ok := deLabels[variety]
	if !ok {
		return g
	}
	parts := []string{l}
	for _, t := range raw {
		t = packkit.CleanText(t)
		lt := strings.ToLower(t)
		if t == "" || slices.ContainsFunc(append(slices.Clone(brazilWords), portugalWords...), func(w string) bool { return strings.Contains(lt, w) }) {
			continue
		}
		if !slices.Contains(parts, t) {
			parts = append(parts, t)
		}
	}
	return labelled(g, variety, map[string]string{variety: strings.Join(parts, ", ")}, labelNames)
}

// glossLine is one line of a meaning pack's glosses.json (format glosses-json): the word, its pt-words key and its
// senses in one language. No reading: the key holds no IPA (R2's key rule).
type glossLine struct {
	Word   string     `json:"word"`
	Key    string     `json:"key"`
	Senses [][]string `json:"senses"`
}

// meaningStats counts one meaning pack.
type meaningStats struct {
	words, senses, spellings, none, long, cut int
}

// meanings makes a meaning pack's lines in one language: an entry's senses, one gloss each, in order; a spelling
// entry's one line naming its headword. Senses over 300 characters are left out (not cut), and past 32 senses.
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

// dictLine is one line of pt-words' dictionary.json (format json): the written form, the entry key, the part of
// speech (kept on a sense without glosses: the pack gives no meanings), the IPA of Portugal as readings of type ipa,
// and the attrs: grammar, the tables, variety and spelling.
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

// dictionary makes pt-words' lines, one per entry, in order.
func dictionary(lx *lexicon) []dictLine {
	out := make([]dictLine, 0, len(lx.lemmas))
	for _, l := range lx.lemmas {
		attrs := map[string]string{}
		for k, v := range l.attrs {
			attrs[k] = v
		}
		if l.variety != "" {
			attrs["variety"] = l.variety
		}
		if l.spelling != "" {
			attrs["spelling"] = l.spelling
			attrs["grammar"] = encodeGrammar(grammar{POS: grammarPos(l.pos)})
		}
		var rs []dictReading
		if l.spelling == "" {
			for _, ipa := range l.ipa {
				rs = append(rs, dictReading{readingIPA, ipa})
			}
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
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, c[k]))
	}
	return strings.Join(parts, ", ")
}
