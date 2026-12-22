package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #799: the committed file parses; the sample build applies its lines and reports the one finding no gloss.
func TestGlossOverrides(t *testing.T) {
	f, err := os.Open("gloss-overrides.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ovs, err := parseGlossOverrides(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(ovs) < 50 {
		t.Errorf("%d lines", len(ovs))
	}
	out, log := buildSample(t, sampleOverrides)
	if !strings.Contains(log, "- applied: en 3, de 3; finding no gloss: 1") || !strings.Contains(log, `en cão|noun "cat"`) {
		t.Errorf("report:\n%s", log)
	}
	b, err := os.ReadFile(filepath.Join(out, idMeaningEN, "glosses.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "to hit, to strike — test line") || strings.Contains(string(b), "to hit; to strike\"") {
		t.Errorf("dar not replaced")
	}
	for _, bad := range []string{"lang\tkey\tgloss\tnew\treason\nxx\tk\ta\tb\tr\n", "lang\tkey\tgloss\tnew\treason\nen\tk\ta\ta\tr\n", "lang\tkey\tgloss\tnew\n"} {
		if _, err := parseGlossOverrides(strings.NewReader(bad)); err == nil {
			t.Errorf("%q parses", bad)
		}
	}
}

// A word whose every gloss a "-" line removes keeps no meaning line in that language (reis, fill review G1059): an
// empty line would read as a word with meanings.
func TestGlossOverridesRemoveLastGloss(t *testing.T) {
	lines := []glossLine{{Word: "reis", Key: "reis|noun", Senses: [][]string{{"Rais"}}}, {Word: "rei", Key: "rei|noun", Senses: [][]string{{"König"}}}}
	ovs := []glossOverride{{lang: "de", key: "reis|noun", gloss: "Rais", repl: removeGloss, line: 2}}
	got, applied, missed := applyGlossOverrides(lines, "de", ovs, nil)
	if applied != 1 || len(missed) != 0 {
		t.Fatalf("applied %d, missed %q", applied, missed)
	}
	if len(got) != 1 || got[0].Key != "rei|noun" {
		t.Errorf("lines: %+v, want only rei|noun", got)
	}
}
