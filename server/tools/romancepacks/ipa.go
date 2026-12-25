package main

import (
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// ipaStats counts the pronunciations read.
type ipaStats struct {
	taught, otherOnly, none int
}

// taughtIPA is the IPA of the taught variety an entry gives (French: the standard of France). English Wiktionary's
// pronunciation templates list the standard first and tag the other regions' lines (Quebec, Louisiana, Belgium), so
// the reading is the first phonemic transcription (/…/) that no tag gives to the other regions, one tagged with the
// taught variety as a whole coming before an untagged one; only without any, the first phonetic one ([…]; bonjour's
// narrow [bõ.ʒuə̯ʁ] tagged France gives way to the untagged /bɔ̃.ʒuʁ/). A transcription
// of one region of the taught variety (Paris, Toulouse, Southern France) or one tagged dialectal is left out. One reading: the others are
// other accents.
func (l *language) taughtIPA(sounds []kSound, st *ipaStats) []string {
	var taught, plain []string
	other := false
	for _, s := range sounds {
		ipa := packkit.CleanText(s.IPA)
		if ipa == "" || strings.Contains(ipa, "…") || l.regionalSound(s.Tags) {
			continue
		}
		switch l.tagVariety(s.Tags, s.RawTags) {
		case l.Other:
			other = true
			continue
		case l.Taught:
			taught = append(taught, ipa)
		default:
			plain = append(plain, ipa)
		}
	}
	// A liaison form (tous: /tuz‿/) gives way to the word's own reading when there is one.
	phonemic := func(x string) bool { return strings.HasPrefix(x, "/") && !strings.HasSuffix(x, "‿/") }
	ipa := ""
	for _, list := range [][]string{taught, plain} {
		if i := slices.IndexFunc(list, phonemic); i >= 0 && ipa == "" {
			ipa = list[i]
		}
	}
	for _, list := range [][]string{taught, plain} {
		if i := slices.IndexFunc(list, func(x string) bool { return strings.HasPrefix(x, "/") }); i >= 0 && ipa == "" {
			ipa = list[i]
		}
	}
	for _, list := range [][]string{taught, plain} {
		if len(list) > 0 && ipa == "" {
			ipa = list[0]
		}
	}
	switch {
	case ipa != "":
		st.taught++
		return []string{ipa}
	case other:
		st.otherOnly++
	default:
		st.none++
	}
	return nil
}

// regionalSound reports whether a pronunciation's tags give it to one region of the taught variety, or call it
// dialectal, rather than to the variety as a whole.
func (l *language) regionalSound(tags []string) bool {
	if slices.Contains(tags, "standard") {
		return false // baleine: "French, Paris, standard"
	}
	taught := slices.ContainsFunc(tags, func(t string) bool { return slices.Contains(l.TaughtTags, t) })
	return slices.ContainsFunc(tags, func(t string) bool {
		return t == "dialectal" || (slices.Contains(l.TaughtTags, t) && !slices.Contains(l.MainTags, t)) ||
			taught && slices.Contains(directionTags, t) // jaune: "France, Southern" /ʒɔn/
	})
}

// directionTags qualify a region tag to a part of it (Southern France).
var directionTags = []string{"Southern", "Northern", "Western", "Eastern", "South", "North", "West", "East"}

// bareIPA is a transcription without its slashes or brackets, syllable dots, spaces, stress marks and the liaison
// and length marks, to compare two editions' transcriptions of one word (German Wiktionary's are mostly phonemic).
func bareIPA(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '/', '[', ']', '.', ' ', '‿', 'ˈ', 'ˌ', 'ː', '(', ')', '\u031E':
			return -1
		case 'g':
			return 'ɡ'
		case 'ʀ':
			return 'ʁ' // German Wiktionary writes French r as uvular trill now and then
		}
		return r
	}, s)
}
