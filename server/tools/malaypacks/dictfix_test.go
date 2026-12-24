package main

import (
	"testing"
)

// A meaning Wiktionary groups under a heading keeps the heading in front,
// after its labels (apa: "What:" over "Used as an interrogative pronoun.").
func TestGlossHeading(t *testing.T) {
	cases := []struct {
		s           kSense
		want, plain string
	}{
		{kSense{Glosses: []string{"What:", "Used as an interrogative pronoun."}, RawGlosses: []string{"What:", "(interrogative) Used as an interrogative pronoun."}},
			"(interrogative) What: used as an interrogative pronoun.", "(interrogative) Used as an interrogative pronoun."},
		{kSense{Glosses: []string{"A bank:", "An institution that offers various financial services."}},
			"A bank: an institution that offers various financial services.", "An institution that offers various financial services."},
		// a child that already starts with the heading, and an acronym, are not changed
		{kSense{Glosses: []string{"Tea:", "Tea: the tea drink."}}, "Tea: the tea drink.", "Tea: the tea drink."},
		{kSense{Glosses: []string{"Unit:", "SI unit of length."}}, "Unit: SI unit of length.", "SI unit of length."},
		// a gloss without a heading, and one that is only its labels
		{kSense{Glosses: []string{"cheap (inexpensive)"}}, "cheap (inexpensive)", "cheap (inexpensive)"},
		{kSense{RawGlosses: []string{"(dated)"}}, "", ""},
	}
	for _, c := range cases {
		if g, p := glosses(c.s); g != c.want || p != c.plain {
			t.Errorf("glosses(%v) = %q, %q; want %q, %q", c.s.Glosses, g, p, c.want, c.plain)
		}
	}
}

// Malay stress: the last syllable but one, or the last when that one has a
// schwa; a transcription with a mark is left as Wiktionary wrote it.
func TestStressIPA(t *testing.T) {
	cases := map[string]string{
		"/murah/":           "/ˈmurah/",
		"/səlamat paɡi/":    "/səˈlamat ˈpaɡi/",
		"/pərlu/":           "/pərˈlu/",
		"/kərd͡ʒa/":         "/kərˈd͡ʒa/",
		"/t͡ʃantek/":        "/ˈt͡ʃantek/",
		"/bərt͡ʃakap/":      "/bərˈt͡ʃakap/",
		"/ˈapə/":            "/ˈapə/",
		"[ma.ʔaf]":          "[ˈma.ʔaf]",
		"[i.jə]":            "[ˈi.jə]",
		"[sə.ko.lah]":       "[səˈko.lah]",
		"/di/":              "/di/",
		"/azə(r)bai̯d͡ʒan/": "/azə(r)ˈbai̯d͡ʒan/",
		"/kəlas/":           "/kəˈlas/",
		"/səkolah/":         "/səˈkolah/",
		"/sukabumi/":        "/sukaˈbumi/",
		"/putra/":           "/ˈputra/",
		"/sampai/":          "/samˈpai/",
	}
	for in, want := range cases {
		if got := stressIPA(in); got != want {
			t.Errorf("stressIPA(%s) = %s; want %s", in, got, want)
		}
	}
}

// The phonemic IPA is preferred; the phonetic one stands in when it is all
// there is.
func TestPickIPA(t *testing.T) {
	if got := pickIPA([]kSound{{IPA: "[ma.ʔaf]"}, {IPA: "/maʔaf/"}}); got != "/ˈmaʔaf/" {
		t.Errorf("pickIPA = %s", got)
	}
	if got := pickIPA([]kSound{{IPA: "[ma.ʔaf]"}}); got != "[ˈma.ʔaf]" {
		t.Errorf("pickIPA = %s", got)
	}
	if got := pickIPA([]kSound{{IPA: "maaf"}}); got != "" {
		t.Errorf("pickIPA = %s", got)
	}
}

// A Malay phrase that a phrase entry lists as a meaning is not one.
func TestMalayPhrase(t *testing.T) {
	if !malayPhrase("phrase", "maaf", "maaf zahir dan batin") {
		t.Error("maaf zahir dan batin is kept")
	}
	for _, c := range [][3]string{{"phrase", "maaf", "Used to express remorse; sorry."}, {"noun", "maaf", "maaf zahir dan batin"}, {"phrase", "selamat pagi", "good morning"}} {
		if malayPhrase(c[0], c[1], c[2]) {
			t.Errorf("%q dropped", c)
		}
	}
}

// An obsolete, archaic or dated meaning is left out of a word with an
// everyday one, unless sense-first.tsv names it; a word with only such
// meanings keeps them.
func TestOldSensesDropped(t *testing.T) {
	lx := &lexicon{words: map[string]*word{
		"ayah":   {key: "ayah", senses: []sense{{pos: "noun", gloss: "A father."}, {pos: "noun", gloss: "(dated) A nursemaid.", old: true, minor: true}}},
		"kalian": {key: "kalian", senses: []sense{{pos: "pron", gloss: "(archaic) You all.", old: true, minor: true}, {pos: "noun", gloss: "All."}}},
		"syahda": {key: "syahda", senses: []sense{{pos: "noun", gloss: "(archaic) A queen.", old: true, minor: true}}},
	}, order: []string{"ayah", "kalian", "syahda"}}
	lines, _ := dictionary(lx, senseFirst{"kalian": "(archaic) You"})
	got := map[string][]string{}
	for _, l := range lines {
		got[l.Written] = append(got[l.Written], l.Glosses...)
	}
	if g := got["ayah"]; len(g) != 1 || g[0] != "A father." {
		t.Errorf("ayah = %q", g)
	}
	if g := got["kalian"]; len(g) != 2 || g[0] != "(archaic) You all." {
		t.Errorf("kalian = %q", g)
	}
	if g := got["syahda"]; len(g) != 1 {
		t.Errorf("syahda = %q", g)
	}
}
