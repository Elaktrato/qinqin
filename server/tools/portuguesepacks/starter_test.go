package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/tools/internal/packkit"
)

// The meaning-pack gaps the Portuguese Starter cards showed (build 51056719839, P15 review round 1; #742, #736), on
// lines shaped like the real extracts'.

// TestParentGloss: wiktextract writes only the leaf senses of a sense with sub-senses, the parent's gloss first in
// their glosses (médico: "doctor, physician" › "consulting room, clinic"). The parent's meaning is the word's main one
// and comes before its sub-senses; a parent that only heads a list ("grape:") loses its colon; a proper name's list
// heading ("a number of places in Australia:") is no meaning.
func TestParentGloss(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	en := glossesOf(t, out, idMeaningEN)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"médico|noun", []string{"doctor, physician", "(by extension, figurative) consulting room, clinic", "(Brazil, by extension, figurative) remedy"}},
		{"uva|noun", []string{"grape", "fruit of the genus Vitis", "any small fruit similar to a grape"}},
		{"Como|name", []string{"Como (a suburb of Perth)"}},
	} {
		if got := en[c.key]; !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.key, got, c.want)
		}
	}
}

// TestFillMainSense: a table line that names the first sense of a German word with one entry needs no gloss: the
// bare headword reads in its main sense (Tisch for mesa, not dropped as a homograph with no gloss, D16). A German
// word with two entries (Kontakt, Rock) still needs one, unless a check word names it as the first meaning (saia:
// Rock, fill-checks.tsv).
func TestFillMainSense(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	de := glossesOf(t, out, idMeaningDE)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"mesa|noun", []string{"Tisch", "Mahl (festliches Essen)"}},
		{"saia|noun", []string{"Rock", "Schürze (test)"}}, // the second from the sample's gloss overrides
		{"contacto|noun", nil},
	} {
		if got := de[c.key]; !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.key, got, c.want)
		}
	}
}

// TestHomographsByEnglish: German Wiktionary's table names the English words of the sense beside the Portuguese one
// (U-Bahn: subway, underground; metro); among Portuguese homographs the one whose English meanings name one of them
// is meant (metro|noun|2 "metro, subway, underground", not metro|noun "metre"). The same joins a German page among
// homographs whose IPA does not tell them apart (meia "die Socke": Socke's table names sock, so the sock homograph).
func TestHomographsByEnglish(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	de := glossesOf(t, out, idMeaningDE)
	en := glossesOf(t, out, idMeaningEN)
	keyOf := func(prefix, gloss string) string {
		for k, g := range en {
			if (k == prefix || strings.HasPrefix(k, prefix+"|")) && slices.ContainsFunc(g, func(x string) bool { return strings.Contains(x, gloss) }) {
				return k
			}
		}
		t.Fatalf("no %s with an English meaning holding %q", prefix, gloss)
		return ""
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{keyOf("metro|noun", "metro, subway"), []string{"U-Bahn"}},
		{keyOf("metro|noun", "metre"), nil},
		{keyOf("meia|noun", "sock"), []string{"die Socke"}},
		{keyOf("meia|noun", "unit of measure"), nil},
	} {
		if got := de[c.key]; !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.key, got, c.want)
		}
	}
	b, err := os.ReadFile(filepath.Join(out, "filled.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "not filled: two entries\tdewiktionary-pt-de\tmetro|") {
		t.Errorf("metro listed as two entries:\n%s", b)
	}
}

// TestGlossOverrideAddRemove: a line of gloss-overrides.tsv whose gloss is "+" adds its new gloss as the first meaning
// (also to a word with none), "+last" as the last; a new gloss "-" removes the gloss (a meaning moved: removed, then
// added where it belongs).
func TestGlossOverrideAddRemove(t *testing.T) {
	out, log := buildSample(t, sampleOverrides)
	en := glossesOf(t, out, idMeaningEN)
	de := glossesOf(t, out, idMeaningDE)
	if got, want := en["mesa|noun"], []string{"meal, food", "table (item of furniture)"}; !slices.Equal(got, want) {
		t.Errorf("en mesa|noun: %q, want %q", got, want)
	}
	if got, want := de["saia|noun"], []string{"Rock", "Schürze (test)"}; !slices.Equal(got, want) {
		t.Errorf("de saia|noun: %q, want %q", got, want)
	}
	if got, want := de["Como|name"], []string{"Como (test)"}; !slices.Equal(got, want) {
		t.Errorf("de Como|name: %q, want %q", got, want)
	}
	if !strings.Contains(log, "- applied: en 3, de 3; finding no gloss: 1") {
		t.Errorf("report:\n%s", log)
	}
	for _, bad := range []string{
		"lang\tkey\tgloss\tnew\treason\nen\tk\t+\t-\tr\n",
		"lang\tkey\tgloss\tnew\treason\nen\tk\t+first\tb\tr\n",
	} {
		if _, err := packkit.ParseGlossOverrides(strings.NewReader(bad)); err == nil {
			t.Errorf("%q parses", bad)
		}
	}
}
