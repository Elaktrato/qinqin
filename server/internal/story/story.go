// Package story checks a story the AI wrote around the learner's due words
// (docs/contracts/story/) before it becomes a book: the shapes and lengths,
// and which of the words the story really uses. Nothing here is stored.
package story

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/lang"
)

// Limits of a checked story.
const (
	MaxTitleRunes            = 60
	MaxTitleTranslationRunes = 120
	MaxParagraphs            = 12
	// MaxTextRunes caps the whole story; the paragraphs past it are dropped
	// (a single one is cut).
	MaxTextRunes = 4000
	// fallbackTitleRunes is how much of the story names it when the model
	// wrote no title.
	fallbackTitleRunes = 20
)

// Story is a checked story. Used are the words the story uses and Missed the
// others, both as the request gave them and in its order.
type Story struct {
	Title            string
	TitleTranslation string
	Paragraphs       []string
	Used, Missed     []string
}

// line is s on one line: control characters (line breaks included) and
// invalid bytes become spaces, every run of white space one space, trimmed.
func line(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError || r == '\uFEFF' {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func capRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n]))
	}
	return s
}

// Paragraphs cleans the paragraphs: each on one line, the empty ones
// dropped, at most MaxParagraphs, and no more than MaxTextRunes in all.
func Paragraphs(in []string) []string {
	var out []string
	total := 0
	for _, p := range in {
		p = line(p)
		if p == "" {
			continue
		}
		if len(out) == MaxParagraphs {
			break
		}
		n := utf8.RuneCountInString(p)
		if total+n > MaxTextRunes {
			if len(out) == 0 {
				out = append(out, capRunes(p, MaxTextRunes))
			}
			break
		}
		out = append(out, p)
		total += n
	}
	return out
}

// Uses splits words into those the text uses and the others: a word is used
// when the text contains it (case ignored), or when the model named it as
// used with a form that the text contains (an inflected verb). A form only
// counts for a word the request gave (formCounts), so a form the model made
// up from other words is not enough. Text, words and forms are compared as
// the language folds them (lang.FoldPlain: in Russian without stress marks
// and with ё as е, #728).
func Uses(language string, words []string, text string, used []ai.StoryUse) (in, out []string) {
	fold := func(s string) string { return lang.FoldPlain(language, strings.ToLower(s)) }
	form := map[string][]string{}
	for _, u := range used {
		w, f := fold(line(u.Word)), fold(line(u.Form))
		if formCounts(w, f) {
			form[wordKey(w)] = append(form[wordKey(w)], f)
		}
	}
	// Case is ignored: a word may open a sentence.
	lower := fold(text)
	for _, w := range words {
		ok := strings.Contains(lower, fold(w))
		for _, f := range form[wordKey(fold(w))] {
			ok = ok || strings.Contains(lower, f)
		}
		if ok {
			in = append(in, w)
		} else {
			out = append(out, w)
		}
	}
	return in, out
}

// Clean checks the reply against the words asked for, in the story's
// language. It reports false for a reply without paragraphs or one that uses
// fewer than half of the words. A language that writes its reading in the word
// (Russian) loses the model's stress marks in the paragraphs and the title:
// the Reader draws stress from the dictionaries (#728).
func Clean(language string, words []string, rep ai.StoryReply) (Story, bool) {
	plain := func(s string) string { return lang.WithoutWrittenReading(language, s) }
	written := make([]string, len(rep.Paragraphs))
	for i, p := range rep.Paragraphs {
		written[i] = plain(p)
	}
	paras := Paragraphs(written)
	if len(paras) == 0 {
		return Story{}, false
	}
	text := strings.Join(paras, "\n")
	in, out := Uses(language, words, text, rep.Used)
	if 2*len(in) < len(words) {
		return Story{}, false
	}
	title := capRunes(line(plain(rep.Title)), MaxTitleRunes)
	if title == "" {
		title = capRunes(paras[0], fallbackTitleRunes)
	}
	return Story{
		Title:            title,
		TitleTranslation: capRunes(line(rep.TitleTranslation), MaxTitleTranslationRunes),
		Paragraphs:       paras,
		Used:             in,
		Missed:           out,
	}, true
}

// wordKey is how the model's "used" list is matched to the words sent: case
// ignored, and a reading in parentheses the model echoed from the prompt
// ("行く (いく)") left out.
func wordKey(w string) string {
	w = strings.ToLower(w)
	if i := strings.LastIndex(w, " ("); i > 0 && strings.HasSuffix(w, ")") {
		w = w[:i]
	}
	return w
}

// formCounts reports whether f may stand for the word w: w does not end in a
// Han character (a Chinese word or a kanji noun does not inflect, so only the
// word itself counts), f has at least two characters, and f starts with w's
// stem, the first half of w (at least one character, at most all but the last;
// case ignored): 食べた for 食べる, 行った for 行く, comió for comer, but never
// 学 for 学校 or 食 for 食べる.
func formCounts(w, f string) bool {
	wr, fr := []rune(wordKey(w)), []rune(strings.ToLower(f))
	if len(wr) == 0 || len(fr) < 2 || unicode.Is(unicode.Han, wr[len(wr)-1]) {
		return false
	}
	need := max(1, min(len(wr)-1, (len(wr)+1)/2))
	if len(fr) < need {
		return false
	}
	for i := 0; i < need; i++ {
		if fr[i] != wr[i] {
			return false
		}
	}
	return true
}
