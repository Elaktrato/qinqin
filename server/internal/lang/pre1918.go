package lang

import (
	"slices"
	"strings"
	"unicode"
)

// Russian spelling from before the 1918 reform. Most Russian books on Project
// Gutenberg and in other public-domain libraries were printed before it: they
// write хлѣбъ for хлеб, Россія for Россия, каѳедра for кафедра, міръ for
// мир, новаго for нового, добрыя for добрые, разсказъ for рассказ. A word of
// such a text that no entry matches as written is looked up by the spellings
// OlderSpellings gives (lookup.Parts), as in Portuguese.

// preReformLetters are the letters the reform replaced, by today's letter.
var preReformLetters = map[rune]rune{
	'ѣ': 'е', 'Ѣ': 'Е',
	'і': 'и', 'І': 'И',
	'ѳ': 'ф', 'Ѳ': 'Ф',
	'ѵ': 'и', 'Ѵ': 'И',
}

// preReformWords are the words whose ѣ became и, or whose ending the reform
// wrote otherwise: the feminine plural онѣ and однѣ, and the genitive ея.
var preReformWords = map[string]string{
	"онѣ": "они", "однѣ": "одни", "однѣхъ": "одних", "однѣмъ": "одним", "однѣми": "одними",
	"ея": "её", "нея": "неё",
}

// preReformEndings are the adjective and pronoun endings the reform wrote
// otherwise, each with today's endings in the order they are tried: the
// genitive singular -аго, -яго (новаго is нового, хорошаго хорошего, синяго
// синего) and the feminine and neuter plural -ыя, -ия (новыя is новые, синія
// синие).
var preReformEndings = []struct {
	old     string
	current []string
}{
	{"аго", []string{"ого", "его"}},
	{"яго", []string{"его"}},
	{"ыя", []string{"ые"}},
	{"ия", []string{"ие"}},
}

// zPrefixes are the prefixes the older spelling wrote with з before every
// voiceless consonant, where today's writes с (безполезный is бесполезный,
// обезпеченіе обеспечение, черезчуръ чересчур). Other prefixes (воз, вз, из,
// низ, раз, роз) kept з only before с, anywhere in the word (разсказъ is
// рассказ, предразсудокъ предрассудок): modernPrefix writes every зс as сс,
// a pair today's spelling never has. расходъ and испугъ were already written
// with с, and возка, низко are words of today.
var zPrefixes = []string{"обез", "без", "чрез", "через"}

// voiceless are the consonants before which без's з is written с.
const voiceless = "кпстфхцчшщ"

// russianModernSpellings returns the spellings of today a word printed before
// the 1918 reform may stand for, each letter keeping its case: first the word
// with ѣ, і, ѳ, ѵ written е, и, ф, и (a Latin i in a Cyrillic word, as some
// digitised books have it, written и too) and a ъ at its end or before a
// hyphen dropped (modernLetters: хлѣбъ is хлеб); a word of preReformWords
// (онѣ is они); then that spelling with its ending (preReformEndings) and its
// prefix's з (zPrefixes) written as today, each and both. Never s itself, at
// most maxOlderSpellings; none for a word without a Cyrillic letter. Some are
// not words, so a caller tries them only when s itself matched nothing.
func russianModernSpellings(s string) []string {
	if !hasCyrillic(s) || strings.ContainsAny(strings.ToLower(s), "їєґў") {
		// A Ukrainian or Belarusian word quoted in a Russian book (Київ)
		// is no older Russian spelling.
		return nil
	}
	var out []string
	add := func(c string) {
		if c != "" && c != s && !strings.ContainsRune(c, ' ') && !slices.Contains(out, c) && len(out) < maxOlderSpellings {
			out = append(out, c)
		}
	}
	if w, ok := preReformWords[strings.ToLower(s)]; ok {
		add(likeCase(w, s))
	}
	base := modernLetters(s)
	add(base)
	ended := modernEndings(base, base != s, unicode.IsUpper([]rune(s)[0]))
	for _, e := range ended {
		add(e)
	}
	for _, c := range append([]string{base}, ended...) {
		add(modernPrefix(c))
	}
	return out
}

