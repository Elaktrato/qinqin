package courses

import (
	"strings"
	"unicode"

	"qinqin/internal/pinyin"
)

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
		b, err := pinyin.ToBopomofo(strings.Join(syls, " "))
		if err != nil {
			return ""
		}
		words = append(words, b)
	}
	return strings.Join(words, " ")
}
