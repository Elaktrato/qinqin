package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/tools/internal/packkit"
)

// #799: the committed file parses; the sample build applies its lines and reports the one finding no gloss.
func TestGlossOverrides(t *testing.T) {
	f, err := os.Open("gloss-overrides.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ovs, err := packkit.ParseGlossOverrides(f)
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
		if _, err := packkit.ParseGlossOverrides(strings.NewReader(bad)); err == nil {
			t.Errorf("%q parses", bad)
		}
	}
}
