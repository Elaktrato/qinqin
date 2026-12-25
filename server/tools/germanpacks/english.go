package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"qinqin/internal/lemma"
	"qinqin/tools/internal/packkit"
)

// The english command: enwiktionary-de-en, German words with English
// meanings, from kaikki.org's extract of English Wiktionary's German
// entries (wiktextract JSONL, plain or .gz). One line per meaning, each
// as Wiktionary writes it with its qualifiers in front ("(colloquial)
// awesome", "(vulgar) to fuck"), so the app's rude-meaning labels read
// them (manifest rudeLabels). Nouns get the article line ("das Haus, die
// Häuser") and every word its first IPA, as in dewiktionary-hr. A form
// the rule table does not lead back to its word (ging, Häuser) gets a line
// of its own with Wiktionary's form-of meaning and the word's first
// meaning ("first/third-person singular preterite of gehen – to go").

const (
	idEnglish     = "enwiktionary-de-en"
	enWiktURL     = "https://en.wiktionary.org"
	enKaikkiURL   = "https://kaikki.org/dictionary/German/"
	maxEnSenses   = 12
	maxEnFormLine = 300
)

func englishManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idEnglish, Name: "Wiktionary German–English", Version: version, Type: "dictionary",
		Language: "de", GlossLanguage: "en", RudeLabels: true, License: "CC BY-SA 4.0", Format: "json",
		Attribution: "English Wiktionary contributors (" + enWiktURL + "), extracted by wiktextract via kaikki.org (" + enKaikkiURL + ")",
		Notice: "The English meanings of German words from [English Wiktionary](" + enWiktURL + "), with the article and plural of nouns " +
			"and the IPA pronunciation, from the [kaikki.org](" + enKaikkiURL + ") extract of " + version + ", shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). " +
			"Irregular forms (ging, Häuser) have short entries that point to the dictionary form, from Wiktionary's form-of pages. " +
			"Verbs carry Wiktionary's conjugation table (present, simple past, perfect, Konjunktiv II, imperative). " +
			"The selection was made automatically and may contain errors.",
	}
}

// enEntry is one line of the extract: a word in one part of speech.
type enEntry struct {
	Word     string    `json:"word"`
	LangCode string    `json:"lang_code"`
	Pos      string    `json:"pos"`
	Senses   []enSense `json:"senses"`
	Sounds   []struct {
		IPA string `json:"ipa"`
	} `json:"sounds"`
	HeadTemplates []struct {
		Name string            `json:"name"`
		Args map[string]string `json:"args"`
	} `json:"head_templates"`
	Forms []struct {
		Form string   `json:"form"`
		Tags []string `json:"tags"`
	} `json:"forms"`
}

type enSense struct {
	Glosses    []string `json:"glosses"`
	RawGlosses []string `json:"raw_glosses"`
	Tags       []string `json:"tags"`
	FormOf     []struct {
		Word string `json:"word"`
	} `json:"form_of"`
	AltOf []struct {
		Word string `json:"word"`
	} `json:"alt_of"`
}

// enWord is a German headword with its English meanings, all its parts
// of speech merged (enOrder).
type enWord struct {
	word, ipa, plural string
	conjugation       string // its first verb entry's conjugation table (enConjugation), "" when none
	genders           []string
	glosses           []string
	articles          []string // each meaning's noun entry article line ("" none), beside glosses
	forms             []bool   // each meaning is an inflected form of another word (Bilder: plural of Bild), beside glosses
}

// enForm is a form-of meaning of the extract.
type enForm struct {
	form, lemma, gloss string
	weight             int // the lemma's: article first, then the word with more meanings
}

// enRaw is what the extract says of a word before ordering: its entries
// (one per part of speech), with each sense's meaning and what it is a
// form of.
type enRaw struct {
	word, ipa, plural string
	conjugation       string // its first verb entry's conjugation table (enConjugation)
	genders           []string
	entries           [][]enRawSense
}

