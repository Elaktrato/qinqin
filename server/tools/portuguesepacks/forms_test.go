package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/freq"
	lemmarules "qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
	lexstore "qinqin/internal/lexicon"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// The committed clitic rules (plugins/data/pt-lemma/rules.json) are what clitic-rules writes: change clitics.go and
// run it, never the file by hand.
func TestCliticRulesCommitted(t *testing.T) {
	want, err := cliticRulesJSON()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../../plugins/data/pt-lemma/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("plugins/data/pt-lemma/rules.json differs from clitics.go: run go run ./tools/portuguesepacks clitic-rules from server/")
	}
	tb, err := lemmarules.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if len(tb.Rules) > lemmarules.MaxRules {
		t.Errorf("%d rules", len(tb.Rules))
	}
	// Every rule reads only a hyphenated word: a word without a hyphen is never rewritten.
	for _, r := range tb.Rules {
		if !strings.Contains(r.From, "-") {
			t.Errorf("rule %q → %q has no hyphen", r.From, r.To)
		}
	}
}

// The clitic rules give each verb form of the plan's examples, with its pronoun named (Portuguese plan P3).
func TestCliticRules(t *testing.T) {
	raw, err := cliticRulesJSON()
	if err != nil {
		t.Fatal(err)
	}
	tb, err := lemmarules.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ surface, form, reason string }{
		{"chama-se", "chama", "pronoun se"},
		{"diz-me", "diz", "pronoun me"},
		{"comprei-o", "comprei", "pronoun o"},
		{"dá-mo", "dá", "pronoun mo"},
		{"amá-lo", "amar", "pronoun o (lo)"},
		{"vendê-la", "vender", "pronoun a (la)"},
		{"parti-los", "partir", "pronoun os (los)"},
		{"possuí-lo", "possuir", "pronoun o (lo)"},
		{"pô-lo", "pôr", "pronoun o (lo)"},
		{"compô-lo", "compor", "pronoun o (lo)"},
		{"fê-lo", "fez", "pronoun o (lo)"},
		{"fá-lo", "faz", "pronoun o (lo)"},
		{"fi-lo", "fiz", "pronoun o (lo)"},
		{"pu-los", "pus", "pronoun os (los)"},
		{"vê-lo", "vês", "pronoun o (lo)"},
		{"amamo-lo", "amamos", "pronoun o (lo)"},
		{"dão-no", "dão", "pronoun o (no)"},
		{"fazem-na", "fazem", "pronoun a (na)"},
		{"põe-nas", "põe", "pronoun as (nas)"},
		{"põe-nos", "põe", "pronoun nos"}, // nos is also "us": the plain pronoun comes first
		{"amamo-nos", "amamos", "pronoun nos"},
		{"vamo-nos", "vamos", "pronoun nos"},
		{"dar-lhe-ei", "darei", "pronoun lhe, mesoclisis"},
		{"dir-se-ia", "diria", "pronoun se, mesoclisis"},
		{"dar-mo-ás", "darás", "pronoun mo, mesoclisis"},
		{"amá-lo-ia", "amaria", "pronoun o (lo), mesoclisis"},
		{"fá-lo-ei", "farei", "pronoun o (lo), mesoclisis"},
		{"di-lo-emos", "diremos", "pronoun o (lo), mesoclisis"},
		{"pô-la-íamos", "poríamos", "pronoun a (la), mesoclisis"},
	} {
		var got []string
		found := false
		for _, d := range tb.Deinflect(c.surface) {
			got = append(got, d.Form)
			if d.Form == c.form && slices.Equal(d.Reasons, []string{c.reason}) && d.Class == cliticClass {
				found = true
			}
		}
		if !found {
			t.Errorf("Deinflect(%q) = %v, want %s (%s)", c.surface, got, c.form, c.reason)
		}
	}
	for _, s := range []string{"casa", "guarda-chuva", "pequeno-almoço", "fim-de-semana", "hei-de"} {
		if got := tb.Deinflect(s); len(got) > 0 {
			t.Errorf("Deinflect(%q) = %+v, want nothing", s, got)
		}
	}
}

