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
	for _, c := range []struct {
		surface, form string
		reasons       []string
	}{
		{"chama-se", "chama", []string{"pronoun se"}},
		{"diz-me", "diz", []string{"pronoun me"}},
		{"comprei-o", "comprei", []string{"pronoun o"}},
		{"dá-mo", "dá", []string{"pronoun mo (me + o)"}},
		{"dá-lho", "dá", []string{"pronoun lho (lhe/lhes + o)"}},
		{"amá-lo", "amar", []string{"pronoun o (written lo)"}},
		{"vendê-la", "vender", []string{"pronoun a (written la)"}},
		{"parti-los", "partir", []string{"pronoun os (written los)"}},
		{"possuí-lo", "possuir", []string{"pronoun o (written lo)"}},
		{"pô-lo", "pôr", []string{"pronoun o (written lo)"}},
		{"compô-lo", "compor", []string{"pronoun o (written lo)"}},
		{"fê-lo", "fez", []string{"pronoun o (written lo)"}},
		{"fá-lo", "faz", []string{"pronoun o (written lo)"}},
		{"fi-lo", "fiz", []string{"pronoun o (written lo)"}},
		{"pu-los", "pus", []string{"pronoun os (written los)"}},
		{"vê-lo", "vês", []string{"pronoun o (written lo)"}},
		{"amamo-lo", "amamos", []string{"pronoun o (written lo)"}},
		{"é-lo", "és", []string{"pronoun o (written lo)"}},
		{"tem-lo", "tens", []string{"pronoun o (written lo)"}},
		{"mantém-lo", "manténs", []string{"pronoun o (written lo)"}},
		{"põe-lo", "pões", []string{"pronoun o (written lo)"}},
		{"dão-no", "dão", []string{"pronoun o (written no)"}},
		{"fazem-na", "fazem", []string{"pronoun a (written na)"}},
		{"põe-nas", "põe", []string{"pronoun as (written nas)"}},
		// nos after a nasal: "us" and "them", both kept (the second in a class of its own).
		{"põe-nos", "põe", []string{"pronoun nos"}},
		{"põe-nos", "põe", []string{"pronoun os (written nos)"}},
		{"amamo-nos", "amamos", []string{"pronoun nos"}},
		{"vamo-nos", "vamos", []string{"pronoun nos"}},
		{"deu-se-lhe", "deu", []string{"pronoun lhe", "pronoun se"}},
		{"dá-no-lo", "dá", []string{"pronoun o (written lo)", "pronoun nos"}},
		{"dar-lhe-ei", "darei", []string{"pronoun lhe (inside the verb)"}},
		{"dir-se-ia", "diria", []string{"pronoun se (inside the verb)"}},
		{"dar-mo-ás", "darás", []string{"pronoun mo (me + o, inside the verb)"}},
		{"amá-lo-ia", "amaria", []string{"pronoun o (written lo, inside the verb)"}},
		{"fá-lo-ei", "farei", []string{"pronoun o (written lo, inside the verb)"}},
		{"di-lo-emos", "diremos", []string{"pronoun o (written lo, inside the verb)"}},
		{"pô-la-íamos", "poríamos", []string{"pronoun a (written la, inside the verb)"}},
		{"dir-se-lhe-ia", "diria", []string{"pronoun lhe (inside the verb)", "pronoun se (inside the verb)"}},
		{"dar-no-lo-á", "dará", []string{"pronoun o (written lo, inside the verb)", "pronoun nos (inside the verb)"}},
		{"dar-vo-lo-ei", "darei", []string{"pronoun o (written lo, inside the verb)", "pronoun vos (inside the verb)"}},
		{"hei-de", "hei", []string{"haver de (older spelling)"}},
		{"hão-de", "hão", []string{"haver de (older spelling)"}},
	} {
		var got []string
		found := false
		for _, d := range tb.Deinflect(c.surface) {
			got = append(got, d.Form+" "+strings.Join(d.Reasons, " › "))
			if d.Form == c.form && slices.Equal(d.Reasons, c.reasons) && (d.Class == cliticClass || d.Class == nasalClass) {
				found = true
			}
		}
		if !found {
			t.Errorf("Deinflect(%q) = %q, want %s %q", c.surface, got, c.form, c.reasons)
		}
	}
	for _, s := range []string{"casa", "guarda-chuva", "pequeno-almoço", "fim-de-semana", "havemos-de"} {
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
		{"Fala-se português.", 0, []string{"falar: pronoun se; present 3rd person singular / imperative 2nd person singular", "se: attached pronoun"}},
		{"Eu dar-lhe-ei isto.", 3, []string{"dar: pronoun lhe (inside the verb); future 1st person singular", "lhe: attached pronoun"}},
		{"Ele pô-lo ali.", 4, []string{"pôr: pronoun o (written lo)", "o: attached pronoun"}},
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