type enRawSense struct {
	gloss, formOf string
	derivedOf     string // a noun derived from this word (Lehrer "agent noun of lehren", Freundin "female equivalent of Freund"): a meaning of its own
	altOf         string // the word this sense is another spelling or form of
	article       bool   // of an article entry: der, ein and their forms come first
	nonstandard   bool   // tagged nonstandard, a misspelling, obsolete...
	noun          string // the article line of its noun entry (das Gehalt, die Gehälter), "" for none
	participle    bool   // a participle or gerund: after the word's own meanings (bekannt "known", then of bekennen)
	pron          bool   // of a pronoun entry: "dative of ich: me, to me" needs no meaning of ich after it
	minor         bool   // obsolete, archaic, dialectal, dated, rare or historical: listed last
	unusable      bool   // a form-of meaning learners do not need (an obsolete or nonstandard spelling)
}

// enSkipPos are the parts of speech left out: names, and entries that are
// no word of their own.
var enSkipPos = []string{"name", "character", "symbol", "punct", "affix", "prefix", "suffix", "infix", "interfix", "circumfix", "romanization"}

// enDerivedPrefixes start the gloss of a noun derived from another word: a word of its own with its own article,
// not an inflected form. Gerunds (das Zahlen beside the plural Zahlen) and adjectival nouns (der Angestellte, whose
// plural depends on the article) stay form-of meanings.
var enDerivedPrefixes = []string{"agent noun of ", "verbal noun of ", "female equivalent of ", "male equivalent of ", "feminine of ", "nominalized feminine of ", "diminutive of ", "augmentative of "}

// enDerived tells whether a noun's form-of meaning is a derived word (Lehrer "agent noun of lehren").
func enDerived(tags []string, gloss string) bool {
	return !slices.Contains(tags, "adjectival") && enDerivedGloss(gloss)
}

// enInflectionRe matches the gloss of an inflected form (Bilder "nominative/accusative/genitive plural of Bild").
var enInflectionRe = regexp.MustCompile(`\b(nominative|genitive|dative|accusative|singular|plural)\b|^inflection of `)

// derivedMeaning is what a derived word's gloss says it means ("agent noun of laufen: runner" is runner), "" when it
// says only what it comes from; any other gloss as it is.
func derivedMeaning(g string) string {
	if !enDerivedGloss(g) {
		return g
	}
	if i := strings.IndexAny(g, ":;"); i >= 0 {
		return strings.TrimSpace(g[i+1:])
	}
	return ""
}

// enDerivedGloss tells whether a gloss, its qualifiers aside, names a derived word ("(rare) agent noun of schauen").
func enDerivedGloss(gloss string) bool {
	gloss = stripQualifiers(gloss)
	for _, p := range enDerivedPrefixes {
		if strings.HasPrefix(gloss, p) {
			return true
		}
	}
	return false
}

// enArticleWeight puts article entries first: einen is "a, an" before
// it is a form of the pronoun einer, den is a form of the article der.
const enArticleWeight = 1000

// enOwnBonus weighs an entry of the word's own against the meanings of a
// word it is a form of: verdammt is "damned" before it is a participle of
// verdammen, lass is the imperative of lassen before "weary".
const enOwnBonus = 2

var (
	enArticles     = map[string]string{"masculine": "der", "feminine": "die", "neuter": "das"}
	enMinorTags    = []string{"obsolete", "archaic", "dialectal", "dated", "rare", "historical", "uncommon"}
	enUnusableTags = []string{"obsolete", "archaic", "nonstandard", "misspelling", "misconstruction", "dialectal", "pronunciation-spelling"}
)

// enGloss is a sense's meaning as Wiktionary writes it, its qualifiers in
// front: the last raw gloss (the most specific of a nested sense), else
// the last gloss. A meaning that is only its qualifiers ("(auxiliary, with
// an infinitive)") is none.
func enGloss(s enSense) string {
	if slices.Contains(s.Tags, "no-gloss") {
		return ""
	}
	for _, gs := range [][]string{s.RawGlosses, s.Glosses} {
		if n := len(gs); n > 0 {
			g := strings.TrimSuffix(cleanText(gs[n-1]), ":")
			if g == "" || len(g) > maxGlossBytes || (strings.HasPrefix(g, "(") && strings.HasSuffix(g, ")") && !strings.Contains(g, ") ")) {
				continue
			}
			return g
		}
	}
	return ""
}

