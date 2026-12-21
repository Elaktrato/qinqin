package main

import (
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// maxIPA is the most IPA readings an entry keeps.
const maxIPA = 3

// regionalWords mark a sound of one region of Portugal (a sub-accent the packs leave out, ruling 8.1): what a tag or
// raw tag holding one of them names.
var regionalWords = []string{"northern", "southern", "central", "lisbon", "porto", "minho", "alentejo", "algarve",
	"azores", "madeira", "beira", "trás-os-montes", "coimbra", "braga", "rural", "dialect", "regional"}

// ipaStats counts the pronunciations read.
type ipaStats struct {
	portugal, brazilOnly, none, regional int
}

// portugalIPA is the IPA of Portugal an English Wiktionary entry gives ({{pt-IPA}}, ruling 8.1): the transcriptions
// labelled Portugal and no region of it, the phonetic ones ([…]) when there are any, else the phonemic ones (/…/), in
// the source's order, at most three. The Brazilian ones are dropped; *brazilOnly says the entry had only those.
func portugalIPA(sounds []kSound, st *ipaStats) []string {
	var phonetic, phonemic []string
	brazil := false
	for _, s := range sounds {
		ipa := packkit.CleanText(s.IPA)
		if ipa == "" {
			continue
		}
		if senseVariety(s.Tags, s.RawTags) == varietyBR {
			brazil = true
			continue
		}
		if !hasAny(s.Tags, s.RawTags, portugalTags, portugalWords) {
			continue
		}
		if regional(s.Tags) || regional(s.RawTags) {
			st.regional++
			continue
		}
		list := &phonemic
		if strings.HasPrefix(ipa, "[") {
			list = &phonetic
		}
		if !slices.Contains(*list, ipa) {
			*list = append(*list, ipa)
		}
	}
	out := phonetic
	if len(out) == 0 {
		out = phonemic
	}
	if len(out) > maxIPA {
		out = out[:maxIPA]
	}
	switch {
	case len(out) > 0:
		st.portugal++
	case brazil:
		st.brazilOnly++
	default:
		st.none++
	}
	return out
}

func regional(tags []string) bool {
	for _, t := range tags {
		lt := strings.ToLower(t)
		for _, w := range regionalWords {
			if strings.Contains(lt, w) {
				return true
			}
		}
	}
	return false
}

// bareIPA is a transcription without its slashes or brackets, syllable dots and spaces, and with the allophones a
// phonetic transcription writes as their phonemes (ð d, β b, ɣ ɡ, ɫ l), to compare two editions' transcriptions of
// one word (German Wiktionary's are mostly phonemic).
func bareIPA(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '/', '[', ']', '.', ' ', '‿':
			return -1
		case 'ð':
			return 'd'
		case 'β':
			return 'b'
		case 'ɣ', 'g':
			return 'ɡ'
		case 'ɫ':
			return 'l'
		}
		return r
	}, s)
}
