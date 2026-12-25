package main

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

// The entry attr variety (English plan §2, owner 2026-12-24: British English is taught): an American spelling, or a
// word of North America only (the United States, Canada). No value: British, or common to both.
const varietyUS = "US"

// Limits: a meaning line's key, the senses of a line, a gloss (the importers').
const (
	maxKeyRunes   = 100
	maxSenses     = 32
	maxGlossRunes = 300
)

// lemma is one English entry of en-words: a headword with one part of speech (the pages of one word and part of
// speech are merged), its IPA, its forms and its meanings.
type lemma struct {
	word, pos, key string
	ipa, ipaUS     string
	variety        string // US or ""
	spelling       string // the British headword this US spelling stands for (color: colour)
	senses         []enSense
	translations   []kTranslation
	forms          []formRow
	de             [][]string // German Wiktionary's meanings (dewiktionary)
	fromBritish    bool       // a British spelling page that took its senses from the US headword (colour)
	joined         bool       // an entry of its own that a US spelling page joined (tire: "a tier", and the tyre line)
	pages          int        // how many pages of the same word and part of speech were merged into it
}

// enSense is one English definition: its text and tags.
type enSense struct {
	gloss string
	tags  []string
	page  int // which of the lemma's merged pages it comes from (0: the first; gray's SI unit is another word)
}

// altPage is a page that is only another spelling of a headword: "Commonwealth standard spelling of color" (a British
// spelling, which becomes the taught headword) or "US standard spelling of favourite" (an American one).
type altPage struct {
	word, pos string
	spelling
	forms      []formRow
	ipa, ipaUS string
	extra      []enSense
	kept       bool // the page would be an entry by the keep rule
}

// wordStats counts the words.
type wordStats struct {
	formPages, altPages, lemmas, merged int
	britishSpellings, usSpellings       int
	spellingKept, spellingJoined        int
	ipaShared                           int // entries that took the IPA of another part of speech of their word
	plainAlts                           int // frequent pages that only point to a headword (okay: OK) // spelling pages of a word that has an entry of its own: left as it is, joined
	britishMissed, usMissed             []string
	usOnly                              int
	marginalForms                       int // inflections whose own meanings were all labelled, left out (girls)
	ipaRP, ipaUSOnly, ipaNone           int
	keysTooLong                         int
	dropped                             int // entries with no sense left after the dated ones were dropped
	deMatched, deUnmatched              int
}

// lexicon is the entries of en-words in order, with an index by word and part of speech.
type lexicon struct {
	lemmas []*lemma
	byKey  map[string]*lemma // word|pos
	alts   []altPage
	pages  []formPage // form pages (went: go), resolved into rows of the lemmas they name
	st     wordStats
	// names are the lower-case spellings of first names, kept or not: en-frequency gives their count to a word
	// spelled so only when it has a few German and Croatian lines (john, harry, but tom, will).
	names map[string]bool
}

func newLexicon() *lexicon { return &lexicon{byKey: map[string]*lemma{}, names: map[string]bool{}} }

func wpKey(word, pos string) string { return word + "|" + pos }

// datedTags are the sense tags of meanings a learner never needs: they are left out unless the entry has nothing else.
var datedTags = []string{"obsolete", "archaic", "dated", "rare", "dialectal", "nonstandard"}

func dated(tags []string) bool {
	return slices.ContainsFunc(tags, func(t string) bool { return slices.Contains(datedTags, t) })
}

// usTags and ukTags are the region tags of English Wiktionary's senses and pronunciations that name North America
// and the British Isles.
var (
	usTags = []string{"US", "General-American", "American", "North-America", "Canada", "Canadian", "Southern-US", "Northern-US", "New-York", "California"}
	ukTags = []string{"UK", "British", "Received-Pronunciation", "Commonwealth", "England", "Southern-England", "Northern-England", "Scotland", "Ireland", "Wales",
		"Estuary-English", "Standard-Southern-British"}
)

// offStandard are the tags of a pronunciation or spelling that is no standard British or American English: a dialect,
// a regional accent, a non-standard or slang form.
var offStandard = []string{"dialectal", "nonstandard", "slang", "Northumbria", "Geordie", "Cockney", "Scotland", "Scottish",
	"Northern-England", "Northern-Ireland", "Ireland", "Irish", "Wales", "Welsh", "Australia", "New-Zealand", "South-Africa",
	"India", "Canada", "Southern-US", "New-York", "Yorkshire", "Lancashire", "Estuary-English", "West-Country",
	"Multicultural-London-English", "Scouse", "Northern", "Appalachia", "African-American-Vernacular"}

