package main

import "qinqin/tools/internal/packkit"

// gloss-overrides.tsv (#206) fixes meanings a review found wrong: a missing meaning (anūkė "granddaughter"), a wrong
// first sense (aikštė "glade" before "square", narys "joint" before "member"), a sense that belongs to no homograph (tirpti "to solidify"), a label
// Wiktionary's tags do not say (kinietis). Its format and semantics are packkit's (ReadGlossOverrides, shared with
// the Portuguese and Spanish packs); the reasons are in REVIEW-meanings.md. The extracts and the AI's answers are never
// edited for a meaning.

// splitGlossOverrides sends each override to the packs that hold the word's meanings in its language: Wiktionary's
// (enwiktionary-lt-en, dewiktionary-lt-de) when they have a line for the key, else the AI packs' (lt-en-ai, lt-de-ai)
// when they have one or the key is an lt-words-ai word; else Wiktionary's, where a "+" line gives an lt-words word its
// first meaning in that language (and a line naming no word is reported). ap is nil without the AI packs.
func splitGlossOverrides(lx *lexicon, ap *aiPacks, ovs []packkit.GlossOverride) (wikt, ai []packkit.GlossOverride) {
	wiktHas := map[string]bool{}
	for _, l := range lx.lemmas {
		if len(l.en) > 0 {
			wiktHas["en\t"+l.key] = true
		}
		if len(l.de) > 0 {
			wiktHas["de\t"+l.key] = true
		}
	}
	aiHas := func(lang, key string) bool {
		if ap == nil {
			return false
		}
		if w := ap.byKey[key]; w != nil {
			return true
		}
		return lang == "de" && ap.deWikt[key] != nil
	}
	for _, o := range ovs {
		if !wiktHas[o.Lang+"\t"+o.Key] && aiHas(o.Lang, o.Key) {
			ai = append(ai, o)
		} else {
			wikt = append(wikt, o)
		}
	}
	return wikt, ai
}
