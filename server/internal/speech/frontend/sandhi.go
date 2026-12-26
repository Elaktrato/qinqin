package frontend

// The spoken tones of a Mandarin reading (docs/contracts/tones/README.md,
// tones/sandhi.json): a Go port of the web's spokenTones
// (apps/web/src/lib/exercises/toneSandhi.ts), so the natural voice speaks
// the tones the tone card grades. qinqin's own code (AGPL-3.0-or-later), not part of the
// misaki port.

// SandhiSyllable is one syllable as the rules see it.
type SandhiSyllable struct {
	// Char is its Han character, or "" when the written form is not one Han
	// character per syllable.
	Char string
	// Plain is the syllable without its tone (bu, yi).
	Plain string
	// Tone is its citation tone, 1–5 (5 neutral).
	Tone int
}

// sandhiNumerals are the characters next to which 一 is a number read out
// and keeps its 1st tone (sandhi.json numerals).
var sandhiNumerals = map[string]bool{
	"〇": true, "零": true, "一": true, "二": true, "三": true, "四": true, "五": true,
	"六": true, "七": true, "八": true, "九": true, "十": true, "两": true, "兩": true,
}

// sandhiOrdinalBefore are the characters after which 一 is an ordinal
// (sandhi.json ordinalBefore).
var sandhiOrdinalBefore = map[string]bool{"第": true, "初": true}

func isBu(s SandhiSyllable) bool { return s.Char == "不" && s.Plain == "bu" && s.Tone == 4 }
func isYi(s SandhiSyllable) bool { return s.Char == "一" && s.Plain == "yi" && s.Tone == 1 }

// wordOf gives the word index of each syllable from syllable counts per
// word; one word when they do not add up.
func wordOf(count int, words []int) []int {
	out := make([]int, count)
	sum := 0
	for _, n := range words {
		if n <= 0 {
			return out
		}
		sum += n
	}
	if words == nil || sum != count {
		return out
	}
	i := 0
	for w, n := range words {
		for range n {
			out[i] = w
			i++
		}
	}
	return out
}

func yiTone(s []SandhiSyllable, i int) int {
	if i+1 >= len(s) || s[i+1].Tone == 5 {
		return 1
	}
	next := s[i+1]
	before := ""
	if i > 0 {
		before = s[i-1].Char
	}
	if sandhiOrdinalBefore[before] || sandhiNumerals[before] || sandhiNumerals[next.Char] {
		return 1
	}
	if next.Tone == 4 {
		return 2
	}
	return 4
}

// SpokenTones gives the tone each syllable is spoken with: 不 before a 4th
// tone is 2; 一 is 2 before a 4th tone and 4 before tones 1–3 (it stays 1
// alone, at the end, before a neutral tone, as an ordinal and next to a
// numeral); a 3rd tone before a 3rd tone is 2, right to left — inside a word
// against the next citation tone, across a word boundary (words: syllable
// counts per word) against the next spoken tone.
func SpokenTones(s []SandhiSyllable, words []int) []int {
	spoken := make([]int, len(s))
	for i, syl := range s {
		switch {
		case isBu(syl):
			spoken[i] = 4
			if i+1 < len(s) && s[i+1].Tone == 4 {
				spoken[i] = 2
			}
		case isYi(syl):
			spoken[i] = yiTone(s, i)
		default:
			spoken[i] = syl.Tone
		}
	}
	word := wordOf(len(s), words)
	for i := len(s) - 2; i >= 0; i-- {
		if s[i].Tone != 3 {
			continue
		}
		following := spoken[i+1]
		if word[i] == word[i+1] {
			following = s[i+1].Tone
		}
		spoken[i] = 3
		if following == 3 {
			spoken[i] = 2
		}
	}
	return spoken
}
