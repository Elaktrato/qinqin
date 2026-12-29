package main

import (
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// ipaStats counts the pronunciations read.
type ipaStats struct {
	taught, otherOnly, none, reflexive int
}

// taughtIPA is the IPA of the taught variety an entry gives (French: the standard of France). English Wiktionary's
// pronunciation templates list the standard first and tag the other regions' lines (Quebec, Louisiana, Belgium) and
// later variants (a register, a traditional /pɑt/), so the reading is the first phonemic transcription (/…/, not a
// liaison form) in the source's order that no tag gives to the other regions; only without any, the first phonetic one
// ([…]; bonjour's narrow [bõ.ʒuə̯ʁ] gives way to /bɔ̃.ʒuʁ/). A transcription of one region of the taught variety
// (Paris, Toulouse, Southern France) or one tagged dialectal is left out, except that a FallbackTags one (Paris) is
// taken when the page gives no other of the taught variety. One reading: the others are other accents.
func (l *language) taughtIPA(sounds []kSound, st *ipaStats) []string {
	var kept, fallback []string
	other := false
	for _, s := range sounds {
		ipa := packkit.CleanText(s.IPA)
		if ipa == "" || strings.Contains(ipa, "…") {
			continue
		}
		if l.regionalSound(s.Tags) {
			if !slices.Contains(s.Tags, "dialectal") && slices.ContainsFunc(s.Tags, func(t string) bool { return slices.Contains(l.FallbackTags, t) }) {
				fallback = append(fallback, ipa)
			}
			continue
		}
		if l.tagVariety(s.Tags, s.RawTags) == l.Other {
			other = true
			continue
		}
		kept = append(kept, ipa)
	}
	if len(kept) == 0 {
		kept = fallback // nom: only "Paris" /nɔ̃/ beside "Quebec"
	}
	// A liaison form (tous: /tuz‿/) gives way to the word's own reading when there is one.
	ipa := ""
	for _, ok := range []func(string) bool{
		func(x string) bool { return strings.HasPrefix(x, "/") && !strings.HasSuffix(x, "‿/") },
		func(x string) bool { return strings.HasPrefix(x, "/") },
		func(string) bool { return true },
	} {
		if i := slices.IndexFunc(kept, ok); i >= 0 {
			ipa = kept[i]
			break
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
