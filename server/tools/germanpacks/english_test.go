package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// TestEnglish: meanings with Wiktionary's qualifiers in front, the
// article line of nouns, form lines only for forms the rules miss, names
// and other languages left out.
func TestEnglish(t *testing.T) {
	src := `{"word":"Haus","lang_code":"de","pos":"noun","sounds":[{"ipa":"[haʊ̯s]"}],"forms":[{"form":"Hauses","tags":["genitive"]},{"form":"Häuser","tags":["plural"]}],"senses":[{"glosses":["house, building"],"tags":["neuter","strong"]},{"glosses":["home"],"tags":["neuter"]}]}
{"word":"geil","lang_code":"de","pos":"adj","senses":[{"glosses":["great"],"raw_glosses":["(colloquial, mildly vulgar) great"]}]}
{"word":"gehen","lang_code":"de","pos":"verb","senses":[{"glosses":["to go"],"raw_glosses":["(intransitive) to go"]}]}
{"word":"ging","lang_code":"de","pos":"verb","senses":[{"glosses":["first/third-person singular preterite of gehen"],"form_of":[{"word":"gehen"}]}]}
{"word":"Häuser","lang_code":"de","pos":"noun","senses":[{"glosses":["nominative plural"],"form_of":[{"word":"Haus"}]}]}
{"word":"Hauses","lang_code":"de","pos":"noun","senses":[{"glosses":["genitive singular of Haus"],"form_of":[{"word":"Haus"}]}]}
{"word":"Berlin","lang_code":"de","pos":"name","senses":[{"glosses":["Berlin"]}]}
{"word":"house","lang_code":"en","pos":"noun","senses":[{"glosses":["Haus"]}]}
{"word":"ich","lang_code":"de","pos":"pron","senses":[{"glosses":["I"]}]}
{"word":"mir","lang_code":"de","pos":"pron","senses":[{"raw_glosses":["(personal) dative of ich: me, to me:"],"form_of":[{"word":"ich"}]}]}
{"word":"mir","lang_code":"de","pos":"pron","senses":[{"raw_glosses":["(dialectal or colloquial) alternative form of wir"],"tags":["alt-of","dialectal"]}]}
{"word":"wollen","lang_code":"de","pos":"adj","senses":[{"glosses":["woollen"]}]}
{"word":"wollen","lang_code":"de","pos":"verb","senses":[{"glosses":["to want"]},{"glosses":["to wish"]}]}
{"word":"können","lang_code":"de","pos":"verb","senses":[{"raw_glosses":["(auxiliary, with an infinitive)"]},{"glosses":["can"]}]}
{"word":"knieet","lang_code":"de","pos":"verb","senses":[{"glosses":["obsolete spelling of kniet"],"tags":["obsolete"],"form_of":[{"word":"knien"}]}]}
{"word":"Leute","lang_code":"de","pos":"noun","senses":[{"glosses":["people"],"tags":["plural","plural-only"]}]}
{"word":"Freund","lang_code":"de","pos":"noun","head_templates":[{"name":"de-noun","args":{"1":"m,s,e"}}],"forms":[{"form":"Freunde","tags":["plural"]}],"senses":[{"glosses":["friend"]}]}
{"word":"Freundin","lang_code":"de","pos":"noun","head_templates":[{"name":"de-noun","args":{"1":"f"}}],"forms":[{"form":"Freundinnen","tags":["plural"]}],"senses":[{"glosses":["female equivalent of Freund"],"tags":["feminine","form-of"],"form_of":[{"word":"Freund"}]}]}
{"word":"Lehrer","lang_code":"de","pos":"noun","head_templates":[{"name":"de-noun","args":{"1":"m","f":"in"}}],"forms":[{"form":"Lehrer","tags":["plural"]}],"senses":[{"glosses":["agent noun of lehren: one who teaches, teacher"],"tags":["agent","form-of","masculine","strong"],"form_of":[{"word":"lehren"}]}]}
{"word":"lehren","lang_code":"de","pos":"verb","senses":[{"glosses":["to teach"]}]}
not json
`
	raws, order, rst, err := readEnglish(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if rst.bad != 1 || !strings.HasPrefix(strings.Join(order, ","), "Haus,geil,gehen,ging") {
		t.Fatalf("order %v, %d bad lines", order, rst.bad)
	}
	words, forms, err := enOrder(raws, order, nil)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := loadRules("../../../plugins/data/de-lemma/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	lines, st := englishLines(words, order, forms, rules)
	got := map[string][]string{}
	reading := map[string]string{}
	for _, l := range lines {
		got[l.Written] = append(got[l.Written], l.Glosses[0])
		if len(l.Readings) > 0 {
			reading[l.Written] = l.Readings[0].Value
		}
	}
	if reading["Haus"] != "das Haus, die Häuser" || len(got["Haus"]) != 2 {
		t.Errorf("Haus: %q %v", reading["Haus"], got["Haus"])
	}
	if g := got["geil"]; len(g) != 1 || g[0] != "(colloquial, mildly vulgar) great" {
		t.Errorf("geil: %v", g)
	}
	if g := got["ging"]; len(g) != 1 || g[0] != "first/third-person singular preterite of gehen – to go" {
		t.Errorf("ging: %v", g)
	}
	if g := got["Häuser"]; len(g) != 1 || g[0] != "nominative plural of Haus – house, building" {
		t.Errorf("Häuser: %v", g)
	}
	// Hauses: the rules lead back to Haus; Berlin is a name; house is English.
	for _, w := range []string{"Hauses", "Berlin", "house"} {
		if got[w] != nil {
			t.Errorf("%s has lines: %v", w, got[w])
		}
	}
	if g := got["mir"]; len(g) != 2 || g[0] != "(personal) dative of ich: me, to me" {
		t.Errorf("mir: the form-of meaning first, the dialectal one last: %v", g)
	}
	if g := got["wollen"]; len(g) != 3 || g[0] != "to want" {
		t.Errorf("wollen: the larger entry first: %v", g)
	}
	if g := got["können"]; len(g) != 1 || g[0] != "can" {
		t.Errorf("können: a meaning that is only its qualifiers is none: %v", g)
	}
	if reading["Leute"] != "die Leute" {
		t.Errorf("Leute: plural-only nouns take die: %q", reading["Leute"])
	}
	// A derived noun (agent noun, female equivalent) is a word of its own, with its article.
	if reading["Freundin"] != "die Freundin, die Freundinnen" || len(got["Freundin"]) != 1 || got["Freundin"][0] != "female equivalent of Freund – friend" {
		t.Errorf("Freundin: %q %v", reading["Freundin"], got["Freundin"])
	}
	if reading["Lehrer"] != "der Lehrer, die Lehrer" || len(got["Lehrer"]) != 1 || got["Lehrer"][0] != "agent noun of lehren: one who teaches, teacher" {
		t.Errorf("Lehrer: %q %v", reading["Lehrer"], got["Lehrer"])
	}
	if got["knieet"] != nil {
		t.Errorf("knieet: obsolete spellings get no form line: %v", got["knieet"])
	}
	if st.words != 12 || st.formLines != 2 {
		t.Errorf("stats %+v", st)
	}
	if _, err := englishManifest("2026-12-22").encode(); err != nil {
		t.Error(err)
	}
}

// TestEnglishFirsts: a reviewed first meaning moves to the front, and a
// word or meaning the extract lacks fails the build.
func TestEnglishFirsts(t *testing.T) {
	src := `{"word":"ja","lang_code":"de","pos":"adv","senses":[{"glosses":["obviously"]},{"glosses":["of course"]}]}
{"word":"ja","lang_code":"de","pos":"intj","senses":[{"glosses":["yes"]}]}
`
	raws, order, _, err := readEnglish(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	words, _, err := enOrder(raws, order, map[string]string{"ja": "yes"})
	if err != nil || strings.Join(words["ja"].glosses, "|") != "yes|obviously|of course" {
		t.Errorf("ja: %v %v", words["ja"], err)
	}
	for _, bad := range []map[string]string{{"ja": "no"}, {"nein": "no"}} {
		if _, _, err := enOrder(raws, order, bad); err == nil {
			t.Errorf("%v: no error", bad)
		}
	}
	if f, err := readFirsts(englishFirst); err != nil || f["ja"] == "" {
		t.Errorf("english-first.tsv: %v", err)
	}
	if _, err := readFirsts("ja\tyes\nja\tno\n"); err == nil {
		t.Error("a word twice: no error")
	}
}

// TestEnglishConjugation: English Wiktionary's conjugation rows (kaikki.org's
// forms of gehen) become the table of the word's first line, in the cells
// dewiktionary-hr writes: no Konjunktiv I, pluperfect or future.
func TestEnglishConjugation(t *testing.T) {
	src, err := os.ReadFile("testdata/enwiktionary-gehen.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	raws, order, _, err := readEnglish(bytes.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	words, forms, err := enOrder(raws, order, nil)
	if err != nil {
		t.Fatal(err)
	}
	lines, st := englishLines(words, order, forms, nil)
	if len(lines) == 0 || st.tables != 1 {
		t.Fatalf("lines %d, tables %d", len(lines), st.tables)
	}
	want := `{"auxiliary":["sein"],"imperative":{"2p":["geht"],"2s":["geh","gehe"]},"participle":["gegangen"],` +
		`"past":{"1p":["gingen"],"1s":["ging"],"2p":["gingt"],"2s":["gingst"],"3p":["gingen"],"3s":["ging"]},` +
		`"perfect":{"1p":["sind gegangen"],"1s":["bin gegangen"],"2p":["seid gegangen"],"2s":["bist gegangen"],"3p":["sind gegangen"],"3s":["ist gegangen"]},` +
		`"present":{"1p":["gehen"],"1s":["gehe"],"2p":["geht"],"2s":["gehst"],"3p":["gehen"],"3s":["geht"]},` +
		`"subjunctive-ii":{"1p":["gingen"],"1s":["ginge"],"2p":["ginget","gingt"],"2s":["gingest","gingst"],"3p":["gingen"],"3s":["ginge"]}}`
	if got := lines[0].Attrs[attrConjugation]; got != want {
		t.Errorf("conjugation:\n got %s\nwant %s", got, want)
	}
	if len(lines) > 1 && lines[1].Attrs != nil {
		t.Errorf("a later line carries attrs: %v", lines[1].Attrs)
	}
}