// englishFirst is the reviewed list of words whose first meaning in the
// extract's order is not the one a learner needs first (ja "yes", not the
// modal particle): word, a tab, a piece of the meaning to put first and,
// after another tab, the reviewers' reason (REVIEW-meanings.md).
//
//go:embed english-first.tsv
var englishFirst string

func readFirsts(src string) (map[string]string, error) {
	firsts := map[string]string{}
	for i, line := range strings.Split(src, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		word, sub, ok := strings.Cut(line, "\t")
		sub, _, _ = strings.Cut(sub, "\t") // the reason after it
		if !ok || word == "" || sub == "" || firsts[word] != "" {
			return nil, fmt.Errorf("english-first.tsv line %d: want a new word, a tab and a meaning", i+1)
		}
		firsts[word] = sub
	}
	return firsts, nil
}

// enPlural is a noun entry's nominative plural, "" for none.
func enPlural(e enEntry) string {
	for _, f := range e.Forms {
		if slices.Equal(f.Tags, []string{"plural"}) || slices.Equal(f.Tags, []string{"nominative", "plural"}) {
			if p := cleanText(f.Form); p != "" && p != "-" {
				return p
			}
		}
	}
	return ""
}

// enHeadGenders is the genders of a noun entry's de-noun head template in
// its order ("n:m[now only Austrian]" is das, then der), a gender with a
// qualifier left out when one without is there (das Gehalt); nil when the
// entry has no such template.
func enHeadGenders(e enEntry) []string {
	for _, h := range e.HeadTemplates {
		if h.Name != "de-noun" {
			continue
		}
		first, _, _ := strings.Cut(h.Args["1"], ",")
		var plain, all []string
		for _, tok := range strings.Split(first, ":") {
			g, q, _ := strings.Cut(tok, "[")
			a, ok := map[string]string{"m": "der", "f": "die", "n": "das", "p": "die"}[strings.TrimSpace(g)]
			if !ok || slices.Contains(all, a) {
				continue
			}
			all = append(all, a)
			if q == "" {
				plain = append(plain, a)
			}
		}
		if len(plain) > 0 {
			return plain
		}
		return all
	}
	return nil
}

// stripQualifiers drops the qualifiers in front of a meaning: "(personal)
// he" is "he" after "accusative of er –".
func stripQualifiers(g string) string {
	for strings.HasPrefix(g, "(") {
		i := strings.Index(g, ") ")
		if i < 0 {
			break
		}
		g = g[i+2:]
	}
	return g
}

func hasAny(tags, of []string) bool {
	return slices.ContainsFunc(tags, func(t string) bool { return slices.Contains(of, t) })
}

type enStats struct {
	lines, entries, words, senses, formLines, bad, tables int
}

