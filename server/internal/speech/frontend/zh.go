// The Chinese front end (docs/contracts/speech/zh-g2p.json). The split of a
// syllable into misaki's paddlespeech-style initial and final (zero initials
// y/w, ü written v, the apical finals ii and iii), the erhua R and the token
// string follow misaki's misaki/zh_frontend.py at commit
// d67010ea49951087bd93e86a24f48f877edb2425 (Copyright hexgrad, Apache-2.0;
// adapted from PaddleSpeech, Copyright (c) 2021 PaddlePaddle Authors,
// Apache-2.0; see LICENSE-misaki and NOTICE). Changed from misaki: the pinyin
// comes from the card's reading (or the server's dictionaries, ZhReading),
// not from pypinyin and jieba; the tones are qinqin's sandhi (sandhi.go)
// over the whole text as one word; there is no word separator; erhua is the
// reading's own (a neutral-tone er after a syllable, CC-CEDICT's r5), not
// misaki's word lists.

package frontend

import (
	"strings"
	"unicode"

	"qinqin/internal/pinyin"
)

// zhSyllable is one syllable of the reading after alignment.
type zhSyllable struct {
	spelled string // pinyin.ToNumbered's spelling without the tone (v for ü, ju not jv)
	tone    int    // citation tone 1–5
	erhua   bool
	char    rune // its Han character
}

// zhItem is a syllable or a punctuation mark, in text order.
type zhItem struct {
	syl   int    // index into the syllables, or -1
	punct string // the mapped punctuation when syl is -1
}

// zhAnalysis is the front end's work on one text (the contract test reads
// every step).
type zhAnalysis struct {
	syllables []zhSyllable
	items     []zhItem
	spoken    []int
}

func (a zhAnalysis) numbered() string {
	parts := make([]string, len(a.syllables))
	for i, s := range a.syllables {
		r := ""
		if s.erhua {
			r = "r"
		}
		parts[i] = s.spelled + r + string(rune('0'+s.tone))
	}
	return strings.Join(parts, " ")
}

func (a zhAnalysis) citation() []int {
	out := make([]int, len(a.syllables))
	for i, s := range a.syllables {
		out[i] = s.tone
	}
	return out
}

// ZhPhonemes gives the Kokoro v1.1-zh tokens of hanzi read with the pinyin
// reading (tone marks or numbers; punctuation in it is ignored). A syllable
// that does not align with a Han character, a symbol other than the
// contract's punctuation, or a syllable without a token is ErrNoReading.
func ZhPhonemes(hanzi, reading string) (string, error) {
	a, err := analyseZh(hanzi, reading)
	if err != nil {
		return "", err
	}
	return a.tokens()
}

func analyseZh(hanzi, reading string) (zhAnalysis, error) {
	var a zhAnalysis
	syls, err := readingSyllables(reading)
	if err != nil {
		return a, err
	}
	hanLeft := 0
	for _, r := range hanzi {
		if unicode.Is(unicode.Han, r) {
			hanLeft++
		}
	}
	si, last := 0, -1 // the next reading syllable; the last aligned syllable (-1 after punctuation)
	merge := func() bool {
		if last < 0 || syls[si] != "er5" {
			return false
		}
		a.syllables[last].erhua = true
		si++
		return true
	}
	for _, r := range hanzi {
		switch {
		case unicode.IsSpace(r):
			continue
		case zhPunctuation[r] != "":
			a.items = append(a.items, zhItem{syl: -1, punct: zhPunctuation[r]})
			last = -1
			continue
		case !unicode.Is(unicode.Han, r):
			return a, ErrNoReading
		}
		for {
			if si >= len(syls) {
				return a, ErrNoReading
			}
			// Erhua: a neutral-tone er after a syllable, on 儿 or as a
			// syllable more than the characters left (画 read huàr).
			if r == '儿' || len(syls)-si > hanLeft {
				if merge() {
					if r == '儿' {
						break
					}
					continue
				}
			}
			s, err := numberedSyllable(syls[si])
			if err != nil {
				return a, err
			}
			s.char = r
			a.syllables = append(a.syllables, s)
			last = len(a.syllables) - 1
			a.items = append(a.items, zhItem{syl: last})
			si++
			break
		}
		hanLeft--
	}
	for si < len(syls) && merge() {
	}
	if si < len(syls) || len(a.syllables) == 0 {
		return a, ErrNoReading
	}
	a.spoken = SpokenTones(a.sandhiSyllables(hanzi), nil)
	return a, nil
}

// sandhiSyllables gives the syllables with their characters when the text
// has one Han character per syllable (tones/README.md), else without.
func (a zhAnalysis) sandhiSyllables(hanzi string) []SandhiSyllable {
	han := 0
	for _, r := range hanzi {
		if unicode.Is(unicode.Han, r) {
			han++
		}
	}
	out := make([]SandhiSyllable, len(a.syllables))
	for i, s := range a.syllables {
		out[i] = SandhiSyllable{Plain: strings.ReplaceAll(s.spelled, "v", "ü"), Tone: s.tone}
		if han == len(a.syllables) {
			out[i].Char = string(s.char)
		}
	}
	return out
}

// readingSyllables splits the reading into numbered syllables; punctuation
// separates like a space.
func readingSyllables(reading string) ([]string, error) {
	clean := strings.Map(func(r rune) rune {
		if zhPunctuation[r] != "" {
			return ' '
		}
		return r
	}, reading)
	if strings.TrimSpace(clean) == "" {
		return nil, ErrNoReading
	}
	syls, err := pinyin.ToNumbered(clean)
	if err != nil {
		return nil, ErrNoReading
	}
	return syls, nil
}

