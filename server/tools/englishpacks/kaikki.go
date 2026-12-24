package main

import (
	"encoding/json"
	"io"
	"slices"

	"qinqin/tools/internal/packkit"
)

// kEntry is the part of one wiktextract entry the tool reads, from either edition's extract: English Wiktionary's
// English entries (src/wiktextract/extractor/en/type_utils.py, WordData) or German Wiktionary's English entries
// (extractor/de/models.py, WordEntry); the fields read are named alike in both. Other fields are ignored.
type kEntry struct {
	Word         string         `json:"word"`
	LangCode     string         `json:"lang_code"`
	Pos          string         `json:"pos"`
	Tags         []string       `json:"tags"`
	Senses       []kSense       `json:"senses"`
	Sounds       []kSound       `json:"sounds"`
	Forms        []kForm        `json:"forms"`
	Translations []kTranslation `json:"translations"`
}

type kSense struct {
	Glosses      []string       `json:"glosses"`
	RawGlosses   []string       `json:"raw_glosses"`
	Tags         []string       `json:"tags"`
	FormOf       []kLink        `json:"form_of"`
	AltOf        []kLink        `json:"alt_of"`
	Translations []kTranslation `json:"translations"`
}

// kLink is a form_of or alt_of target.
type kLink struct {
	Word string `json:"word"`
}

type kSound struct {
	IPA  string   `json:"ipa"`
	Tags []string `json:"tags"`
	Note string   `json:"note"` // "Received Pronunciation, General American, strong form"; "weak form"
}

type kForm struct {
	Form string   `json:"form"`
	Tags []string `json:"tags"`
}

// kTranslation is one line of a translation table: the language code (de, sh, hr), the word, the table's gloss (the
// English sense it translates) and its tags (gender, script, region).
type kTranslation struct {
	Code  string   `json:"code"`
	Lang  string   `json:"lang"`
	Word  string   `json:"word"`
	Sense string   `json:"sense"`
	Tags  []string `json:"tags"`
	Page  int      `json:"-"` // which of the lemma's merged pages it comes from (0: the first)
}

// readStats counts the lines of one extract, and keeps the first lines that do not decode for REPORT.md.
type readStats struct {
	lines, bad, otherLang, skippedPos, entries int
	badLines                                   []string
}

// maxWordBytes is the longest dictionary word read.
const maxWordBytes = 200

// skippedPos are the parts of speech never read: names (the learner meets them in texts, not in a dictionary of
// words), and packkit's letters, affixes and symbols.
var skippedPos = append([]string{"name"}, packkit.SkippedPos...)

// readExtract calls fn for every English entry (lang_code en) of a JSONL extract whose part of speech is a word's;
// lines that do not decode, other languages and letters, affixes, symbols and names are counted.
func readExtract(r io.Reader, fn func(kEntry), st *readStats) error {
	lines, err := packkit.EachLine(r, func(b []byte, n int) error {
		var e kEntry
		if err := json.Unmarshal(b, &e); err != nil {
			st.bad++
			packkit.KeepBadLine(&st.badLines, b, n, err)
			return nil
		}
		if e.LangCode != "en" {
			st.otherLang++
			return nil
		}
		e.Word = packkit.CleanText(e.Word)
		if e.Word == "" || len(e.Word) > maxWordBytes || slices.Contains(skippedPos, e.Pos) {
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

// glossOf is a sense's text: its raw gloss (with Wiktionary's labels, "(transitive) To improve.") when given, else its
// most specific gloss; "" for a sense with none.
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
