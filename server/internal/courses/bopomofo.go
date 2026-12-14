package courses

import (
	"strings"
	"unicode"

	"qinqin/internal/pinyin"
)

// neutralMark is bopomofo's mark for the neutral tone, written before the syllable.
const neutralMark = "˙"

// bopomofoOf is a Chinese example's pinyin line in bopomofo, one space between syllables (README "Notes"):
// punctuation and hyphens are dropped. Empty for another language, an empty line or pinyin that does not convert.
func bopomofoOf(reading, language string) string {
	if language != "zh" || strings.TrimSpace(reading) == "" {
		return ""
	}
	var words []string
	for _, tok := range strings.FieldsFunc(reading, func(r rune) bool { return unicode.IsSpace(r) || r == '-' }) {
		tok = strings.TrimFunc(tok, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		if tok == "" {
			continue
		}
		syls, err := pinyin.ToNumbered(tok)
		if err != nil {
			return ""
		}
		for _, syl := range syls {
			b, err := pinyin.ToBopomofo(syl)
			if err != nil {
				return ""
			}
			if strings.HasSuffix(syl, "5") {
				b = neutralMark + b // the neutral tone's ˙ goes before the syllable; pinyin's table writes none
			}
			words = append(words, b)
		}
	}
	return strings.Join(words, " ")
}
