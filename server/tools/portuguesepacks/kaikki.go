package main

import (
	"encoding/json"
	"fmt"
	"io"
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

// kHead is a head template of English Wiktionary's extract: its name (pt-noun) and its arguments (a noun's genders in
// "1": "m,f<l:obsolete>"). An argument that is no string is ignored.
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

// etymNumber is an entry's etymology number. English Wiktionary's extract wrote it as a number and, since December
// 2026, writes it as a string ("1"); both read. A string that is no number reads as 0 (no number), never as an
// unreadable line: the field only orders homographs.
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

// readStats counts the lines of one extract, and keeps the first lines that do not decode (line number, word,
// error) for REPORT.md, so a change of the extract's format is seen.
type readStats struct {
	lines, bad, otherLang, skippedPos, entries int
	badLines                                   []string
}

// noteBad counts a line that does not decode and keeps the first few.
func (st *readStats) noteBad(b []byte, n int, err error) {
	st.bad++
	packkit.KeepBadLine(&st.badLines, b, n, err)
}

// readExtract calls fn for every Portuguese entry (lang_code pt) of a JSONL extract whose part of speech is a word's;
// lines that do not decode (the first few kept with their error), other languages and letters, affixes and symbols
// are counted.
func readExtract(r io.Reader, fn func(kEntry), st *readStats) error {
	lines, err := packkit.EachLine(r, func(b []byte, n int) error {
		var e kEntry
		if err := json.Unmarshal(b, &e); err != nil {
			st.noteBad(b, n, err)
			return nil
		}
		if e.LangCode != "pt" {
			st.otherLang++
			return nil
		}
		e.Word = packkit.CleanText(e.Word)
		if e.Word == "" || len(e.Word) > maxWordBytes || slices.Contains(packkit.SkippedPos, e.Pos) {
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

// hasAny reports whether a tag list holds one of the tags, or a raw tag containing one of the words (any case).
func hasAny(tags, raw []string, want []string, rawWords []string) bool {
	for _, t := range tags {
		if slices.Contains(want, t) {
			return true
		}
	}
	for _, t := range raw {
		lt := strings.ToLower(t)
		for _, w := range rawWords {
			if strings.Contains(lt, w) {
				return true
			}
		}
	}
	return false
}

// Variety tags of a sense or a sound: English Wiktionary's labels (Brazil, Portugal), German Wiktionary's
// (brasilianisch, Brasilien; Portugal, europäisches Portugiesisch) as tags or raw tags.
var (
	brazilTags    = []string{"Brazil", "Brazilian", "Brazilian-Portuguese"}
	brazilWords   = []string{"brazil", "brasil"}
	portugalTags  = []string{"Portugal", "European-Portuguese", "Portugal-Portuguese"}
	portugalWords = []string{"portugal", "european portuguese", "europäisch"}
)

// senseVariety is BR for a sense labelled Brazil only, PT for one labelled Portugal only, else "".
func senseVariety(tags, raw []string) string {
	br := hasAny(tags, raw, brazilTags, brazilWords)
	pt := hasAny(tags, raw, portugalTags, portugalWords)
	switch {
	case br && !pt:
		return varietyBR
	case pt && !br:
		return varietyPT
	}
	return ""
}