// readEnglish reads the extract: every German word with its entries, in
// first-seen order.
func readEnglish(r io.Reader) (map[string]*enRaw, []string, enStats, error) {
	raws := map[string]*enRaw{}
	var order []string
	var st enStats
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc.Scan() {
		st.lines++
		var e enEntry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			st.bad++
			continue
		}
		e.Word = cleanText(e.Word)
		if e.LangCode != "de" || e.Word == "" || len(e.Word) > maxWordBytes || slices.Contains(enSkipPos, e.Pos) {
			continue
		}
		st.entries++
		var senses []enRawSense
		var genders []string
		pluralOnly := false
		for _, s := range e.Senses {
			g := enGloss(s)
			if g == "" {
				continue
			}
			rs := enRawSense{
				gloss:       g,
				minor:       hasAny(s.Tags, enMinorTags) || hasAny(s.Tags, enUnusableTags),
				article:     e.Pos == "article",
				pron:        e.Pos == "pron",
				nonstandard: hasAny(s.Tags, enUnusableTags),
				participle:  slices.Contains(s.Tags, "participle") || slices.Contains(s.Tags, "gerund"),
			}
			if len(s.AltOf) > 0 {
				rs.altOf = cleanText(s.AltOf[0].Word)
			} else if strings.Contains(g, "spelling of ") || strings.Contains(g, "alternative form of ") {
				rs.altOf = "?"
			}
			// A form of "the third person singular or plural" (sich) is a
			// meaning of its own.
			// A noun's "agent noun of lehren" or "female equivalent of
			// Freund" is a word of its own (der Lehrer, die Freundin), not an
			// inflected form: no case or number tag.
			if len(s.FormOf) > 0 && !strings.Contains(s.FormOf[0].Word, " ") && e.Pos == "noun" && enDerived(s.Tags, g) {
				rs.derivedOf = cleanText(s.FormOf[0].Word)
			} else if len(s.FormOf) > 0 && !strings.Contains(s.FormOf[0].Word, " ") {
				rs.formOf = cleanText(s.FormOf[0].Word)
				rs.unusable = hasAny(s.Tags, enUnusableTags) || rs.formOf == e.Word
			}
			senses = append(senses, rs)
			if e.Pos == "noun" && rs.formOf == "" {
				for _, t := range s.Tags {
					if a, ok := enArticles[t]; ok && !slices.Contains(genders, a) {
						genders = append(genders, a)
					}
				}
				pluralOnly = pluralOnly || slices.Contains(s.Tags, "plural-only")
			}
		}
		if len(senses) == 0 {
			continue
		}
		var nounGenders []string
		if e.Pos == "noun" {
			g := enHeadGenders(e)
			if len(g) == 0 {
				g = genders
			}
			if len(g) == 0 && pluralOnly {
				g = []string{"die"} // die Leute
			}
			nounGenders = g
			if a := articleLine(g, e.Word, enPlural(e)); a != "" {
				for i := range senses {
					if senses[i].formOf == "" {
						senses[i].noun = a
					}
				}
			}
		}
		w := raws[e.Word]
		if w == nil {
			w = &enRaw{word: e.Word}
			raws[e.Word] = w
			order = append(order, e.Word)
		}
		w.entries = append(w.entries, senses)
		if w.ipa == "" {
			for _, s := range e.Sounds {
				if s.IPA != "" {
					w.ipa = cleanText(s.IPA)
					break
				}
			}
		}
		if e.Pos == "verb" && w.conjugation == "" {
			w.conjugation = enConjugation(e)
		}
		if e.Pos == "noun" && len(w.genders) == 0 && len(nounGenders) > 0 {
			w.genders, w.plural = nounGenders, enPlural(e)
		}
	}
	return raws, order, st, sc.Err()
}

// enConjugation is the conjugation table of a verb entry
// (docs/contracts/inflection/tables.json), from the rows of English
// Wiktionary's conjugation table the extract gives as forms, in the cells
// German Wiktionary's are filed in (tables.go): English Wiktionary writes
// the Präteritum "preterite", the Konjunktiv II "subjunctive subjunctive-ii",
// the participle "participle past" and the perfect a "multiword-construction".
// "" when the entry has no table, so German with English meanings has the
// tables of the conjugation drill without the Croatian dictionary.
func enConjugation(e enEntry) string {
	var in inflection
	for _, f := range e.Forms {
		form := cleanText(f.Form)
		if form == "" || slices.Contains(f.Tags, "alternative") {
			continue
		}
		in.addForm("verb", form, "", enTableTags(f.Tags))
	}
	return in.conjugationTable()
}

// enTableTags are the tags of an English Wiktionary conjugation row in
// German Wiktionary's words (tables.go's finiteTags and addForm).
func enTableTags(tags []string) []string {
	has := func(t string) bool { return slices.Contains(tags, t) }
	if has("participle") && has("past") && len(tags) == 2 {
		return []string{"participle-2"}
	}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		switch {
		case t == "preterite":
			out = append(out, "past")
		case t == "multiword-construction" && has("perfect"):
		case t == "subjunctive" && has("subjunctive-ii"):
		default:
			out = append(out, t)
		}
	}
	return out
}