// dialectTags are the tags of a spelling of a dialect or of a form no standard English writes; the other countries
// (Canada, Ireland...) are no such tag for a spelling: Commonwealth spellings name them.
var dialectTags = []string{"dialectal", "nonstandard", "slang", "Northumbria", "Geordie", "Cockney", "Scotland", "Scottish",
	"Northern-England", "Yorkshire", "Lancashire", "West-Country", "Scouse", "Northern"}

func hasAny(tags, want []string) bool {
	return slices.ContainsFunc(tags, func(t string) bool { return slices.Contains(want, t) })
}

// spellingRe reads a spelling sense's gloss: "Commonwealth and Ireland standard spelling of color", "British spelling
// of analyze", "Australia, UK, Canada, Ireland, New Zealand, and South Africa standard spelling of center", "US
// standard spelling of favourite", "Commonwealth spelling of mold (“loose soil”)". Group 1 is the regions, group 2
// the headword, group 3 or 4 the sense the spelling is limited to ("US and Canada spelling of tyre: The rubber
// covering on a wheel").
var spellingRe = regexp.MustCompile(`^(?:[Cc]hiefly |[Mm]ainly |[Ee]specially )?([A-Z][A-Za-z., -]*?)(?: English)?(?: standard)? (?:spelling|form) of ([^(“:]+?)(?: \(“([^”]*)”\)|: (.+?))?\.?$`)

// britishNames and usNames are the region names of a spelling gloss that make it British or American.
var (
	britishNames = []string{"Commonwealth", "British", "UK", "Britain", "England", "Oxford", "Non-Oxford"}
	usNames      = []string{"US", "American", "America"}
)

// spelling is what a spelling sense says: the headword it spells, whether the page is the British (or the American)
// spelling, the one sense it is limited to ("loose soil" of mold; "" for all), and shared when the headword is a
// British spelling too ("Non-Oxford British spelling of realize": realize is Oxford's British spelling; "Alternative
// spelling of curb" tagged UK: both are used).
type spelling struct {
	target, sense   string
	british, shared bool
	alt             bool // Wiktionary's "Alternative form of", which may sound otherwise: the page keeps its own IPA
	plain           bool // a page that only points to its headword, no region named (okay: OK)
}

// spellingSense reads one sense as a British or American spelling of a headword: "Commonwealth standard spelling of
// color", or Wiktionary's "Alternative spelling of center" when the sense is tagged UK (or US) alone. ok is false
// for any other sense.
func spellingSense(s kSense) (sp spelling, ok bool) {
	g := ""
	if len(s.Glosses) > 0 {
		g = packkit.CleanText(s.Glosses[len(s.Glosses)-1])
	}
	m := spellingRe.FindStringSubmatch(g)
	var b, u bool
	var words []string
	if m != nil {
		words = strings.FieldsFunc(m[1], func(r rune) bool { return r == ' ' || r == ',' })
		named := func(names []string) bool {
			return slices.ContainsFunc(words, func(w string) bool { return slices.Contains(names, w) })
		}
		b, u = named(britishNames), named(usNames)
	}
	if b != u {
		sp = spelling{target: strings.TrimSpace(m[2]), sense: strings.TrimSpace(m[3] + m[4]), british: b, shared: slices.Contains(words, "Non-Oxford")}
	} else if len(s.AltOf) > 0 && slices.Contains(s.Tags, "alt-of") && (strings.HasPrefix(g, "Alternative spelling of ") || strings.HasPrefix(g, "Alternative form of ")) {
		b, u := hasAny(s.Tags, []string{"UK", "British", "Commonwealth"}), hasAny(s.Tags, []string{"US"})
		// A dialect, old or slang form (strang for strong, licenced) is no British spelling; a region of Britain
		// beside a British tag is (whisky: Scotland, UK).
		if b == u || dated(s.Tags) || hasAny(s.Tags, []string{"dialectal", "nonstandard", "slang"}) || !b && hasAny(s.Tags, dialectTags) {
			return spelling{}, false
		}
		sp.alt = strings.HasPrefix(g, "Alternative form of ")
		if m != nil {
			sp.sense = strings.TrimSpace(m[3] + m[4])
		}
		// "Alternative spelling" says both spellings are used there (kerb, curb): the headword keeps its meanings.
		sp.british, sp.shared = b, true
	} else {
		return spelling{}, false
	}
	if len(s.AltOf) > 0 && s.AltOf[0].Word != "" {
		sp.target = packkit.CleanText(s.AltOf[0].Word)
	}
	// "draft in some of its senses" (draught): no one headword, so the page is an entry of its own.
	if strings.Contains(sp.target, " in ") || strings.Contains(sp.target, " (") {
		return spelling{}, false
	}
	return sp, sp.target != ""
}