func numberedSyllable(s string) (zhSyllable, error) {
	if len(s) < 2 {
		return zhSyllable{}, ErrNoReading
	}
	tone := int(s[len(s)-1] - '0')
	if tone < 1 || tone > 5 {
		return zhSyllable{}, ErrNoReading
	}
	return zhSyllable{spelled: s[:len(s)-1], tone: tone}, nil
}

// zhInitials are misaki's initials, the two-letter ones first.
var zhInitials = []string{"zh", "ch", "sh", "b", "p", "m", "f", "d", "t", "n", "l", "g", "k", "h", "j", "q", "x", "r", "z", "c", "s"}

// initialFinal splits a numbered spelling as pypinyin's strict INITIALS and
// FINALS styles do, which misaki reads: zero initials y and w give medial
// finals (yu → v, you → iou, wen → uen), u after j, q, x is v, iu, ui and un
// are iou, uei and uen, and i after z, c, s is ii, after zh, ch, sh, r iii.
func initialFinal(spelled string) (initial, final string) {
	switch {
	case strings.HasPrefix(spelled, "y"):
		rest := spelled[1:]
		switch {
		case strings.HasPrefix(rest, "i"):
			return "", rest
		case strings.HasPrefix(rest, "u"):
			return "", "v" + rest[1:]
		default:
			return "", "i" + rest
		}
	case strings.HasPrefix(spelled, "w"):
		rest := spelled[1:]
		if rest == "u" {
			return "", "u"
		}
		return "", "u" + rest
	}
	for _, ini := range zhInitials {
		if strings.HasPrefix(spelled, ini) {
			initial = ini
			break
		}
	}
	final = spelled[len(initial):]
	if initial == "" {
		return "", final
	}
	if (initial == "j" || initial == "q" || initial == "x") && strings.HasPrefix(final, "u") {
		final = "v" + final[1:]
	}
	switch final {
	case "iu":
		final = "iou"
	case "ui":
		final = "uei"
	case "un":
		final = "uen"
	case "i":
		switch initial {
		case "z", "c", "s":
			final = "ii"
		case "zh", "ch", "sh", "r":
			final = "iii"
		}
	}
	return initial, final
}

// zhFinals are the keys of zhMap that are finals.
var zhFinals = func() map[string]bool {
	m := map[string]bool{}
	for k := range zhMap {
		m[k] = true
	}
	for _, ini := range zhInitials {
		delete(m, ini)
	}
	return m
}()

// syllableTokens is misaki's token string of one syllable without its tone.
func syllableTokens(s zhSyllable) (string, error) {
	initial, final := initialFinal(s.spelled)
	var b strings.Builder
	b.WriteString(zhMap[initial])
	switch {
	case s.erhua && final == "e":
		// misaki's _eR → _er: the final e with erhua is er.
		b.WriteString(zhMap["er"])
		return b.String(), nil
	case zhFinals[final]:
		b.WriteString(zhMap[final])
	case final == "" && (initial == "n" || initial == "m"):
		// The syllabic nasals (嗯 n, 呣 m): pypinyin's final n or m, a
		// consonant token in ZH_MAP.
	default:
		return "", ErrNoReading
	}
	if s.erhua {
		b.WriteString("R")
	}
	return b.String(), nil
}

func (a zhAnalysis) tokens() (string, error) {
	var b strings.Builder
	for _, it := range a.items {
		if it.syl < 0 {
			b.WriteString(it.punct)
			continue
		}
		s := a.syllables[it.syl]
		t, err := syllableTokens(s)
		if err != nil {
			return "", err
		}
		b.WriteString(t)
		b.WriteRune(rune('0' + a.spoken[it.syl]))
	}
	return b.String(), nil
}

// zhMaxWord is the longest written form, in characters, ZhReading tries at
// one position (as lexicon.Store.Pinyin).
const zhMaxWord = 8

// ZhLookup answers, for the written forms the server's installed zh
// dictionaries hold, the first pinyin reading of the best-ranked entry;
// forms it does not hold are absent from the map.
type ZhLookup func(forms []string) (map[string]string, error)

// ZhReading reads hanzi with the server's zh dictionaries: at each position
// the longest written form (up to 8 characters) that lookup holds, its first
// reading. A Han character left unread is ErrNoReading; punctuation is
// skipped (ZhPhonemes reads it from the text).
func ZhReading(hanzi string, lookup ZhLookup) (string, error) {
	var runs [][]rune
	var cur []rune
	for _, r := range hanzi {
		if unicode.Is(unicode.Han, r) {
			cur = append(cur, r)
			continue
		}
		if len(cur) > 0 {
			runs, cur = append(runs, cur), nil
		}
	}
	if len(cur) > 0 {
		runs = append(runs, cur)
	}
	if len(runs) == 0 {
		return "", ErrNoReading
	}
	seen := map[string]bool{}
	var forms []string
	for _, run := range runs {
		for i := range run {
			for j := i + 1; j <= min(len(run), i+zhMaxWord); j++ {
				if f := string(run[i:j]); !seen[f] {
					seen[f] = true
					forms = append(forms, f)
				}
			}
		}
	}
	readings, err := lookup(forms)
	if err != nil {
		return "", err
	}
	var out []string
	for _, run := range runs {
		for i := 0; i < len(run); {
			n := 0
			for j := min(len(run), i+zhMaxWord); j > i; j-- {
				if v := strings.TrimSpace(readings[string(run[i:j])]); v != "" {
					out = append(out, v)
					n = j - i
					break
				}
			}
			if n == 0 {
				return "", ErrNoReading
			}
			i += n
		}
	}
	return strings.Join(out, " "), nil
}