// PreReformSearchSpellings returns, in a language whose profile folds
// pre1918 (Russian), the spellings of today a search query printed before
// the 1918 reform may stand for: those russianModernSpellings gives the query
// without stress marks and in lower case (Хлѣбъ is хлеб), then each with its
// other written spellings (WrittenSpellings: capitalised, е and ё as each
// other), taken in turns, so the е and ё spellings of a first one that is no
// word (обезпечение) leave room for the next one's (Обеспечение). The lower-case
// pass reads a capitalised query without an older letter too (Новаго is
// нового): a search has no sentence to tell a name by. Never the query itself, at most maxSpellings; none in another
// language. Some are not words, so search tries them only when no tier
// before found one (lexicon.Store.Search; the device's copy is
// apps/web/src/lib/offline/pre1918.ts).
func PreReformSearchSpellings(language, query string) []string {
	if !ProfileOf(language).Folds(FoldPre1918) || query == "" {
		return nil
	}
	plain := StripStress(query)
	var bases []string
	for _, s := range []string{plain, strings.ToLower(plain)} {
		for _, c := range russianModernSpellings(s) {
			if !slices.Contains(bases, c) {
				bases = append(bases, c)
			}
		}
	}
	out := []string{}
	add := func(c string) {
		if c != query && !slices.Contains(out, c) && len(out) < maxSpellings {
			out = append(out, c)
		}
	}
	for _, c := range bases {
		add(c)
	}
	written := make([][]string, len(bases))
	for i, c := range bases {
		written[i] = WrittenSpellings(language, c)
	}
	for turn, more := 0, true; more; turn++ {
		more = false
		for _, ws := range written {
			if turn < len(ws) {
				add(ws[turn])
				more = true
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// PreReformLetters reports whether s, in a language whose profile folds
// pre1918 (Russian), has a letter only a spelling from before the 1918 reform
// writes (modernLetters changes it: Россія, Петръ), so it is no name of
// today's spelling or another language.
func PreReformLetters(language, s string) bool {
	return ProfileOf(language).Folds(FoldPre1918) && hasCyrillic(s) && modernLetters(s) != s
}

// modernLetters is s with the letters of preReformLetters written as today,
// a Latin i or I in a Cyrillic word written и or И, and a ъ that ends
// the word or comes before a hyphen dropped.
func modernLetters(s string) string {
	runes := []rune(s)
	var b strings.Builder
	for i, r := range runes {
		if m, ok := preReformLetters[r]; ok {
			b.WriteRune(m)
			continue
		}
		if (r == 'i' || r == 'I') && latinIInCyrillic(runes, i) {
			b.WriteRune(withCase('и', r))
			continue
		}
		if (r == 'ъ' || r == 'Ъ') && i > 0 && (i+1 == len(runes) || joinerRune(runes[i+1])) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// modernEndings are s with its ending of preReformEndings written as today,
// in the order given; none when it has none or nothing comes before it. The
// ending -ия only when marked (the word had a letter of the older spelling:
// синія), since здания and знания are words of today; any ending only after
// at least two letters (саго stays, not сего) and, in a capitalised word,
// only when marked (Живаго is a name, not живого; a search query is read in
// lower case too: PreReformSearchSpellings).
func modernEndings(s string, marked, capital bool) []string {
	runes := []rune(s)
	lower := []rune(strings.ToLower(s))
	if capital && !marked {
		return nil
	}
	for _, e := range preReformEndings {
		if e.old == "ия" && !marked {
			continue
		}
		old := []rune(e.old)
		if len(lower) < len(old)+2 || string(lower[len(lower)-len(old):]) != e.old {
			continue
		}
		stem := runes[:len(runes)-len(old)]
		var out []string
		for _, c := range e.current {
			var b strings.Builder
			b.WriteString(string(stem))
			for j, r := range []rune(c) {
				b.WriteRune(withCase(r, runes[len(stem)+j]))
			}
			out = append(out, b.String())
		}
		return out
	}
	return nil
}

// modernPrefix is s with each з before с written с (зс is сс), and the з of a
// prefix of zPrefixes, at the start or after не, written с before a voiceless
// consonant; s itself when it has none.
func modernPrefix(s string) string {
	runes := []rune(s)
	lower := []rune(strings.ToLower(s))
	out := slices.Clone(runes)
	for i := 0; i+1 < len(lower); i++ {
		if lower[i] == 'з' && lower[i+1] == 'с' {
			out[i] = withCase('с', runes[i])
		}
	}
	starts := []int{0}
	if strings.HasPrefix(string(lower), "не") {
		starts = append(starts, 2)
	}
	for _, at := range starts {
		rest := string(lower[at:])
		for _, p := range zPrefixes {
			n := len([]rune(p))
			if strings.HasPrefix(rest, p) && len(lower) > at+n+1 && strings.ContainsRune(voiceless, lower[at+n]) {
				out[at+n-1] = withCase('с', runes[at+n-1])
				return string(out)
			}
		}
	}
	return string(out)
}

// likeCase is w with each letter in the case of like's letter at its place
// (Онѣ gives Они, ОНѢ ОНИ); w and like have as many letters.
func likeCase(w, like string) string {
	lr := []rune(like)
	wr := []rune(w)
	for i := range wr {
		if i < len(lr) {
			wr[i] = withCase(wr[i], lr[i])
		}
	}
	return string(wr)
}

// latinIInCyrillic reports whether the letter at i stands beside a Cyrillic
// letter, before and after it or at a word's edge (Россiя, iюня).
func latinIInCyrillic(runes []rune, i int) bool {
	cyr := func(j int) bool { return j >= 0 && j < len(runes) && unicode.Is(unicode.Cyrillic, runes[j]) }
	edge := func(j int) bool { return j < 0 || j >= len(runes) || !unicode.IsLetter(runes[j]) }
	return cyr(i-1) && (cyr(i+1) || edge(i+1)) || edge(i-1) && cyr(i+1)
}

// hasCyrillic reports whether s has a Cyrillic letter.
func hasCyrillic(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Cyrillic, r) {
			return true
		}
	}
	return false
}

// joinerRune reports whether r joins two parts of one word: a hyphen or a
// non-breaking hyphen (какъ-то).
func joinerRune(r rune) bool {
	return r == '-' || r == '\u2011'
}
