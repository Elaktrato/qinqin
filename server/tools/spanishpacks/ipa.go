package main

import (
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// ipaStats counts the pronunciations read.
type ipaStats struct {
	spain, latAmOnly, none int
}

// spainIPA is the IPA of Spain (Madrid's standard: distinción, yeísmo) an entry gives: English Wiktionary's {{es-IPA}}
// lists that accent first (hacer: /aˈθeɾ/, then seseo's /aˈseɾ/; calle: /ˈkaʝe/ before the ʎ and ʃ accents), and
// kaikki.org's extract keeps the order but not the accent names. So the reading is the first phonemic transcription
// (/…/; else the first phonetic one, […]) that no tag gives to Latin America only; a transcription tagged Spain comes
// before an untagged one. A transcription of one region (Andalusia's /eɾ/ for el, its aspirated [e(h)ˈt̪(ʰ)a(ɾ)] for
// estar) or one tagged dialectal is not Madrid's standard and is left out, so the untagged /el/ and /esˈtaɾ/ win. One
// reading: the others are other accents.
func spainIPA(sounds []kSound, st *ipaStats) []string {
	var spain, plain []string
	latAm := false
	for _, s := range sounds {
		ipa := packkit.CleanText(s.IPA)
		if ipa == "" || strings.Contains(ipa, "…") || regionalSound(s.Tags) {
			continue
		}
		switch tagVariety(s.Tags, s.RawTags) {
		case varietyLatAm:
			latAm = true
			continue
		case varietyES:
			spain = append(spain, ipa)
		default:
			plain = append(plain, ipa)
		}
	}
	pick := func(list []string) string {
		if i := slices.IndexFunc(list, func(x string) bool { return strings.HasPrefix(x, "/") }); i >= 0 {
			return list[i]
		}
		if len(list) > 0 {
			return list[0]
		}
		return ""
	}
	ipa := pick(spain)
	if ipa == "" {
		ipa = pick(plain)
	}
	switch {
	case ipa != "":
		st.spain++
		return []string{ipa}
	case latAm:
		st.latAmOnly++
	default:
		st.none++
	}
	return nil
}

// regionalSound reports whether a pronunciation's tags give it to one region of Spain, or call it dialectal, rather
// than to Spain as a whole.
func regionalSound(tags []string) bool {
	return slices.ContainsFunc(tags, func(t string) bool {
		return t == "dialectal" || (slices.Contains(spainTags, t) && t != "Spain" && t != "Castile")
	})
}

// bareIPA is a transcription without its slashes or brackets, syllable dots and spaces, and with the allophones a
// phonetic transcription writes as their phonemes (ð d, β b, ɣ ɡ), to compare two editions' transcriptions of one word
// (German Wiktionary's are mostly phonemic).
func bareIPA(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '/', '[', ']', '.', ' ', '‿', 'ˈ', 'ˌ', '\u031E':
			return -1
		case 'ð':
			return 'd'
		case 'β':
			return 'b'
		case 'ɣ', 'g':
			return 'ɡ'
		}
		return r
	}, s)
}