// The sample's pt-forms installs with the server's importer, and with pt-words, its English meanings and the clitic
// rules, a lookup leads conjugated and clitic forms to the verb, the pronoun named, and a contraction to its parts.
func TestFormsInstallAndLookup(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, id := range []string{idWords, idMeaningEN} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
			t.Fatalf("import %s: %v", id, err)
		}
	}
	p, err := pack.LoadPack(filepath.Join(out, idForms))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lemmaforms.Import(ctx, sqlDB, p); err != nil {
		t.Fatalf("import %s: %v", idForms, err)
	}
	t.Cleanup(func() { lemmaforms.SetLive() })
	raw, err := cliticRulesJSON()
	if err != nil {
		t.Fatal(err)
	}
	tb, err := lemmarules.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	lemmarules.SetInstalled(map[string]*lemmarules.Table{"pt": tb})
	t.Cleanup(func() { lemmarules.SetInstalled(nil) })

	s := lookup.Service{Lexicon: lexstore.Store{DB: sqlDB}, Freq: freq.Store{DB: sqlDB}, DB: sqlDB}
	for _, c := range []struct {
		text   string
		offset int
		want   []string // term: reasons
	}{
		{"Eu fui lá.", 3, []string{"ir: preterite 1st person singular", "ser: preterite 1st person singular"}},
		{"Fala-se português.", 0, []string{"falar: pronoun se; present 3rd person singular / imperative 2nd person singular", "se: clitic pronoun"}},
		{"Eu dar-lhe-ei isto.", 3, []string{"dar: pronoun lhe, mesoclisis; future 1st person singular", "lhe: clitic pronoun"}},
		{"Ele pô-lo ali.", 4, []string{"pôr: pronoun o (lo)"}}, // the sample has no entry lo
		{"a casa do Rui", 7, []string{"do: ", "de: part of a contraction", "o: part of a contraction"}},
		{"os pães", 4, []string{"pão: plural"}},
		{"sede", 0, []string{"sede: ", "sede: ", "ser: imperative 2nd person plural"}},
	} {
		rs, err := s.Lookup(ctx, "pt", c.text, c.offset, nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range rs {
			got = append(got, r.Term+": "+strings.Join(r.Reasons, "; "))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("Lookup(%q, %d) = %q, want %q", c.text, c.offset, got, c.want)
		}
	}
}

// FuzzFormsFile: no conjugation, grammar or comparison attr makes the form index builder panic, and what it writes
// the server's reader accepts.
func FuzzFormsFile(f *testing.F) {
	for _, s := range []string{
		`{"present":{"1s":["falo"],"3s":["fala"]},"participle":["falado"],"gerund":["falando"],"negative-imperative":{"2s":["não fales"]}}`,
		`{"pos":"noun","plural":["pães"],"feminine":["alemã"]}`,
		`{"comparative":["melhor"]}`,
		`{"present":{"1s":[""]},"participle":["a b"]}`,
		`{"present":[1,2]}`,
		`[]`,
		``,
	} {
		f.Add("verb", s)
		f.Add("noun", s)
		f.Add("contraction", s)
	}
	f.Fuzz(func(t *testing.T, pos, attr string) {
		lines := []dictLine{
			{Written: "falar", POS: []string{pos}, Attrs: map[string]string{"conjugation": attr, "grammar": attr, "comparison": attr}},
			{Written: "de", POS: []string{"preposition"}},
			{Written: "o", POS: []string{"article"}},
		}
		var st formsStats
		data := formsFile(lines, []formPage{{word: pos, pos: "noun", of: []formOf{{word: "falar", tags: []string{attr}}}}}, &st)
		if _, err := lemmaforms.Scan("pt", bytes.NewReader(data), func(lemmaforms.Row) error { return nil }); err != nil {
			t.Fatalf("the reader refuses what the builder wrote: %v\n%s", err, data)
		}
	})
}