// spellingTarget reads a page whose first sense says it is a British or American spelling of a headword (colour:
// "Commonwealth and Ireland standard spelling of color"); ok is false when it is not one. extra are the page's senses
// that are no spelling of that headword (grey's South African slang sense), kept beside the headword's meanings.
func spellingTarget(e kEntry) (sp spelling, extra []enSense, ok bool) {
	if len(e.Senses) == 0 {
		return spelling{}, nil, false
	}
	sp, ok = spellingSense(e.Senses[0])
	if !ok {
		return spelling{}, nil, false
	}
	for _, s := range e.Senses[1:] {
		if o, ok := spellingSense(s); ok && o.target == sp.target && o.british == sp.british {
			continue
		}
		if len(s.FormOf) > 0 || len(s.AltOf) > 0 || hasAny(s.Tags, []string{"alt-of", "form-of", "misspelling"}) {
			continue
		}
		if g := glossOf(s); g != "" {
			extra = append(extra, enSense{gloss: g, tags: s.Tags})
		}
	}
	return sp, extra, true
}

// plainAlt reads a page whose every sense points to a headword by alt_of with no region (okay: "Alternative
// spelling of OK"; TV: "Abbreviation of television", then rarer initialisms): its first sense's headword, a single
// word. A first sense that is a misspelling, dated, dialect, regional or slang makes none (is: Geordie "us").
func plainAlt(e kEntry) (string, bool) {
	if len(e.Senses) == 0 || !formOnly(e) {
		return "", false
	}
	s := e.Senses[0]
	if len(s.AltOf) != 1 || slices.Contains(s.Tags, "misspelling") || dated(s.Tags) ||
		hasAny(s.Tags, offStandard) {
		return "", false
	}
	target := packkit.CleanText(s.AltOf[0].Word)
	if strings.Contains(target, " ") {
		return "", false
	}
	return target, target != ""
}

// formOnly reports whether every sense of a page is a form of or another spelling of a headword (went, colour's
// "alternative spelling"): such a page is no entry of its own.
func formOnly(e kEntry) bool {
	if len(e.Senses) == 0 {
		return true
	}
	for _, s := range e.Senses {
		if len(s.FormOf) == 0 && len(s.AltOf) == 0 && !slices.Contains(s.Tags, "form-of") && !slices.Contains(s.Tags, "alt-of") {
			return false
		}
	}
	return true
}

// pickIPA is a page's British IPA (Received Pronunciation, UK, British; a phonemic /…/ before a phonetic […]) and its
// American IPA (General American, US); a pronunciation with no region counts as British when the page has no British
// one, so a word whose single transcription names no accent still has one.
func pickIPA(sounds []kSound) (rp, us string) {
	sounds = noteTags(sounds)
	// tier says how well a pronunciation fits the accent taught (higher is better, 0 is never): British English is
	// Received Pronunciation, then a UK one, then an untagged one; American English is General American, then a US
	// one. A line tagged with regional accents only (Scotland, Australia...) and the Standard Southern British lines,
	// which use their own vowel letters (/sawˈθɪjst/), are never picked.
	tier := func(s kSound, british bool) int {
		rp := slices.Contains(s.Tags, "Received-Pronunciation")
		if s.IPA == "" || slices.Contains(s.Tags, "obsolete") || !rp && slices.Contains(s.Tags, "Standard") && slices.Contains(s.Tags, "Southern") ||
			!wholeIPA(s.IPA) {
			return 0
		}
		main := []string{"US", "American", "North-America"}
		if british {
			main = []string{"UK", "British", "England", "Southern-England", "Commonwealth"}
		}
		switch {
		case british && slices.Contains(s.Tags, "Received-Pronunciation"), !british && slices.Contains(s.Tags, "General-American"):
			return 4
		case hasAny(s.Tags, main) && !hasAny(s.Tags, dialectTags):
			return 3 // UK beside Canada, Australia... (is, fix, two): the countries share it
		case hasAny(s.Tags, offStandard):
			return 0
		case british && plain(s.Tags) && !looksAmerican(s.IPA), !british && plain(s.Tags) && looksAmerican(s.IPA):
			return 2
		}
		return 0 // a regional accent alone
	}
	// A phonemic line (/sɜːf/) beats a phonetic one ([θɾ̪̊ɪɫ]) whatever its tags: learners read the phonemic one.
	best := func(british bool) string {
		b, bs := "", 0
		for _, s := range sounds {
			v := tier(s, british)
			if v > 0 && strings.HasPrefix(s.IPA, "/") {
				v += 10
			}
			if v > 0 && slices.Contains(s.Tags, "weak") {
				v = max(1, v-5) // a weak form (in /ən/, would /wəd/) only when the word has no other
			}
			if v > bs {
				b, bs = s.IPA, v
			}
		}
		// "/pleɪ̯/ [pɫ̥eɪ̯ ~ pʰɫeɪ̯]": one line with both transcriptions keeps the phonemic one.
		if strings.HasPrefix(b, "/") {
			if i := strings.Index(b[1:], "/"); i >= 0 {
				b = b[:i+2]
			}
		}
		return b
	}
	rp, us = best(true), best(false)
	// The American line is shown beside the British one, so only a phonemic one compares.
	if us == rp || rp != "" && !strings.HasPrefix(us, "/") {
		us = ""
	}
	return rp, us
}

