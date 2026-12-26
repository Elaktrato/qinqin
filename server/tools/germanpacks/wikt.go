package main

import (
	"encoding/json"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"qinqin/tools/internal/packkit"
)

// wEntry is the part of one entry of a kaikki.org extract of the German
// Wiktionary (wiktextract's German edition, src/wiktextract/extractor/de/
// models.py, WordEntry) that the tool reads; other fields are ignored.
type wEntry struct {
	Word         string         `json:"word"`
	LangCode     string         `json:"lang_code"`
	Pos          string         `json:"pos"`
	Tags         []string       `json:"tags"`
	Senses       []wSense       `json:"senses"`
	Translations []wTranslation `json:"translations"`
	Sounds       []struct {
		IPA string `json:"ipa"`
	} `json:"sounds"`
	Forms []wForm `json:"forms"`
}

type wSense struct {
	Glosses    []string `json:"glosses"`
	SenseIndex string   `json:"sense_index"`
	Tags       []string `json:"tags"`
	RawTags    []string `json:"raw_tags"`
	Examples   []struct {
		Text string `json:"text"`
	} `json:"examples"`
	FormOf []struct {
		Word string `json:"word"`
	} `json:"form_of"`
}

type wTranslation struct {
	Word       string   `json:"word"`
	LangCode   string   `json:"lang_code"`
	SenseIndex string   `json:"sense_index"`
	Tags       []string `json:"tags"`
}

type wForm struct {
	Form    string   `json:"form"`
	Tags    []string `json:"tags"`
	Article string   `json:"article"`
}

// eachEntry calls fn for every entry of a JSONL extract (read by packkit.EachLine); a line that does not decode is
// counted and skipped, blank lines are skipped.
func eachEntry(r io.Reader, fn func(wEntry)) (lines, bad int, err error) {
	lines, err = packkit.EachLine(r, func(b []byte, _ int) error {
		var e wEntry
		if json.Unmarshal(b, &e) != nil {
			bad++
			return nil
		}
		fn(e)
		return nil
	})
	return lines, bad, err
}

// skippedPos are the parts of speech that never become entries: letters,
// affixes and redirects.
var skippedPos = []string{"character", "affix", "prefix", "suffix", "infix", "interfix", "soft-redirect", "symbol"}

// lemma is one German headword with everything the packs need, merged over
// its extract entries (one per part of speech).
type headword struct {
	word     string
	pos      []string
	genders  []string // der, die, das in the order first seen
	plural   string   // nominative plural, "" when none or unknown
	ipa      string
	senses   []gSense // the German meanings, in order
	trans    []hrSense
	forms    []formOf          // the forms that may need their own line (irregularForms)
	allForms []string          // every single-word form, for the form index
	weight   int               // senses and translations into any language: how established the word is
	tables   map[string]string // its declension, conjugation or comparison attrs (tables.go)
	entries  int               // the extract entries read into it
	nouns    map[int]nounEntry // its noun entries by entry number: their own gender and plural
}

// nounEntry is the gender and plural of one noun entry of a word. Two
// entries of one word can differ (das Gehalt, die Gehälter: salary; der
// Gehalt, die Gehalte: content), and each meaning keeps its own.
type nounEntry struct {
	genders []string
	plural  string
}

// gSense is one German meaning: its index ("1", "2a"), its gloss and its
// Croatian register note (register.go), "" for none.
type gSense struct {
	index, gloss, note string
	entry              int // the extract entry it comes from (headword.nouns)
}

// hrSense is the target-language translations of one or more senses.
type hrSense struct {
	keys  []string // the sense indexes they belong to ("" when the extract gives none)
	words []string
	entry int // the extract entry they come from (headword.nouns)
}

// formOf is a form of a lemma with the kind the form line names.
type formOf struct {
	form, kind string
}

// Form kinds that get a form line when the rule table cannot reach the lemma.
const (
	kindParticiple  = "participle"
	kindPast        = "past"
	kindPresent     = "present"
	kindSubjunctive = "subjunctive"
	kindPlural      = "plural"
	kindComparative = "comparative"
	kindSuperlative = "superlative"
)

