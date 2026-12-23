package lang

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Hangul (Korean plan K1, docs/contracts/languages/hangul.json): syllable
// blocks taken apart into their letters (jamo) and put together again, the
// final consonant (batchim) of a word, the initial consonants (초성) a
// Korean dictionary is searched by, and the Revised Romanization of Korean
// (문화관광부 고시 제2000-8호) of a Hangul spelling, which search reads
// (saram finds 사람) and nothing shows outside the Scripts trainer (owner
// answer Q3 b). The web port is apps/web/src/lib/languages/hangul.ts; both
// read the fixture.

const (
	hangulBase  = 0xAC00 // 가
	hangulLast  = 0xD7A3 // 힣
	medialCount = 21
	finalCount  = 28
	// syllablesPerInitial is the syllables that share one initial consonant:
	// they are consecutive, so an initial is a range of code points.
	syllablesPerInitial = medialCount * finalCount
)

// The compatibility jamo (the letters a keyboard types alone, U+3131–U+3163)
// of the initials, medials and finals, in the order of the syllable formula.
var (
	hangulInitials = []rune("ㄱㄲㄴㄷㄸㄹㅁㅂㅃㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ")
	hangulMedials  = []rune("ㅏㅐㅑㅒㅓㅔㅕㅖㅗㅘㅙㅚㅛㅜㅝㅞㅟㅠㅡㅢㅣ")
	// hangulFinals[0] is no final.
	hangulFinals = []rune("\x00ㄱㄲㄳㄴㄵㄶㄷㄹㄺㄻㄼㄽㄾㄿㅀㅁㅂㅄㅅㅆㅇㅈㅊㅋㅌㅍㅎ")
)

// IsHangulSyllable reports whether r is a precomposed syllable block (가–힣).
func IsHangulSyllable(r rune) bool { return r >= hangulBase && r <= hangulLast }

// DecomposeSyllable returns the initial, medial and final of a syllable block
// as compatibility jamo (final 0 when it has none); ok is false for any
// other rune.
func DecomposeSyllable(r rune) (initial, medial, final rune, ok bool) {
	if !IsHangulSyllable(r) {
		return 0, 0, 0, false
	}
	i := int(r - hangulBase)
	initial = hangulInitials[i/syllablesPerInitial]
	medial = hangulMedials[i%syllablesPerInitial/finalCount]
	if t := i % finalCount; t > 0 {
		final = hangulFinals[t]
	}
	return initial, medial, final, true
}

// ComposeSyllable puts an initial, a medial and a final (0 for none),
// compatibility jamo, together into a syllable block; ok is false when one
// of them cannot stand in its place (ㄸ, ㅃ and ㅉ are never finals).
func ComposeSyllable(initial, medial, final rune) (rune, bool) {
	l := indexOf(hangulInitials, initial)
	v := indexOf(hangulMedials, medial)
	t := 0
	if final != 0 {
		t = indexOf(hangulFinals, final)
	}
	if l < 0 || v < 0 || t < 0 {
		return 0, false
	}
	return rune(hangulBase + (l*medialCount+v)*finalCount + t), true
}

func indexOf(rs []rune, r rune) int {
	for i, x := range rs {
		if x == r {
			return i
		}
	}
	return -1
}

// HangulJamo returns s with every syllable block written as its jamo
// (compatibility letters: 한국 is ㅎㅏㄴㄱㅜㄱ); other runes stay.
func HangulJamo(s string) string {
	var b strings.Builder
	for _, r := range NormalizeHangul(s) {
		l, v, t, ok := DecomposeSyllable(r)
		if !ok {
			b.WriteRune(r)
			continue
		}
		b.WriteRune(l)
		b.WriteRune(v)
		if t != 0 {
			b.WriteRune(t)
		}
	}
	return b.String()
}

// HasBatchim reports whether the last syllable block of word ends in a
// final consonant (책 does, 나무 does not): the choice between 이/가,
// 을/를, 은/는 and 과/와. False when word does not end in a syllable block.
func HasBatchim(word string) bool {
	r, _ := utf8.DecodeLastRuneInString(strings.TrimSpace(NormalizeHangul(word)))
	_, _, t, ok := DecomposeSyllable(r)
	return ok && t != 0
}

