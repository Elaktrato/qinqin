package lexicon

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// How well a gloss fits the text searched for (glossFit), best first.
const (
	fitWhole    = iota // one of the gloss's comma- or semicolon-separated meanings is the text
	fitLabelled        // so after a leading label in brackets ("(Mexico, informal) hello")
	fitWord            // the gloss holds the text as whole words ("eat" in "eat out", not in "great")
	fitPartial         // the gloss holds the text some other way
)

// glossFit is how well gloss g fits text: whether one of its meanings, the
// parts between commas and semicolons, is text (ASCII letters compared
// without case, as GlossHolds), with or without a leading label, else
// whether g holds text as whole words.
func glossFit(g, text string) int {
	want := asciiLower(strings.TrimSpace(text))
	g = asciiLower(strings.TrimSpace(g))
	fit := fitWhole
	if m := leadingLabel.FindStringIndex(g); m != nil {
		g, fit = g[m[1]:], fitLabelled
	}
	for part := range strings.FieldsFuncSeq(g, func(r rune) bool { return r == ',' || r == ';' }) {
		if strings.TrimSpace(part) == want {
			return fit
		}
	}
	if holdsWord(g, want) {
		return fitWord
	}
	return fitPartial
}

// holdsWord reports whether g holds want with no letter or digit right
// before or after it.
func holdsWord(g, want string) bool {
	if want == "" {
		return false
	}
	for from := 0; from < len(g); {
		i := strings.Index(g[from:], want)
		if i < 0 {
			return false
		}
		i += from
		before, _ := utf8.DecodeLastRuneInString(g[:i])
		after, _ := utf8.DecodeRuneInString(g[i+len(want):])
		if !wordRune(before) && !wordRune(after) {
			return true
		}
		_, size := utf8.DecodeRuneInString(g[i:])
		from = i + size
	}
	return false
}

// wordRune reports whether r is part of a word (utf8.RuneError, the rune
// before the start or after the end, is not).
func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// leadingLabel is a gloss's leading label in brackets.
var leadingLabel = regexp.MustCompile(`^\([^()]*\)`)
