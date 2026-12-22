package main

import (
	"regexp"
	"slices"
	"strings"
)

// Other spellings and variant forms (Portuguese plan §4, rulings 8.5, P2.3, P2.4, P2.11): which English Wiktionary
// pages are another spelling of a word, which are variant forms (words of their own), and how the spelling pages are
// resolved into entries.

// Kinds of alternative-spelling pages (English Wiktionary's {{alt form}}, {{pt-pre-reform}} and the like).
const (
	altPre1990 = "pre1990"
	altBR      = "BR"
	altPT      = "PT"
	altPTForm  = "PT form" // a European form of a word filed under its Brazilian form: another word (planear, planejar)
	altOther   = "alt"
)

var (
	pre1990Re = regexp.MustCompile(`(?i)pre-reform|pre-1990|pre-AO|superseded|former standard|obsolete spelling|archaic spelling|dated spelling|before the (1990|orthographic)|prescribed spelling`)
	brSpellRe = regexp.MustCompile(`(?i)brazil`)
	ptSpellRe = regexp.MustCompile(`(?i)european portuguese|portugal`)
	spellOfRe = regexp.MustCompile(`(?i)\b(spelling|form) of\b`)
	// ptFormRe: a page that calls itself Portugal's form of a word, not its spelling ("European Portuguese standard
	// form of planejar", "Portugal form of salto triplo"): a word of its own (REVIEW.md: planear/planejar).
	ptFormRe = regexp.MustCompile(`(?i)\b(european portuguese|portugal)( standard)? form of\b`)
	// pointerRe: a sense whose only text points at another spelling, with no alt_of or form_of link (económico:
	// "European Portuguese standard spelling of econômico"; acção: "pre-reform spelling (used until 1943 in Brazil and
	// 1990 in Portugal) of ação; …"; the first real build, #736; "prescribed spelling of táxi under the Orthographic
	// Agreement of 1931, …", D14). The target ends at ":", ";", ",", " (", "“", " under " or " /" ("pênis /pénis").
	pointerRe = regexp.MustCompile(`^(?:(?:European|Brazilian) Portuguese (?:standard )?(?:spelling|form)|pre-reform spelling \([^()]*\)|prescribed spelling) of (.+)$`)
	// usedUntilRe: a pre-reform gloss's dates, Portugal's when it names both countries.
	usedUntilRe = regexp.MustCompile(`\(used until (\d{4})(?: in Brazil and (\d{4}) in Portugal)?\)`)
	// variantGlossRe: a sense that names what kind of variant it is, when its tags do not (the gloss without labels).
	variantGlossRe = regexp.MustCompile(`(?i)^(abbreviation|acronym|initialism|clipping|ellipsis|contraction|(apocopic|syncopic|apheretic|aphetic) form|eye dialect spelling|pronunciation spelling|(deliberate )?misspelling|misconstruction|nonstandard (form|spelling)|informal spelling|short for)\b`)
	// ageFormRe: a gloss that calls a word an archaic, dated or obsolete form of another (pera: "archaic form of
	// pedra"), not a spelling of it (round 1 on the real build, D2).
	ageFormRe = regexp.MustCompile(`(?i)^(archaic|dated|obsolete|early modern) form of\b`)
	// brazilFormerRe: a Brazilian pre-reform spelling ("(Brazilian Portuguese spelling) pre-reform spelling (used until
	// 1990) of traqueia"), which Portugal did not use (D7).
	brazilFormerRe = regexp.MustCompile(`^\([^()]*Brazilian Portuguese spelling[^()]*\) pre-reform spelling\b`)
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
		if ageForm(s) {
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

// ageForm reports whether a sense is an archaic, dated or obsolete form of a word, a word of its own (round 1 on the
// real build, D2: pera "archaic form of pedra", auga "(Northern Portugal) archaic form of água", "dated form",
// "obsolete form", an "alternative form" labelled archaic, dated or obsolete): only an archaic or obsolete spelling
// ("archaic spelling of Meca", "obsolete spelling of nós") or a pre-reform one is a spelling.
func ageForm(s kSense) bool {
	if len(s.Glosses) == 0 {
		return false
	}
	g := strings.ToLower(strings.TrimSpace(s.Glosses[len(s.Glosses)-1]))
	old := slices.Contains(s.Tags, "obsolete") || slices.Contains(s.Tags, "archaic")
	if !old && !slices.Contains(s.Tags, "dated") && !ageFormRe.MatchString(g) {
		return false
	}
	if strings.Contains(g, "pre-reform") || strings.Contains(g, "prescribed spelling") {
		return false
	}
	return !(old && strings.Contains(g, "spelling of"))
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
	for _, end := range []string{" (", " under ", " /"} {
		if i := strings.Index(target, end); i >= 0 {
			target = target[:i]
		}
	}
	target = strings.TrimRight(strings.TrimSpace(target), ".")
	if target == "" || len(target) > maxWordBytes {
		return kLink{}, false
	}
	return kLink{Word: target}, true
}

// isObsolete reports whether a spelling page's gloss makes it obsolete in Portugal, not a spelling Portugal used
// until 1990 (round 1 on the real build, D2): only a line that names 1990 for Portugal is "former" (a pre-reform
// gloss's date for Portugal: "used until 1943 in Brazil and 1990 in Portugal"; "used until 1990"); an earlier date
// (1911, 1920, 1945, 1971, 1973, the 1931 agreement), no date, or an archaic or obsolete spelling is obsolete.
func isObsolete(gloss string) bool {
	if m := usedUntilRe.FindStringSubmatch(gloss); m != nil {
		year := m[1]
		if m[2] != "" {
			year = m[2]
		}
		return year != "1990"
	}
	return !strings.Contains(gloss, "1990")
}

// isFormPage reports whether every sense of an entry is an inflected form of another word (pães: plural of pão);
// form pages make no entry (the form index, P3, reads them).
func isFormPage(e kEntry) bool {
	if len(e.Senses) == 0 {
		return false
	}
	for _, s := range e.Senses {
		// An archaic, dated or obsolete "form of" is a word of its own (D2: oabaçu, "rare form of babaçu", obsolete).
		if len(s.FormOf) == 0 || isSpellingSense(s) || ageForm(s) && pointsElsewhere(s) {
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
		// "(Portugal) alternative form of X" names X's Brazilian spelling only for such a pair (aspeto, aspecto); another
		// pair is two words (round 1 on the real build, D1): when every sense of X is Brazilian the European word takes
		// a copy of them (brócolos, brócolis), else it keeps Wiktionary's line and X its meanings (terrar, aterrar).
		if l.altKind == altPT && ptAlternativeForm(l.entry) && !spellingPair(l.word, t.word) {
			if sensesVariety(t.en) != varietyBR {
				lx.st.ptFormsOwn++
				l.altKind = ""
				l.en = lx.englishSenses(l.entry, false)
				continue
			}
			form = true
		}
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
		switch g, _ := entryGender(own); g {
		case "":
			own.Tags = append(slices.Clone(own.Tags), t.entry.Tags...)
		default:
			// The gender its page gives, also on its sense, which the Brazilian page's senses replace (duche m, ducha f).
			own.Tags = append(slices.Clone(own.Tags), genderNames(g)...)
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

// ptAlternativeForm reports whether a European page's link is an alt_of "form of" (Wiktionary's "(Portugal)
// alternative form of X"), not a page that calls itself a spelling ("European Portuguese standard spelling of X").
func ptAlternativeForm(e kEntry) bool {
	s := e.Senses[0]
	return len(s.AltOf) > 0 && strings.Contains(strings.ToLower(glossOf(s)), "form of")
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
// Brazil label named the spelling, not the word (fato "(Brazil) fact" is facto "fact"). A region's label names the
// meaning, and stays with its variety (bidé "(South Brazil) nightstand").
func unlabelBrazil(ss []sense) []sense {
	out := make([]sense, len(ss))
	for i, s := range ss {
		if s.variety == varietyBR {
			s.gloss = unlabel(s.gloss)
			if !regionLabelled(s.gloss, varietyBR) {
				s.variety = ""
			}
		}
		out[i] = s
	}
	return out
}

// regionLabelled reports whether a gloss's leading label names a region of the variety's country.
func regionLabelled(g, variety string) bool {
	m := leadLabel.FindStringSubmatch(g)
	return m != nil && slices.ContainsFunc(strings.Split(m[1], ","), func(p string) bool { return labelCountry(p) == variety })
}

var leadLabel = regexp.MustCompile(`^\(([^()]*)\) `)

// unlabel drops Brazil from a gloss's leading label: "(Brazil) fact" is "fact", "(Brazil, informal) x" is
// "(informal) x", "(Brasilien) wirtschaftlich" is "wirtschaftlich"; a region of Brazil stays ("(South Brazil) x").
func unlabel(g string) string {
	m := leadLabel.FindStringSubmatchIndex(g)
	if m == nil {
		return g
	}
	var keep []string
	for _, part := range strings.Split(g[m[2]:m[3]], ",") {
		part = strings.TrimSpace(part)
		if part != "" && !plainBrazil(part) {
			keep = append(keep, part)
		}
	}
	if len(keep) == 0 {
		return g[m[1]:]
	}
	return "(" + strings.Join(keep, ", ") + ") " + g[m[1]:]
}

// plainBrazil reports whether a label part names Brazil itself, not a region of it ("Brazil", "chiefly Brazil",
// "Brasilien").
func plainBrazil(part string) bool {
	p := strings.ToLower(strings.TrimSpace(part))
	for q := labelQualifierRe.ReplaceAllString(p, ""); q != p; q = labelQualifierRe.ReplaceAllString(p, "") {
		p = q
	}
	return slices.Contains([]string{"brazil", "brazilian", "brazilian portuguese", "brasilien", "brasilianisch"}, p)
}

// spellingGloss is the one meaning a spelling entry gets in each language: what spelling it is, and of which word
// (the wording of the teacher review, REVIEW.md).
func spellingGloss(l *lemma, lang string) string {
	x := l.spelling
	switch {
	case l.variety == varietyPre1990 && l.brazilFormer:
		if lang == "de" {
			return "alte brasilianische Schreibweise von " + x + " (vor der Rechtschreibreform von 1990)"
		}
		return "former Brazilian spelling of " + x + " (before the 1990 spelling reform)"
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

// dropFormSpellings leaves out an obsolete spelling, or an entry whose every sense is an obsolete form of a word,
// whose written form is a form of another word of the same part of speech in pt-forms (nos, a form of nós; chegarão,
// of chegar; araçás, the plural of araçá): the form index links it to its word (round 1 on the real build, D3). A
// former spelling stays (dêem, pára), and so does a form of the entry's own word (estropear).
func (lx *lexicon) dropFormSpellings() {
	forms := map[string]bool{}
	for _, row := range strings.Split(string(formsFile(dictionary(lx), lx.formPages, &formsStats{})), "\n") {
		if f := strings.Split(row, "\t"); len(f) == 4 && f[0] != f[1] {
			forms[f[0]+"\t"+f[2]] = true
		}
	}
	kept := lx.lemmas[:0]
	for _, l := range lx.lemmas {
		obsolete := l.spelling != "" && l.variety == varietyPre1990 && l.obsolete || l.spelling == "" && l.obsoleteForm
		if obsolete && !l.varietyFixed && forms[l.word+"\t"+l.pos] {
			lx.st.formSpellings = append(lx.st.formSpellings, l.word+"|"+l.pos)
			lx.byWord[l.word] = slices.DeleteFunc(lx.byWord[l.word], func(x *lemma) bool { return x == l })
			continue
		}
		kept = append(kept, l)
	}
	lx.lemmas = kept
	slices.Sort(lx.st.formSpellings)
}
