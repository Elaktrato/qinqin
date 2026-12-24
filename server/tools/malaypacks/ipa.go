package main

import (
	"strings"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

// pickIPA is a word's pronunciation: Wiktionary's first phonemic IPA
// (/ˈapə/), else its first phonetic one ([ma.ʔaf]), which is all many Malay
// entries have. A transcription without a stress mark gets Malay's: on the
// last syllable but one, or on the last when that one has a schwa
// (/səlamat paɡi/ is /səˈlamat ˈpaɡi/, /pərlu/ is /pərˈlu/), word by word.
func pickIPA(sounds []kSound) string {
	var phonetic string
	for _, s := range sounds {
		ipa := packkit.CleanText(s.IPA)
		switch {
		case strings.HasPrefix(ipa, "/") && strings.HasSuffix(ipa, "/") && len(ipa) > 2:
			return stressIPA(ipa)
		case phonetic == "" && strings.HasPrefix(ipa, "[") && strings.HasSuffix(ipa, "]") && len(ipa) > 2:
			phonetic = ipa
		}
	}
	if phonetic == "" {
		return ""
	}
	return stressIPA(phonetic)
}

// stressIPA adds the stress mark to each word of a transcription that has
// none; one with a mark anywhere is Wiktionary's own and stays.
func stressIPA(ipa string) string {
	if strings.ContainsAny(ipa, "ˈˌ") {
		return ipa
	}
	open, close := ipa[:1], ipa[len(ipa)-1:]
	words := strings.Split(ipa[1:len(ipa)-1], " ")
	for i, w := range words {
		words[i] = stressWord(w)
	}
	return open + strings.Join(words, " ") + close
}

const ipaVowels = "aeiouəɛɔɪʊɐæɑ"

// nonSyllabic is the mark of a vowel that belongs to the one before it
// (the i̯ of ai̯).
const nonSyllabic = '\u032F'

// stressWord marks one word. A word written with syllable dots (ma.ʔaf) is
// split at them; otherwise each vowel is a syllable (ia in albenia is two)
// unless marked non-syllabic, and a syllable starts at the consonant before
// its vowel (two before it for a cluster such as pr or kl). A word of one
// syllable, or one whose syllables cannot be told, stays as it is.
func stressWord(w string) string {
	if strings.Contains(w, ".") {
		sylls := strings.Split(w, ".")
		k := stressed(len(sylls), func(i int) bool { return strings.ContainsRune(sylls[i], 'ə') })
		if k < 0 {
			return w
		}
		sylls[k] = "ˈ" + sylls[k]
		out := sylls[0]
		for i := 1; i < len(sylls); i++ {
			if i == k {
				out += sylls[i]
			} else {
				out += "." + sylls[i]
			}
		}
		return out
	}
	rs := []rune(w)
	var nuclei []int // index of each syllable's vowel
	for i, r := range rs {
		if !strings.ContainsRune(ipaVowels, r) {
			continue
		}
		if i+1 < len(rs) && rs[i+1] == nonSyllabic {
			if len(nuclei) > 0 {
				continue
			}
		}
		nuclei = append(nuclei, i)
	}
	k := stressed(len(nuclei), func(i int) bool { return rs[nuclei[i]] == 'ə' })
	if k < 0 {
		return w
	}
	start := nuclei[k]
	prev := -1
	if k > 0 {
		prev = nuclei[k-1]
	}
	// The consonants between the two vowels: the syllable takes the last (with its tie and marks).
	var cons []int
	for i := prev + 1; i < start; i++ {
		if isConsonant(rs[i]) {
			cons = append(cons, i)
		}
	}
	if len(cons) > 0 {
		at := cons[len(cons)-1]
		if at > 0 && rs[at-1] == '\u0361' && len(cons) > 1 { // t͡ʃ: the tie joins two letters
			at = cons[len(cons)-2]
		}
		if len(cons) >= 2 && k > 0 {
			first := cons[len(cons)-2]
			if first == at-1 && strings.ContainsRune("pbtdkɡf", rs[first]) && strings.ContainsRune("rl", rs[at]) {
				at = first
			}
		}
		start = at
	}
	if k == 0 {
		start = 0
		for start < len(rs) && (rs[start] == '(' || rs[start] == '-') {
			start++
		}
	}
	return string(rs[:start]) + "ˈ" + string(rs[start:])
}

// stressed is the syllable Malay stresses among n: the last but one, or the
// last when the last but one has a schwa; -1 for a word of one syllable.
func stressed(n int, schwa func(int) bool) int {
	if n < 2 {
		return -1
	}
	if schwa(n - 2) {
		return n - 1
	}
	return n - 2
}

func isConsonant(r rune) bool {
	if r < utf8.RuneSelf {
		return r >= 'a' && r <= 'z' && !strings.ContainsRune(ipaVowels, r)
	}
	return strings.ContainsRune("ŋɲʃʒɡʔɣχçʎɾɹʋθðʤʧ", r)
}
