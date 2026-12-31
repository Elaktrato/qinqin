package lang

import (
	"slices"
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
// from a Latin letter: acute, grave, circumflex, tilde, diaeresis, cedilla,
// and Lithuanian's ogonek, caron, dot above and macron (ą č ė ū, #206: a
// learner without a Lithuanian keyboard types zmogus for žmogus).
func strippedMark(r rune) bool {
	switch r {
	case '\u0301', '\u0300', '\u0302', '\u0303', '\u0308', '\u0327', '\u0328', '\u030C', '\u0307', '\u0304':
		return true
	}
	return false
}

// ligatures are the Latin ligatures StripDiacritics writes as two letters.
var ligatures = map[rune]string{'œ': "oe", 'Œ': "Oe", 'æ': "ae", 'Æ': "Ae"}

// StripDiacritics removes the acute, grave, circumflex, tilde, diaeresis,
// cedilla, ogonek, caron, dot above and macron of every Latin letter, composed or written after it (café,
// cafe + U+0301 and ç all lose them), and writes the ligatures œ and æ as
// the two letters a learner types (French cœur is coeur, ex æquo ex aequo);
// case is kept, marks on other scripts stay (ё, й). The result is NFC.
func StripDiacritics(s string) string {
	var b strings.Builder
	latin := false // the base letter the next marks belong to is Latin
	// Invalid UTF-8 first becomes U+FFFD, as in StripStress: NFD leaves the text after an invalid byte as it is, so a
	// letter there would keep its composed mark (ó) until a second call.
	for _, r := range norm.NFD.String(strings.ToValidUTF8(s, "\uFFFD")) {
		if unicode.Is(unicode.Mn, r) {
			if latin && strippedMark(r) {
				continue
			}
		} else {
			latin = unicode.Is(unicode.Latin, r)
			if two, ok := ligatures[r]; ok {
				b.WriteString(two)
				continue
			}
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// FormFold is the key a written form is searched by in a language whose
// profile folds diacritics (Portuguese, Lithuanian): lower case without
// marks (Café is cafe, ação acao, žmogùs zmogus). Empty in any other
// language: its forms have no key but their own search key (FormKey).
func FormFold(language, text string) string {
	if !ProfileOf(language).Folds(FoldDiacritics) {
		return ""
	}
	return StripDiacritics(strings.ToLower(text))
}

// FormKey is the search key a written form is stored with (forms.fold):
// FormFold, and in Korean (FoldHangul, #209) the form's Revised
// Romanization (HangulSearchKey: 사람 is saram), which only search reads.
// The other readers of FormFold (the older spellings, the typed-answer
// partners) mean the folding of marks, which Korean has none of.
func FormKey(language, text string) string {
	if ProfileOf(language).Folds(FoldHangul) {
		return HangulSearchKey(text)
	}
	return FormFold(language, text)
}

// QueryFold is the key search looks a query up by among the forms' keys
// (FormKey): the query's own FormFold, except in Korean, where only a query
// typed in Latin letters is looked up by its romanization (HangulQueryKey:
// saram finds 사람); a Hangul query is matched as written, so 사 does not
// find every form whose romanization begins with sa.
func QueryFold(language, query string) string {
	if ProfileOf(language).Folds(FoldHangul) {
		return HangulQueryKey(query)
	}
	return FormFold(language, query)
}

// CurrentSpellings returns, in a language whose profile folds ao1990
// (Portuguese), the current spellings a spelling from before the 1990
// agreement may stand for: a c or p after a vowel and before c, ç or t was
// silent and is no longer written (acção is ação, óptimo ótimo, accionar
// acionar). Each such letter is dropped or kept on its own: the spelling
// with every one dropped first, then the others with more dropped before
// fewer. Then the spelling without the hyphens the agreement dropped
// (hyphenSpelling: fim-de-semana is fim de semana, auto-estrada autoestrada,
// #741) and its own silent letters dropped. Never s itself, at most
// maxCurrentSpellings. Some are not words (pacto gives pato, cor-de-rosa cor
// de rosa), so a caller tries them only when s itself is not one.
func CurrentSpellings(language, s string) []string {
	if !ProfileOf(language).Folds(FoldAO1990) || s == "" {
		return nil
	}
	out := silentSpellings(s, maxCurrentSpellings)
	if joined := hyphenSpelling(s); joined != "" && joined != s && len(out) < maxCurrentSpellings {
		out = append(out, joined)
		out = append(out, silentSpellings(joined, maxCurrentSpellings-len(out))...)
	}
	return out
}

// silentSpellings is s with its silent c and p dropped (CurrentSpellings'
// first rule), more dropped first, at most max.
func silentSpellings(s string, max int) []string {
	runes := []rune(s)
	var silent []int // the indexes of the letters that may be dropped
	for i := 1; i+1 < len(runes); i++ {
		if silentConsonant(runes[i-1], runes[i], runes[i+1]) {
			silent = append(silent, i)
		}
	}
	if len(silent) == 0 || max <= 0 {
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
	for dropped := n; dropped >= 1 && len(out) < max; dropped-- {
		for _, p := range picks {
			if p.dropped != dropped || len(out) == max {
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

// The words that link the parts of a compound the 1990 agreement writes
// without hyphens (fim de semana, dia a dia), the forms of haver before de
// (hei de), and the prefixes ending in a vowel it joins to a word beginning
// with r, s or another vowel (web: languages/diacritics.ts).
var (
	hyphenLinkers = []string{"de", "da", "do", "das", "dos", "a", "à", "ao", "aos", "e", "em", "no", "na", "com", "sem", "que"}
	haverForms    = []string{"hei", "hás", "há", "heis", "hão"}
	joinPrefixes  = []string{"ante", "anti", "arqui", "auto", "contra", "extra", "infra", "intra", "macro", "micro", "mini",
		"multi", "neo", "pluri", "proto", "pseudo", "retro", "semi", "supra", "tele", "ultra", "agro", "aero", "eletro", "hidro",
		"foto", "geo", "bio", "radio", "socio", "poli", "mono", "co"}
)

// hyphenWords are older spellings the rules of hyphenSpelling do not give
// (teacher review): pára- compounds, manda-chuva, sócio-económico.
var hyphenWords = map[string]string{
	"pára-quedas": "paraquedas", "pára-quedista": "paraquedista", "pára-choques": "para-choques",
	"pára-brisas": "para-brisas", "pára-raios": "para-raios", "pára-lamas": "para-lamas",
	"manda-chuva": "mandachuva", "sócio-económico": "socioeconómico",
}

// hyphenSpelling is the spelling the 1990 agreement gives a word it no
// longer hyphenates, "" for none: one of hyphenWords (pára-quedas:
// paraquedas, its first letter's case kept); a compound with a linking word loses its
// hyphens (fim-de-semana: fim de semana), haver and de too (hei-de: hei de);
// a prefix ending in a vowel joins a word beginning with another vowel
// (auto-estrada: autoestrada) or with r or s, doubled (contra-regra:
// contrarregra), and co any word but one beginning with h (co-autor:
// coautor, co-herdeiro). The same vowel, an h or another prefix keeps it.
func hyphenSpelling(s string) string {
	if to, ok := hyphenWords[strings.ToLower(s)]; ok {
		if first, _ := utf8.DecodeRuneInString(s); unicode.IsUpper(first) {
			r := []rune(to)
			r[0] = unicode.ToUpper(r[0])
			return string(r)
		}
		return to
	}
	parts := strings.Split(s, "-")
	if len(parts) < 2 || slices.Contains(parts, "") {
		return ""
	}
	lower := make([]string, len(parts))
	for i, p := range parts {
		lower[i] = strings.ToLower(p)
	}
	switch {
	case len(parts) == 2 && lower[1] == "de" && slices.Contains(haverForms, lower[0]):
		return strings.Join(parts, " ")
	case len(parts) >= 3 && slices.ContainsFunc(lower[1:len(lower)-1], func(p string) bool { return slices.Contains(hyphenLinkers, p) }):
		return strings.Join(parts, " ")
	case len(parts) != 2 || !slices.Contains(joinPrefixes, lower[0]):
		return ""
	}
	first, _ := utf8.DecodeRuneInString(StripDiacritics(lower[1]))
	last, _ := utf8.DecodeLastRuneInString(lower[0])
	second, _ := utf8.DecodeRuneInString(parts[1])
	switch {
	case first == 'r' || first == 's':
		return parts[0] + string(second) + parts[1]
	case strings.ContainsRune("aeiou", first) && (first != last || lower[0] == "co"):
		return parts[0] + parts[1]
	}
	return ""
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
