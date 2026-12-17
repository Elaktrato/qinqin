package pinyin

import "strings"

// ToneQuery is a search query read for the tones it gives, letter by letter:
// its letters are those of Plain(query), and each tone sits on a letter (a
// mark) or right after one (a digit). Matching it against a reading needs
// only the reading's syllables, never a split of the query, so "sāngè"
// matches sān gè however a splitter would cut it.
type ToneQuery struct {
	letters int
	mark    map[int]int  // letter index: the tone of the mark on it
	digit   map[int]int  // letter index: the tone of the digit after it
	cut     map[int]bool // letter index: a space or apostrophe after it
}

// combiningTones are the combining marks of tones 1-4 (macron, acute,
// caron, grave), as a decomposed query writes them.
var combiningTones = map[rune]int{0x0304: 1, 0x0301: 2, 0x030C: 3, 0x0300: 4}

// ReadQueryTones reads a search query as pinyin letters with the tones it
// gives: tone marks, or digits after a syllable (1-4; 5 and 0 the neutral
// tone, "wo3men5" and "wo3men0"). ok is false when the query holds
// anything else, or gives no tone, so a toneless query ranks as before.
func ReadQueryTones(query string) (q ToneQuery, ok bool) {
	q = ToneQuery{mark: map[int]int{}, digit: map[int]int{}, cut: map[int]bool{}}
	last := func() int { return q.letters - 1 }
	toned := false
	prev := rune(0)
	for _, r := range strings.ToLower(strings.TrimSpace(query)) {
		switch {
		case r >= 'a' && r <= 'z', r == 'ü', r == 'ê':
			q.letters++
		case toneMarks[r].tone != 0:
			q.letters++
			q.mark[last()] = toneMarks[r].tone
			toned = true
		case combiningTones[r] != 0:
			if q.letters == 0 || q.mark[last()] != 0 {
				return ToneQuery{}, false
			}
			q.mark[last()] = combiningTones[r]
			toned = true
		case r == 0x0308 || r == ':': // ü written u with a diaeresis, or u:
			if prev != 'u' {
				return ToneQuery{}, false
			}
		case r == 0x0302: // ê written e with a circumflex
			if prev != 'e' {
				return ToneQuery{}, false
			}
		case r >= '0' && r <= '5':
			if q.letters == 0 || q.digit[last()] != 0 {
				return ToneQuery{}, false
			}
			tone := int(r - '0')
			if tone == 0 {
				tone = 5
			}
			q.digit[last()] = tone
			toned = true
		case r == ' ' || r == '\t' || r == '\'' || r == '’':
			if q.letters > 0 {
				q.cut[last()] = true
			}
		default:
			return ToneQuery{}, false
		}
		prev = r
	}
	return q, toned && q.letters > 0
}

// ReadingTone is one syllable of a reading: how many letters of its plain
// form (Plain) it spans, and its tone (5 the neutral one).
type ReadingTone struct {
	Letters int
	Tone    int
}

// ReadingTones reads a dictionary's pinyin reading as syllables, split as
// ToNumbered splits them; an erhua r ("nǎr", CC-CEDICT's "na3 r5") is a
// neutral syllable of one letter. ok is false when the reading is not
// pinyin.
func ReadingTones(reading string) (syls []ReadingTone, ok bool) {
	for _, tok := range strings.Fields(reading) {
		for _, part := range splitSyllables(tok) {
			letters := len(Plain(part))
			if isErhua(part) {
				syls = append(syls, ReadingTone{letters, 5})
				continue
			}
			syl, err := parse(part)
			if err != nil || letters == 0 {
				return nil, false
			}
			tone := syl.tone
			if tone == 0 {
				tone = 5
			}
			syls = append(syls, ReadingTone{letters, tone})
		}
	}
	return syls, len(syls) > 0
}

// MatchTones reports whether a reading has the tones a query gives, the
// query's letters being the reading's plain form (prefix: its start). Each
// syllable the query covers takes the tone of a mark on its letters or a
// digit after its last letter, or any tone when the query gives none; a
// digit, space or apostrophe inside a syllable, or a tone on a syllable the
// query only starts ("ma3" against mǎi), is no match.
func MatchTones(q ToneQuery, reading []ReadingTone, prefix bool) bool {
	total := 0
	for _, s := range reading {
		total += s.Letters
	}
	if total < q.letters || (!prefix && total != q.letters) {
		return false
	}
	start := 0
	for _, s := range reading {
		if start >= q.letters {
			break
		}
		end := start + s.Letters
		given := 0
		give := func(t int) bool {
			if given != 0 && given != t {
				return false
			}
			given = t
			return true
		}
		for i := start; i < min(end, q.letters); i++ {
			if t := q.mark[i]; t != 0 && !give(t) {
				return false
			}
			if t := q.digit[i]; t != 0 && (i != end-1 || !give(t)) {
				return false
			}
			if q.cut[i] && i != end-1 && i != q.letters-1 {
				return false
			}
		}
		if given != 0 && (end > q.letters || given != s.Tone) {
			return false
		}
		start = end
	}
	return true
}