// enOrder turns the extract's words into headwords and form lines. A word
// with a meaning of its own is a headword; its form-of meanings are
// meanings too ("ihn: accusative of er; him"). Its entries are listed by
// weight (its own meanings, plus for a form-of meaning the meanings of
// the word it is a form of), so the common word comes first (wollen "to
// want" before the adjective "woollen", weiß of wissen beside "white"),
// and obsolete, archaic, dialectal, dated, rare and historical meanings
// last. A word with only form-of meanings gets form lines (englishLines).
func enOrder(raws map[string]*enRaw, order []string, firsts map[string]string) (map[string]*enWord, []enForm, error) {
	own := map[string]int{}
	for _, k := range order {
		for _, e := range raws[k].entries {
			for _, s := range e {
				if s.formOf == "" {
					own[k]++
				}
			}
		}
	}
	// meaning is what a form-of meaning adds of its word: the first
	// everyday meaning of the word's largest entry.
	meaning := map[string]string{}
	// ofPlural is, for a word whose noun entries differ, the first meaning
	// of the noun entry a plural ends ("Gehalt|Gehälter": salary, the
	// content's plural being Gehalte).
	ofPlural := map[string]string{}
	for _, k := range order {
		best := -1
		nouns := map[string]string{} // plural: first meaning of its entry
		lines := map[string]string{} // article line: its plural
		for _, e := range raws[k].entries {
			for _, s := range e {
				if _, pl, ok := strings.Cut(s.noun, ", die "); ok && s.formOf == "" && !s.minor && s.altOf == "" && lines[s.noun] == "" {
					lines[s.noun] = pl
					if _, seen := nouns[pl]; seen {
						nouns[pl] = "" // der Ex and die Ex, both die Exen: the word's meaning
					} else {
						nouns[pl] = stripQualifiers(s.gloss)
					}
				}
			}
			n, first := 0, ""
			if e[0].article {
				n = enArticleWeight
			}
			for _, s := range e {
				if s.formOf == "" {
					n++
					if first == "" && !s.minor && s.altOf == "" {
						first = derivedMeaning(stripQualifiers(s.gloss))
						// "nominative masculine singular definite article, the"
						if _, the, ok := strings.Cut(first, "article, "); ok {
							first = the
						}
					}
				}
			}
			if first != "" && n > best {
				best, meaning[k] = n, first
			}
		}
		if len(lines) > 1 {
			for pl, m := range nouns {
				if m != "" {
					ofPlural[k+"|"+pl] = m
				}
			}
		}
	}
	// A reviewed first meaning (english-first.tsv) is the word's meaning.
	for k, sub := range firsts {
		if r := raws[k]; r != nil {
			for _, e := range r.entries {
				for _, s := range e {
					if s.formOf == "" && strings.Contains(s.gloss, sub) && !strings.Contains(meaning[k], sub) {
						meaning[k] = stripQualifiers(s.gloss)
					}
				}
			}
		}
	}
	// usable: a form-of meaning is shown when its word has an everyday
	// meaning that does not lead back to the form (Leute is the plural of
	// Leut, an "alternative form of Leute").
	usable := func(k string, s enRawSense) bool {
		if s.unusable || meaning[s.formOf] == "" {
			return false
		}
		for _, e := range raws[s.formOf].entries {
			for _, l := range e {
				if l.altOf == k && !l.minor && !l.nonstandard {
					return false
				}
			}
		}
		return true
	}
	withMeaning := func(form string, s enRawSense) string {
		g := s.gloss
		if !strings.Contains(g, s.formOf) {
			g += " of " + s.formOf // Wiktionary's gloss sometimes leaves the word to its link
		}
		// "dative of ich: me, to me" carries its meaning already; so does
		// a pronoun's form.
		m := meaning[s.formOf]
		if pm := ofPlural[s.formOf+"|"+form]; pm != "" {
			m = pm
		}
		if !s.pron && !strings.Contains(g, ": ") && !strings.Contains(g, m) && len(g)+len(m)+5 <= maxEnFormLine {
			g += " – " + m
		}
		return g
	}
	words := map[string]*enWord{}
	var forms []enForm
	for _, k := range order {
		r := raws[k]
		if own[k] == 0 {
			for _, e := range r.entries {
				for _, s := range e {
					if usable(k, s) {
						w := own[s.formOf]
						if s.article {
							w += enArticleWeight
						}
						forms = append(forms, enForm{k, s.formOf, withMeaning(k, s), w})
					}
				}
			}
			continue
		}
		type weighted struct {
			senses []enRawSense
			weight int
		}
		var es []weighted
		for _, e := range r.entries {
			w, form := 0, 0
			if e[0].article {
				w = enArticleWeight
			}
			for _, s := range e {
				switch {
				case s.formOf == "":
					w++
				case usable(k, s) && !s.participle:
					form = max(form, own[s.formOf])
				}
			}
			if w > 0 {
				w += enOwnBonus
			}
			w += form
			es = append(es, weighted{e, w})
		}
		slices.SortStableFunc(es, func(a, b weighted) int { return b.weight - a.weight })
		wordMeaning := meaning
		type meaning struct {
			gloss, noun string
			form        bool
		}
		var major, minor []meaning
		seenForm := map[string]bool{}
		for _, e := range es {
			for _, s := range e.senses {
				g := s.gloss
				if s.formOf != "" {
					// "accusative masculine singular of ein" once, though
					// the extract has it under article and numeral.
					key := s.formOf + "\x00" + strings.TrimSpace(strings.SplitN(strings.SplitN(g, " of ", 2)[0], ":", 2)[0])
					if !usable(k, s) || seenForm[key] {
						continue
					}
					seenForm[key] = true
					g = withMeaning(k, s)
				}
				if m := wordMeaning[s.derivedOf]; s.derivedOf != "" && m != "" && !strings.Contains(g, ": ") && !strings.Contains(g, m) &&
					len(g)+len(m)+5 <= maxEnFormLine {
					g += " – " + m // "female equivalent of Freund – friend"
				}
				m := meaning{g, s.noun, s.formOf != "" && enInflectionRe.MatchString(s.gloss)}
				if s.minor {
					minor = append(minor, m)
				} else {
					major = append(major, m)
				}
			}
		}
		all := append(major, minor...)
		if sub, ok := firsts[k]; ok {
			i := slices.IndexFunc(all, func(m meaning) bool { return strings.Contains(m.gloss, sub) })
			if i < 0 {
				return nil, nil, fmt.Errorf("english-first.tsv: %s has no meaning with %q", k, sub)
			}
			moved := make([]meaning, 0, len(all))
			moved = append(moved, all[i])
			moved = append(moved, all[:i]...)
			all = append(moved, all[i+1:]...)
		}
		w := &enWord{word: k, ipa: r.ipa, plural: r.plural, genders: r.genders, conjugation: r.conjugation}
		for _, m := range all {
			if len(w.glosses) < maxEnSenses && !slices.Contains(w.glosses, m.gloss) {
				w.glosses = append(w.glosses, m.gloss)
				w.articles = append(w.articles, m.noun)
				w.forms = append(w.forms, m.form)
			}
		}
		words[k] = w
	}
	for k := range firsts {
		if words[k] == nil {
			return nil, nil, fmt.Errorf("english-first.tsv: %s is no headword", k)
		}
	}
	return words, forms, nil
}