// HangulInitials returns the initial consonant of every syllable block of
// s (사랑 is ㅅㄹ), other runes left out.
func HangulInitials(s string) string {
	var b strings.Builder
	for _, r := range NormalizeHangul(s) {
		if l, _, _, ok := DecomposeSyllable(r); ok {
			b.WriteRune(l)
		}
	}
	return b.String()
}

// NormalizeHangul is s in NFC: Hangul typed or copied as conjoining jamo
// (U+1100 ᄒ + U+1161 ᅡ + U+11AB ᆫ) becomes the syllable block (한) that
// dictionaries store.
func NormalizeHangul(s string) string { return norm.NFC.String(s) }

// The romanization of the Revised Romanization: initials, medials, and the
// sound a final has before a consonant or at the end of a word.
var (
	rrInitials = []string{"g", "kk", "n", "d", "tt", "r", "m", "b", "pp", "s", "ss", "", "j", "jj", "ch", "k", "t", "p", "h"}
	rrMedials  = []string{"a", "ae", "ya", "yae", "eo", "e", "yeo", "ye", "o", "wa", "wae", "oe", "yo", "u", "wo", "we", "wi", "yu", "eu", "ui", "i"}
)

// The seven sounds a final consonant is read as (and none).
const (
	fNone = iota
	fK
	fN
	fT
	fL
	fM
	fP
	fNG
)

var finalSoundRR = []string{"", "k", "n", "t", "l", "m", "p", "ng"}

// finalSound is the representative sound of each final (index into
// hangulFinals): 값 ends in p, 닭 in k, 앉 in n.
var finalSound = []int{fNone, fK, fK, fK, fN, fN, fN, fT, fL, fK, fM, fL, fL, fL, fP, fL, fM, fP, fP, fT, fT, fNG, fT, fT, fK, fT, fP, fT}

// Initial indexes the rules name.
const (
	iG  = 0
	iN  = 2
	iD  = 3
	iR  = 5
	iM  = 6
	iB  = 7
	iS  = 9
	iO  = 11 // ㅇ, silent
	iJ  = 12
	iCH = 14
	iK  = 15
	iT  = 16
	iP  = 17
	iH  = 18
)

// Final indexes the rules name.
const (
	tG  = 1
	tKK = 2
	tGS = 3
	tN  = 4
	tNJ = 5
	tNH = 6
	tD  = 7
	tL  = 8
	tLG = 9
	tLM = 10
	tLB = 11
	tLS = 12
	tLT = 13
	tLP = 14
	tLH = 15
	tM  = 16
	tB  = 17
	tBS = 18
	tS  = 19
	tSS = 20
	tNG = 21
	tJ  = 22
	tCH = 23
	tK  = 24
	tT  = 25
	tP  = 26
	tH  = 27
)

// liaison is what a final becomes before a syllable that begins with the
// silent ㅇ: the consonant moves over (음악 eumak; a double final leaves its
// first letter and moves the second: 앉아 anja, 읽어 ilgeo; ㅎ falls silent:
// 좋아 joa). Each pair is the final's romanized remainder and the moved
// initial.
var liaison = map[int][2]string{
	tG: {"", "g"}, tKK: {"", "kk"}, tGS: {"k", "s"}, tN: {"", "n"}, tNJ: {"n", "j"}, tNH: {"", "n"},
	tD: {"", "d"}, tL: {"", "r"}, tLG: {"l", "g"}, tLM: {"l", "m"}, tLB: {"l", "b"}, tLS: {"l", "s"},
	tLT: {"l", "t"}, tLP: {"l", "p"}, tLH: {"", "r"}, tM: {"", "m"}, tB: {"", "b"}, tBS: {"p", "s"},
	tS: {"", "s"}, tSS: {"", "ss"}, tNG: {"ng", ""}, tJ: {"", "j"}, tCH: {"", "ch"}, tK: {"", "k"},
	tT: {"", "t"}, tP: {"", "p"}, tH: {"", ""},
}

