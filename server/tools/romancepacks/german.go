package main

import (
	"regexp"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// addGerman takes one entry of German Wiktionary: its German senses join the entry of the same form and part of
// speech (the one whose IPA matches, for homographs; the headword, for another spelling), or make an entry of their
// own for a word English Wiktionary lacks. A form page is counted.
func (lx *lexicon) addGerman(e kEntry) {
	if isFormPage(e) || isAltPage(e) || slices.Contains(e.Tags, "form-of") { // "Konjugierte Form" pages tag the entry
		lx.st.formPages++
		return
	}
	var senses []sense
	for _, s := range e.Senses {
		g := ""
		if n := len(s.Glosses); n > 0 {
			g = packkit.CleanText(strings.Join(s.Glosses, " "))
		}
		if g == "" || slices.Contains(s.Tags, "no-gloss") {
			continue
		}
		v := lx.lang.tagVariety(s.Tags, s.RawTags)
		lx.st.senseLabels["de "+orNone(v)]++
		senses = append(senses, sense{lx.lang.germanLabelled(g, v, s.RawTags), v})
	}
	if len(senses) == 0 {
		lx.st.deDropped++
		return
	}
	pos := packkit.PosName(e.Pos)
	var cands []*lemma
	for _, l := range lx.byWord[e.Word] {
		if l.pos == pos {
			cands = append(cands, l)
		}
	}
	if len(cands) == 0 {
		// German Wiktionary names some parts of speech otherwise (le: Artikel, English article; y: Adverb, English
		// pronoun; premier: Numerale, English adjective; million: Substantiv, English numeral).
		for _, l := range lx.byWord[e.Word] {
			if slices.Contains(posKin[pos], l.pos) {
				cands = append(cands, l)
			}
		}
	}
	// A page of no word class (a phrase, an abbreviation, a page tagged phrase: en berne) joins the word's one entry, unless another German page made
	// it (les: Artikel, then Pronomen); a noun, verb, adjective or adverb page of a word English has only in another
	// class makes its own entry (enceinte: the adjective "schwanger", English only the noun).
	if len(cands) == 0 && len(lx.byWord[e.Word]) == 1 && !lx.byWord[e.Word][0].fromGerman &&
		(!slices.Contains(wordClasses, pos) || slices.Contains(e.Tags, "phrase")) {
		cands = lx.byWord[e.Word]
	}
	var target *lemma
	switch len(cands) {
	case 0:
	case 1:
		target = cands[0]
	default:
		target = cands[0]
		guessed := true
		// A noun's gender tells homographs apart (le livre "Buch", la livre "Pfund"), else an IPA only one of them has;
		// with several of the page's gender, only they are candidates.
		if g := germanGender(e.Tags); pos == "noun" && g != "" {
			same := slices.DeleteFunc(slices.Clone(cands), func(l *lemma) bool { gl, _ := lx.lang.entryGender(l.entry); return gl != g })
			switch len(same) {
			case 0:
			case 1:
				target, guessed = same[0], false
				lx.st.deByGender++
			default:
				cands, target = same, same[0]
			}
		}
		for _, s := range e.Sounds {
			ipa := bareIPA(s.IPA)
			if !guessed {
				break
			}
			if ipa == "" {
				continue
			}
			if c := lx.only(cands, func(l *lemma) bool {
				return slices.ContainsFunc(l.ipa, func(x string) bool { return bareIPA(x) == ipa })
			}); c != nil {
				target, guessed = c, false
				lx.st.deByIPA++
			}
		}
		if guessed && target.spelling == "" {
			lx.deGuesses = append(lx.deGuesses, deGuess{word: e.Word, pos: target.pos, target: target, senses: senses})
		}
	}
	if target != nil && target.spelling != "" {
		for _, h := range lx.byWord[target.spelling] {
			if h.spelling == "" && h.pos == target.pos {
				target = h
				// German Wiktionary's own spelling line ("reformierte Rechtschreibung (1990) von oignon") says nothing
				// on the headword.
				senses = slices.DeleteFunc(senses, func(s sense) bool { return spellingLineRe.MatchString(s.gloss) })
				break
			}
		}
		if len(senses) == 0 {
			lx.st.deDropped++
			return
		}
	}
	if target == nil {
		lx.st.deNew++
		lx.push(&lemma{word: e.Word, pos: pos, fromGerman: true, entry: e, de: senses, ipa: lx.lang.taughtIPA(e.Sounds, &lx.st.ipa)})
		return
	}
	lx.st.deMatched++
	for _, s := range senses {
		if !slices.ContainsFunc(target.de, func(x sense) bool { return x.gloss == s.gloss }) {
			target.de = append(target.de, s)
		}
	}
}

// spellingLineRe is a German sense that only names another spelling ("Nebenform von", "reformierte Rechtschreibung
// (1990) von").
var spellingLineRe = regexp.MustCompile(`(?i)(schreibung|schreibweise|nebenform|variante)\b[^:]*\bvon\b`)

// only is the one candidate ok holds for, nil for none or several.
func (lx *lexicon) only(cands []*lemma, ok func(*lemma) bool) *lemma {
	var found *lemma
	for _, c := range cands {
		if ok(c) {
			if found != nil {
				return nil
			}
			found = c
		}
	}
	return found
}

// germanGender is a German Wiktionary page's gender tag (m, f), "" for none or both.
func germanGender(tags []string) string {
	m, f := genderTags(tags)
	switch {
	case m && !f:
		return "m"
	case f && !m:
		return "f"
	}
	return ""
}

// germanLabelled is a German sense with its variety label in front and the source's other labels of that sense beside
// it ("(außerhalb Frankreichs, umgangssprachlich) Auto"); a sense without a variety label is left as the source gives
// it.
func (lg *language) germanLabelled(g, variety string, raw []string) string {
	l, ok := lg.DeLabels[variety]
	if !ok {
		return g
	}
	parts := []string{l}
	for _, t := range raw {
		t = packkit.CleanText(t)
		if t == "" || lg.tagVariety(nil, []string{t}) != "" {
			continue
		}
		if !slices.Contains(parts, t) {
			parts = append(parts, t)
		}
	}
	return "(" + strings.Join(parts, ", ") + ") " + g
}

// wordClasses are the parts of speech whose German page joins no entry of another part of speech outside posKin.
var wordClasses = []string{"noun", "verb", "adjective", "adverb"}

// posKin are the parts of speech a German page's part of speech may stand for when the word has no entry of its own
// part of speech.
var posKin = map[string][]string{
	"determiner": {"article", "adjective"}, "article": {"determiner"},
	"adjective": {"determiner", "numeral"}, "numeral": {"adjective", "determiner", "noun"},
	"noun": {"name", "numeral"}, "name": {"noun"}, "adverb": {"pronoun", "interjection", "preposition"},
}
