package hearing

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Lookup answers, for the written forms the server's dictionaries hold,
// the first reading of the best-ranked entry (lexicon.Store.PinyinReadings
// for Chinese, KanaReadings for Japanese); forms it does not hold are
// absent.
type Lookup func(forms []string) (map[string]string, error)

// maxForm is the longest form, in characters, tried at one position.
const maxForm = 8

// ReadingOf reads text with the server's dictionaries, for Compare: in
// Chinese the pinyin of every Han character (the longest form found at
// each position, its first reading); in Japanese kana, kana passed
// through and each run with Han characters read as the longest form found
// at its first Han character. ok is false when a Han character stays
// unread, when Chinese text holds anything but Han characters, and when a
// Japanese single Han character is followed by kana (a conjugated word
// the dictionary cannot read safely): the comparison is then made as
// written. Punctuation and spaces are skipped.
func ReadingOf(language, text string, lookup Lookup) (string, bool) {
	lang := strings.ToLower(strings.SplitN(language, "-", 2)[0])
	rs := []rune(stripPunct(norm.NFKC.String(text)))
	if len(rs) == 0 || lookup == nil {
		return "", false
	}
	han := func(r rune) bool { return unicode.Is(unicode.Han, r) || r == '々' }
	switch lang {
	case "zh":
		for _, r := range rs {
			if !han(r) {
				return "", false
			}
		}
	case "ja":
	default:
		return "", false
	}
	seen := map[string]bool{}
	var forms []string
	for i, r := range rs {
		if !han(r) {
			continue
		}
		for j := i + 1; j <= min(len(rs), i+maxForm); j++ {
			if f := string(rs[i:j]); !seen[f] {
				seen[f] = true
				forms = append(forms, f)
			}
		}
	}
	if len(forms) == 0 {
		if lang == "ja" && isKana(string(rs)) {
			return string(rs), true
		}
		return "", false
	}
	found, err := lookup(forms)
	if err != nil {
		return "", false
	}
	var out []string
	for i := 0; i < len(rs); {
		if !han(rs[i]) {
			if lang == "ja" && isKana(string(rs[i])) {
				out = append(out, string(rs[i]))
				i++
				continue
			}
			return "", false
		}
		n := 0
		for j := min(len(rs), i+maxForm); j > i; j-- {
			if v := strings.TrimSpace(found[string(rs[i:j])]); v != "" {
				if lang == "ja" && (!isKana(stripPunct(v))) {
					continue
				}
				out = append(out, v)
				n = j - i
				break
			}
		}
		if n == 0 {
			return "", false
		}
		if lang == "ja" && n == 1 && i+1 < len(rs) && unicode.Is(unicode.Hiragana, rs[i+1]) {
			return "", false
		}
		i += n
	}
	if lang == "ja" {
		return kanaOnly(strings.Join(out, "")), true
	}
	return strings.Join(out, " "), true
}
