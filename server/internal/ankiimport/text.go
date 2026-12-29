package ankiimport

import (
	"html"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	scriptOrStyle = regexp.MustCompile(`(?is)<\s*(script|style)\b[^>]*>.*?<\s*/\s*(script|style)\s*>`)
	rubyNotes     = regexp.MustCompile(`(?is)<\s*(rt|rp)\b[^>]*>.*?<\s*/\s*(rt|rp)\s*>`)
	blockTag      = regexp.MustCompile(`(?i)<\s*/?\s*(br|div|p|li|ul|ol|tr|td|th|hr|h[1-6]|table|blockquote)\b[^>]*>`)
	anyTag        = regexp.MustCompile(`<[^>]*>`)
	soundRef      = regexp.MustCompile(`\[sound:[^\]]*\]`)
	// furigana is Anki's own pattern (rslib template filters): a base runs back
	// to the previous space or tag end; the space before it is dropped.
	furigana = regexp.MustCompile(` ?([^ >]+?)\[(.+?)\]`)
	clozeC1  = regexp.MustCompile(`(?s)\{\{c1::(.*?)(?:::.*?)?\}\}`)
)

// CleanField turns an Anki field into plain text: with html, script and
// style blocks and ruby annotations go with their content, block tags
// become a space, other tags go and entities are decoded; sound references
// go; control and bidi characters are removed, every run of white space is
// one space, trimmed, and the text is NFC.
func CleanField(s string, isHTML bool) string {
	if isHTML {
		s = scriptOrStyle.ReplaceAllString(s, "")
		s = rubyNotes.ReplaceAllString(s, "")
		s = blockTag.ReplaceAllString(s, " ")
		s = anyTag.ReplaceAllString(s, "")
		s = html.UnescapeString(s)
	}
	// Each pass shortens s, so this ends; one pass could leave a reference
	// its removal made ([sou[sound:a]nd:b]).
	for soundRef.MatchString(s) {
		s = soundRef.ReplaceAllString(s, "")
	}
	var b strings.Builder
	space := false
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			space = true
			continue
		case unicode.IsControl(r), unicode.Is(unicode.Bidi_Control, r), r == '\u200b', r == '\ufeff':
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	// NFC last: removing a character above can join a base and its mark.
	return norm.NFC.String(b.String())
}

// SplitFurigana reads Anki's furigana syntax (日本[にほん]): the written
// form without the brackets and the reading (Anki's kanji: and kana:
// filters); ok is false when the text has none (written is then s).
func SplitFurigana(s string) (written, reading string, ok bool) {
	if !furigana.MatchString(s) {
		return s, "", false
	}
	written = strings.TrimSpace(furigana.ReplaceAllString(s, "$1"))
	reading = strings.TrimSpace(furigana.ReplaceAllString(s, "$2"))
	return written, reading, true
}

// ClozeAnswer is the text of the first c1 deletion of a cloze field, as
// written (still HTML); false when it has none.
func ClozeAnswer(s string) (string, bool) {
	m := clozeC1.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// Mapping is which field of a note type is the written form and which the
// reading (-1: none).
type Mapping struct {
	Written int `json:"written"`
	Reading int `json:"reading"`
}

// The field names a guess recognises, most specific first (fields.json).
var (
	writtenNames = []string{"word", "expression", "vocab", "vocabulary", "kanji", "hanzi", "simplified", "traditional",
		"written", "term", "headword", "japanese", "chinese", "単語", "語彙", "漢字", "词", "单词", "詞", "單詞", "front",
		"vorderseite", "wort", "begriff", "vokabel", "riječ", "palabra", "mot", "parola", "palavra", "слово", "단어", "žodis", "perkataan"}
	readingNames = []string{"reading", "pinyin", "kana", "furigana", "hiragana", "yomi", "pronunciation", "zhuyin",
		"読み", "よみ", "かな", "拼音", "注音",
		"aussprache", "izgovor", "pronunciación", "prononciation", "pronuncia", "pronúncia", "произношение", "발음", "tarimas", "sebutan", "ipa"}
)

func fieldKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(norm.NFC.String(name)), ""))
}

// bestNamed is the field whose name comes first in names; -1 for none.
func bestNamed(fields []string, names []string, skip int) int {
	best, rank := -1, len(names)
	for i, f := range fields {
		if i == skip {
			continue
		}
		k := fieldKey(f)
		for j, n := range names {
			if k == n && j < rank {
				best, rank = i, j
			}
		}
	}
	return best
}

// GuessMapping guesses a note type's mapping from its field names: the
// written form is the field named first in writtenNames (a cloze type's
// "Text"), else the sort field; the reading the field named first in
// readingNames, else none.
func GuessMapping(fields []string, sortField int, cloze bool) Mapping {
	m := Mapping{Written: -1, Reading: -1}
	if cloze {
		m.Written = bestNamed(fields, []string{"text"}, -1)
	} else {
		m.Written = bestNamed(fields, writtenNames, -1)
	}
	if m.Written < 0 {
		m.Written = sortField
	}
	if m.Written < 0 || m.Written >= len(fields) {
		m.Written = 0
	}
	if !cloze {
		m.Reading = bestNamed(fields, readingNames, m.Written)
	}
	return m
}

// Valid reports whether m fits a note type of n fields.
func (m Mapping) Valid(n int) bool {
	return m.Written >= 0 && m.Written < n && m.Reading >= -1 && m.Reading < n && m.Reading != m.Written
}
