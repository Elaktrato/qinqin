package lang

import (
	"strings"
	"unicode"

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

// StressMarks is the marks stressed writes into text, which spells the same
// word or words without them (ApplyStress): Russian stress (U+0301 on a
// Cyrillic letter; a grave there is secondary stress and gives none) and
// Lithuanian accents (an acute, grave or tilde on a Latin letter). The
// letters must be equal once stressed's marks are stripped (StripInWord) and
// both are lower-cased; text may have no such marks of its own.
func StressMarks(text, stressed string) ([]StressMark, bool) {
	t := []rune(norm.NFC.String(text))
	if StripInWord(text) != string(t) {
		return nil, false
	}
	plain := []rune(StripInWord(stressed))
	if len(plain) != len(t) {
		return nil, false
	}
	for i := range t {
		if unicode.ToLower(t[i]) != unicode.ToLower(plain[i]) {
			return nil, false
		}
	}
	marks := []StressMark{}
	add := func(i int, m rune) {
		if i >= 0 && (len(marks) == 0 || marks[len(marks)-1].Index != i) {
			marks = append(marks, StressMark{i, m})
		}
	}
	i := -1         // the index in plain of the last rune kept
	base := rune(0) // the last letter (not a mark), as decomposed
	// One rune of the NFC spelling at a time: a composed letter (ĩ, ѐ) is
	// one letter of plain whatever marks it loses; a mark written on its own
	// (l + U+0303) is a mark of the letter before.
	for _, r := range norm.NFC.String(stressed) {
		if !unicode.Is(unicode.Mn, r) {
			i++
			parts := []rune(norm.NFD.String(string(r)))
			base = parts[0]
			for _, m := range parts[1:] {
				if writtenInWord(base, m) {
					add(i, m)
				}
			}
			continue
		}
		switch {
		case writtenInWord(base, r):
			add(i, r)
		case strippedInWord(base, r):
			// secondary stress, or the dot that goes with an accent mark (i̇̃)
		default:
			i++ // a mark of its own that stays in plain
		}
	}
	if i != len(plain)-1 {
		return nil, false
	}
	return marks, true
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
