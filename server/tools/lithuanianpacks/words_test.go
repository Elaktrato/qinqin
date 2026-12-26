package main

import (
	"path/filepath"
	"testing"
)

// A form-of page that names only a derivation (berniukas: diminutive of bernas) is an entry with its meaning, but an
// adjective's form that names only a gender (gera: neuter of geras) is a form row; a page headed Noun whose head
// template is a verb's (šalti) is a verb.
func TestDerivedWordPages(t *testing.T) {
	out := buildFixture(t)
	words := readLines[dictLine](t, filepath.Join(out, idWords, "dictionary.json"))
	if _, ok := words["berniukas|noun"]; !ok {
		t.Error("berniukas, a diminutive page, is no entry")
	}
	if _, ok := words["šalti|verb"]; !ok {
		t.Errorf("šalti is no verb: %v", words["šalti|noun"])
	}
	if _, ok := words["gera|adjective"]; ok {
		t.Error("gera, the neuter of geras, is an entry")
	}
	wantRow(t, formRows(t, filepath.Join(out, idForms)), "gera", "geras adjective neut")
	en := readLines[glossLine](t, filepath.Join(out, idMeaningEN, "glosses.json"))
	if s := en["berniukas|noun"].Senses; len(s) != 1 || s[0][0] != "diminutive of bernas; lad" {
		t.Errorf("berniukas senses %v", s)
	}
	for _, c := range []struct {
		pos  string
		tags []string
		want bool
	}{
		{"noun", []string{"diminutive", "form-of"}, true},               // berniukas
		{"noun", []string{"feminine", "form-of"}, true},                 // aktorė, gydytoja
		{"noun", []string{"form-of", "noun-from-verb"}, true},           // švietimas
		{"verb", []string{"form-of", "reflexive"}, true},                // rinktis
		{"determiner", []string{"compound", "form-of"}, true},           // šitas
		{"adjective", []string{"form-of", "neuter"}, false},             // gera
		{"adjective", []string{"form-of"}, false},                       // antri, pirmasis
		{"adjective", []string{"feminine", "form-of", "neuter"}, false}, // lietuviška
		{"noun", []string{"form-of", "genitive", "singular"}, false},
		{"verb", []string{"form-of", "participle", "past"}, false},
	} {
		s := kSense{Glosses: []string{"x of y"}, Tags: c.tags, FormOf: []kLink{{Word: "y"}}}
		if got := isDerivedWord(s, c.pos, "en"); got != c.want {
			t.Errorf("isDerivedWord(%s %v) = %v", c.pos, c.tags, got)
		}
	}
}
