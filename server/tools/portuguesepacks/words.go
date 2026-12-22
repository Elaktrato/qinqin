package main

import (
	"fmt"
	"regexp"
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
	formOf         string // the Brazilian form whose meanings a European form took (planear: planejar), until an override joins them
	varietyFixed   bool   // set by variety-overrides.tsv: finish leaves it
	fromGerman     bool
	entry          kEntry // the English entry, for a page that gives its data to its pt-PT spelling
}

// Kinds of alternative-spelling pages (English Wiktionary's {{alt form}}, {{pt-pre-reform}} and the like).
const (
	altPre1990 = "pre1990"
	altBR      = "BR"
	altPT      = "PT"
	altPTForm  = "PT form" // a European form of a word filed under its Brazilian form: another word (planear, planejar)
	altOther   = "alt"
)

var (
	pre1990Re = regexp.MustCompile(`(?i)pre-reform|pre-1990|pre-AO|superseded|former standard|obsolete spelling|archaic spelling|dated spelling|before the (1990|orthographic)`)
	brSpellRe = regexp.MustCompile(`(?i)brazil`)
	ptSpellRe = regexp.MustCompile(`(?i)european portuguese|portugal`)
	spellOfRe = regexp.MustCompile(`(?i)\b(spelling|form) of\b`)
	// ptFormRe: a page that calls itself Portugal's form of a word, not its spelling ("European Portuguese standard
	// form of planejar", "Portugal form of salto triplo"): a word of its own (REVIEW.md: planear/planejar).
	ptFormRe = regexp.MustCompile(`(?i)\b(european portuguese|portugal)( standard)? form of\b`)
	// pointerRe: a sense whose only text points at another spelling, with no alt_of or form_of link (económico:
	// "European Portuguese standard spelling of econômico"; acção: "pre-reform spelling (used until 1943 in Brazil and
	// 1990 in Portugal) of ação; …"; the first real build, #736). The target ends at ":", ";", ",", " (" or "“".
	pointerRe = regexp.MustCompile(`^(?:(?:European|Brazilian) Portuguese (?:standard )?(?:spelling|form)|pre-reform spelling \([^()]*\)) of (.+)$`)
	// usedUntilRe: a pre-reform gloss's dates, Portugal's when it names both countries.
	usedUntilRe = regexp.MustCompile(`\(used until (\d{4})(?: in Brazil and (\d{4}) in Portugal)?\)`)
	// variantGlossRe: a sense that names what kind of variant it is, when its tags do not (the gloss without labels).
	variantGlossRe = regexp.MustCompile(`(?i)^(abbreviation|acronym|initialism|clipping|ellipsis|contraction|(apocopic|syncopic|apheretic|aphetic) form|eye dialect spelling|pronunciation spelling|(deliberate )?misspelling|misconstruction|nonstandard (form|spelling)|informal spelling|short for)\b`)
	// obsoleteRe: a gloss that calls a spelling obsolete or dates it to a reform before 1990 (pharmacia: "Obsolete
	// spelling of farmácia"), whose line then says "obsolete spelling" (teacher review).
	obsoleteRe = regexp.MustCompile(`(?i)\bobsolete\b|\b(pre-|before )?19(11|43|45)\b`)
)

// altKindOf reads what an alternative-spelling sense says it is: a spelling from before 1990 (checked first: "usage
// abolished in Portugal" names Portugal too), a Brazilian or a European spelling, a European form (another word), or
// another alternative form. The country is read from the sense's tags and from the gloss before "spelling of" /
// "form of" only: "eye dialect spelling of bem, representing Portugal Portuguese" and "abbreviation of Sergipe: a
// state of Brazil" name a country after it. A sense labelled both Brazil and Portugal is no variety's spelling.
func altKindOf(s kSense, gloss string) string {
	tags := append(slices.Clone(s.Tags), s.RawTags...)
	if pre1990Re.MatchString(gloss) || slices.Contains(tags, "obsolete") || slices.Contains(tags, "archaic") || slices.Contains(tags, "dated") {
		return altPre1990
	}
	head := gloss
	if loc := spellOfRe.FindStringIndex(gloss); loc != nil {
		head = gloss[:loc[1]]
	}
	br := brSpellRe.MatchString(head) || hasAny(s.Tags, s.RawTags, brazilTags, nil)
	pt := ptSpellRe.MatchString(head) || hasAny(s.Tags, s.RawTags, portugalTags, nil)
	switch {
	case br && pt:
		return altOther
	case br:
		return altBR
	case pt && ptFormRe.MatchString(head):
		return altPTForm
	case pt:
		return altPT
	}
	return altOther
}