// lexicon is the German lemmas of an extract and the forms that point to
// them.
type lexicon struct {
	fixes  fixSet // croatian-fixes.tsv's lines for dewiktionary-hr (nil: none)
	lemmas map[string]*headword
	order  []string            // lemma words in first-seen order
	formOf map[string][]string // a form (as written) → the lemmas it is a form of
	// cased counts, by the word in lower case, how often the example
	// sentences write it in lower case [0] and with a capital [1] inside a
	// sentence (casing.go).
	cased map[string]*[2]int
	stats extractStats
}

type extractStats struct {
	lines, bad, otherLang, skippedPos, formEntries, translated int
	otherCodes                                                 map[string]int // translations into neighbouring codes (sh, bs, sr) for the report
	formTags                                                   map[string]int // "pos|tags" of the forms read, for the report
}

var genderArticle = map[string]string{"masculine": "der", "feminine": "die", "neuter": "das"}

// readExtract reads a German-edition extract and keeps the German entries.
// lang is the translation language kept (hr).
func readExtract(r io.Reader, lang string) (*lexicon, error) {
	lx := &lexicon{lemmas: map[string]*headword{}, formOf: map[string][]string{}, cased: map[string]*[2]int{}}
	lx.stats.otherCodes = map[string]int{}
	lx.stats.formTags = map[string]int{}
	lines, bad, err := eachEntry(r, func(e wEntry) {
		if e.LangCode != "de" {
			lx.stats.otherLang++
			return
		}
		for _, s := range e.Senses {
			for _, x := range s.Examples {
				lx.countCase(x.Text)
			}
		}
		word := cleanText(e.Word)
		if word == "" || len(word) > maxWordBytes || slices.Contains(skippedPos, e.Pos) {
			lx.stats.skippedPos++
			return
		}
		if isFormEntry(e) {
			lx.stats.formEntries++
			for _, s := range e.Senses {
				for _, f := range s.FormOf {
					if w := cleanText(f.Word); w != "" && w != word {
						lx.addFormOf(word, w)
					}
				}
			}
			return
		}
		lx.add(word, e, lang)
	})
	lx.stats.lines, lx.stats.bad = lines, bad
	if err != nil {
		return nil, err
	}
	for _, l := range lx.lemmas {
		if len(l.trans) > 0 {
			lx.stats.translated++
		}
	}
	return lx, nil
}

// isFormEntry reports whether an entry is the page of an inflected form
// (every sense a form of another word) rather than a lemma.
func isFormEntry(e wEntry) bool {
	if len(e.Senses) == 0 {
		return false
	}
	for _, s := range e.Senses {
		if len(s.FormOf) == 0 {
			return false
		}
	}
	return true
}

func (lx *lexicon) addFormOf(form, lemmaWord string) {
	if !slices.Contains(lx.formOf[form], lemmaWord) {
		lx.formOf[form] = append(lx.formOf[form], lemmaWord)
	}
}

