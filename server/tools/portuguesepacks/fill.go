package main

import (
	"encoding/json"

	"qinqin/tools/internal/wiktfill"
)

// The fill-in from translation tables (#742, Portuguese plan P4) is the shared wiktfill package's: a Portuguese word
// with no German (English) meaning takes the German (English) words whose translation table lists it, by the teacher
// review's rules (REVIEW.md, "P4", decisions D1–D26). fill-checks.tsv holds the teachers' check words.

// ptFill is what the fill knows of Portuguese: Portugal is taught, Brazil is the other variety.
var ptFill = wiktfill.Lang{
	Code: "pt", Name: "Portuguese", WordsPack: idWords,
	Taught: varietyPT, Other: varietyBR, TaughtName: "Portugal", OtherName: "Brazilian",
	Variety:   senseVariety,
	Labels:    map[string]map[string]string{"en": enLabels, "de": deLabels},
	Masculine: "o", Feminine: "a",
	OtherColumn: "brazil",
}

// fillEntries are the lexicon's entries as the fill reads them, with the map back to their lemmas, and the German
// pages joined to the first of several homographs.
func fillEntries(lx *lexicon) ([]*wiktfill.Entry, map[*wiktfill.Entry]*lemma, []wiktfill.Guess) {
	entries := make([]*wiktfill.Entry, 0, len(lx.lemmas))
	back := map[*wiktfill.Entry]*lemma{}
	of := map[*lemma]*wiktfill.Entry{}
	for _, l := range lx.lemmas {
		e := &wiktfill.Entry{Word: l.word, Pos: l.pos, Key: l.key, Spelling: l.spelling, Variety: l.variety,
			Gender: nounGender(l), EN: toFill(l.en), DE: toFill(l.de)}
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

// nounGender is a noun entry's gender (m, f, common) or "" when it has none (it changes with the meaning). A head that
// names both genders, one of them qualified (chiclete: Brazil m, Portugal f), is common here: a table line of either
// gender names the word.
func nounGender(l *lemma) string {
	if g, _ := tagGender(l.entry); g == "common" {
		return g
	}
	var g grammar
	if json.Unmarshal([]byte(l.attrs["grammar"]), &g) != nil {
		return ""
	}
	return g.Gender
}