// variantTags are the labels of an alternative form that is not another spelling of the same word: an abbreviation,
// a clipping, a contraction, a dialect, colloquial or eye-dialect form, a misspelling (the first real build, #736:
// tar, the clipping of estar, had become estar's headword). Such a sense is a word of its own with Wiktionary's line
// ("(chiefly Portugal) clipping of estar"), never a spelling entry.
var variantTags = []string{
	"abbreviation", "acronym", "initialism", "clipping", "ellipsis", "contraction", "apocopic", "syncopic",
	"pronunciation-spelling", "eye-dialect", "misspelling", "misconstruction", "hypercorrect", "nonstandard",
	"dialectal", "regional", "colloquial", "informal", "slang", "Internet", "humorous", "euphemistic", "vulgar",
	"childish", "familiar", "endearing", "derogatory",
}

// plainSpellingTags are the tags a European spelling may carry and still take the headword's place: the link, the
// country and grammar. Any other label (uncommon, proscribed, idiomatic, a region of Portugal) keeps it a word of its
// own (Madride, "(Portugal, uncommon) alternative form of Madrid").
var plainSpellingTags = []string{
	"alt-of", "alternative", "standard", "Portugal", "European-Portuguese", "Portugal-Portuguese", "masculine", "feminine",
	"neuter", "singular", "plural", "plural-only", "singular-only", "countable", "uncountable", "invariable",
	"comparable", "not-comparable", "by-personal-gender", "transitive", "intransitive", "ambitransitive", "reflexive",
	"pronominal", "usually", "numeral", "cardinal",
}

// isVariantForm reports whether a sense that points at another word is a variant form, not another spelling: it
// carries a variant label, its gloss names one, or it is a European spelling with a label beyond the country and
// grammar. A gloss that says it is a spelling with no link (pointerOf: "pre-reform spelling … of daquele", tagged
// contraction) is a spelling whatever its variant labels; as a European spelling it still passes the label check
// ("(rare) European Portuguese standard spelling of ozônio" stays a word of its own).
func isVariantForm(s kSense) bool {
	if _, ptr := pointerOf(s); !ptr {
		if slices.ContainsFunc(s.Tags, func(t string) bool { return slices.Contains(variantTags, t) }) {
			return true
		}
		if n := len(s.Glosses); n > 0 && variantGlossRe.MatchString(strings.TrimSpace(s.Glosses[n-1])) {
			return true
		}
	}
	if altKindOf(s, glossOf(s)) != altPT {
		return false
	}
	if slices.ContainsFunc(s.Tags, func(t string) bool { return !slices.Contains(plainSpellingTags, t) }) {
		return true
	}
	return slices.ContainsFunc(s.RawTags, func(t string) bool {
		lt := strings.ToLower(t)
		return !strings.Contains(lt, "portugal") && !strings.Contains(lt, "european portuguese")
	})
}

// pointerOf reads a sense with no alt_of or form_of link whose gloss only points at another spelling (pointerRe).
func pointerOf(s kSense) (kLink, bool) {
	if len(s.AltOf) > 0 || len(s.FormOf) > 0 || len(s.Glosses) == 0 {
		return kLink{}, false
	}
	m := pointerRe.FindStringSubmatch(strings.TrimSpace(s.Glosses[len(s.Glosses)-1]))
	if m == nil {
		return kLink{}, false
	}
	target := m[1]
	if i := strings.IndexAny(target, ":;,“"); i >= 0 {
		target = target[:i]
	}
	if i := strings.Index(target, " ("); i >= 0 {
		target = target[:i]
	}
	target = strings.TrimRight(strings.TrimSpace(target), ".")
	if target == "" || len(target) > maxWordBytes {
		return kLink{}, false
	}
	return kLink{Word: target}, true
}