// addExtra keeps the meanings of a spelling page that makes no entry of its own (its headword missing, or the
// word already an entry): beside the entry's, else as an entry when the keep rule takes the page.
func (lx *lexicon) addExtra(a altPage) {
	if len(a.extra) == 0 {
		return
	}
	if l, ok := lx.byKey[wpKey(a.word, a.pos)]; ok {
		l.senses = append(l.senses, a.extra...)
		return
	}
	if !a.kept {
		return
	}
	l := &lemma{word: a.word, pos: a.pos, ipa: a.ipa, ipaUS: a.ipaUS, forms: a.forms, senses: a.extra}
	lx.byKey[wpKey(a.word, a.pos)] = l
	lx.lemmas = append(lx.lemmas, l)
}

// plain reports whether a pronunciation names no accent (a weak form names none either).
func plain(tags []string) bool {
	return !slices.ContainsFunc(tags, func(t string) bool { return t != "weak" })
}

// noteTags adds the accents and forms a pronunciation's note names to its tags: Wiktionary writes "Received
// Pronunciation, General American, strong form" or "weak form" there for many function words. A form is "weak" (also
// "unstressed"); Early Modern English counts as obsolete; another capitalised name becomes a tag ("New Zealand":
// New-Zealand), so the line is no longer untagged.
func noteTags(sounds []kSound) []kSound {
	out := make([]kSound, len(sounds))
	for i, s := range sounds {
		out[i] = s
		if s.Note == "" {
			continue
		}
		tags := slices.Clone(s.Tags)
		for _, n := range strings.Split(s.Note, ",") {
			switch n = strings.TrimSpace(n); {
			case n == "":
			case strings.Contains(n, "weak") || strings.Contains(n, "unstressed"):
				tags = append(tags, "weak")
			case strings.Contains(n, "strong") || strings.Contains(n, "stressed"):
			case n == "Early Modern" || strings.HasPrefix(n, "Middle"):
				tags = append(tags, "obsolete")
			case n == "Standard Southern British":
				tags = append(tags, "Standard", "Southern")
			case n != "" && unicode.IsUpper([]rune(n)[0]):
				// An accent or a place (General American, New Zealand, Local Dublin); a lower-case note names a sound
				// change (wine–whine merger, t-flapping, happy-tensing) and is no accent.
				tags = append(tags, strings.ReplaceAll(n, " ", "-"))
			}
		}
		out[i].Tags = tags
	}
	return out
}

// rhoticRe finds an r after a vowel that no vowel follows (four /foɹ/, treasure /ˈtɹɛʒəɹ/): Received Pronunciation
// has none, so an untagged line with one is American.
var rhoticRe = regexp.MustCompile(`[aeiouɑɒɔəɛɪʊʌæɜː]ɹ($|[^aeiouɑɒɔəɛɪʊʌæɜjw(])`)

// looksAmerican reports whether an untagged transcription is General American: ɚ, ɝ, oʊ (both /boʊθ/) or a
// rhotic r.
func looksAmerican(ipa string) bool {
	t := strings.NewReplacer(".", "", "ˈ", "", "ˌ", "", "/", "", "[", "", "]", "").Replace(ipa)
	return strings.ContainsAny(t, "ɚɝ") || strings.Contains(t, "oʊ") || rhoticRe.MatchString(t)
}

