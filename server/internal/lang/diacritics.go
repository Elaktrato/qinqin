package lang

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Portuguese folding (#735, docs/contracts/languages/diacritics.json;
// Portuguese plan rulings 8.5 and 8.6). A learner types cafe for café and
// acao for ação, and a text or a learner from before the 1990 spelling
// agreement writes acção for ação and óptimo for ótimo. Search finds the
// word either way (lexicon.Search: a form's key FormFold, and
// CurrentSpellings when the query finds no word as typed); typed answers
// take the same folding on the device (apps/web/src/lib/languages/
// typedSpelling.ts), which also keeps the marks that tell two words apart
// (avô/avó). The web port is apps/web/src/lib/languages/diacritics.ts.

// maxCurrentSpellings caps the current spellings of one query.
const maxCurrentSpellings = 8

// strippedMark reports whether r is one of the marks StripDiacritics removes
// from a Latin letter: acute, grave, circumflex, tilde, diaeresis, cedilla.
func strippedMark(r rune) bool {
	switch r {
	case '\u0301', '\u0300', '\u0302', '\u0303', '\u0308', '\u0327':
		return true
	}
	return false
}

// StripDiacritics removes the acute, grave, circumflex, tilde, diaeresis
// and cedilla of every Latin letter, composed or written after it (café,
// cafe + U+0301 and ç all lose them); case is kept, marks on other scripts
// stay (ё, й). The result is NFC.
func StripDiacritics(s string) string {
	var b strings.Builder
	latin := false // the base letter the next marks belong to is Latin
	for _, r := range norm.NFD.String(s) {
		if unicode.Is(unicode.Mn, r) {
			if latin && strippedMark(r) {
				continue
			}
		} else {
			latin = unicode.Is(unicode.Latin, r)
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// FormFold is the key a written form is searched by in a language whose
// profile folds diacritics (Portuguese): lower case without marks (Café is
// cafe, ação acao). Empty in any other language: its forms have no key.
func FormFold(language, text string) string {
	if !ProfileOf(language).Folds(FoldDiacritics) {
		return ""
	}
	return StripDiacritics(strings.ToLower(text))
}

// CurrentSpellings returns, in a language whose profile folds ao1990
// (Portuguese), the current spellings a spelling from before the 1990
// agreement may stand for: a c or p after a vowel and before c, ç or t was
// silent and is no longer written (acção is ação, óptimo ótimo, accionar
// acionar). Each such letter is dropped or kept on its own: the spelling
// with every one dropped first, then the others with more dropped before
// fewer, never s itself, at most maxCurrentSpellings. Some are not words
// (pacto gives pato), so a caller tries them only when s itself is not one.
func CurrentSpellings(language, s string) []string {
	if !ProfileOf(language).Folds(FoldAO1990) || s == "" {
		return nil
	}
	runes := []rune(s)
	var silent []int // the indexes of the letters that may be dropped
	for i := 1; i+1 < len(runes); i++ {
		if silentConsonant(runes[i-1], runes[i], runes[i+1]) {
			silent = append(silent, i)
		}
	}
	if len(silent) == 0 {
		return nil
	}
	// Every subset of the droppable letters but the empty one (s itself),
	// by the number dropped, most first; within a number in the order the
	// bits count (the first letters dropped first). The letters are few:
	// a longer run is cut at the cap's worth of them.
	n := min(len(silent), maxCurrentSpellings)
	type pick struct{ mask, dropped int }
	var picks []pick
	for mask := 1; mask < 1<<n; mask++ {
		picks = append(picks, pick{mask, bitCount(mask)})
	}
	var out []string
	for dropped := n; dropped >= 1 && len(out) < maxCurrentSpellings; dropped-- {
		for _, p := range picks {
			if p.dropped != dropped || len(out) == maxCurrentSpellings {
				continue
			}
			var b strings.Builder
			k := 0
			for i, r := range runes {
				if k < n && silent[k] == i {
					k++
					if p.mask&(1<<(k-1)) != 0 {
						continue
					}
				}
				b.WriteRune(r)
			}
			out = append(out, b.String())
		}
	}
	return out
}

// silentConsonant reports whether cur, between prev and next, is a c or p
// the 1990 agreement no longer writes: after a vowel, before c, ç or t.
func silentConsonant(prev, cur, next rune) bool {
	c := unicode.ToLower(cur)
	if c != 'c' && c != 'p' {
		return false
	}
	switch unicode.ToLower(next) {
	case 'c', 'ç', 't':
	default:
		return false
	}
	base, _ := utf8.DecodeRuneInString(StripDiacritics(string(unicode.ToLower(prev))))
	return strings.ContainsRune("aeiou", base)
}

// bitCount is the number of set bits of m.
func bitCount(m int) int {
	n := 0
	for ; m != 0; m &= m - 1 {
		n++
	}
	return n
}