// isObsolete reports whether a spelling page's gloss makes it obsolete in Portugal, not a spelling Portugal used
// until 1990: a pre-reform gloss's date for Portugal ("used until 1943 in Brazil and 1911 in Portugal": obsolete;
// "… and 1990 in Portugal": former), else obsoleteRe.
func isObsolete(gloss string) bool {
	if m := usedUntilRe.FindStringSubmatch(gloss); m != nil {
		year := m[1]
		if m[2] != "" {
			year = m[2]
		}
		n, _ := strconv.Atoi(year)
		return n < 1990
	}
	return obsoleteRe.MatchString(gloss)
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
	formsCopied                                        int // European forms given the Brazilian form's meanings
	pointers                                           int // senses read as a spelling link from their gloss alone
	variantPages                                       int // pages of variant forms, read as words of their own
	overrides, overrideMissing, overrideAmbiguous      int
	overrideExamples                                   []string
	ipa                                                ipaStats
	senseLabels                                        map[string]int // English and German senses by variety label
	keysTooLong                                        int
	tables                                             tableStats
	deMatched, deByIPA, deNew, deRedirected, deDropped int
}

// isFormPage reports whether every sense of an entry is an inflected form of another word (pães: plural of pão);
// form pages make no entry (the form index, P3, reads them).
func isFormPage(e kEntry) bool {
	if len(e.Senses) == 0 {
		return false
	}
	for _, s := range e.Senses {
		if len(s.FormOf) == 0 || isSpellingSense(s) {
			return false
		}
	}
	return true
}

// isSpellingSense: a sense that sends the reader to another spelling of the same word: an alt_of link, a form_of
// link that says "spelling of" or "form of", or a gloss that only points at the spelling (pointerOf); never a variant
// form (isVariantForm).
func isSpellingSense(s kSense) bool {
	if !pointsElsewhere(s) {
		return false
	}
	return !isVariantForm(s)
}

// pointsElsewhere: a sense that links to another word as its spelling or variant (not an inflected form).
func pointsElsewhere(s kSense) bool {
	if len(s.AltOf) > 0 {
		return true
	}
	if _, ok := pointerOf(s); ok {
		return true
	}
	return len(s.FormOf) > 0 && spellOfRe.MatchString(glossOf(s))
}

// isAltPage reports whether every sense of an entry is another spelling of a word.
func isAltPage(e kEntry) bool {
	if len(e.Senses) == 0 {
		return false
	}
	for _, s := range e.Senses {
		if !isSpellingSense(s) {
			return false
		}
	}
	return true
}

func linkOf(s kSense) kLink {
	if len(s.AltOf) > 0 {
		return s.AltOf[0]
	}
	if p, ok := pointerOf(s); ok {
		return p
	}
	return s.FormOf[0]
}

// lexicon is the entries of pt-words in order, with an index by written form.
type lexicon struct {
	lemmas []*lemma
	byWord map[string][]*lemma
	st     wordStats
	// formPages are English Wiktionary's pages of an inflected form (minha: feminine singular of meu; casinha:
	// diminutive of casa), which make no entry: pt-forms indexes them (#741).
	formPages []formPage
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
		return
	}
	l := &lemma{word: e.Word, pos: posName(e.Pos), etym: int(e.EtymologyNumber), entry: e}
	if isAltPage(e) {
		lx.st.altPages++
		s := e.Senses[0]
		link := linkOf(s)
		if _, ok := pointerOf(s); ok {
			lx.st.pointers++
		}
		l.altKind, l.altTarget, l.altExtra = altKindOf(s, glossOf(s)), packkit.CleanText(link.Word), packkit.CleanText(link.Extra)
		l.obsolete = isObsolete(glossOf(s))
		lx.st.alt[l.altKind]++
		lx.push(l)
		return
	}
	if len(e.Senses) > 0 && !slices.ContainsFunc(e.Senses, func(s kSense) bool { return !pointsElsewhere(s) }) {
		lx.st.variantPages++ // every sense points at another word, and one is a variant form (tar, SE, ao)
	}
	lx.st.lemmas++
	l.en = lx.englishSenses(e, len(e.Senses) > 1)
	lx.push(l)
}