// RomanizeHangul returns the Revised Romanization of a Hangul spelling, in
// lower case: each word (a run of syllable blocks) as it is pronounced
// across its syllables, the assimilations written (신라 silla, 종로 jongno,
// 한국말 hangungmal, 같이 gachi, 좋고 joko) and the tensing not (울산 ulsan,
// 압구정 apgujeong), as the rules say. Where ㄱ, ㄷ or ㅂ meet a following ㅎ
// they stay apart (묵호 mukho), the rule for nouns. What the spelling does
// not show is not guessed: ㄴ added between the parts of a compound (학여울
// Hangnyeoul) and the ㄹ of some compounds read as ㄴ (신문로 Sinmunno). Runes
// that are not syllable blocks are kept as they are.
func RomanizeHangul(s string) string {
	runes := []rune(NormalizeHangul(s))
	var b strings.Builder
	for i := 0; i < len(runes); {
		if !IsHangulSyllable(runes[i]) {
			b.WriteRune(runes[i])
			i++
			continue
		}
		j := i
		for j < len(runes) && IsHangulSyllable(runes[j]) {
			j++
		}
		romanizeWord(&b, runes[i:j])
		i = j
	}
	return b.String()
}

type syllable struct{ l, v, t int }

// romanizeWord writes one run of syllable blocks.
func romanizeWord(b *strings.Builder, word []rune) {
	syl := make([]syllable, len(word))
	for k, r := range word {
		n := int(r - hangulBase)
		syl[k] = syllable{n / syllablesPerInitial, n % syllablesPerInitial / finalCount, n % finalCount}
	}
	// initial is the romanized initial of each syllable, set while the
	// previous final is read.
	initial := make([]string, len(syl))
	for k, s := range syl {
		initial[k] = rrInitials[s.l]
	}
	for k, s := range syl {
		b.WriteString(initial[k])
		b.WriteString(rrMedials[s.v])
		if s.t == 0 {
			continue
		}
		if k+1 == len(syl) {
			b.WriteString(finalSoundRR[finalSound[s.t]])
			continue
		}
		fin, next := joinFinal(s.t, syl[k+1])
		b.WriteString(fin)
		if next != nil {
			initial[k+1] = *next
		}
	}
}

// joinFinal reads final t before the syllable n: what the final is written
// as and, when the meeting changes it, what n's initial is written as.
func joinFinal(t int, n syllable) (string, *string) {
	str := func(s string) *string { return &s }
	sound := finalSound[t]
	switch n.l {
	case iO:
		// Palatalisation: ㄷ or ㅌ before 이 is read ㅈ or ㅊ (해돋이 haedoji, 같이 gachi).
		if n.v == 20 { // ㅣ
			switch t {
			case tD:
				return "", str("j")
			case tT:
				return "", str("ch")
			case tLT:
				return "l", str("ch")
			}
		}
		l := liaison[t]
		return l[0], str(l[1])
	case iH:
		switch t {
		case tH:
			return "", str("h")
		case tNH:
			return "n", str("h")
		case tLH:
			return "l", str("h")
		case tJ:
			return "", str("ch") // 맞히다 machida
		case tD:
			if n.v == 20 { // 히: 굳히다 guchida
				return "", str("ch")
			}
		}
	}
	// A final ㅎ (alone, or after ㄴ or ㄹ) makes a following ㄱ, ㄷ or ㅈ
	// aspirated (좋고 joko, 놓다 nota, 낳지 nachi) and falls silent before ㄴ
	// and ㅅ (놓는 nonneun; 싫네 sille).
	if t == tH || t == tNH || t == tLH {
		rest := ""
		switch t {
		case tNH:
			rest = "n"
		case tLH:
			rest = "l"
		}
		switch n.l {
		case iG:
			return rest, str("k")
		case iD:
			return rest, str("t")
		case iJ:
			return rest, str("ch")
		case iN:
			switch t {
			case tH:
				return "n", nil
			case tLH:
				return "l", str("l")
			}
			return "n", nil
		case iS:
			return rest, nil
		}
		if t == tH {
			return "t", nil
		}
		return rest, nil
	}
	switch n.l {
	case iN, iM:
		// Nasalisation: k, t, p before ㄴ or ㅁ are read ng, n, m (한국말 hangungmal, 십만 simman).
		switch sound {
		case fK:
			return "ng", nil
		case fT:
			return "n", nil
		case fP:
			return "m", nil
		case fL:
			if n.l == iN {
				return "l", str("l") // 설날 seollal, 별내 byeollae
			}
		}
	case iR:
		switch sound {
		case fN, fL:
			return "l", str("l") // 신라 silla, 울릉 ulleung, 대관령 daegwallyeong
		case fM, fNG:
			return finalSoundRR[sound], str("n") // 종로 jongno, 심리 simni
		case fK:
			return "ng", str("n") // 백리 baengni
		case fP:
			return "m", str("n") // 왕십리 wangsimni
		case fT:
			return "n", str("n")
		}
	case iH:
		// ㄱ, ㅂ before ㅎ in a noun stay apart (묵호 mukho, 집현전 jiphyeonjeon).
		return finalSoundRR[sound], nil
	}
	return finalSoundRR[sound], nil
}

