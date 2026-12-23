package lang

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Lithuanian accent marks (#206, docs/contracts/languages/accents.json;
// Lithuanian plan §2). Dictionaries mark a Lithuanian word's stress and tone
// with an acute (výras), a grave (rankà) or a tilde (vaĩkas, and on l, m, n,
// r in a mixed diphthong: vil̃kas); ordinary text never writes them. They
// are Lithuanian's reading of type stress, written in the word like Russian
// stress (ReadingStress), and search and typed answers ignore them
// (FoldAccents). A lower-case i or j keeps its dot under a mark in some
// sources (i̇̃, written i + U+0307 + U+0303): that dot is not a letter of its
// own and goes with the mark. The letters' own marks stay (ą č ę ė į š ų ū
// ž). The web port is apps/web/src/lib/languages/accents.ts.

const (
	tilde    = '\u0303'
	dotAbove = '\u0307'
)

// accentMark reports whether r is one of the accent marks StripAccents
// removes from a Latin letter.
func accentMark(r rune) bool { return r == acute || r == grave || r == tilde }

// softDotted reports whether r is a letter whose dot a mark above replaces
// (Lithuanian i and j).
func softDotted(r rune) bool { return r == 'i' || r == 'j' }

// StripAccents removes the accent marks of every Latin letter: the acute,
// grave and tilde, composed (ã, ì) or written after the letter, and the dot
// above a lower-case i or j that a source keeps under such a mark (i̇̃ is i).
// The letters' own marks (ogonek, caron, the dot of ė, macron) stay, as do
// marks on other scripts (молоко́). The result is NFC.
func StripAccents(s string) string {
	var b strings.Builder
	base := rune(-1) // the letter the next marks belong to
	for _, r := range norm.NFD.String(strings.ToValidUTF8(s, "\uFFFD")) {
		if unicode.Is(unicode.Mn, r) {
			if base >= 0 && unicode.Is(unicode.Latin, base) && (accentMark(r) || (r == dotAbove && softDotted(base))) {
				continue
			}
		} else {
			base = r
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// StripInWord removes every mark a reading written in the word may carry:
// Russian stress (StripStress) and Lithuanian accents (StripAccents). Only
// a reading's own spelling is ever stripped this way: a Latin word's accents
// in another language's text are its letters.
func StripInWord(s string) string { return StripAccents(StripStress(s)) }

// StressMark is one mark a stressed spelling writes into a text: the
// code-point index of its letter in the text (NFC) and the mark (U+0301 for
// Russian stress; U+0301, U+0300 or U+0303 for a Lithuanian accent).
type StressMark struct {
	Index int
	Mark  rune
}

// StressMarks is the marks stressed writes into text (ApplyStress), letter
// by letter (NFD clusters: a base character and the marks after it; case
// aside, by strings.ToLower): a letter of stressed that equals the text's is
// unmarked; one that equals it once its in-word marks are dropped (Russian
// U+0301 and U+0300 on a Cyrillic letter; an acute, grave or tilde on a
// Latin letter and the dot of an accented i) gives a mark at that letter's
// code-point index in text (NFC): U+0301 on a Cyrillic letter (a grave there
// is secondary stress and gives none), the acute, grave or tilde on a Latin
// one. A text letter's own Latin accent stays a letter (café in a Russian
// sentence). False when the letters differ, or text has Russian stress marks
// of its own (ё and е differ). The web port is stress.ts stressMarks.
func StressMarks(text, stressed string) ([]StressMark, bool) {
	if StripStress(text) != norm.NFC.String(text) {
		return nil, false
	}
	tc, sc := clusters(text), clusters(stressed)
	if len(tc) != len(sc) {
		return nil, false
	}
	// Lower-cased as the web port's goLower does, one code point at a time
	// (İ is i); strings.EqualFold folds otherwise.
	same := func(a, b string) bool {
		la, lb := strings.ToLower(norm.NFC.String(a)), strings.ToLower(norm.NFC.String(b))
		return la == lb
	}
	marks := []StressMark{}
	// The mark follows the cluster's last code point in the NFC text (a
	// letter NFC writes in two, с̈, takes it after both; NFC may also join
	// clusters, as jamo into a Hangul syllable). committed is the NFC length
	// of the text before the last cluster that starts with an ASCII
	// character (nothing composes with one), pending the clusters since.
	committed := 0
	var pending []rune
	for i, t := range tc {
		if t[0] < utf8.RuneSelf && len(pending) > 0 {
			committed += len([]rune(norm.NFC.String(string(pending))))
			pending = pending[:0]
		}
		pending = append(pending, t...)
		at := committed + len([]rune(norm.NFC.String(string(pending)))) - 1
		s := sc[i]
		if !same(string(t), string(s)) {
			base := s[0]
			kept := []rune{base}
			var mark rune
			for _, m := range s[1:] {
				if !strippedInWord(base, m) {
					kept = append(kept, m)
				}
				if mark == 0 && writtenInWord(base, m) {
					mark = m
				}
			}
			if !same(string(t), string(kept)) {
				return nil, false
			}
			if mark != 0 {
				marks = append(marks, StressMark{at, mark})
			}
		}
	}
	return marks, true
}

// clusters cuts s (NFD) into letters: a base character and the marks after
// it; a leading mark is a letter of its own.
func clusters(s string) [][]rune {
	var out [][]rune
	for _, r := range norm.NFD.String(s) {
		if unicode.Is(unicode.Mn, r) && len(out) > 0 {
			out[len(out)-1] = append(out[len(out)-1], r)
		} else {
			out = append(out, []rune{r})
		}
	}
	return out
}

// StripReading removes the marks of language's in-word reading from s:
// Russian stress where the profile folds stress, Lithuanian accents where it
// folds accents; a Latin accent in Russian text (café) stays. The web port is
// stress.ts stripReading.
func StripReading(language, s string) string {
	p := ProfileOf(language)
	if p.Folds(FoldStress) {
		s = StripStress(s)
	}
	if p.Folds(FoldAccents) {
		s = StripAccents(s)
	}
	return s
}

// strippedInWord reports whether StripInWord drops m, a mark of base:
// U+0301 or U+0300 on a Cyrillic letter, an acute, grave or tilde on a Latin
// letter, the dot above a Latin i or j.
func strippedInWord(base, m rune) bool {
	switch {
	case unicode.Is(unicode.Cyrillic, base):
		return m == acute || m == grave
	case unicode.Is(unicode.Latin, base):
		return accentMark(m) || (m == dotAbove && softDotted(base))
	}
	return false
}

// writtenInWord reports whether StressMarks writes m, a mark of base:
// U+0301 on a Cyrillic letter (a grave there is secondary stress), an acute,
// grave or tilde on a Latin letter.
func writtenInWord(base, m rune) bool {
	switch {
	case unicode.Is(unicode.Cyrillic, base):
		return m == acute
	case unicode.Is(unicode.Latin, base):
		return accentMark(m)
	}
	return false
}