// englishSenses is an English page's senses, labelled; with skipSpelling, a spelling note beside real senses ("also
// spelled …") is left out: the senses are the word.
func (lx *lexicon) englishSenses(e kEntry, skipSpelling bool) []sense {
	var out []sense
	for _, s := range e.Senses {
		if skipSpelling && isSpellingSense(s) {
			continue
		}
		g := glossOf(s)
		if g == "" {
			continue
		}
		v := senseVariety(s.Tags, s.RawTags)
		lx.st.senseLabels["en "+orNone(v)]++
		out = append(out, sense{labelled(g, v, enLabels, labelNames), v})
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

// resolveSpellings turns the alternative-spelling pages into entries (Portuguese plan §4, rulings 8.5 and 8.7):
//
//   - a European spelling of a word English Wiktionary files under its Brazilian spelling (económico, "European
//     Portuguese standard spelling of econômico") becomes the headword, with that word's senses, forms and IPA; the
//     Brazilian page becomes the Brazilian spelling of it;
//   - a European form of a word filed under its Brazilian form (planear, "European Portuguese standard form of
//     planejar") is another word (REVIEW.md): it takes a copy of that word's senses and variety PT, the Brazilian word
//     keeps its senses and takes variety BR;
//   - a Brazilian spelling (BR) and a spelling from before 1990 (pre1990) of a headword are entries of their own with
//     the attr variety and the attr spelling naming the headword;
//   - another alternative form names its headword in spelling, with no variety.
//
// A European page whose headword is not in the extract stays an entry of its own with its own line; another page keeps
// its link (both counted).
func (lx *lexicon) resolveSpellings() {
	for _, l := range lx.lemmas {
		if l.altKind != altPT && l.altKind != altPTForm {
			continue
		}
		t := pickTarget(lx.sameWord(l.altTarget, l.pos), l.altExtra, true)
		if t == nil {
			lx.st.altUnresolved++
			l.altKind = ""
			l.en = lx.englishSenses(l.entry, false)
			continue
		}
		// Wiktionary calls double spellings "forms" too (contacto, perspetiva, bidé): a pair that differs only in its
		// accents or in a c or p one country writes is a spelling.
		form := l.altKind == altPTForm && !spellingPair(l.word, t.word)
		l.altKind = ""
		if form {
			lx.st.formsCopied++
			l.en, l.variety, l.formOf = unlabelBrazil(t.en), varietyPT, t.word
			if t.variety == "" {
				t.variety = varietyBR
			}
		} else {
			lx.st.inverted++
			l.en, t.en = unlabelBrazil(t.en), nil
		}
		// The European page's own head: its forms (never the Brazilian page's, spelled the Brazilian way), its gender
		// and IPA when it gives them, else the Brazilian page's.
		own := l.entry
		if g, _ := entryGender(own); g == "" {
			own.Tags = append(slices.Clone(own.Tags), t.entry.Tags...)
		}
		if len(portugalIPA(own.Sounds, &ipaStats{})) == 0 {
			own.Sounds = t.entry.Sounds
		}
		own.Senses = t.entry.Senses
		l.entry = own
		if !form {
			t.variety, t.spelling = varietyBR, l.word
		}
	}
	for _, l := range lx.lemmas {
		if l.altKind == "" {
			continue
		}
		// The link stays when its headword is not in the extract (pharmacia, farmácia): it names the spelling.
		target := l.altTarget
		if len(lx.byWord[target]) == 0 {
			lx.st.altUnresolved++
		} else {
			lx.st.altResolved++
		}
		switch l.altKind {
		case altBR:
			l.variety = varietyBR
		case altPre1990:
			l.variety = varietyPre1990
		}
		l.spelling, l.altKind = target, ""
	}
	// A spelling of a spelling names the headword (acção → ação, when ação is itself listed as another spelling).
	for _, l := range lx.lemmas {
		for i := 0; i < 3 && l.spelling != ""; i++ {
			next := ""
			for _, t := range lx.byWord[l.spelling] {
				if t.pos == l.pos && t.spelling != "" && t.spelling != l.word {
					next = t.spelling
				}
			}
			if next == "" {
				break
			}
			l.spelling = next
		}
	}
}

// spellingPair reports whether a European and a Brazilian written form are two spellings of one word: the same once
// accents are folded (bidé, bidê), or one with a c or p the other lacks before c, ç or t (contacto, contato;
// perspetiva, perspectiva).
func spellingPair(pt, br string) bool {
	return foldAccents(pt) == foldAccents(br) || formerInPortugal(pt, br) || formerInPortugal(br, pt)
}

var accentFolder = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o",
	"õ", "o", "ú", "u", "ü", "u")

func foldAccents(s string) string { return accentFolder.Replace(strings.ToLower(s)) }

// unlabelBrazil is the senses of a word filed under its Brazilian spelling, given to its European spelling: their
// Brazil label named the spelling, not the word (fato "(Brazil) fact" is facto "fact").
func unlabelBrazil(ss []sense) []sense {
	out := make([]sense, len(ss))
	for i, s := range ss {
		if s.variety == varietyBR {
			s.gloss, s.variety = unlabel(s.gloss), ""
		}
		out[i] = s
	}
	return out
}

var leadLabel = regexp.MustCompile(`^\(([^()]*)\) `)

// unlabel drops Brazil from a gloss's leading label: "(Brazil) fact" is "fact", "(Brazil, informal) x" is
// "(informal) x", "(Brasilien) wirtschaftlich" is "wirtschaftlich".
func unlabel(g string) string {
	m := leadLabel.FindStringSubmatchIndex(g)
	if m == nil {
		return g
	}
	var keep []string
	for _, part := range strings.Split(g[m[2]:m[3]], ",") {
		part = strings.TrimSpace(part)
		if lp := strings.ToLower(part); part != "" && !strings.Contains(lp, "brazil") && !strings.Contains(lp, "brasil") {
			keep = append(keep, part)
		}
	}
	if len(keep) == 0 {
		return g[m[1]:]
	}
	return "(" + strings.Join(keep, ", ") + ") " + g[m[1]:]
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
	pos := posName(e.Pos)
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
		for _, s := range e.Sounds {
			ipa := bareIPA(s.IPA)
			if c := slices.IndexFunc(cands, func(l *lemma) bool {
				return slices.ContainsFunc(l.ipa, func(x string) bool { return bareIPA(x) == ipa })
			}); ipa != "" && c >= 0 {
				target = cands[c]
				lx.st.deByIPA++
				break
			}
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

// spellingGloss is the one meaning a spelling entry gets in each language: what spelling it is, and of which word
// (the wording of the teacher review, REVIEW.md).
func spellingGloss(l *lemma, lang string) string {
	x := l.spelling
	switch {
	case l.variety == varietyBR && formerInPortugal(l.word, x):
		if lang == "de" {
			return "brasilianische Schreibweise von " + x + "; in Portugal die alte Schreibweise (vor der Rechtschreibreform von 1990)"
		}
		return "Brazilian spelling of " + x + "; in Portugal, the former spelling (before the 1990 spelling reform)"
	case l.variety == varietyBR:
		if lang == "de" {
			return "brasilianische Schreibweise von " + x
		}
		return "Brazilian spelling of " + x
	case l.variety == varietyPre1990 && l.obsolete:
		if lang == "de" {
			return "veraltete Schreibweise von " + x
		}
		return "obsolete spelling of " + x
	case l.variety == varietyPre1990:
		if lang == "de" {
			return "alte Schreibweise von " + x + " (vor der Rechtschreibreform von 1990)"
		}
		return "former spelling of " + x + " (before the 1990 spelling reform)"
	}
	if lang == "de" {
		return "Nebenform von " + x
	}
	return "alternative form of " + x
}

// formerInPortugal reports whether a Brazilian spelling is also Portugal's spelling from before 1990: the pt-PT
// headword with one c or p put back after a vowel and before c, ç or t (recepção for receção, aspecto for aspeto).
// A Brazilian spelling that drops a consonant Portugal keeps (contato, fato) is not.
func formerInPortugal(br, head string) bool {
	b, h := []rune(strings.ToLower(br)), []rune(strings.ToLower(head))
	if len(b) != len(h)+1 {
		return false
	}
	for i := 1; i < len(b)-1; i++ {
		if (b[i] == 'c' || b[i] == 'p') && strings.ContainsRune("aeiouáéíóúâêôãõ", b[i-1]) && strings.ContainsRune("cçt", b[i+1]) &&
			string(b[:i])+string(b[i+1:]) == string(h) {
			return true
		}
	}
	return false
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
