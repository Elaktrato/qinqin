package main

import (
	"path/filepath"
	"testing"
)

// A form-of page that names only a derivation (berniukas: diminutive of bernas) is an entry with its meaning; a page
// headed Noun whose head template is a verb's (šalti) is a verb.
func TestDerivedWordPages(t *testing.T) {
	out := buildFixture(t)
	words := readLines[dictLine](t, filepath.Join(out, idWords, "dictionary.json"))
	if _, ok := words["berniukas|noun"]; !ok {
		t.Error("berniukas, a diminutive page, is no entry")
	}
	if _, ok := words["šalti|verb"]; !ok {
		t.Errorf("šalti is no verb: %v", words["šalti|noun"])
	}
	en := readLines[glossLine](t, filepath.Join(out, idMeaningEN, "glosses.json"))
	if s := en["berniukas|noun"].Senses; len(s) != 1 || s[0][0] != "diminutive of bernas; lad" {
		t.Errorf("berniukas senses %v", s)
	}
	for _, c := range []struct {
		tags []string
		want bool
	}{
		{[]string{"diminutive", "form-of"}, true},
		{[]string{"feminine", "form-of"}, true},
		{[]string{"form-of", "noun-from-verb"}, true},
		{[]string{"form-of", "genitive", "singular"}, false},
		{[]string{"form-of", "participle", "past"}, false},
	} {
		s := kSense{Glosses: []string{"x of y"}, Tags: c.tags, FormOf: []kLink{{Word: "y"}}}
		if got := isDerivedWord(s, "en"); got != c.want {
			t.Errorf("isDerivedWord(%v) = %v", c.tags, got)
		}
	}
}
