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

// A filled meaning that only repeats one before it is left out: another sense of the same German entry after one with
// a bracket (conta: Konto (Bankwesen), Konto (Buchhaltung), Konto (EDV); receção: Empfang four times), or a word an
// earlier bracket names (esposa: Frau (verheiratete Frau, Ehefrau), then Ehefrau). A bracketed sense after the bare
// word stays (merda: Scheiße, then Scheiße (etwas sehr Schlechtes)), and so does another German entry of the same word
// (banco: Bank the institute, Bank the seat).
func TestRepeatedMeaning(t *testing.T) {
	m := func(gloss, base string, entry int) shownMeaning { return shownMeaning{gloss, base, entry} }
	for _, c := range []struct {
		before []shownMeaning
		next   shownMeaning
		want   bool
	}{
		{[]shownMeaning{m("Konto (Bankwesen)", "Konto", 7)}, m("Konto (Buchhaltung)", "Konto", 7), true},
		{[]shownMeaning{m("Empfang (Rezeption)", "Empfang", 3), m("Gesellschaft (festliche Veranstaltung)", "Gesellschaft", 9)},
			m("Empfang (das Bekommen)", "Empfang", 3), true},
		{[]shownMeaning{m("Berlin (Hauptstadt Deutschlands)", "Berlin", 2)}, m("Berlin", "Berlin", 2), true},
		{[]shownMeaning{m("Frau (verheiratete Frau, Ehefrau)", "Frau", 1)}, m("Ehefrau", "Ehefrau", 4), true},
		{[]shownMeaning{m("rechtlich (das Recht betreffend; gesetzlich)", "rechtlich", 1), m("legal", "legal", 2)}, m("gesetzlich", "gesetzlich", 3), true},
		{[]shownMeaning{m("Scheiße (Kot)", "Scheiße", 1)}, m("Kot", "Kot", 2), true},
		{[]shownMeaning{m("Scheiße", "Scheiße", 1)}, m("Scheiße (etwas sehr Schlechtes)", "Scheiße", 1), false},
		{[]shownMeaning{m("Bank (Geldinstitut)", "Bank", 1)}, m("Bank (Sitzbank)", "Bank", 2), false},
		{[]shownMeaning{m("Frau (verheiratete Frau, Ehefrau)", "Frau", 1)}, m("Gattin", "Gattin", 5), false},
		{[]shownMeaning{m("Rechnung (Mathematik)", "Rechnung", 1)}, m("Konto (Bankwesen)", "Konto", 2), false},
	} {
		if got := repeatsEarlier(c.before, c.next); got != c.want {
			t.Errorf("%q after %v: %v, want %v", c.next.gloss, c.before, got, c.want)
		}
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
