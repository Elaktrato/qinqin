package main

import (
	"encoding/json"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/collocations"
	"qinqin/tools/internal/packkit"
)

// Chinese collocations come from the usage examples of English Wiktionary's Chinese entries (kaikki.org's extract):
// Wiktionary writes a word's typical partners as short examples ({{zh-co}}: 打电话 under 打, 解决问题 under 问题),
// and longer ones as sentences. A collocation is an example that:
//   - is Mandarin (no dialect tag, a pinyin reading: no tone numbers, no Hokkien or Cantonese romanisation),
//   - is the simplified spelling (a traditional example only when no simplified one follows it: the same in both),
//   - is 2 to 8 characters of Chinese script, without punctuation, Latin letters or digits,
//   - holds the head word (its simplified spelling) once, at its start or its end, and its pinyin is two words (打电话,
//     not the compound 打开 nor the phrase 打一人物),
//   - the rest of it is the partner.
// Each is also listed under its partner when the partner is a word of the extract (打电话 under 电话 and under 打).

// zhMaxRunes is the longest phrase kept.
const zhMaxRunes = 8

// zhDialectTags are the example tags of a Chinese variety other than Mandarin.
var zhDialectTags = []string{"Cantonese", "Jyutping", "Hokkien", "Wu", "Hakka", "Teochew", "Min-Nan", "Min-Dong", "Min-Bei",
	"Shanghainese", "Xiang", "Gan", "Taishanese", "Taiwanese-Hokkien", "Classical-Chinese", "Literary-Chinese", "Cantonese-Jyutping",
	"Peng'im", "Pe̍h-ōe-jī", "Wugniu"}

type zhEntry struct {
	Word     string `json:"word"`
	Pos      string `json:"pos"`
	LangCode string `json:"lang_code"`
	Forms    []struct {
		Form string   `json:"form"`
		Tags []string `json:"tags"`
	} `json:"forms"`
	Senses []struct {
		Examples []struct {
			Text        string   `json:"text"`
			Roman       string   `json:"roman"`
			English     string   `json:"english"`
			Translation string   `json:"translation"`
			Tags        []string `json:"tags"`
		} `json:"examples"`
	} `json:"senses"`
}

