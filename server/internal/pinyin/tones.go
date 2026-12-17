package pinyin

import "strings"

// Syllable is one pinyin syllable of a search query or a reading, as
// ToNumbered spells it without its digit (ü written v, u after j, q, x),
// with its tone: 1 to 4, 5 the neutral tone, 0 a query syllable that gives
// no tone.
type Syllable struct {
	Plain string
	Tone  int
}

// QuerySyllables reads a search query (tone numbers or tone marks, spaces
// optional) as syllables with the tones it gives: a syllable without a
// digit or a mark gives none (0), and the digits 0 and 5 both give the
// neutral tone ("wo3men0" is wǒ men with a neutral men). ok is false when
// the query is not pinyin or gives no tone at all, so a toneless query
// ranks as before.
func QuerySyllables(query string) (syls []Syllable, ok bool) {
	numbered, err := numberedTones(strings.ReplaceAll(query, "0", "5"), 0)
	if err != nil {
		return nil, false
	}
	syls = toSyllables(numbered)
	for _, s := range syls {
		if s.Tone != 0 {
			return syls, true
		}
	}
	return nil, false
}

// ReadingSyllables reads a dictionary's pinyin reading as syllables; a
// syllable without a mark or digit is the neutral tone (5), as in
// ToNumbered. ok is false when the reading is not pinyin.
func ReadingSyllables(reading string) (syls []Syllable, ok bool) {
	numbered, err := ToNumbered(reading)
	if err != nil {
		return nil, false
	}
	return toSyllables(numbered), true
}

// TonesMatch reports whether a reading has the syllables and tones of a
// query (QuerySyllables): the same syllables (prefix: the reading may go
// on), each with the query's tone where the query gives one. In a prefix
// match the query's last syllable may be the start of the reading's when
// the query gives it no tone ("zhong1g" is cut short, "ma3" is not).
func TonesMatch(query, reading []Syllable, prefix bool) bool {
	if len(reading) < len(query) || (!prefix && len(reading) != len(query)) {
		return false
	}
	for i, q := range query {
		r := reading[i]
		partial := prefix && i == len(query)-1 && q.Tone == 0 && strings.HasPrefix(r.Plain, q.Plain)
		if q.Plain != r.Plain && !partial {
			return false
		}
		if q.Tone != 0 && q.Tone != r.Tone {
			return false
		}
	}
	return true
}

func toSyllables(numbered []string) []Syllable {
	out := make([]Syllable, len(numbered))
	for i, n := range numbered {
		out[i] = Syllable{Plain: n[:len(n)-1], Tone: int(n[len(n)-1] - '0')}
	}
	return out
}
