package main

import (
	"strings"
	"testing"
)

// gehaltDE is German Wiktionary's two Gehalt entries (der Gehalt, die
// Gehalte: content; das, in Austria der, Gehalt, die Gehälter: salary) and
// Bank (die Bänke: bench; die Banken: bank).
const gehaltDE = `{"word":"Gehalt","lang_code":"de","pos":"noun","tags":["masculine"],"forms":[{"form":"Gehalt","tags":["nominative","singular"],"article":"der"},{"form":"Gehalte","tags":["nominative","plural"],"article":"die"}],"senses":[{"senseid":"1","sense_index":"1","glosses":["Menge einer Substanz"]}],"translations":[{"word":"udio","lang_code":"hr","sense_index":"1"}]}
{"word":"Gehalt","lang_code":"de","pos":"noun","tags":["masculine","neuter"],"forms":[{"form":"Gehalt","tags":["nominative","singular"],"article":"das"},{"form":"Gehalt","tags":["nominative","singular"],"article":"der"},{"form":"Gehälter","tags":["nominative","plural"],"article":"die"}],"senses":[{"sense_index":"1","glosses":["Geldbetrag für Arbeit"]}],"translations":[{"word":"plaća","lang_code":"hr","sense_index":"1"}]}
{"word":"Bank","lang_code":"de","pos":"noun","tags":["feminine"],"forms":[{"form":"Bänke","tags":["nominative","plural"],"article":"die"}],"senses":[{"sense_index":"1","glosses":["Sitzgelegenheit"]}],"translations":[{"word":"klupa","lang_code":"hr","sense_index":"1"}]}
{"word":"Bank","lang_code":"de","pos":"noun","tags":["feminine"],"forms":[{"form":"Banken","tags":["nominative","plural"],"article":"die"}],"senses":[{"sense_index":"1","glosses":["Geldinstitut"]}],"translations":[{"word":"banka","lang_code":"hr","sense_index":"1"}]}
{"word":"Haus","lang_code":"de","pos":"noun","tags":["neuter"],"forms":[{"form":"Häuser","tags":["nominative","plural"],"article":"die"}],"senses":[{"sense_index":"1","glosses":["Gebäude"]}],"translations":[{"word":"kuća","lang_code":"hr","sense_index":"1"}]}
`

