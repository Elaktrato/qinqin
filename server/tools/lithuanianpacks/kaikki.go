package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lang"
	"qinqin/tools/internal/packkit"
)

// kEntry is the part of one wiktextract entry the tool reads, from either edition's extract: English Wiktionary's
// (src/wiktextract/extractor/en/type_utils.py, WordData) or German Wiktionary's (extractor/de/models.py, WordEntry);
// the fields read are named alike in both. Other fields are ignored.
type kEntry struct {
	Word                string      `json:"word"`
	LangCode            string      `json:"lang_code"`
	Pos                 string      `json:"pos"`
	EtymologyNumber     etymNumber  `json:"etymology_number"`
	Tags                []string    `json:"tags"`
	Senses              []kSense    `json:"senses"`
	Forms               []kForm     `json:"forms"`
	HeadTemplates       []kTemplate `json:"head_templates"`
	InflectionTemplates []kTemplate `json:"inflection_templates"`
}

// kTemplate is a head or inflection template of English Wiktionary's extract: its name (lt-noun, lt-conj) and its
// arguments. An argument that is no string is ignored.
type kTemplate struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

// arg is a template argument as a string, "" when it is absent or no string.
func (t kTemplate) arg(name string) string {
	s, _ := t.Args[name].(string)
	return s
}

type kSense struct {
	Glosses    []string `json:"glosses"`
	RawGlosses []string `json:"raw_glosses"`
	Tags       []string `json:"tags"`
	RawTags    []string `json:"raw_tags"`
	FormOf     []kLink  `json:"form_of"`
	AltOf      []kLink  `json:"alt_of"`
}

// kLink is a form_of or alt_of target.
type kLink struct {
	Word string `json:"word"`
}

type kForm struct {
	Form   string   `json:"form"`
	Tags   []string `json:"tags"`
	Source string   `json:"source"`
}

// etymNumber is an entry's etymology number, written by the extract as a number or (since December 2026) a string;
// a string that is no number reads as 0. It only orders homographs.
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

// readStats counts the lines of one extract.
type readStats struct {
	lines, bad, otherLang, skippedPos, names, entries int
	badLines                                          []string
}

// maxBadLines is how many unreadable lines REPORT.md names.
const maxBadLines = 5

// maxWordBytes bounds a headword: longer ones (phrases, proverbs) are left out.
const maxWordBytes = 120

// readExtract calls fn for every Lithuanian entry (lang_code lt) of a JSONL extract whose part of speech is a
// word's; unreadable lines (the first few kept), other languages, names, letters, affixes and symbols are counted.
func readExtract(r io.Reader, fn func(kEntry), st *readStats) error {
	lines, err := packkit.EachLine(r, func(b []byte, n int) error {
		var e kEntry
		if err := json.Unmarshal(b, &e); err != nil {
			st.bad++
			if len(st.badLines) < maxBadLines {
				st.badLines = append(st.badLines, fmt.Sprintf("line %d: %.200s", n, err.Error()))
			}
			return nil
		}
		if e.LangCode != "lt" {
			st.otherLang++
			return nil
		}
		e.Word = norm.NFC.String(packkit.CleanText(e.Word))
		switch {
		case e.Pos == "name":
			st.names++
			return nil
		case e.Word == "" || len(e.Word) > maxWordBytes || slices.Contains(skippedPos, e.Pos):
			st.skippedPos++
			return nil
		}
		st.entries++
		fn(e)
		return nil
	})
	st.lines = lines
	return err
}

// skippedPos are the parts of speech that never become entries: letters, affixes, symbols, proverbs and redirects.
var skippedPos = []string{"character", "symbol", "punct", "affix", "prefix", "suffix", "infix", "interfix", "circumfix",
	"soft-redirect", "romanization", "proverb"}

// posNames are the extracts' part-of-speech codes as the packs write them; a code not listed is written as given.
var posNames = map[string]string{
	"adj": "adjective", "adv": "adverb", "pron": "pronoun", "prep": "preposition", "conj": "conjunction",
	"det": "determiner", "num": "numeral", "intj": "interjection", "prep_phrase": "phrase", "abbrev": "abbreviation",
}

func posName(code string) string {
	if n, ok := posNames[code]; ok {
		return n
	}
	if code == "" || code == "unknown" {
		return "other"
	}
	return code
}

// accented is a source's spelling with its accent marks, cleaned: NFC, and without the dot English Wiktionary keeps
// on a lower-case i or j under an accent (ei̇̃ti is eĩti; the dot of ė stays). "" when it holds no Lithuanian letter.
func accented(s string) string {
	s = packkit.CleanText(s)
	d := []rune(norm.NFD.String(s))
	out := d[:0]
	base := rune(-1) // the letter the next marks belong to
	for _, c := range d {
		if !unicode.Is(unicode.Mn, c) {
			base = c
		} else if c == '\u0307' && (base == 'i' || base == 'j') {
			continue // į̇̃ is į̃: the dot of i under its ogonek and accent
		}
		out = append(out, c)
	}
	return norm.NFC.String(string(out))
}

// plain is a spelling without its accent marks (lang.StripAccents), the form the dictionary writes.
func plain(s string) string {
	return norm.NFC.String(lang.StripAccents(accented(s)))
}

// isWord reports whether s is a word the packs keep: at least one letter; letters, combining marks, a hyphen, an
// apostrophe or a space between words.
func isWord(s string) bool {
	if !strings.ContainsFunc(s, unicode.IsLetter) {
		return false // "", and the dash a table writes for a missing form
	}
	for _, c := range s {
		if !(unicode.IsLetter(c) || unicode.Is(unicode.Mn, c) || c == '-' || c == ' ' || c == '\'' || c == '’') {
			return false
		}
	}
	return true
}

// hasTag reports whether tags hold t.
func hasTag(tags []string, t string) bool { return slices.Contains(tags, t) }
