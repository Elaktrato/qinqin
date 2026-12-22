package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// The ready-made decks' review (#750, REVIEW.md "The decks' word data") found word data the parser read wrong: these
// tests hold each case with the extract's own shape.

func entryJSON(t *testing.T, s string) kEntry {
	t.Helper()
	var e kEntry
	if err := json.Unmarshal([]byte(s), &e); err != nil {
		t.Fatal(err)
	}
	return e
}

// A gender the head qualifies (obsolete, rare, nonstandard, another country) is not the word's gender in Portugal:
// mapa is masculine ("m or (obsolete) f"), not common; drive is feminine in Portugal.
func TestGenderOfAQualifiedHead(t *testing.T) {
	for _, c := range []struct{ name, entry, want string }{
		{"mapa", `{"word":"mapa","pos":"noun","head_templates":[{"name":"pt-noun","args":{"1":"m,f<l:obsolete>","dim":"mapinha"}}],
			"senses":[{"glosses":["map"],"tags":["feminine","masculine","obsolete"]}]}`, "m"},
		{"drive", `{"word":"drive","pos":"noun","head_templates":[{"name":"pt-noun","args":{"1":"m<l:Brazil>,f<l:Portugal>"}}],
			"senses":[{"glosses":["drive"],"tags":["Brazil","Portugal","feminine","masculine"]}]}`, "f"},
		{"cedilha", `{"word":"cedilha","pos":"noun","head_templates":[{"name":"pt-noun","args":{"1":"f,m<l:nonstandard>"}}],
			"senses":[{"glosses":["cedilla"],"tags":["feminine","masculine","nonstandard"]}]}`, "f"},
		{"no qualifier: one form for both", `{"word":"estudante","pos":"noun","head_templates":[{"name":"pt-noun","args":{"1":"mf"}}],
			"senses":[{"glosses":["student"],"tags":["feminine","masculine"]}]}`, "common"},
		{"no gender of Portugal: the tags", `{"word":"flat","pos":"noun","head_templates":[{"name":"pt-noun","args":{"1":"m<l:Brazil>,f<l:Mozambique>"}}],
			"senses":[{"glosses":["flat"],"tags":["Brazil","Mozambique","feminine","masculine"]}]}`, "common"},
		{"a head with no template", `{"word":"casa","pos":"noun","senses":[{"glosses":["house"],"tags":["feminine"]}]}`, "f"},
	} {
		if got, _ := entryGender(entryJSON(t, c.entry)); got != c.want {
			t.Errorf("%s: gender %q, want %q", c.name, got, c.want)
		}
	}
}

// The fill's gender check (D13) still takes a table line of either gender a qualified head names: Kaugummi's table
// names o chiclete (Brazil), Landkarte's a mapa (obsolete).
func TestFillGenderOfAQualifiedHead(t *testing.T) {
	e := entryJSON(t, `{"word":"chiclete","pos":"noun","head_templates":[{"name":"pt-noun","args":{"1":"m<l:Brazil>,f<l:Portugal>"}}],
		"senses":[{"glosses":["gum"],"tags":["Brazil","Portugal","feminine","masculine"]}]}`)
	l := &lemma{word: "chiclete", pos: "noun", entry: e, attrs: map[string]string{"grammar": encodeGrammar(nominalGrammar("noun", e, nil, &tableStats{formTags: map[string]int{}}))}}
	if g := nounGender(l); g != "common" {
		t.Errorf("chiclete: the fill's gender %q, want common", g)
	}
}

// A feminine noun's masculine forms (filha: filho, filhos) are its counterpart's, not its plurals.
func TestFeminineNounPlural(t *testing.T) {
	e := entryJSON(t, `{"word":"filha","pos":"noun","forms":[{"form":"filhas","tags":["plural"]},{"form":"filho","tags":["masculine"]},
		{"form":"filhos","tags":["masculine","plural"]}],"senses":[{"glosses":["daughter"],"tags":["feminine"]}]}`)
	g := nominalGrammar("noun", e, nil, &tableStats{formTags: map[string]int{}})
	if g.Gender != "f" || !slices.Equal(g.Plural, []string{"filhas"}) || g.Feminine != nil || g.FemininePlural != nil {
		t.Errorf("filha = %+v, want feminine, plural filhas only", g)
	}
}