// readZh reads kaikki.org's extract of English Wiktionary's Chinese entries.
func readZh(r io.Reader) (*extraction, error) {
	ex := newExtraction()
	heads := map[string]bool{}
	var found []collocations.Row
	lines, err := packkit.EachLine(r, func(b []byte, n int) error {
		var e zhEntry
		if err := json.Unmarshal(b, &e); err != nil {
			packkit.KeepBadLine(&ex.badLines, b, n, err)
			return nil
		}
		if e.LangCode != "zh" || e.Pos == "soft-redirect" || e.Pos == "name" {
			return nil
		}
		ex.entries++
		head := e.Word
		for _, f := range e.Forms {
			if slices.Contains(f.Tags, "Simplified-Chinese") && f.Form != "" {
				head = f.Form
				break
			}
		}
		if !hanOnly(head) {
			return nil
		}
		heads[head] = true
		for _, s := range e.Senses {
			for i, x := range s.Examples {
				ex.seen++
				trad := slices.Contains(x.Tags, "Traditional-Chinese")
				if trad && !slices.Contains(x.Tags, "Simplified-Chinese") && i+1 < len(s.Examples) &&
					slices.Contains(s.Examples[i+1].Tags, "Simplified-Chinese") {
					continue // the simplified twin follows
				}
				if slices.ContainsFunc(x.Tags, func(t string) bool { return slices.Contains(zhDialectTags, t) }) {
					ex.drop("a dialect example")
					continue
				}
				row, why := zhRow(head, x.Text, x.Roman, firstNonEmpty(x.English, x.Translation))
				if why != "" {
					ex.drop(why)
					continue
				}
				found = append(found, row)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	ex.lines = lines
	for _, row := range found {
		ex.add(row, "example")
	}
	for _, row := range found {
		if heads[row.Partner] {
			ex.add(collocations.Row{Word: row.Partner, Phrase: row.Phrase, Partner: row.Word, Reading: row.Reading,
				Meaning: row.Meaning}, "under the partner")
		}
	}
	return ex, nil
}

// zhRow is the collocation of head an example gives, or why it is none.
func zhRow(head, text, roman, meaning string) (collocations.Row, string) {
	text = strings.TrimSpace(text)
	roman = packkit.CleanText(roman)
	n := utf8.RuneCountInString(text)
	switch {
	case !hanOnly(text):
		return collocations.Row{}, "not only Chinese characters"
	case n > zhMaxRunes:
		return collocations.Row{}, "a sentence (longer than 8 characters)"
	case strings.Count(text, head) != 1 || text == head:
		return collocations.Row{}, "the head word not once in it"
	case !pinyinLike(roman):
		return collocations.Row{}, "no pinyin reading"
	case !strings.Contains(roman, " "):
		return collocations.Row{}, "one word (a compound or an idiom)"
	case len(strings.Fields(roman)) > 2:
		return collocations.Row{}, "more than two words"
	case unicode.IsUpper([]rune(roman)[0]):
		return collocations.Row{}, "a name (capitalised pinyin)"
	}
	var partner string
	words := strings.Fields(roman)
	headSyllables := utf8.RuneCountInString(head)
	switch {
	case strings.HasPrefix(text, head):
		partner = strings.TrimPrefix(text, head)
		if pinyinSyllables(words[0]) != headSyllables {
			return collocations.Row{}, "the head word part of a longer word"
		}
	case strings.HasSuffix(text, head):
		partner = strings.TrimSuffix(text, head)
		if pinyinSyllables(words[1]) != headSyllables {
			return collocations.Row{}, "the head word part of a longer word"
		}
	default:
		return collocations.Row{}, "the head word inside it"
	}
	return collocations.Row{Word: head, Phrase: text, Partner: partner, Reading: roman, Meaning: cleanMeaning(meaning)}, ""
}

// pinyinSyllables counts the syllables of one pinyin word by its vowel groups: pinyin writes an apostrophe where a
// syllable starting with a vowel follows another (fáng'ài), so two syllables never share a group (bǎnquán: 2).
func pinyinSyllables(word string) int {
	n, inVowel := 0, false
	for _, r := range strings.ToLower(word) {
		v := strings.ContainsRune("aeiouüvāáǎàēéěèīíǐìōóǒòūúǔùǖǘǚǜ", r)
		if v && !inVowel {
			n++
		}
		inVowel = v
	}
	return n
}

// hanOnly: s is one or more Chinese characters (Han script, 〇) and nothing else.
func hanOnly(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.Is(unicode.Han, r) && r != '〇' {
			return false
		}
	}
	return true
}

// pinyinLike: a reading in Hanyu Pinyin with tone marks: Latin letters (with diacritics), spaces and apostrophes,
// no tone numbers, superscripts or hyphens (Jyutping, Pe̍h-ōe-jī).
func pinyinLike(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch {
		case r == ' ' || r == '\'' || r == '’':
		case unicode.IsLetter(r) && unicode.Is(unicode.Latin, r):
		case unicode.Is(unicode.Mn, r): // a combining tone mark
		default:
			return false
		}
	}
	return !strings.ContainsRune(s, 'ⁿ')
}

func firstNonEmpty(xs ...string) string {
	for _, x := range xs {
		if strings.TrimSpace(x) != "" {
			return x
		}
	}
	return ""
}

// cleanMeaning is a meaning as a pack keeps it: clean text, at most MaxNoteBytes (cut at a word).
func cleanMeaning(s string) string {
	s = packkit.CleanText(s)
	if len(s) <= collocations.MaxNoteBytes {
		return s
	}
	cut := s[:collocations.MaxNoteBytes-3]
	for !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	if i := strings.LastIndexByte(cut, ' '); i > 0 {
		cut = cut[:i]
	}
	return cut + "..."
}