// HangulSearchKey is a Korean written form's search key: its Revised
// Romanization with only the Latin letters and digits kept (사람 is
// saram, 공부하다 gongbuhada); empty when the form has no syllable block.
func HangulSearchKey(text string) string {
	text = NormalizeHangul(text)
	if strings.IndexFunc(text, IsHangulSyllable) < 0 {
		return ""
	}
	return asciiKey(RomanizeHangul(strings.ToLower(text)))
}

// HangulQueryKey is the search key of a query typed in Latin letters (saram,
// "gongbu hada"): its letters and digits in lower case, spaces, hyphens and
// apostrophes dropped; empty for a query with any other rune or under two
// letters, which is searched as written.
func HangulQueryKey(query string) string {
	for _, r := range query {
		ok := r == ' ' || r == '-' || r == '\'' || r == '’' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !ok {
			return ""
		}
	}
	key := asciiKey(strings.ToLower(query))
	if len(key) < 2 {
		return ""
	}
	return key
}

func asciiKey(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// InitialRange is the syllable blocks one rune of an initial-consonant query
// stands for, From to To inclusive: a consonant (ㅅ) all the syllables it
// begins (사–싷), a syllable block just itself.
type InitialRange struct{ From, To rune }

// HangulInitialQuery reads a query of initial consonants (ㅅㄹ finds 사랑 and
// 사람), also mixed with syllable blocks as an IME leaves a word being typed
// (사ㄹ): one range per initial. A final cluster stands for its two
// consonants (ㅄ is ㅂㅅ and finds 버스: a desktop IME joins two lone
// consonants into one). Nil unless every rune is a syllable block, one of
// the 19 initial consonants or a cluster, at least one is a consonant, and
// there are at most MaxInitialQueryRunes ranges.
func HangulInitialQuery(query string) []InitialRange {
	query = NormalizeHangul(strings.TrimSpace(query))
	if utf8.RuneCountInString(query) > MaxInitialQueryRunes {
		return nil
	}
	var out []InitialRange
	consonant := false
	for _, r := range query {
		if IsHangulSyllable(r) {
			out = append(out, InitialRange{r, r})
			continue
		}
		parts := []rune{r}
		if pair, ok := clusterInitials[r]; ok {
			parts = pair[:]
		}
		for _, p := range parts {
			l := indexOf(hangulInitials, p)
			if l < 0 {
				return nil
			}
			from := rune(hangulBase + l*syllablesPerInitial)
			out = append(out, InitialRange{from, from + syllablesPerInitial - 1})
		}
		consonant = true
	}
	if !consonant || len(out) > MaxInitialQueryRunes {
		return nil
	}
	return out
}

// clusterInitials are the final clusters and the two consonants each is
// written with.
var clusterInitials = map[rune][2]rune{
	'ㄳ': {'ㄱ', 'ㅅ'}, 'ㄵ': {'ㄴ', 'ㅈ'}, 'ㄶ': {'ㄴ', 'ㅎ'}, 'ㄺ': {'ㄹ', 'ㄱ'},
	'ㄻ': {'ㄹ', 'ㅁ'}, 'ㄼ': {'ㄹ', 'ㅂ'}, 'ㄽ': {'ㄹ', 'ㅅ'}, 'ㄾ': {'ㄹ', 'ㅌ'},
	'ㄿ': {'ㄹ', 'ㅍ'}, 'ㅀ': {'ㄹ', 'ㅎ'}, 'ㅄ': {'ㅂ', 'ㅅ'},
}

// MaxInitialQueryRunes bounds an initial-consonant query (one SQL condition
// per character, a cluster two, on the server): a longer query is no
// initial query.
const MaxInitialQueryRunes = 32

// MatchesInitialQuery reports whether form begins with the syllables q
// stands for.
func MatchesInitialQuery(q []InitialRange, form string) bool {
	runes := []rune(NormalizeHangul(form))
	if len(runes) < len(q) || len(q) == 0 {
		return false
	}
	for i, r := range q {
		if runes[i] < r.From || runes[i] > r.To {
			return false
		}
	}
	return true
}
