package main

import (
	"strings"
	"unicode"

	"qinqin/internal/lang"
)

// Stress marks. OpenRussian writes an apostrophe after the stressed vowel
// (молоко'); the packs write the combining acute accent U+0301 after it
// (молоко́), the way Russian textbooks print stress. The conversion is the
// shared stress module's (lang.MarkStress, #709, docs/contracts/languages/
// stress.json); this file only drops the marks that module keeps as text (an
// apostrophe after a consonant), counts what happens for REPORT.md, and
// reads the export's own quirks (cleanForm, headword).
const (
	acute          = '\u0301'
	sourceMark     = '\''
	combiningGrave = "\u0300"
)

// vowels are the Russian vowel letters, lower and upper case.
const vowels = "аеёиоуыэюяАЕЁИОУЫЭЮЯ"

func isVowel(r rune) bool { return strings.ContainsRune(vowels, r) }

func isYo(r rune) bool { return r == 'ё' || r == 'Ё' }

// stressStats counts what the conversion did, for REPORT.md.
type stressStats struct {
	marks       int // marks written
	yoDropped   int // marks on ё dropped (ё is always stressed)
	oneVowel    int // marks on a one-vowel word dropped
	stray       int // marks after a consonant, a sign or nothing, dropped
	twoMarks    int // words that keep two marks (compounds, variant stress)
	unmarked    int // words of more than one vowel, no ё and no mark
	yoRestored  int // ё put back from the bare form
	conflicts   int // the bare form's ё and the source's mark disagree: no mark kept
	caseFromAcc int // the bare form differs from the accented one in letter case only: the accented one's case kept
}

// stressed converts one form in the source's notation (apostrophe after the
// stressed vowel) to the packs' notation (U+0301 after it) with
// lang.MarkStress: a mark on ё or on a word of one vowel (a hyphenated
// compound is one word, R1.5) goes, two or more marks in one word stay. An
// apostrophe after anything but a vowel is dropped here (the export has no
// д'Артаньян). Each mark is counted as MarkStress treats it.
func stressed(src string, st *stressStats) string {
	var b strings.Builder
	runes := []rune(src)
	for i, r := range runes {
		if r != sourceMark {
			b.WriteRune(r)
			continue
		}
		prev := rune(0)
		if i > 0 {
			prev = runes[i-1]
		}
		switch {
		case !isVowel(prev):
			st.stray++
			continue // dropped
		case isYo(prev):
			st.yoDropped++
		case vowelsInPart(runes, i) <= 1:
			st.oneVowel++
		default:
			st.marks++
		}
		b.WriteRune(r)
	}
	return lang.MarkStress(b.String())
}

// vowelsInPart counts the vowels of the word (the space-separated part) of
// runes that holds position at: a hyphenated compound is one word, so its
// one-vowel part keeps its mark (конфере́нц-за́л).
func vowelsInPart(runes []rune, at int) int {
	start, end := at, at
	for start > 0 && !isPartBreak(runes[start-1]) {
		start--
	}
	for end < len(runes) && !isPartBreak(runes[end]) {
		end++
	}
	n := 0
	for _, r := range runes[start:end] {
		if isVowel(r) {
			n++
		}
	}
	return n
}

func isPartBreak(r rune) bool { return unicode.IsSpace(r) }

// plain removes the stress marks of a converted form.
func plain(s string) string { return strings.ReplaceAll(s, string(acute), "") }

// marks counts the stress marks of a converted form.
func marks(s string) int { return strings.Count(s, string(acute)) }

// headword gives a word's written form and its stressed form from the
// export's bare and accented columns. The bare form is the written form;
// where the two differ only in letter case, the accented one's case is kept
// (Неме'тчина). Where the bare form has ё and the accented one е, the ё is
// put back into the stressed form (a mark on that е goes: ё carries the
// stress); when the mark stands on another vowel, the two columns disagree
// and the stressed form is the bare one, unmarked (ё shows the stress).
func headword(bare, accented string, st *stressStats) (written, stress string) {
	stress = stressed(accented, st)
	p := []rune(plain(stress))
	b := []rune(bare)
	if len(p) != len(b) {
		return bare, stress
	}
	caseDiff, yo := false, false
	for i := range b {
		switch {
		case b[i] == p[i]:
		case isYo(b[i]) && (p[i] == 'е' || p[i] == 'Е'):
			yo = true
		case unicode.ToLower(b[i]) == unicode.ToLower(p[i]):
			caseDiff = true
		default:
			return bare, stress // other letters: the columns name different spellings
		}
	}
	if !yo {
		if caseDiff {
			st.caseFromAcc++
			return string(p), stress
		}
		return bare, stress
	}
	// Put ё back, letter by letter of the stressed form; the mark on the е
	// that is ё goes.
	sr := []rune(stress)
	out := make([]rune, 0, len(sr))
	bi := 0
	for i := 0; i < len(sr); i++ {
		r := sr[i]
		if r == acute {
			out = append(out, r)
			continue
		}
		if isYo(b[bi]) && !isYo(r) {
			r = b[bi]
			if i+1 < len(sr) && sr[i+1] == acute {
				i++
				st.marks--
			}
		}
		out = append(out, r)
		bi++
	}
	if n := marks(string(out)); n > 0 {
		// A mark on another vowel than the ё: the columns disagree.
		st.conflicts++
		st.marks -= n
		return bare, bare
	}
	st.yoRestored++
	return bare, string(out)
}

// cleanForm normalises one form of the export before its stress is read:
// wiki brackets ([[са'мый]]) and one pair of enclosing round brackets (an
// optional form: (до'лжною)) go; a grave accent (ѐ, ѝ, or a backtick after
// a vowel, or a combining grave U+0300) is the export's secondary stress and goes, except in a form with
// no apostrophe at all, where it is the stress (поднакопѝть). ok is false
// for a form that is then not Russian letters, apostrophes, spaces and
// hyphens (Latin look-alikes, notes, $, =>, _), which the build leaves out.
func cleanForm(src string) (string, bool) {
	s := strings.NewReplacer("[[", "", "]]", "").Replace(strings.TrimSpace(src))
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	if strings.ContainsRune(s, sourceMark) {
		s = strings.NewReplacer("ѐ", "е", "ѝ", "и", "`", "", combiningGrave, "").Replace(s)
	} else {
		s = strings.NewReplacer("ѐ", "е'", "ѝ", "и'", "`", "'", combiningGrave, "'").Replace(s)
	}
	if s == "" {
		return "", false
	}
	letters := 0
	for _, r := range s {
		switch {
		case isRussianLetter(r):
			letters++
		case r == sourceMark || r == ' ' || r == '-':
		default:
			return "", false
		}
	}
	return s, letters > 0
}

// isRussianLetter: а-я, ё and their capitals (not і, ї, є, ґ or ў).
func isRussianLetter(r rune) bool {
	return (r >= 'а' && r <= 'я') || (r >= 'А' && r <= 'Я') || r == 'ё' || r == 'Ё'
}
