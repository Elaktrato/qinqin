package main

import (
	"slices"
	"strings"
	"unicode"
)

// The sense rules of the meaning packs (ko-decks review round 2, #209): a
// sense whose meanings only give the headword's romanization ("i", "eun",
// "beon") or only krdict's "(no equivalent expression)" is a placeholder,
// and a sense equal to an earlier sense of the same word repeats it.
// pruneSenses runs after overrides.tsv, so an override addresses a line's
// senses as krdict's equivalents give them, and a placeholder an override
// replaced is a meaning like any other.

// placeholderGlosses are krdict's "no equivalent" texts, lower-cased.
var placeholderGlosses = map[string]bool{
	"(no equivalent expression)":     true,
	"(no hay expresión equivalente)": true,
}

// pruneSenses drops a line's placeholder senses when one sense is left that
// is not one (a line of placeholders only is kept as it is), then every
// sense equal to an earlier one, then every sense whose glosses an earlier
// kept sense all gives (커피: "coffee" after "coffee, coffee beans, ground
// coffee"; a reader would see the same word twice); it counts each. A romanization in the first
// sense stays and counts as a meaning: for a culture word it is the English
// name of the thing (씨름 "ssireum", 보름 "boreum"), and a later sense is
// often a figurative one (씨름 "struggle"). So beside it a later
// romanization or "(no equivalent expression)" sense goes.
func pruneSenses(lines []glossLine, st *meaningStats) {
	for i := range lines {
		l := &lines[i]
		var roms map[string]bool
		if !l.loan {
			roms = romanizations(l.Word, l.Reading)
		}
		kinds := make([]int, len(l.Senses))
		meaning := false
		for j, s := range l.Senses {
			kinds[j] = senseKind(s, roms)
			if kinds[j] == senseMeaning || j == 0 && kinds[j] == senseRomanization {
				meaning = true
			}
		}
		var senses [][]string
		var origin []int
		given := map[string]bool{}
		for j, s := range l.Senses {
			switch {
			case meaning && kinds[j] == senseRomanization && j > 0:
				st.romanized++
			case meaning && kinds[j] == sensePlaceholder:
				st.noEquivalent++
			case slices.ContainsFunc(senses, func(p []string) bool { return slices.Equal(p, s) }):
				st.repeated++
			case len(s) > 0 && !slices.ContainsFunc(s, func(g string) bool { return !given[g] }):
				st.covered++
			default:
				senses = append(senses, s)
				if j < len(l.origin) {
					origin = append(origin, l.origin[j])
				}
				for _, g := range s {
					given[g] = true
				}
			}
		}
		l.Senses = senses
		if l.origin != nil {
			l.origin = origin
		}
	}
}

const (
	senseMeaning = iota
	senseRomanization
	sensePlaceholder
)

// senseKind: a placeholder when every meaning is "(no equivalent
// expression)" or a romanization of the headword (roms), and at least one
// is the first; a romanization when every meaning is one. A capitalised
// meaning is never a romanization: it is a name English uses (Busan).
func senseKind(s []string, roms map[string]bool) int {
	none, rom := 0, 0
	for _, g := range s {
		switch {
		case placeholderGlosses[strings.ToLower(g)]:
			none++
		case roms[romanKey(g)] && !startsUpper(g):
			rom++
		default:
			return senseMeaning
		}
	}
	if none > 0 {
		return sensePlaceholder
	}
	if rom > 0 {
		return senseRomanization
	}
	return senseMeaning
}

func startsUpper(g string) bool {
	for _, r := range g {
		return unicode.IsUpper(r)
	}
	return false
}

// romanKey is a gloss as a romanization compares: lower-cased, without
// spaces, hyphens and apostrophes ("-geodeun-nyo", "gangneng-i").
func romanKey(g string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' || r == '\'' || r == '’' {
			return -1
		}
		return unicode.ToLower(r)
	}, g)
}