// A European form that takes its Brazilian word's senses keeps the gender its own page gives on its sense: duche is
// masculine, though ducha is feminine.
func TestEuropeanFormKeepsItsGender(t *testing.T) {
	lx := newLexicon()
	lx.addEnglish(entryJSON(t, `{"word":"ducha","pos":"noun","forms":[{"form":"duchas","tags":["plural"]}],
		"senses":[{"glosses":["shower"],"tags":["feminine"]}]}`))
	lx.addEnglish(entryJSON(t, `{"word":"duche","pos":"noun","forms":[{"form":"duches","tags":["plural"]}],
		"senses":[{"glosses":["European Portuguese standard form of ducha (“shower”)"],"tags":["masculine"],"alt_of":[{"word":"ducha"}]}]}`))
	lx.resolveSpellings()
	lx.finish()
	ls := lx.byWord["duche"]
	if len(ls) != 1 {
		t.Fatalf("duche: %d entries, want 1", len(ls))
	}
	var g grammar
	if err := json.Unmarshal([]byte(ls[0].attrs["grammar"]), &g); err != nil {
		t.Fatal(err)
	}
	if g.Gender != "m" || !slices.Equal(g.Plural, []string{"duches"}) {
		t.Errorf("duche = %+v, want masculine, plural duches", g)
	}
}

// A filled meaning that only repeats one before it is left out (#860, the decks' review round 2): the same German
// gloss text, the same sense of the same German entry written again (one sense named by two table lines), or the word
// an earlier meaning's bracket is (Scheiße (Kot), then Kot; round 2). Another sense of the same German entry is a
// meaning of its own and stays (apagar: löschen the fire, the light, the data; conta: Konto (Bankwesen), Konto
// (Buchhaltung)), and so does the bare word beside a bracketed sense (afundar: versinken, versinken (in einen Zustand
// geraten)), a word named among others in a bracket (de novo: neuerdings (erneut, nochmals, wiederum), then wiederum)
// and another German entry of the same word (banco: Bank the institute, Bank the seat).
func TestRepeatedMeaning(t *testing.T) {
	m := func(gloss, base string, entry int, sense string) shownMeaning {
		return shownMeaning{gloss, base, entry, sense}
	}
	for _, c := range []struct {
		before []shownMeaning
		next   shownMeaning
		want   bool
	}{
		{[]shownMeaning{m("Konto (Bankwesen)", "Konto", 7, "1")}, m("Konto (Bankwesen)", "Konto", 8, "2"), true},
		{[]shownMeaning{m("Konto (Bankwesen)", "Konto", 7, "1")}, m("Konto (Geldkonto)", "Konto", 7, "1"), true},
		{[]shownMeaning{m("Empfang (Rezeption)", "Empfang", 3, "4")}, m("Empfang (die Rezeption)", "Empfang", 3, "4"), true},
		{[]shownMeaning{m("Scheiße (Kot)", "Scheiße", 1, "1")}, m("Kot", "Kot", 2, ""), true},
		{[]shownMeaning{m("Konto (Bankwesen)", "Konto", 7, "1")}, m("Konto (Buchhaltung)", "Konto", 7, "2"), false},
		{[]shownMeaning{m("löschen (ein Feuer vernichten)", "löschen", 5, "1")},
			m("löschen (das Leuchten einer Lichtquelle beenden)", "löschen", 5, "2"), false},
		{[]shownMeaning{m("versinken (in einen Zustand geraten)", "versinken", 2, "2")}, m("versinken", "versinken", 2, ""), false},
		{[]shownMeaning{m("Berlin (Hauptstadt Deutschlands)", "Berlin", 2, "1")}, m("Berlin (deutsches Bundesland)", "Berlin", 2, "3"), false},
		{[]shownMeaning{m("neuerdings (erneut, nochmals, wiederum)", "neuerdings", 1, "2")}, m("wiederum", "wiederum", 3, "1"), false},
		{[]shownMeaning{m("Scheiße", "Scheiße", 1, "")}, m("Scheiße (etwas sehr Schlechtes)", "Scheiße", 1, "2"), false},
		{[]shownMeaning{m("Bank (Geldinstitut)", "Bank", 1, "1")}, m("Bank (Sitzbank)", "Bank", 2, "1"), false},
		{[]shownMeaning{m("Rechnung (Mathematik)", "Rechnung", 1, "1")}, m("Konto (Bankwesen)", "Konto", 2, "1"), false},
	} {
		if got := repeatsEarlier(c.before, c.next); got != c.want {
			t.Errorf("%q after %v: %v, want %v", c.next.gloss, c.before, got, c.want)
		}
	}
}