// wholeIPA reports whether a transcription is a whole word in IPA: not a fragment (/ˈd͡ʒʊ-/, /ə-/) nor a dictionary
// respelling (/di-ˈbär-mənt/), whose letters with diacritics IPA does not use.
func wholeIPA(ipa string) bool {
	t := strings.Trim(ipa, "/[]")
	return !strings.Contains(t, "-") && !strings.ContainsAny(t, "ôēīāōūᵊ")
}

// add reads one English Wiktionary page: a form page, a spelling page or (when keep says so) an entry.
func (lx *lexicon) add(e kEntry, keep func(word string, e kEntry) bool) {
	if e.Pos == "name" && givenName(e) {
		lx.names[strings.ToLower(e.Word)] = true
	}
	pos := packkit.PosName(e.Pos)
	if sp, extra, ok := spellingTarget(e); ok {
		rp, us := pickIPA(e.Sounds)
		lx.alts = append(lx.alts, altPage{word: e.Word, pos: pos, spelling: sp, forms: tableForms(e), ipa: rp, ipaUS: us, extra: extra, kept: keep(e.Word, e)})
		lx.st.altPages++
		return
	}
	// okay ("Alternative spelling of OK"), TV ("Abbreviation of television"): a frequent page that only points to one
	// headword is an entry with its headword's meanings, the headword left as it is.
	if t, ok := plainAlt(e); ok && keep(e.Word, e) {
		rp, us := pickIPA(e.Sounds)
		lx.alts = append(lx.alts, altPage{word: e.Word, pos: pos, spelling: spelling{target: t, british: true, shared: true, plain: true},
			forms: tableForms(e), ipa: rp, ipaUS: us, kept: true})
		lx.st.plainAlts++
		return
	}
	if formOnly(e) {
		if p, ok := readFormPage(e, pos); ok {
			lx.pages = append(lx.pages, p)
			lx.st.formPages++
		}
		return
	}
	// A page with meanings and form senses (better: "comparative of good" and "to improve") is both.
	if p, ok := readFormPage(e, pos); ok {
		lx.pages = append(lx.pages, p)
	}
	if !keep(e.Word, e) {
		return
	}
	var senses []enSense
	for _, s := range e.Senses {
		// The page's form senses ("plural of key" on keys) went into the form index above.
		if len(s.AltOf) > 0 || len(s.FormOf) > 0 || hasAny(s.Tags, []string{"alt-of", "form-of", "misspelling"}) {
			continue
		}
		if g := glossOf(s); g != "" {
			senses = append(senses, enSense{gloss: g, tags: s.Tags})
		}
	}
	if len(senses) == 0 {
		return
	}
	trs := slices.DeleteFunc(senseOrder(e), func(t kTranslation) bool { return !wantedCode(t.Code) })
	rp, us := pickIPA(e.Sounds)
	k := wpKey(e.Word, pos)
	if l, ok := lx.byKey[k]; ok {
		for i := range senses {
			senses[i].page = l.pages
		}
		for i := range trs {
			trs[i].Page = l.pages
		}
		l.pages++
		l.senses = append(l.senses, senses...)
		l.translations = append(l.translations, trs...)
		l.forms = append(l.forms, tableForms(e)...)
		if l.ipa == "" {
			l.ipa = rp
		}
		if l.ipaUS == "" {
			l.ipaUS = us
		}
		lx.st.merged++
		return
	}
	l := &lemma{word: e.Word, pos: pos, ipa: rp, ipaUS: us, senses: senses, translations: trs, forms: tableForms(e), pages: 1}
	lx.byKey[k] = l
	lx.lemmas = append(lx.lemmas, l)
}

// wantedCode: the translation lines read: German, Croatian and Serbo-Croatian (whose Latin lines are read as
// Croatian, meanings.go).
func wantedCode(code string) bool { return code == "de" || code == "hr" || code == "sh" }