// TestNounEntriesKeepTheirArticle: a word whose noun entries differ in
// gender or plural gives each meaning its own entry's article line, in the
// Croatian dictionary, in gaps.tsv for the AI pack and in the English one.
func TestNounEntriesKeepTheirArticle(t *testing.T) {
	lx, err := readExtract(strings.NewReader(gehaltDE), "hr")
	if err != nil {
		t.Fatal(err)
	}
	lines, _ := lx.dictionaryLines(nil)
	got := map[string]string{}
	for _, l := range lines {
		got[l.Glosses[0]] = articleOfLine(l)
		if l.Written == "Bänke" && l.Glosses[0] != "množina imenice „Bank“ – klupa" || l.Written == "Banken" && l.Glosses[0] != "množina imenice „Bank“ – banka" {
			t.Errorf("form line %s: %s", l.Written, l.Glosses[0])
		}
	}
	for gloss, want := range map[string]string{
		"udio": "der Gehalt, die Gehalte", "plaća": "das/der Gehalt, die Gehälter",
		"klupa": "die Bank, die Bänke", "banka": "die Bank, die Banken", "kuća": "das Haus, die Häuser",
	} {
		if got[gloss] != want {
			t.Errorf("%s: article %q, want %q", gloss, got[gloss], want)
		}
	}

	// gaps.tsv names each meaning's article; the AI pack's lines take it.
	g := lx.lemmas["Gehalt"]
	g.trans = nil
	tsv, n := lx.gapsTSV([]ranked{{word: "Gehalt", count: 1}}, 1, nil, nil)
	if n != 1 || !strings.Contains(string(tsv), "\tder Gehalt, die Gehalte ¦ das/der Gehalt, die Gehälter\n") {
		t.Fatalf("gaps.tsv:\n%s", tsv)
	}
	gaps, err := readGaps(strings.NewReader(string(tsv)))
	if err != nil {
		t.Fatal(err)
	}
	ai, _, err := aiLines(gaps, strings.NewReader(`{"word":"Gehalt","senses":[["udio"],["plaća"]]}`+"\n"), nil)
	// The plural's form line names the meaning of its own entry.
	if err != nil || len(ai) != 4 || articleOfLine(ai[0]) != "der Gehalt, die Gehalte" || articleOfLine(ai[1]) != "das/der Gehalt, die Gehälter" ||
		ai[3].Written != "Gehälter" || ai[3].Glosses[0] != "množina imenice „Gehalt“ – plaća" {
		t.Errorf("AI lines %+v, %v", ai, err)
	}

	// English Wiktionary: the head template's order, the Austrian gender left out.
	en := `{"word":"Gehalt","lang_code":"de","pos":"noun","head_templates":[{"name":"de-noun","args":{"1":"m,s:es"}}],"forms":[{"form":"Gehalte","tags":["plural"]}],"senses":[{"glosses":["content"],"tags":["masculine"]}]}
{"word":"Gehalt","lang_code":"de","pos":"noun","head_templates":[{"name":"de-noun","args":{"1":"n:m[now only Austrian],s:es,^er"}}],"forms":[{"form":"Gehälter","tags":["plural"]}],"senses":[{"glosses":["salary"],"tags":["Austrian","masculine","neuter"]}]}
{"word":"Haus","lang_code":"de","pos":"noun","forms":[{"form":"Häuser","tags":["plural"]}],"senses":[{"glosses":["house"],"tags":["neuter"]}]}
{"word":"Gehälter","lang_code":"de","pos":"noun","senses":[{"glosses":["plural of Gehalt"],"tags":["form-of","plural"],"form_of":[{"word":"Gehalt"}]}]}
`
	raws, order, _, err := readEnglish(strings.NewReader(en))
	if err != nil {
		t.Fatal(err)
	}
	words, forms, err := enOrder(raws, order, nil)
	if err != nil {
		t.Fatal(err)
	}
	enLines, _ := englishLines(words, order, forms, nil)
	got = map[string]string{}
	sawForm := false
	for _, l := range enLines {
		sawForm = sawForm || l.Written == "Gehälter"
		got[l.Glosses[0]] = articleOfLine(l)
		if l.Written == "Gehälter" && l.Glosses[0] != "plural of Gehalt – salary" {
			t.Errorf("English form line Gehälter: %s", l.Glosses[0])
		}
	}
	if !sawForm {
		t.Error("no English form line for Gehälter")
	}
	for gloss, want := range map[string]string{"content": "der Gehalt, die Gehalte", "salary": "das Gehalt, die Gehälter", "house": "das Haus, die Häuser"} {
		if got[gloss] != want {
			t.Errorf("English %s: article %q, want %q", gloss, got[gloss], want)
		}
	}
}

// TestPluralOnly: die Leute has no gender and no singular; a noun with a singular is no plural-only noun.
func TestPluralOnly(t *testing.T) {
	leute := wEntry{Word: "Leute", Pos: "noun", Forms: []wForm{
		{Form: "Leute", Tags: []string{"nominative", "plural"}, Article: "die"},
		{Form: "Leuten", Tags: []string{"dative", "plural"}, Article: "den"},
	}}
	haus := wEntry{Word: "Häuser", Pos: "noun", Forms: []wForm{
		{Form: "Haus", Tags: []string{"nominative", "singular"}, Article: "das"},
		{Form: "Häuser", Tags: []string{"nominative", "plural"}, Article: "die"},
	}}
	if !pluralOnly(leute) || pluralOnly(haus) || pluralOnly(wEntry{Word: "Eltern", Pos: "noun"}) {
		t.Errorf("pluralOnly: Leute %v, Häuser %v", pluralOnly(leute), pluralOnly(haus))
	}
}
