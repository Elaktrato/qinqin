package main

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
)

// kEntry is the part of one wiktextract entry the tool reads, from either edition's extract: English Wiktionary's
// (src/wiktextract/extractor/en/type_utils.py, WordData) or German Wiktionary's (extractor/de/models.py, WordEntry);
// the fields read are named alike in both. Other fields are ignored.
type kEntry struct {
	Word            string     `json:"word"`
	LangCode        string     `json:"lang_code"`
	Pos             string     `json:"pos"`
	EtymologyNumber etymNumber `json:"etymology_number"`
	Tags            []string   `json:"tags"`
	RawTags         []string   `json:"raw_tags"`
	Senses          []kSense   `json:"senses"`
	Sounds          []kSound   `json:"sounds"`
	Forms           []kForm    `json:"forms"`
	HeadTemplates   []kHead    `json:"head_templates"`
}

// kHead is a head template of English Wiktionary's extract: its name (fr-noun) and its arguments. An argument that is
// no string is ignored.
type kHead struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

type kSense struct {
	Glosses    []string `json:"glosses"`
	RawGlosses []string `json:"raw_glosses"`
	Tags       []string `json:"tags"`
	RawTags    []string `json:"raw_tags"`
	FormOf     []kLink  `json:"form_of"`
	AltOf      []kLink  `json:"alt_of"`
}

// kLink is a form_of or alt_of target: the word, and the sense it names when the source gives one ("extra").
type kLink struct {
	Word  string `json:"word"`
	Extra string `json:"extra"`
}

type kSound struct {
	IPA     string   `json:"ipa"`
	Tags    []string `json:"tags"`
	RawTags []string `json:"raw_tags"`
}

type kForm struct {
	Form    string   `json:"form"`
	Tags    []string `json:"tags"`
	RawTags []string `json:"raw_tags"`
}

// etymNumber is an entry's etymology number, written as a number or (since December 2026) as a string; a string that
// is no number reads as 0 (the field only orders homographs).
type etymNumber int

func (n *etymNumber) UnmarshalJSON(b []byte) error {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch x := v.(type) {
	case float64:
		*n = etymNumber(x)
	case string:
		i, _ := strconv.Atoi(strings.TrimSpace(x))
		*n = etymNumber(i)
	case nil:
		*n = 0
	default:
		return fmt.Errorf("etymology_number: want a number or a string, got %s", b)
	}
	return nil
}

// readStats counts the lines of one extract, and keeps the first lines that do not decode for REPORT.md.
type readStats struct {
	lines, bad, otherLang, skippedPos, entries int
	badLines                                   []string
}

// maxWordBytes is the longest dictionary word read.
const maxWordBytes = 200

// readExtract calls fn for every entry of the language (its lang_code) of a JSONL extract whose part of speech is a
// word's; lines that do not decode, other languages and letters, affixes and symbols are counted.
func (l *language) readExtract(r io.Reader, fn func(kEntry), st *readStats) error {
	lines, err := packkit.EachLine(r, func(b []byte, n int) error {
		var e kEntry
		if err := json.Unmarshal(b, &e); err != nil {
			st.bad++
			packkit.KeepBadLine(&st.badLines, b, n, err)
			return nil
		}
		if e.LangCode != l.Code {
			st.otherLang++
			return nil
		}
		e.Word = packkit.CleanText(e.Word)
		if e.Word == "" || len(e.Word) > maxWordBytes || slices.Contains(packkit.SkippedPos, e.Pos) {
			st.skippedPos++
			return nil
		}
		st.entries++
		l.dropPreferenceLabels(&e)
		l.linkSpellings(&e)
		fn(e)
		return nil
	})
	st.lines = lines
	return err
}

// varietyOld is the entry variety of a spelling or form no longer used (French: clef beside clé is common; an
// "obsolete spelling of" page is old): another spelling, linked to its headword (attr spelling).
const varietyOld = "old"

// leadLabel is a gloss's leading label in brackets ("(Quebec, colloquial) car").
var leadLabel = regexp.MustCompile(`^\(([^()]*)\)`)

