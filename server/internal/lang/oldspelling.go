package lang

import (
	"slices"
	"strings"
	"unicode"
)

// Older Portuguese spellings in the Reader (#752, Portuguese plan P19 and the
// P1 teacher review, docs/contracts/languages/REVIEW.md). Most Portuguese books
// on Project Gutenberg predate the 1911 reform, or the 1945 and 1990 ones: they
// write pharmacia for farmácia, theatro for teatro, lyrio for lírio, elle for
// ele, acção for ação, êle for ele. A word of such a text that no entry matches
// as written is looked up by the spellings OlderSpellings gives (lookup.Parts).

// maxOlderSpellings caps the spellings of one word.
const maxOlderSpellings = 8

// doubledConsonants are the consonants an older spelling doubled where the
// current one writes one (elle, anno, effeito, commercio, attenção); rr, ss
// and cc (acção, cc before e or i) are still written.
const doubledConsonants = "bdfglmnpt"

// OlderSpellings returns, in a language whose profile folds ao1990
// (Portuguese), the spellings a word written before the reforms may stand
// for, as written first: s with ph, th and rh written f, t and r, y written i
// and a doubled consonant written once (pharmacia is farmacia, theatro
// teatro, estylo estilo, elle ele), then CurrentSpellings of s and of that
// spelling (acção is ação). Never s itself, at most maxOlderSpellings. Their
// accents may still differ from the current word's (farmacia for farmácia):
// a caller matches them by FormFold. Some are not words, so a caller tries
// them only when s itself matched nothing.
func OlderSpellings(language, s string) []string {
	if !ProfileOf(language).Folds(FoldAO1990) || s == "" {
		return nil
	}
	var out []string
	add := func(c string) {
		if c != "" && c != s && !strings.ContainsRune(c, ' ') && !slices.Contains(out, c) && len(out) < maxOlderSpellings {
			out = append(out, c)
		}
	}
	modern := etymologicalSpelling(s)
	add(modern)
	for _, c := range CurrentSpellings(language, s) {
		add(c)
	}
	if modern != s {
		for _, c := range CurrentSpellings(language, modern) {
			add(c)
		}
	}
	return out
}

// etymologicalSpelling rewrites the letters the 1911 reform dropped: ph, th
// and rh as f, t and r, y as i, and a doubled consonant of doubledConsonants
// as one. A letter keeps its case (Pharmacia is Farmacia, PHARMACIA
// FARMACIA).
func etymologicalSpelling(s string) string {
	runes := []rune(s)
	var b strings.Builder
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		lower := unicode.ToLower(r)
		var next rune
		if i+1 < len(runes) {
			next = unicode.ToLower(runes[i+1])
		}
		switch {
		case next == 'h' && (lower == 'p' || lower == 't' || lower == 'r'):
			if lower == 'p' {
				r = withCase('f', r)
			}
			b.WriteRune(r)
			i++
		case lower == 'y':
			b.WriteRune(withCase('i', r))
		case next == lower && strings.ContainsRune(doubledConsonants, lower):
			// The first of the two is dropped; the second is written on the next turn.
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// withCase is the letter lower in the case of like.
func withCase(lower, like rune) rune {
	if unicode.IsUpper(like) {
		return unicode.ToUpper(lower)
	}
	return lower
}