// romanizations are the Revised Romanization spellings krdict gives for a
// headword with no English equivalent: of the written form with the sound
// changes RR writes (a final consonant carried to a following vowel,
// aspiration with ㅎ, nasalisation, the ㄹ rules, ㄷ and ㅌ before 이 as ㅈ
// and ㅊ, and with and without the inserted ㄴ of 거든요 [거든뇨]), and of the pronunciation as krdict writes
// it, also with its tensed consonants plain (RR does not write them: 시집살이
// [시집싸리] sijipsari). Keys as romanKey makes them.
func romanizations(word, reading string) map[string]bool {
	out := map[string]bool{}
	forms := []string{word}
	if reading != "" {
		forms = append(forms, reading, untensed(reading))
	}
	for _, f := range forms {
		variants := []string{""}
		for _, tok := range strings.Fields(f) {
			var next []string
			for _, v := range variants {
				for _, r := range romanizeToken(tok) {
					if len(next) < 64 {
						next = append(next, v+r)
					}
				}
			}
			variants = next
		}
		for _, v := range variants {
			if k := romanKey(v); k != "" {
				out[k] = true
			}
		}
	}
	return out
}

// Hangul syllables: initial (19), medial (21) and final (28) by index.
const (
	hangulFirst = 0xAC00
	hangulCount = 11172
	iNg         = 11 // ㅇ, silent as an initial; the final ㅇ is ng
	iH          = 18 // ㅎ
	iR          = 5  // ㄹ
	iN          = 2  // ㄴ
	iM          = 6  // ㅁ
	iD          = 3  // ㄷ
	iT          = 16 // ㅌ
	iJ          = 12 // ㅈ
	iCh         = 14 // ㅊ
	vI          = 20 // ㅣ
)

var (
	romanInitials = []string{"g", "kk", "n", "d", "tt", "r", "m", "b", "pp", "s", "ss", "", "j", "jj", "ch", "k", "t", "p", "h"}
	romanVowels   = []string{"a", "ae", "ya", "yae", "eo", "e", "yeo", "ye", "o", "wa", "wae", "oe", "yo", "u", "wo", "we", "wi", "yu", "eu", "ui", "i"}
	// finalParts are a final's consonants as initials (ㄳ: ㄱ ㅅ; ㅇ: iNg).
	finalParts = [][]int{nil, {0}, {1}, {0, 9}, {2}, {2, 12}, {2, 18}, {3}, {5}, {5, 0}, {5, 6}, {5, 7}, {5, 9}, {5, 16}, {5, 17}, {5, 18},
		{6}, {7}, {7, 9}, {9}, {10}, {iNg}, {12}, {14}, {15}, {16}, {17}, {18}}
	// doubleSound is the sound of a double final before a consonant.
	doubleSound = map[[2]int]string{{0, 9}: "k", {2, 12}: "n", {2, 18}: "n", {5, 0}: "k", {5, 6}: "m", {5, 7}: "l", {5, 9}: "l",
		{5, 16}: "l", {5, 17}: "p", {5, 18}: "l", {7, 9}: "p"}
)

// consonantSound is an initial consonant's sound at the end of a syllable.
func consonantSound(c int) string {
	switch c {
	case 0, 1, 15:
		return "k"
	case 7, 8, 17:
		return "p"
	case iN:
		return "n"
	case iR:
		return "l"
	case iM:
		return "m"
	case iNg:
		return "ng"
	}
	return "t"
}

type syllable struct {
	ini, vow, fin int
	other         rune // not a Hangul syllable
}

func syllables(s string) []syllable {
	var out []syllable
	for _, r := range s {
		c := int(r) - hangulFirst
		if c < 0 || c >= hangulCount {
			out = append(out, syllable{other: r})
			continue
		}
		out = append(out, syllable{ini: c / 588, vow: c % 588 / 28, fin: c % 28})
	}
	return out
}

