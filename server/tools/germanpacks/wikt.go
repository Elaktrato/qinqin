package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"encoding/json"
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
	FormOf     []struct {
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

// maxLine is the longest extract line read; a longer line stops the run.
const maxLine = 64 << 20

// eachEntry calls fn for every entry of a JSONL extract; a line that does
// not decode is counted and skipped, blank lines are skipped.
func eachEntry(r io.Reader, fn func(wEntry)) (lines, bad int, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), maxLine)
	for sc.Scan() {
		lines++
		b := sc.Bytes()
		if len(b) == 0 {
			continue
		}
		var e wEntry
		if json.Unmarshal(b, &e) != nil {
			bad++
			continue
		}
		fn(e)
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return lines, bad, fmt.Errorf("line %d is longer than %d bytes", lines+1, maxLine)
		}
		return lines, bad, err
	}
	return lines, bad, nil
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
}

// gSense is one German meaning: its index ("1", "2a") and its gloss.
type gSense struct {
	index, gloss string
}

// hrSense is the target-language translations of one or more senses.
type hrSense struct {
	keys  []string // the sense indexes they belong to ("" when the extract gives none)
	words []string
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
	lemmas map[string]*headword
	order  []string            // lemma words in first-seen order
	formOf map[string][]string // a form (as written) → the lemmas it is a form of
	stats  extractStats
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
	lx := &lexicon{lemmas: map[string]*headword{}, formOf: map[string][]string{}}
	lx.stats.otherCodes = map[string]int{}
	lx.stats.formTags = map[string]int{}
	lines, bad, err := eachEntry(r, func(e wEntry) {
		if e.LangCode != "de" {
			lx.stats.otherLang++
			return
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
	if e.Pos == "noun" {
		for _, t := range e.Tags {
			if a, ok := genderArticle[t]; ok && !slices.Contains(l.genders, a) {
				l.genders = append(l.genders, a)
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
		l.senses = append(l.senses, gSense{index: prefix + s.SenseIndex, gloss: g})
	}
	l.weight += len(e.Senses) + len(e.Translations)
	l.trans = append(l.trans, translations(e.Translations, lang, prefix, lx.stats.otherCodes)...)
	var in inflection
	for _, f := range e.Forms {
		form := cleanText(f.Form)
		in.addForm(e.Pos, form, cleanText(f.Article), f.Tags)
		if e.Pos == "verb" || e.Pos == "noun" || e.Pos == "adj" {
			lx.stats.formTags[e.Pos+"|"+strings.Join(f.Tags, ",")]++
		}
		if !singleWord(form) || form == word || slices.Contains(f.Tags, "auxiliary") || slices.Contains(f.Tags, "imperative") ||
			!slices.ContainsFunc(f.Tags, isInflectionTag) {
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
	}
	l.addTables(&in)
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

var spaceRun = regexp.MustCompile(`\s+`)

// germanNotes are German labels the extract sometimes leaves inside a
// translation ("čovjek kein Plural"): they are cut out.
var germanNotes = regexp.MustCompile(`(?i)\b(kein Plural|nur Plural|nur Singular|Plural|Singular|umgangssprachlich|ugs\.|veraltet|selten|regional|österreichisch|schweizerisch)(\b|$)`)

// cleanTranslation is a translation without German labels.
func cleanTranslation(s string) string {
	return cleanText(germanNotes.ReplaceAllString(cleanText(s), ""))
}

// cleanText drops control and bidi characters and collapses white space.
func cleanText(s string) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	s = strings.Map(func(r rune) rune {
		if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) || r == 0x200B {
			return -1
		}
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(spaceRun.ReplaceAllString(s, " "))
}