// Another sense of a German entry takes a place under the meaning cap (D23) like any meaning, so a lower-ranked word
// stays cut (#860: when the repeat rule left out apagar's second and third löschen, the freed places let comum's
// "platt (erschöpft)", cacau's "Schickermoos" and posição's "Stellung" up); a true repeat takes none.
func TestRepeatedMeaningUnderCap(t *testing.T) {
	lx := newLexicon()
	l := &lemma{word: "apagar", pos: "verb", key: "apagar|verb"}
	lx.push(l)
	f := newFiller(lx, "de", nil)
	add := func(gloss, base string, order int, sense string, weight int) {
		f.cands[l] = append(f.cands[l], fillCand{gloss: gloss, base: base, lineReg: -1, headReg: -1, weight: weight, order: order, sense: sense})
	}
	add("löschen (ein Feuer vernichten)", "löschen", 1, "1", 20)
	add("löschen (Feuer bekämpfen)", "löschen", 1, "1", 19)
	add("löschen (das Leuchten einer Lichtquelle beenden)", "löschen", 1, "2", 18)
	add("löschen (Inhalte oder Daten entfernen)", "löschen", 1, "3", 17)
	add("ausmachen", "ausmachen", 2, "", 16)
	add("tilgen", "tilgen", 3, "", 15)
	add("abwischen", "abwischen", 4, "", 14)
	f.order = []*lemma{l}
	f.apply()
	var got []string
	for _, s := range l.de {
		got = append(got, s.gloss)
	}
	want := []string{"löschen (ein Feuer vernichten)", "löschen (das Leuchten einer Lichtquelle beenden)",
		"löschen (Inhalte oder Daten entfernen)", "ausmachen", "tilgen"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// ipa-overrides.tsv replaces an entry's IPA of Portugal where Wiktionary's is not Portugal's (camião /kaˈmjɐ̃w̃/) or
// opens with a fast-speech form (dezassete [d͡zɐˈsɛt]).
func TestIPAOverrides(t *testing.T) {
	ovs, err := parseIPAOverrides(strings.NewReader("word\tpos\tipa\treason\ncamião\tnoun\t/kɐˈmjɐ̃w̃/\tunstressed a\n" +
		"equipa\tnoun\t/iˈki.pɐ/; /eˈki.pɐ/\torder\nnada\tnoun\t/x/\tnot in the extract\n"))
	if err != nil {
		t.Fatal(err)
	}
	lx := newLexicon()
	camiao := &lemma{word: "camião", pos: "noun", ipa: []string{"/kaˈmjɐ̃w̃/"}}
	equipa := &lemma{word: "equipa", pos: "noun", ipa: []string{"/eˈki.pɐ/", "/iˈki.pɐ/"}}
	verb := &lemma{word: "equipa", pos: "verb", ipa: []string{"/eˈki.pɐ/"}}
	lx.push(camiao)
	lx.push(equipa)
	lx.push(verb)
	missed := lx.applyIPAOverrides(ovs)
	if !slices.Equal(camiao.ipa, []string{"/kɐˈmjɐ̃w̃/"}) || !slices.Equal(equipa.ipa, []string{"/iˈki.pɐ/", "/eˈki.pɐ/"}) || !slices.Equal(verb.ipa, []string{"/eˈki.pɐ/"}) {
		t.Errorf("camião %v, equipa %v, equipa (verb) %v", camiao.ipa, equipa.ipa, verb.ipa)
	}
	if !slices.Equal(missed, []string{"nada|noun"}) {
		t.Errorf("missed %v, want nada|noun", missed)
	}
	if ovs, err := readIPAOverrides("ipa-overrides.tsv"); err != nil || len(ovs) == 0 {
		t.Errorf("ipa-overrides.tsv: %v (%d lines)", err, len(ovs))
	}
	for _, bad := range []string{
		"word\tpos\n",
		"word\tpos\tipa\treason\ncamião\tnoun\t/kɐˈmjɐ̃w̃/\n",
		"word\tpos\tipa\treason\ncamião\tnum\t/kɐˈmjɐ̃w̃/\twhy\n",
		"word\tpos\tipa\treason\ncamião\tnoun\tkɐˈmjɐ̃w̃\twhy\n",
		"word\tpos\tipa\treason\ncamião\tnoun\t\twhy\n",
	} {
		if _, err := parseIPAOverrides(strings.NewReader(bad)); err == nil {
			t.Errorf("parseIPAOverrides accepted %q", bad)
		}
	}
}

// A label wiktextract reads as a form ("metaphonic", desporto's plural: the head's open ó) is no form of the word: it
// never stands in a plural or feminine list (#860, the decks' review D29).
func TestFormLabelLeftOut(t *testing.T) {
	st := &tableStats{formTags: map[string]int{}}
	noun := entryJSON(t, `{"word":"desporto","pos":"noun","forms":[{"form":"desportos","tags":["plural"]},{"form":"metaphonic","tags":["plural"]}],
		"senses":[{"glosses":["sport"],"tags":["masculine"]}]}`)
	if g := nominalGrammar("noun", noun, nil, st); !slices.Equal(g.Plural, []string{"desportos"}) {
		t.Errorf("desporto plural %q, want desportos", g.Plural)
	}
	adj := entryJSON(t, `{"word":"novo","pos":"adj","forms":[{"form":"nova","tags":["feminine"]},{"form":"novos","tags":["masculine","plural"]},
		{"form":"novas","tags":["feminine","plural"]},{"form":"metaphonic","tags":["feminine","plural"]}],"senses":[{"glosses":["new"]}]}`)
	if g := nominalGrammar("adjective", adj, nil, st); !slices.Equal(g.FemininePlural, []string{"novas"}) || !slices.Equal(g.Plural, []string{"novos"}) {
		t.Errorf("novo = %+v, want plural novos, feminine plural novas", g)
	}
}

// grammar-overrides.tsv gives an entry the gender and plural of Portugal where Wiktionary's head does not (#860, the
// decks' review: o wok, not a wok; os covers, not coveres); a field left empty keeps the build's.
func TestGrammarOverrides(t *testing.T) {
	ovs, err := parseGrammarOverrides(strings.NewReader("key\tgender\tplural\tnumber\treason\nwok|noun\tm\t\t\tused masculine\n" +
		"cover|noun\tm\tcovers\t\tthe plural in use\nnada|noun\tm\t\t\tnot in the extract\n" +
		"óculos|noun\t\t\tplural-only\tos óculos (#748)\n"))
	if err != nil {
		t.Fatal(err)
	}
	lx := newLexicon()
	wok := &lemma{word: "wok", pos: "noun", key: "wok|noun", attrs: map[string]string{"grammar": encodeGrammar(grammar{POS: "noun", Gender: "f", Plural: []string{"woks"}})}}
	cover := &lemma{word: "cover", pos: "noun", key: "cover|noun", attrs: map[string]string{"grammar": encodeGrammar(grammar{POS: "noun", Gender: "common", Plural: []string{"coveres"}})}}
	oculos := &lemma{word: "óculos", pos: "noun", key: "óculos|noun", attrs: map[string]string{"grammar": encodeGrammar(grammar{POS: "noun", Gender: "m"})}}
	lx.push(wok)
	lx.push(cover)
	lx.push(oculos)
	missed := lx.applyGrammarOverrides(ovs)
	for _, c := range []struct {
		l    *lemma
		want grammar
	}{
		{wok, grammar{POS: "noun", Gender: "m", Plural: []string{"woks"}}},
		{cover, grammar{POS: "noun", Gender: "m", Plural: []string{"covers"}}},
		{oculos, grammar{POS: "noun", Gender: "m", Number: "plural-only"}},
	} {
		if got := c.l.attrs["grammar"]; got != encodeGrammar(c.want) {
			t.Errorf("%s: %s, want %s", c.l.key, got, encodeGrammar(c.want))
		}
	}
	if !slices.Equal(missed, []string{"nada|noun"}) {
		t.Errorf("missed %v, want nada|noun", missed)
	}
	if ovs, err := readGrammarOverrides("grammar-overrides.tsv"); err != nil || len(ovs) == 0 {
		t.Errorf("grammar-overrides.tsv: %v (%d lines)", err, len(ovs))
	}
	for _, bad := range []string{
		"key\tgender\n",
		"key\tgender\tplural\treason\nwok|noun\tm\t\twhy\n",
		"key\tgender\tplural\tnumber\treason\nwok|noun\tm\t\t\t\n",
		"key\tgender\tplural\tnumber\treason\nwok|noun\t\t\t\twhy\n",
		"key\tgender\tplural\tnumber\treason\nwok|noun\tn\t\t\twhy\n",
		"key\tgender\tplural\tnumber\treason\nwok\tm\t\t\twhy\n",
		"key\tgender\tplural\tnumber\treason\nwok|noun\t\t\tmany\twhy\n",
		"key\tgender\tplural\tnumber\treason\nwok|noun\tm\t\t\n",
	} {
		if _, err := parseGrammarOverrides(strings.NewReader(bad)); err == nil {
			t.Errorf("parseGrammarOverrides accepted %q", bad)
		}
	}
}