// finish resolves the spelling pages, drops dated senses, marks American words and spellings and gives the keys.
func (lx *lexicon) finish() {
	// A US headword's own meanings, before a British spelling takes them (two British spellings of one headword,
	// anaesthetise and anaesthetize, both take them).
	owned := map[*lemma]meanings{}
	ownOf := func(l *lemma) meanings {
		if o, ok := owned[l]; ok {
			return o
		}
		return meanings{l.senses, l.translations}
	}
	// The headwords a British spelling spells: their pages tag every sense US because the spelling is American
	// (curb, license, polarize), which is no sign of a word used only in North America.
	spelled := map[string]bool{}
	for _, a := range lx.alts {
		if a.british {
			spelled[a.target] = true
		}
	}
	for _, a := range lx.alts {
		target := lx.byKey[wpKey(a.target, a.pos)]
		if a.british && target != nil && target.fromBritish {
			target = nil // a British spelling of a British spelling
		}
		if a.british {
			// colour: "Commonwealth standard spelling of color". The British spelling is taught: it takes the US
			// headword's meanings and translations, and the US headword becomes its American spelling.
			if target == nil {
				if !a.plain && !slices.Contains(lx.st.britishMissed, a.word) {
					lx.st.britishMissed = append(lx.st.britishMissed, a.word)
				}
				lx.addExtra(a)
				continue
			}
			if _, ok := lx.byKey[wpKey(a.word, a.pos)]; ok {
				lx.st.spellingKept++
				lx.addExtra(a)
				continue
			}
			o := ownOf(target)
			// The spelling is of the headword's first page: another word of the same spelling and part of speech
			// (gray, the SI unit) keeps its own meanings on the US headword.
			senses, trs, rest := o.firstPage()
			if a.sense != "" {
				senses, trs = senseOf(o, a.sense)
			}
			ipa, ipaUS := a.ipa, a.ipaUS
			if !a.alt && !a.plain && ipa == "" && ipaUS == "" { // TV sounds unlike television
				ipa, ipaUS = target.ipa, target.ipaUS // colour sounds like color
			}
			l := &lemma{word: a.word, pos: a.pos, ipa: ipa, ipaUS: ipaUS,
				senses: append(britishSenses(senses), a.extra...), translations: slices.Clone(trs), forms: a.forms, fromBritish: true}
			lx.byKey[wpKey(a.word, a.pos)] = l
			lx.lemmas = append(lx.lemmas, l)
			if !a.plain {
				lx.st.britishSpellings++
			}
			// A spelling of one sense (storey, the floor of a building, for story) or a British spelling too (realize, Oxford's)
			// leaves the headword as it is; otherwise its meanings are now the British entry's.
			if a.sense != "" || a.shared {
				continue
			}
			owned[target] = o
			line := enSense{gloss: "US spelling of " + a.word + "."}
			target.spelling = a.word
			target.senses, target.translations = append([]enSense{line}, rest.senses...), rest.translations
			if len(rest.senses) > 0 {
				target.joined = true // gray: the grey line, then the unit
			} else {
				target.variety = varietyUS
			}
			continue
		}
		// favorite: "US standard spelling of favourite": an entry of its own, marked American and linked.
		if target == nil {
			if !slices.Contains(lx.st.usMissed, a.word) {
				lx.st.usMissed = append(lx.st.usMissed, a.word)
			}
			lx.addExtra(a)
			continue
		}
		line := enSense{gloss: "US spelling of " + a.target + "."}
		if l, ok := lx.byKey[wpKey(a.word, a.pos)]; ok {
			// tire: the page of another etymology ("a tier") is the entry; the spelling line goes first.
			switch {
			case a.sense != "":
				// luster: "Alternative form of lustrum: a five-year period" is one sense beside the entry's own.
				l.senses = append(append(l.senses, enSense{gloss: "US spelling of " + a.target + " (" + a.sense + ")."}), a.extra...)
			case l.spelling == "":
				l.senses = append(append([]enSense{line}, l.senses...), a.extra...)
				l.spelling, l.joined = a.target, true
				lx.st.spellingJoined++
			}
			continue
		}
		l := &lemma{word: a.word, pos: a.pos, ipa: cmp.Or(a.ipa, target.ipa), ipaUS: cmp.Or(a.ipaUS, target.ipaUS),
			variety: varietyUS, spelling: a.target, forms: a.forms, senses: append([]enSense{line}, a.extra...)}
		lx.byKey[wpKey(a.word, a.pos)] = l
		lx.lemmas = append(lx.lemmas, l)
		lx.st.usSpellings++
	}
	kept := lx.lemmas[:0]
	for _, l := range lx.lemmas {
		if l.spelling == "" || l.joined {
			live := slices.DeleteFunc(slices.Clone(l.senses), func(s enSense) bool { return dated(s.tags) })
			if len(live) == 0 {
				// Only dated meanings (went, the noun "a path"): no entry.
				delete(lx.byKey, wpKey(l.word, l.pos))
				lx.st.dropped++
				continue
			}
			l.senses = live
			if l.variety == "" && !l.fromBritish && !spelled[l.word] && usOnly(l.senses) {
				l.variety = varietyUS
				lx.st.usOnly++
			}
		}
		kept = append(kept, l)
	}
	lx.lemmas = kept
	// A spelling of a US spelling leads on to the British headword (color-blind, color blind: colour blind).
	for _, l := range lx.lemmas {
		for range 4 {
			n := lx.byKey[wpKey(l.spelling, l.pos)]
			if l.spelling == "" || n == nil || n.spelling == "" || n.joined || n.spelling == l.word {
				break
			}
			if len(l.senses) > 0 && l.senses[0].gloss == "US spelling of "+l.spelling+"." {
				l.senses[0].gloss = "US spelling of " + n.spelling + "."
			}
			l.spelling = n.spelling
		}
	}
	// A US spelling whose British headword had only dated meanings (abastardize) has nothing to lead to.
	kept = lx.lemmas[:0]
	for _, l := range lx.lemmas {
		if l.spelling != "" && lx.byKey[wpKey(l.spelling, l.pos)] == nil {
			if l.joined {
				l.spelling, l.joined = "", false // tire's "a tier" stays
				l.senses = l.senses[1:]
			} else {
				delete(lx.byKey, wpKey(l.word, l.pos))
				lx.st.dropped++
				continue
			}
		}
		kept = append(kept, l)
	}
	lx.lemmas = kept
	// A word's entries come main part of speech first, by its senses and German and Croatian translation lines (go,
	// time: the verb, the noun, not the adjective or interjection): entry ids follow this order, and a lookup or a
	// starter deck row without a part of speech takes the first. firstPos names the main one of a few frequent words
	// where the count misleads (well: the adverb, not the water well).
	slices.SortStableFunc(lx.lemmas, func(a, b *lemma) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.word), strings.ToLower(b.word)), cmp.Compare(a.word, b.word),
			cmp.Compare(firstPosRank(b), firstPosRank(a)), cmp.Compare(lemmaWeight(b), lemmaWeight(a)), cmp.Compare(a.pos, b.pos))
	})
	// Wiktionary often gives the sounds on one part of speech only (fight the verb, not the noun): the others of the
	// same word take them.
	sounds := map[string][2]string{}
	for _, l := range lx.lemmas {
		if _, ok := sounds[l.word]; !ok && (l.ipa != "" || l.ipaUS != "") {
			sounds[l.word] = [2]string{l.ipa, l.ipaUS}
		}
	}
	for _, l := range lx.lemmas {
		if s, ok := sounds[l.word]; ok && l.ipa == "" && l.ipaUS == "" {
			l.ipa, l.ipaUS = s[0], s[1]
			lx.st.ipaShared++
		}
	}
	out := lx.lemmas[:0]
	for _, l := range lx.lemmas {
		l.key = wpKey(l.word, l.pos)
		if utf8.RuneCountInString(l.key) > maxKeyRunes {
			lx.st.keysTooLong++
			delete(lx.byKey, l.key)
			continue
		}
		switch {
		case l.ipa != "":
			lx.st.ipaRP++
		case l.ipaUS != "":
			lx.st.ipaUSOnly++
		default:
			lx.st.ipaNone++
		}
		out = append(out, l)
	}
	lx.lemmas = out
	lx.resolvePages()
	lx.st.lemmas = len(lx.lemmas)
}