// englishLines is the pack's dictionary: every headword in the extract's
// order, then the form lines a lookup needs (the form is no headword and
// the rule table does not lead back to its word), one per form and word.
func englishLines(words map[string]*enWord, order []string, forms []enForm, rules *lemma.Table) ([]dictLine, enStats) {
	var lines []dictLine
	var st enStats
	for _, k := range order {
		w := words[k]
		if w == nil {
			continue // only form-of meanings: a form line below
		}
		h := headword{word: w.word, genders: w.genders, plural: w.plural, ipa: w.ipa}
		rs := h.readings()
		var distinct []string
		for _, a := range w.articles {
			if a != "" && !slices.Contains(distinct, a) {
				distinct = append(distinct, a)
			}
		}
		split := len(distinct) > 1
		st.words++
		for i, g := range w.glosses {
			line := dictLine{Written: w.word, Kind: "word", Readings: rs, Glosses: []string{g}}
			if i == 0 && w.conjugation != "" {
				// The table goes on the word's first line, as in dewiktionary-hr (dict.go).
				line.Attrs = map[string]string{attrConjugation: w.conjugation}
				st.tables++
			}
			if split || w.forms[i] && len(distinct) > 0 {
				// Its own noun entry's article: das Gehalt, die Gehälter is
				// the salary, der Gehalt, die Gehalte the content. An
				// inflected form's meaning takes none (Bilder: the plural of
				// Bild is no "der Bilder").
				line.Readings = nil
				if a := w.articles[i]; a != "" {
					line.Readings = append(line.Readings, dictReading{readingArticle, a})
				}
				if w.ipa != "" {
					line.Readings = append(line.Readings, dictReading{readingIPA, w.ipa})
				}
			}
			lines = append(lines, line)
			st.senses++
		}
	}
	// A form gets its lines, one per word it is a form of, unless the
	// rules lead back to every one of those words. Then a lookup finds them
	// without it; else it shows all of them, eine "a, an" before "one".
	var order2 []string
	byForm := map[string][]enForm{}
	for _, f := range forms {
		if words[f.lemma] == nil || words[f.form] != nil {
			continue
		}
		if byForm[f.form] == nil {
			order2 = append(order2, f.form)
		}
		byForm[f.form] = append(byForm[f.form], f)
	}
	for _, form := range order2 {
		fs := byForm[form]
		var cands []lemma.Candidate
		if rules != nil {
			cands = rules.Deinflect(form)
		}
		if !slices.ContainsFunc(fs, func(f enForm) bool {
			return !slices.ContainsFunc(cands, func(c lemma.Candidate) bool { return c.Form == f.lemma })
		}) {
			continue
		}
		slices.SortStableFunc(fs, func(a, b enForm) int { return b.weight - a.weight })
		seen := map[string]bool{}
		for _, f := range fs {
			if seen[f.lemma] {
				continue
			}
			seen[f.lemma] = true
			lines = append(lines, dictLine{Written: form, Kind: "word", Glosses: []string{f.gloss}})
			st.formLines++
		}
	}
	return lines, st
}

