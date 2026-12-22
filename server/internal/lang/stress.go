package lang

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Russian stress marks (#709, docs/contracts/languages/stress.json; plan
// ruling 8.4): the stressed form is Russian's reading, written in the word
// with a combining acute (U+0301) after the stressed vowel. Search and typed
// answers ignore the marks and take е for ё (FoldPlain). The web port is
// apps/web/src/lib/languages/stress.ts.

const (
	acute = '\u0301' // the stress mark
	grave = '\u0300' // secondary stress in some sources
)

// russianVowels are the vowels a stress mark may follow.
const russianVowels = "аеёиоуыэюяАЕЁИОУЫЭЮЯ"

func isRussianVowel(r rune) bool { return strings.ContainsRune(russianVowels, r) }

// inWord: the runes a word of MarkStress is made of.
func inWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.Is(unicode.Mn, r) || r == '\'' || r == '-'
}

// MarkStress writes a source's stress notation as marks: an apostrophe
// after the stressed vowel (OpenRussian's молоко') becomes U+0301 after it,
// and a mark already given counts the same. Per word, a word of one vowel
// and ё get no mark (ё is always stressed), two marks stay (variant
// stress), and a vowel marked twice gets one. An apostrophe after anything
// but a vowel stays (д'Артаньян). The result is NFC.
func MarkStress(s string) string {
	runes := []rune(norm.NFC.String(s))
	var b strings.Builder
	for i := 0; i < len(runes); {
		if !inWord(runes[i]) {
			b.WriteRune(runes[i])
			i++
			continue
		}
		j := i
		for j < len(runes) && inWord(runes[j]) {
			j++
		}
		markWord(&b, runes[i:j])
		i = j
	}
	return b.String()
}

// markWord writes one word of MarkStress.
func markWord(b *strings.Builder, word []rune) {
	out := make([]rune, 0, len(word))
	marked := map[int]bool{} // index in out of a marked vowel
	vowels := 0
	last := -1 // the index in out of the vowel the next mark would follow
	for _, r := range word {
		switch {
		case (r == '\'' || r == acute) && last >= 0:
			marked[last] = true
		case unicode.Is(unicode.Mn, r):
			out = append(out, r) // another mark of the letter before
		default:
			last = -1
			if isRussianVowel(r) {
				vowels++
				last = len(out)
			}
			out = append(out, r)
		}
	}
	for i, r := range out {
		b.WriteRune(r)
		if marked[i] && vowels > 1 && r != 'ё' && r != 'Ё' {
			b.WriteRune(acute)
		}
	}
}

// StripStress removes the stress marks: U+0301 and U+0300 on a Cyrillic
// letter, also inside a composed letter (ѐ is е). ё and й stay; marks on
// another script stay (café). The result is NFC.
func StripStress(s string) string {
	var b strings.Builder
	base := rune(-1)
	// Invalid UTF-8 first becomes U+FFFD: NFD leaves the text after an invalid byte as it is, so a letter there would
	// keep its composed stress mark (Ѐ) until a second call.
	for _, r := range norm.NFD.String(strings.ToValidUTF8(s, "\uFFFD")) {
		if r == acute || r == grave {
			if base >= 0 && unicode.Is(unicode.Cyrillic, base) {
				continue
			}
		} else if !unicode.Is(unicode.Mn, r) {
			base = r
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// WithoutWrittenReading is text an AI wrote in language without the reading
// the language writes in the word (Russian stress marks, #728): the marks the
// app shows come from the dictionaries and the form index (R7), never from a
// model. Any other language is unchanged.
func WithoutWrittenReading(language, s string) string {
	if !ProfileOf(language).StressReading() {
		return s
	}
	return StripStress(s)
}

// FoldStressYo is what Russian search and typed answers compare: the stress
// marks stripped and ё written е (Ё as Е). Case is unchanged.
func FoldStressYo(s string) string {
	return foldYo(StripStress(s))
}

var yoReplacer = strings.NewReplacer("ё", "е", "Ё", "Е")

func foldYo(s string) string { return yoReplacer.Replace(s) }

// FoldPlain folds s as language's profile says (Profile.Folding): stress
// marks stripped (FoldStress), ё as е (FoldYo). A language without them
// (German: its umlauts are other spellings, WrittenSpellings) is unchanged.
func FoldPlain(language, s string) string {
	p := ProfileOf(language)
	if p.Folds(FoldStress) {
		s = StripStress(s)
	}
	if p.Folds(FoldYo) {
		s = foldYo(s)
	}
	return s
}

// ApplyStress writes the stress marks of stressed into text, which spells
// the same word or words without them (docs/contracts/languages/stress.json,
// apply; #719): the letters must be equal rune by rune once stressed's marks
// are stripped and both are lower-cased, so the case of text stays (Стали
// takes ста́ли's mark as Ста́ли), but ё and е differ. Only U+0301 marks are
// written (a grave, or a composed ѐ, is secondary stress). It reports false
// when they do not spell the same, or text has stress marks of its own.
func ApplyStress(text, stressed string) (string, bool) {
	vowels, ok := StressedVowels(text, stressed)
	if !ok {
		return "", false
	}
	runes := []rune(norm.NFC.String(text))
	var b strings.Builder
	k := 0
	for i, r := range runes {
		b.WriteRune(r)
		if k < len(vowels) && vowels[k] == i {
			b.WriteRune(acute)
			k++
		}
	}
	return norm.NFC.String(b.String()), true
}

// StressedVowels is ApplyStress's answer as the code-point indices in text
// (NFC) of the letters stressed marks, in order.
func StressedVowels(text, stressed string) ([]int, bool) {
	t := []rune(norm.NFC.String(text))
	if StripStress(text) != string(t) {
		return nil, false
	}
	plain := []rune(StripStress(stressed))
	if len(plain) != len(t) {
		return nil, false
	}
	for i := range t {
		if unicode.ToLower(t[i]) != unicode.ToLower(plain[i]) {
			return nil, false
		}
	}
	vowels := []int{}
	i := -1           // the index in plain of the last rune kept
	cyrillic := false // whether the last letter (not a mark) is Cyrillic
	for _, r := range norm.NFC.String(stressed) {
		switch {
		case (r == acute || r == grave) && cyrillic:
			// a stress mark: StripStress drops it
			if r == acute && i >= 0 && (len(vowels) == 0 || vowels[len(vowels)-1] != i) {
				vowels = append(vowels, i)
			}
		default:
			i++
			if !unicode.Is(unicode.Mn, r) {
				cyrillic = unicode.Is(unicode.Cyrillic, r)
			}
		}
	}
	if i != len(plain)-1 {
		return nil, false
	}
	return vowels, true
}