func (lx *lexicon) add(word string, e wEntry, lang string) {
	l := lx.lemmas[word]
	if l == nil {
		l = &headword{word: word}
		lx.lemmas[word] = l
		lx.order = append(lx.order, word)
	}
	if e.Pos != "" && !slices.Contains(l.pos, e.Pos) {
		l.pos = append(l.pos, e.Pos)
	}
	entry := l.entries
	l.entries++
	var noun nounEntry
	if e.Pos == "noun" {
		for _, t := range e.Tags {
			if a, ok := genderArticle[t]; ok {
				if !slices.Contains(l.genders, a) {
					l.genders = append(l.genders, a)
				}
				if !slices.Contains(noun.genders, a) {
					noun.genders = append(noun.genders, a)
				}
			}
		}
	}
	if l.ipa == "" {
		for _, s := range e.Sounds {
			if ipa := cleanText(s.IPA); ipa != "" {
				l.ipa = ipa
				break
			}
		}
	}
	// Sense indexes restart per part of speech: a second entry's indexes
	// are kept apart by prefixing its position.
	prefix := ""
	if len(l.senses) > 0 {
		prefix = strconv.Itoa(len(l.pos)) + ":"
	}
	for _, s := range e.Senses {
		if slices.Contains(s.Tags, "no-gloss") || len(s.Glosses) == 0 {
			continue
		}
		g := cleanText(strings.Join(s.Glosses, " "))
		if g == "" || len(g) > maxGlossBytes {
			continue
		}
		l.senses = append(l.senses, gSense{index: prefix + s.SenseIndex, gloss: g, note: registerNote(s.Tags, s.RawTags), entry: entry})
	}
	l.weight += len(e.Senses) + len(e.Translations)
	for _, t := range translations(e.Translations, lang, prefix, lx.stats.otherCodes) {
		t.entry = entry
		l.trans = append(l.trans, t)
	}
	var in inflection
	for _, f := range e.Forms {
		form := cleanText(f.Form)
		in.addForm(e.Pos, form, cleanText(f.Article), f.Tags)
		if e.Pos == "verb" || e.Pos == "noun" || e.Pos == "adj" {
			lx.stats.formTags[e.Pos+"|"+strings.Join(f.Tags, ",")]++
		}
		if sub := subordinateForm(e.Pos, form, f.Tags); sub != "" {
			// A separable verb's form of a subordinate clause, written as
			// one word (aufstand): the reader joins a verb and its particle
			// into it (separable verbs, lookup/separable.go).
			form = sub
		} else if !singleWord(form) || form == word || slices.Contains(f.Tags, "auxiliary") || slices.Contains(f.Tags, "imperative") ||
			!slices.ContainsFunc(f.Tags, isInflectionTag) {
			continue
		}
		if form == word {
			continue
		}
		if !slices.Contains(l.allForms, form) {
			l.allForms = append(l.allForms, form)
		}
		lx.addFormOf(form, word)
		if k := formKind(e.Pos, f.Tags); k != "" && !slices.ContainsFunc(l.forms, func(x formOf) bool { return x.form == form }) {
			l.forms = append(l.forms, formOf{form, k})
			if k == kindPlural && l.plural == "" && e.Pos == "noun" {
				l.plural = form
			}
		}
		if formKind(e.Pos, f.Tags) == kindPlural && e.Pos == "noun" && noun.plural == "" {
			noun.plural = form
		}
	}
	l.addTables(&in)
	if e.Pos == "noun" && len(noun.genders) == 0 && pluralOnly(e) {
		// die Leute, die Eltern, die Ferien: a plural-only noun has no
		// gender, its table's article is die.
		noun.genders, noun.plural = []string{"die"}, ""
		if !slices.Contains(l.genders, "die") {
			l.genders = append(l.genders, "die")
		}
	}
	if len(noun.genders) > 1 {
		// The order of the entry's table (das Gehalt, then the Austrian der
		// Gehalt), not of its tags.
		var table []string
		for _, f := range e.Forms {
			if a := cleanText(f.Article); slices.Contains(noun.genders, a) && !slices.Contains(table, a) &&
				slices.Contains(f.Tags, "nominative") && slices.Contains(f.Tags, "singular") {
				table = append(table, a)
			}
		}
		if len(table) == len(noun.genders) {
			noun.genders = table
		}
	}
	if len(noun.genders) > 0 {
		if l.nouns == nil {
			l.nouns = map[int]nounEntry{}
		}
		l.nouns[entry] = noun
	}
}

// pluralOnly tells whether a noun entry is plural-only: its table has the word as its nominative plural (die
// Leute) and no nominative singular.
func pluralOnly(e wEntry) bool {
	plural := false
	for _, f := range e.Forms {
		if slices.Contains(f.Tags, "nominative") {
			if slices.Contains(f.Tags, "singular") {
				return false
			}
			plural = plural || slices.Contains(f.Tags, "plural") && cleanText(f.Form) == e.Word && cleanText(f.Article) == "die"
		}
	}
	return plural
}

// subordinateForm is the one-word form of a verb's indicative or
// subjunctive cell of a subordinate clause ("er/sie/es aufsteht",
// "ich aufstand") without its pronoun, "" for any other form. Only a
// separable verb writes it differently from the main clause's ("stand
// auf"); for another verb it is the same word and adds nothing new.
func subordinateForm(pos, form string, tags []string) string {
	if pos != "verb" || !slices.Contains(tags, "subordinate-clause") || slices.Contains(tags, "imperative") ||
		!slices.Contains(tags, "present") && !slices.Contains(tags, "past") {
		return ""
	}
	if i := strings.LastIndexByte(form, ' '); i >= 0 {
		form = form[i+1:]
	}
	if !singleWord(form) {
		return ""
	}
	return form
}

