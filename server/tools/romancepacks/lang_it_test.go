package main

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/freq"
	"qinqin/internal/lemmaforms"
	lexstore "qinqin/internal/lexicon"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// TestItalianSpelling: a table cell loses the stress marks Italian does not write, and keeps the ones it does.
func TestItalianSpelling(t *testing.T) {
	for in, want := range map[string]string{
		"pàrlo": "parlo", "parlàre": "parlare", "sóno": "sono", "èssere": "essere", "parlò": "parlò", "sarò": "sarò",
		"creò": "creò", "può": "può", "città": "città", "hò": "ho", "stà": "sta", "fù": "fu", "è": "è", "dà": "dà",
		"dà'": "da'", "bell\u2019": "bell'", "mi làvo": "mi lavo",
	} {
		if got := italianSpelling(in); got != want {
			t.Errorf("italianSpelling(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestItalianContractions: the articulated prepositions and their parts.
func TestItalianContractions(t *testing.T) {
	c := italianContractions()
	for form, want := range map[string][]string{
		"del": {"di", "il"}, "dello": {"di", "lo"}, "dell'": {"di", "l'"}, "dei": {"di", "i"}, "degli": {"di", "gli"},
		"al": {"a", "il"}, "agli": {"a", "gli"}, "nel": {"in", "il"}, "nelle": {"in", "le"}, "sul": {"su", "il"},
		"dalla": {"da", "la"}, "col": {"con", "il"},
	} {
		if got := c[form]; !slices.Equal(got, want) {
			t.Errorf("%s = %q, want %q", form, got, want)
		}
	}
	if len(c) != 39 {
		t.Errorf("%d contractions, want 39 (5 prepositions × 7 articles, col coi pel pei)", len(c))
	}
}

// TestItalianWords: the Italian sample's entries: the auxiliary, the plural in -a, an elided headword with its parts.
func TestItalianWords(t *testing.T) {
	out := buildItalianSample(t)
	ws := map[string]dictLine{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, italian.idWords(), "dictionary.json")) {
		ws[l.Key] = l
	}
	for _, c := range [][2]string{
		{"essere|verb", `"auxiliary":["essere"]`},
		{"parlare|verb", `"auxiliary":["avere"]`},
		{"andare|verb", `"auxiliary":["essere"]`},
		{"parlare|verb", `"1s":["parlo"]`}, // no stress mark (pàrlo)
		{"essere|verb", `"1s":["sono"]`},
		{"avere|verb", `"1s":["ho"]`}, // the table's hò
	} {
		if l, ok := ws[c[0]]; !ok || !strings.Contains(l.Attrs["conjugation"], c[1]) {
			t.Errorf("%s: conjugation lacks %s: %s", c[0], c[1], l.Attrs["conjugation"])
		}
	}
	if g := grammarOf(t, ws["uovo|noun"]); !slices.Equal(g.Plural, []string{"uova"}) || len(g.FemininePlural) != 0 {
		t.Errorf("uovo = %+v, want the plural uova (no feminine plural: uovo has no feminine)", g)
	}
	if g := grammarOf(t, ws["dell'|contraction"]); !slices.Equal(g.Parts, []string{"di", "l'"}) {
		t.Errorf("dell' parts = %q, want di, l'", g.Parts)
	}
	if _, ok := ws["l'|article"]; !ok {
		t.Error("l'|article missing: elided headwords keep their apostrophe")
	}
	if m := meaningsOf(t, out, italian.idMeaningEN()); len(m["po'|noun"]) == 0 {
		t.Error("po' has no English meaning")
	}
}

// TestItalianFormsLookup: the Italian packs install, and a lookup leads a form to its word.
func TestItalianFormsLookup(t *testing.T) {
	out := buildItalianSample(t)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, id := range []string{italian.idWords(), italian.idMeaningEN(), italian.idMeaningDE()} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatal(err)
		}
		res, err := dict.ImportLexicon(ctx, sqlDB, &p)
		if err != nil {
			t.Fatalf("import %s: %v", id, err)
		}
		if res.Unknown != 0 {
			t.Errorf("%s: %d lines found no word", id, res.Unknown)
		}
	}
	p, err := pack.LoadPack(filepath.Join(out, italian.idForms()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lemmaforms.Import(ctx, sqlDB, p); err != nil {
		t.Fatalf("import %s: %v", italian.idForms(), err)
	}
	t.Cleanup(func() { lemmaforms.SetLive() })
	s := lookup.Service{Lexicon: lexstore.Store{DB: sqlDB}, Freq: freq.Store{DB: sqlDB}, DB: sqlDB}
	for _, c := range []struct {
		text   string
		offset int
		want   string // the first result's term
	}{
		{"Io parlo.", 3, "parlare"},
		{"le uova", 3, "uovo"},
		{"Ho fame.", 0, "avere"},
		{"Sono qui.", 0, "essere"},
		{"le case belle", 9, "bello"},
	} {
		rs, err := s.Lookup(ctx, "it", c.text, c.offset, nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range rs {
			got = append(got, r.Term)
		}
		if !slices.Contains(got, c.want) {
			t.Errorf("Lookup(%q, %d) = %q, want %s among them", c.text, c.offset, got, c.want)
		}
	}
}

// TestItalianPronominalCell: a pronominal verb's cell loses its pronoun and is spelled again (si fà is fa, mi dò do).
func TestItalianPronominalCell(t *testing.T) {
	for in, want := range map[string]string{"si fà": "fa", "mi dò": "do", "se ne và": "va", "si fàrà": "farà", "mi làvo": "lavo"} {
		if got := italian.verbForm(kForm{Form: in}); got != want {
			t.Errorf("verbForm(%q) = %q, want %q", in, got, want)
		}
	}
}
