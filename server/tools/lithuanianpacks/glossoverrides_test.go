package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/tools/internal/packkit"
)

// The committed gloss-overrides.tsv parses; the fixture's lines go to the pack that holds the word's meanings
// (namas and vaikas: Wiktionary's; pamiršti, an lt-words-ai word: lt-de-ai) and the one finding no gloss is reported.
func TestGlossOverrides(t *testing.T) {
	f, err := os.Open("gloss-overrides.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	ovs, err := packkit.ParseGlossOverrides(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(ovs) < 20 {
		t.Errorf("%d lines", len(ovs))
	}
	out := buildFixture(t)
	en := readLines[glossLine](t, filepath.Join(out, idMeaningEN, "glosses.json"))
	if s := en["vaikas|noun"].Senses; len(s) != 2 || s[0][0] != "kid" || s[1][0] != "child" {
		t.Errorf("vaikas senses %v", s)
	}
	if s := en["namas|noun"].Senses; len(s) == 0 || s[0][0] != "house, building" {
		t.Errorf("namas senses %v", s)
	}
	de := readLines[glossLine](t, filepath.Join(out, idMeaningDEAI, "glosses.json"))
	if s := de["pamiršti|verb"].Senses; len(s) != 1 || s[0][0] != "nicht mehr wissen, vergessen" {
		t.Errorf("lt-de-ai pamiršti senses %v", s)
	}
	report, err := os.ReadFile(filepath.Join(out, "REPORT.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(report), "- applied: en 2, de 1; finding no gloss: 1") || !strings.Contains(string(report), `en namas|noun "no such gloss"`) {
		t.Errorf("report:\n%s", report)
	}
}

// Applied to the pinned enwiktionary-lt-en, a "+" line moves a sense the word has to the front instead of adding a
// near-duplicate: narys has Wiktionary's "member (person who belongs to an organization, etc.)" once, first.
func TestGlossOverridesPinnedPack(t *testing.T) {
	path := "../../../plugins/data/enwiktionary-lt-en/glosses.json"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no pinned pack (make data)")
	}
	f, err := os.Open("gloss-overrides.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	ovs, err := packkit.ParseGlossOverrides(f)
	if err != nil {
		t.Fatal(err)
	}
	var lines []packkit.GlossLine
	for _, l := range readLines[packkit.GlossLine](t, path) {
		lines = append(lines, l)
	}
	lines, _, _ = packkit.ApplyGlossOverrides(lines, "en", ovs, nil)
	for _, l := range lines {
		if l.Key != "narys|noun" {
			continue
		}
		var member []string
		for _, s := range l.Senses {
			if strings.Contains(strings.Join(s, "; "), "member") {
				member = append(member, s...)
			}
		}
		if len(member) != 1 || !strings.Contains(l.Senses[0][0], "member") {
			t.Errorf("narys senses %v", l.Senses)
		}
		return
	}
	t.Error("no narys|noun")
}