// inflectionTags mark a form of an inflection table; a form without one
// (a language code such as "war" listed on Waray) is not indexed, nor is
// an imperative ("vater" of vatern would hide Vater in a lower-case list).
var inflectionTags = []string{"nominative", "genitive", "dative", "accusative", "singular", "plural", "present", "past",
	"participle", "participle-2", "subjunctive", "subjunctive-i", "subjunctive-ii", "imperative", "comparative",
	"superlative", "positive", "infinitive", "first-person", "second-person", "third-person"}

func isInflectionTag(t string) bool { return slices.Contains(inflectionTags, t) }

// formKind names the forms a learner looks up and the rule table may not
// reach: the participle, past and stem-changed present of verbs, the
// plural of nouns, the comparison of adjectives. "" for another form.
func formKind(pos string, tags []string) string {
	has := func(t ...string) bool {
		for _, x := range t {
			if !slices.Contains(tags, x) {
				return false
			}
		}
		return true
	}
	switch pos {
	case "verb":
		// The overview table tags its cells with the tense and mood only
		// ("present", "past"), not always the person.
		switch {
		case has("participle-2"), has("participle", "perfect"), has("past", "participle"):
			return kindParticiple
		case has("imperative"), has("participle"), has("infinitive"):
			return ""
		case has("subjunctive-ii"):
			return kindSubjunctive
		case has("past"):
			return kindPast
		case has("present"):
			return kindPresent
		}
	case "noun":
		if has("nominative", "plural") {
			return kindPlural
		}
	case "adj":
		if has("comparative") {
			return kindComparative
		}
		if has("superlative") {
			return kindSuperlative
		}
	}
	return ""
}

// translations groups the translations into lang by sense index.
func translations(ts []wTranslation, lang, prefix string, other map[string]int) []hrSense {
	var out []hrSense
	for _, t := range ts {
		if t.LangCode != lang {
			if t.LangCode == "sh" || t.LangCode == "bs" || t.LangCode == "sr" {
				other[t.LangCode]++
			}
			continue
		}
		w := cleanTranslation(t.Word)
		if w == "" || len(w) > maxGlossBytes {
			continue
		}
		var keys []string
		for _, k := range senseKeys(t.SenseIndex) {
			keys = append(keys, prefix+k)
		}
		if len(keys) == 0 {
			keys = []string{prefix}
		}
		i := slices.IndexFunc(out, func(h hrSense) bool { return slices.Equal(h.keys, keys) })
		if i < 0 {
			out = append(out, hrSense{keys: keys})
			i = len(out) - 1
		}
		if !slices.Contains(out[i].words, w) {
			out[i].words = append(out[i].words, w)
		}
	}
	return out
}

var senseToken = regexp.MustCompile(`(\d+)([a-z]?)(?:\s*[–-]\s*(\d+))?`)

// senseKeys reads a sense index list ("1", "1, 2", "1–3", "2a") into keys.
func senseKeys(s string) []string {
	var keys []string
	for _, m := range senseToken.FindAllStringSubmatch(s, -1) {
		from, _ := strconv.Atoi(m[1])
		if m[3] != "" && m[2] == "" {
			to, _ := strconv.Atoi(m[3])
			if to >= from && to-from < 20 {
				for i := from; i <= to; i++ {
					keys = append(keys, strconv.Itoa(i))
				}
				continue
			}
		}
		keys = append(keys, m[1]+m[2])
	}
	return keys
}

// singleWord reports whether s is one word of letters (with inner hyphens
// or apostrophes), the only forms the index keeps.
func singleWord(s string) bool {
	if s == "" || len(s) > maxWordBytes {
		return false
	}
	for i, r := range s {
		if unicode.IsLetter(r) {
			continue
		}
		if (r == '-' || r == '\'') && i > 0 && i < len(s)-1 {
			continue
		}
		return false
	}
	return true
}

// germanNotes are German labels the extract sometimes leaves inside a
// translation ("čovjek kein Plural"): they are cut out.
var germanNotes = regexp.MustCompile(`(?i)\b(kein Plural|nur Plural|nur Singular|Plural|Singular|umgangssprachlich|ugs\.|veraltet|selten|regional|österreichisch|schweizerisch)(\b|$)`)

// cleanTranslation is a translation without German labels.
func cleanTranslation(s string) string {
	return cleanText(germanNotes.ReplaceAllString(cleanText(s), ""))
}

// cleanText drops control and bidi characters and collapses white space (packkit.CleanText).
func cleanText(s string) string { return packkit.CleanText(s) }
