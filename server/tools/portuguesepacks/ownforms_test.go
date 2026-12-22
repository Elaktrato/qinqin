package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// #835: the level placements melhor, pior and vários (A2) need words of their own, though English Wiktionary files
// them as form pages (comparative degree of bom; masculine plural of vário). A form page with a comparative sense (the
// suppletive melhor and pior, as maior and menor are entries) and a determiner's form page whose word has no
// determiner page (vários: vário is only an adjective) are entries; their form-index lines stay. Other form pages of
// determiners (minha, meus: meu is a determiner) make no entry.
func TestFormPagesOfTheirOwn(t *testing.T) {
	out, report := buildSample(t, sampleOverrides)
	keys, byWord := words(t, out)
	en := meaningsOf(t, out, idMeaningEN)
	for key, want := range map[string]string{
		"melhor|adjective":  "comparative degree of bom: better",
		"melhor|adverb":     "comparative degree of bem: better",
		"vários|determiner": "masculine plural of vário",
	} {
		if _, ok := keys[key]; !ok {
			t.Errorf("no entry %s", key)
			continue
		}
		if got := en[key]; len(got) == 0 || got[0][0] != want {
			t.Errorf("%s (en) = %v, want %q first", key, got, want)
		}
	}
	if got := en["melhor|adjective"]; len(got) != 2 || got[1][0] != "(with definite article) superlative degree of bom: best" {
		t.Errorf("melhor|adjective (en) = %v, want the superlative second", got)
	}
	for _, w := range []string{"minha", "meus"} {
		if ls := byWord[w]; len(ls) > 0 {
			t.Errorf("%s: entries %v, want none (a form of the determiner meu)", w, ls)
		}
	}
	forms := string(gunzip(t, mustRead(t, filepath.Join(out, idForms, "forms.tsv.gz"))))
	for _, want := range []string{"melhor\tbom\tadjective\t", "melhor\tbem\tadverb\t", "vários\tvário\tadjective\t"} {
		if !strings.Contains(forms, want) {
			t.Errorf("forms.tsv lacks %q", want)
		}
	}
	if want := "- form pages that are words of their own (a comparative; a determiner form of a word with no determiner page): 3: melhor|adjective, melhor|adverb, vários|determiner"; !strings.Contains(report, want) {
		t.Errorf("REPORT.md lacks %q:\n%s", want, report)
	}
}