// buildEnglish writes enwiktionary-de-en into dir.
func buildEnglish(extract, version, rulesPath, dir string, out io.Writer) error {
	rules, err := loadRules(rulesPath)
	if err != nil {
		return err
	}
	f, err := openMaybeGzip(extract)
	if err != nil {
		return err
	}
	defer f.Close()
	raws, order, rst, err := readEnglish(f)
	if err != nil {
		return err
	}
	firsts, err := readFirsts(englishFirst)
	if err != nil {
		return err
	}
	words, forms, err := enOrder(raws, order, firsts)
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return fmt.Errorf("%s: no German entry with a meaning: is this kaikki.org's extract of English Wiktionary's German entries?", extract)
	}
	lines, st := englishLines(words, order, forms, rules)
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	m := englishManifest(version)
	report := fmt.Sprintf("%d extract lines (%d unreadable), %d German entries, %d words with %d meanings, %d form lines, %d conjugation tables\n",
		rst.lines, rst.bad, rst.entries, st.words, st.senses, st.formLines, st.tables)
	fmt.Fprint(out, report)
	return packkit.WritePack(dir, m, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         []byte(packkit.BySALicence("the dictionary in this directory (dictionary.json), from English Wiktionary (" + enWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md":  []byte(attribution(m, report)),
	})
}