// britishSenses are a US headword's senses for its British spelling: the labels that only say where the US spelling
// is used ("(Canada, US) The point in the interior of a circle...") are dropped from the text and the tags.
func britishSenses(ss []enSense) []enSense {
	spellingOnly := []string{"US", "Canada", "North America", "North American", "American", "alternative", "chiefly US",
		"American spelling", "Canadian spelling", "chiefly American spelling", "US spelling", "US and Canada"}
	out := make([]enSense, 0, len(ss))
	for _, s := range ss {
		s.tags = slices.DeleteFunc(slices.Clone(s.tags), func(t string) bool { return slices.Contains(usTags, t) || t == "alternative" })
		if rest, ok := strings.CutPrefix(s.gloss, "("); ok {
			if label, text, ok := strings.Cut(rest, ") "); ok {
				var keep []string
				for _, l := range strings.Split(strings.ReplaceAll(label, " and ", ","), ",") {
					if l = strings.TrimSpace(l); l != "" && !slices.Contains(spellingOnly, l) {
						keep = append(keep, l)
					}
				}
				switch {
				case len(keep) == 0:
					s.gloss = text
				default:
					s.gloss = "(" + strings.Join(keep, ", ") + ") " + text
				}
			}
		}
		out = append(out, s)
	}
	return out
}

