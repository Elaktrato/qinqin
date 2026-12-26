package main

import (
	"qinqin/tools/internal/wiktfill"
)

// The fill-in from translation tables is the shared wiktfill package's (the Portuguese teachers' rules,
// portuguesepacks/REVIEW.md "P4"): a Spanish word with no German (English) meaning takes the German (English) words
// whose translation table lists it. fill-checks.tsv holds the teachers' check words.

// esFill is what the fill knows of Spanish: Spain's Spanish is taught, Latin America's is the other variety.
var esFill = wiktfill.Lang{
	Code: "es", Name: "Spanish", WordsPack: idWords,
	Taught: varietyES, Other: varietyLatAm, TaughtName: "Spain", OtherName: "Latin American",
	Variety:   tagVariety,
	Labels:    map[string]map[string]string{"en": enLabels, "de": deLabels},
	Masculine: "el", Feminine: "la",
	OtherColumn: "latam",
}

// fillEntries are the lexicon's entries as the fill reads them, with the map back to their lemmas, and the German
// pages joined to the first of several homographs.
func fillEntries(lx *lexicon) ([]*wiktfill.Entry, map[*wiktfill.Entry]*lemma, []wiktfill.Guess) {
	entries := make([]*wiktfill.Entry, 0, len(lx.lemmas))
	back := map[*wiktfill.Entry]*lemma{}
	of := map[*lemma]*wiktfill.Entry{}
	for _, l := range lx.lemmas {
		gender := ""
		if l.pos == "noun" && l.spelling == "" {
			gender, _ = entryGender(l.entry)
		}
		e := &wiktfill.Entry{Word: l.word, Pos: l.pos, Key: l.key, Spelling: l.spelling, Variety: l.variety,
			Gender: gender, EN: toFill(l.en), DE: toFill(l.de)}
		entries = append(entries, e)
		back[e], of[l] = l, e
	}
	var guesses []wiktfill.Guess
	for _, g := range lx.deGuesses {
		if e := of[g.target]; e != nil {
			guesses = append(guesses, wiktfill.Guess{Word: g.word, Pos: g.pos, Target: e, Senses: toFill(g.senses)})
		}
	}
	return entries, back, guesses
}

// fillBack writes the meanings the fill gave or moved back into the lemmas.
func fillBack(back map[*wiktfill.Entry]*lemma) {
	for e, l := range back {
		l.en, l.de = fromFill(e.EN), fromFill(e.DE)
	}
}

func toFill(ss []sense) []wiktfill.Sense {
	if ss == nil {
		return nil
	}
	out := make([]wiktfill.Sense, len(ss))
	for i, s := range ss {
		out[i] = wiktfill.Sense{Gloss: s.gloss, Variety: s.variety}
	}
	return out
}

func fromFill(ss []wiktfill.Sense) []sense {
	if ss == nil {
		return nil
	}
	out := make([]sense, len(ss))
	for i, s := range ss {
		out[i] = sense{s.Gloss, s.Variety}
	}
	return out
}
