package main

import (
	"slices"

	"qinqin/tools/internal/packkit"
)

// Form pages that are words of their own (#835): English Wiktionary files melhor and pior as the comparative degree
// of bom and mau, and vários as the plural of vário, while learners look them up, and the level placements teach them,
// as words (maior and menor are entries already). Their form-index lines stay, so the word page also links the word
// they are a form of.

// isComparativePage reports whether a form page has a comparative sense ("comparative degree of bom: better"): only
// the suppletive melhor and pior are written so.
func isComparativePage(e kEntry) bool {
	return slices.ContainsFunc(e.Senses, func(s kSense) bool { return slices.Contains(s.Tags, "comparative") })
}

// addOwnDeterminers makes an entry of each determiner's form page whose word has pages but no determiner one
// (vários: vário is only an adjective); the form pages of a determiner (minha, meus of meu; meos of the old spelling
// meo) stay forms. It runs once every English page is read.
func (lx *lexicon) addOwnDeterminers() {
	for _, e := range lx.detForms {
		of := packkit.CleanText(e.Senses[0].FormOf[0].Word)
		words := lx.byWord[of]
		if len(words) == 0 || slices.ContainsFunc(words, func(l *lemma) bool { return l.pos == "determiner" }) {
			continue
		}
		lx.st.ownForms = append(lx.st.ownForms, e.Word+"|"+packkit.PosName(e.Pos))
		lx.addLemma(e)
	}
	lx.detForms = nil
	slices.Sort(lx.st.ownForms)
}