// untensed is a pronunciation with a tensed initial after a final
// consonant made plain (싸 → 사 in 시집싸리).
func untensed(s string) string {
	syl := syllables(s)
	plain := map[int]int{1: 0, 4: 3, 8: 7, 10: 9, 13: 12}
	var b strings.Builder
	for i, x := range syl {
		if x.other != 0 {
			b.WriteRune(x.other)
			continue
		}
		if p, ok := plain[x.ini]; ok && i > 0 && syl[i-1].other == 0 && syl[i-1].fin != 0 {
			x.ini = p
		}
		b.WriteRune(rune(hangulFirst + x.ini*588 + x.vow*28 + x.fin))
	}
	return b.String()
}

// romanizeToken romanizes one word of a headword, with and without the
// inserted ㄴ (a final consonant before 이, 야, 여, 요, 유, 얘, 예).
func romanizeToken(tok string) []string {
	syl := syllables(tok)
	plain := romanizeSyllables(syl, false)
	if inserted := romanizeSyllables(syl, true); inserted != plain {
		return []string{plain, inserted}
	}
	return []string{plain}
}

func romanizeSyllables(syl []syllable, insertN bool) string {
	n := len(syl)
	ini := make([]int, n)
	fin := make([]string, n)
	for i, x := range syl {
		ini[i] = x.ini
	}
	hangul := func(i int) bool { return i < n && syl[i].other == 0 }
	for i, x := range syl {
		if x.other != 0 || x.fin == 0 {
			continue
		}
		parts := finalParts[x.fin]
		last := parts[len(parts)-1]
		single := len(parts) == 1
		sound := consonantSound(parts[0])
		if !single {
			sound = doubleSound[[2]int{parts[0], last}]
		}
		if !hangul(i + 1) {
			fin[i] = sound
			continue
		}
		next := ini[i+1]
		if next == iNg && parts[0] != iNg {
			if insertN && slices.Contains([]int{2, 3, 6, 7, 12, 17, 20}, syl[i+1].vow) {
				next = iN
				ini[i+1] = iN
			} else {
				// The final is carried to the vowel (ㅎ is silent; of a double final the second;
				// ㄷ and ㅌ before 이 become ㅈ and ㅊ, which RR writes: 같이 gachi, 굳이 guji).
				switch {
				case single && last == iH:
				case single && syl[i+1].vow == vI && (last == iD || last == iT):
					ini[i+1] = map[int]int{iD: iJ, iT: iCh}[last]
				case single:
					ini[i+1] = last
				case last == iH:
					ini[i+1] = parts[0]
				default:
					fin[i] = consonantSound(parts[0])
					ini[i+1] = last
				}
				continue
			}
		}
		rest := ""
		if !single {
			rest = consonantSound(parts[0])
		}
		switch {
		case last == iH && (next == 0 || next == 3 || next == 12):
			ini[i+1] = map[int]int{0: 15, 3: 16, 12: 14}[next]
			fin[i] = rest
			continue
		case last == iH && next == 9:
			ini[i+1] = 10
			fin[i] = rest
			continue
		case last == iH && next == iN:
			if rest == "l" {
				ini[i+1] = iR
				fin[i] = "l"
			} else {
				fin[i] = "n"
			}
			continue
		case next == iH && (sound == "k" || sound == "t" || sound == "p"):
			ini[i+1] = map[string]int{"k": 15, "t": 16, "p": 17}[sound]
			if rest == "l" {
				fin[i] = "l"
			}
			continue
		case next == iN || next == iM:
			if s, ok := map[string]string{"k": "ng", "t": "n", "p": "m"}[sound]; ok {
				sound = s
			}
			if sound == "l" && next == iN {
				ini[i+1] = iR
			}
		case next == iR:
			switch sound {
			case "n":
				sound = "l"
			case "m", "ng":
				ini[i+1] = iN
			case "k", "p":
				sound = map[string]string{"k": "ng", "p": "m"}[sound]
				ini[i+1] = iN
			}
		}
		fin[i] = sound
	}
	var b strings.Builder
	for i, x := range syl {
		if x.other != 0 {
			b.WriteRune(x.other)
			continue
		}
		c := romanInitials[ini[i]]
		if ini[i] == iR && i > 0 && fin[i-1] == "l" {
			c = "l"
		}
		b.WriteString(c + romanVowels[x.vow] + fin[i])
	}
	return b.String()
}