// englishVariety is an English sense's variety from its tags; named reports whether its gloss's leading label names
// a region already, so that the line does not say it twice. kaikki.org's raw tags are not read in the English extract
// (they are the rest of a phrase). A misspelling has none.
func (l *language) englishVariety(s kSense, gloss string) (variety string, named bool) {
	if slices.Contains(s.Tags, "misspelling") {
		return "", false
	}
	return l.tagVariety(s.Tags, nil), l.regionNamed(gloss)
}

// regionNamed reports whether a gloss's leading label names a region of either variety: one of the region words, or
// a region tag written as words ("(North America) car").
func (l *language) regionNamed(gloss string) bool {
	return labelNames(gloss, slices.Concat(l.TaughtWords, l.OtherWords), slices.Concat(l.TaughtTags, l.OtherTags))
}

// labelNames reports whether a gloss's leading label names one of the region words or region tags.
func labelNames(gloss string, words, tags []string) bool {
	m := leadLabel.FindStringSubmatch(gloss)
	if m == nil {
		return false
	}
	lb := strings.ToLower(m[1])
	if slices.ContainsFunc(words, func(w string) bool { return strings.Contains(lb, w) }) {
		return true
	}
	parts := strings.FieldsFunc(lb, func(r rune) bool { return r == ',' || r == ';' })
	return slices.ContainsFunc(tags, func(t string) bool {
		name := strings.ToLower(strings.ReplaceAll(t, "-", " "))
		// A whole label part ("US", "North America"), never a substring ("usually").
		return slices.ContainsFunc(parts, func(w string) bool { return strings.TrimSpace(w) == name })
	})
}

// preferenceRe is a head label's word that makes a region a preference, not a limit: "chiefly Quebec", "more common
// in Belgium".
var preferenceRe = regexp.MustCompile(`(?i)\b(chiefly|more common|mainly|especially)\b|^or$`)

// dropPreferenceLabels takes the other regions' tags off the senses of an entry whose head label ({{tlb}}) names them
// only as a preference: wiktextract copies the head label's region onto every sense, which would make a word used
// everywhere a regional one.
func (l *language) dropPreferenceLabels(e *kEntry) {
	pref, gendered := false, false
	for _, h := range e.HeadTemplates {
		// A region qualifying one gender of the noun head (légume: "m,f<q:Louisiana>") is no label of the senses, except
		// of a sense whose own label names it (poison: "(Louisiana) herbicide").
		if g, _ := h.Args["1"].(string); h.Name == l.NounHead && strings.Contains(g, "<q:") {
			gendered = true
		}
		if h.Name != "tlb" {
			continue
		}
		for _, v := range h.Args {
			if s, ok := v.(string); ok && preferenceRe.MatchString(strings.TrimSpace(s)) {
				pref = true
			}
		}
	}
	if !pref && !gendered {
		return
	}
	for i := range e.Senses {
		if !pref && labelNames(glossOf(e.Senses[i]), l.OtherWords, l.OtherTags) { // not drigaille's "(Brittany)"
			continue
		}
		e.Senses[i].Tags = slices.DeleteFunc(slices.Clone(e.Senses[i].Tags), func(t string) bool { return slices.Contains(l.OtherTags, t) })
	}
}

// linkSpellings gives a sense whose gloss names another spelling without an alt_of link (French "post-1990 spelling
// of oignon": ognon) the link the language's SpellingOf reads, so that the page is another spelling of its headword.
func (l *language) linkSpellings(e *kEntry) {
	if l.SpellingOf == nil {
		return
	}
	for i, s := range e.Senses {
		if len(s.AltOf) > 0 || len(s.FormOf) > 0 || len(s.Glosses) == 0 {
			continue
		}
		if m := l.SpellingOf.FindStringSubmatch(s.Glosses[len(s.Glosses)-1]); m != nil {
			e.Senses[i].AltOf = []kLink{{Word: m[1]}}
		}
	}
}