// meanings are a headword's senses and translation lines.
type meanings struct {
	senses       []enSense
	translations []kTranslation
}

// firstPage splits a headword's meanings into those of its first page and the rest (the pages of other words of the
// same spelling and part of speech).
func (m meanings) firstPage() (senses []enSense, trs []kTranslation, rest meanings) {
	for _, s := range m.senses {
		if s.page == 0 {
			senses = append(senses, s)
		} else {
			rest.senses = append(rest.senses, s)
		}
	}
	for _, t := range m.translations {
		if t.Page == 0 {
			trs = append(trs, t)
		} else {
			rest.translations = append(rest.translations, t)
		}
	}
	return senses, trs, rest
}

// senseOf is the part of a headword's meanings that a spelling of one sense spells: the senses and translation
// tables whose text has the sense's words (mold's "loose soil"), else the sense's words as its one meaning.
func senseOf(o meanings, sense string) ([]enSense, []kTranslation) {
	has := func(text string) bool { return strings.Contains(strings.ToLower(text), strings.ToLower(sense)) }
	var ss []enSense
	for _, s := range o.senses {
		if has(s.gloss) {
			ss = append(ss, s)
		}
	}
	if len(ss) == 0 {
		ss = []enSense{{gloss: sense}}
	}
	var ts []kTranslation
	for _, t := range o.translations {
		if has(t.Sense) {
			ts = append(ts, t)
		}
	}
	return ss, ts
}

// usOnly: every sense is labelled for North America and none for Britain (sidewalk, apartment's "flat" sense alone is
// not enough: the word has others).
func usOnly(ss []enSense) bool {
	for _, s := range ss {
		if !hasAny(s.tags, usTags) || hasAny(s.tags, ukTags) {
			return false
		}
	}
	return len(ss) > 0
}

// dictLine is one line of en-words' dictionary.json.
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

// dictionary makes en-words' lines, one per entry, in order: the British IPA as the reading, the American one (when
// it differs) in the attr ipaUS, the variety and the British spelling of an American one.
func dictionary(lx *lexicon) []dictLine {
	out := make([]dictLine, 0, len(lx.lemmas))
	for _, l := range lx.lemmas {
		d := dictLine{Written: l.word, Key: l.key, Kind: "word", POS: []string{l.pos}}
		if l.ipa != "" {
			d.Readings = []dictReading{{Type: readingIPA, Value: l.ipa}}
		}
		attrs := map[string]string{}
		if l.ipaUS != "" {
			attrs["ipaUS"] = l.ipaUS
		}
		if l.variety != "" {
			attrs["variety"] = l.variety
		}
		if l.spelling != "" {
			attrs["spelling"] = l.spelling
		}
		if len(attrs) > 0 {
			d.Attrs = attrs
		}
		out = append(out, d)
	}
	return out
}

// lemmaWeight is how much an entry has to say: its English senses and German and Croatian translation lines.
func lemmaWeight(l *lemma) int { return len(l.senses) + len(l.translations) }

// firstPos is the main part of speech of frequent words whose senses and lines point elsewhere.
var firstPos = map[string]string{
	"well": "adverb", "up": "adverb", "down": "adverb", "off": "adverb", "back": "adverb", "out": "adverb",
	"one": "numeral", "kind": "noun", "help": "verb", "love": "verb", "this": "determiner", "what": "pronoun",
	"over": "preposition", "after": "preposition", "before": "preposition", "since": "conjunction", "as": "conjunction",
	"no": "determiner", "all": "determiner", "much": "determiner", "more": "determiner", "some": "determiner",
	"need": "verb", "must": "verb", "might": "verb", "talk": "verb", "stop": "verb", "show": "verb", "stay": "verb",
	"watch": "verb", "really": "adverb", "even": "adverb", "still": "adverb", "first": "adjective", "name": "noun",
	"phone": "noun", "mine": "pronoun", "inside": "preposition", "yeah": "interjection", "okay": "interjection",
	"uh": "interjection", "nobody": "pronoun",
	"two": "numeral", "three": "numeral", "four": "numeral", "five": "numeral", "six": "numeral", "seven": "numeral",
	"eight": "numeral", "nine": "numeral", "ten": "numeral", "hundred": "numeral", "thousand": "numeral",
	"million": "numeral",
}

// firstPosRank puts firstPos's part of speech first.
func firstPosRank(l *lemma) int {
	if firstPos[l.word] == l.pos {
		return 1
	}
	return 0
}
