package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/families"
	"qinqin/internal/pack"
)

// The sample's links: what each source gives and what each rule leaves out.
func TestBuildKeepsTheDerivationsAndLeavesOutWhatIsNoFamilyLink(t *testing.T) {
	out := t.TempDir()
	var log bytes.Buffer
	if err := run([]string{"build", "--extract", "testdata/kaikki-sample.jsonl", "--language", "de", "--version", "2026-12-24", "--out", out}, &log); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(out, "de-families")
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m := p.Manifest; m.Type != families.Type || m.Format != families.Format || m.Language != "de" || m.License != "CC BY-SA 4.0" ||
		m.Version != "2026-12-24" {
		t.Fatalf("manifest %+v", m)
	}
	f, err := os.Open(filepath.Join(dir, families.File))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	links, err := families.ParseLinks(f)
	if err != nil {
		t.Fatal(err)
	}
	want := []families.Link{
		{Word: "Abseite", From: "Seite"},       // {{compound}}; not from the letter a
		{Word: "Fahrer", From: "fahren"},       // {{ety|de|:af|fahren<t:…>|-er}}
		{Word: "Fahrerin", From: "Fahrer"},     // "female equivalent of"
		{Word: "Fahrt", From: "fahren"},        // fahren's Derived terms; the phrase is left out
		{Word: "Kindergarten", From: "Garten"}, // {{compound}}; la:hortus is another language
		{Word: "Kindergarten", From: "Kind"},   //
		{Word: "Weite", From: "weit"},          // {{suffix}}: the base, not the suffix e
		{Word: "verstehen", From: "stehen"},    // {{prefix}}: the base, not the prefix ver
		{Word: "zurückfahren", From: "fahren"}, // not from its particle zurück
		{Word: "überfahren", From: "fahren"},   // not from the preposition über
	}
	if !reflect.DeepEqual(links, want) {
		t.Fatalf("links\n got %v\nwant %v", links, want)
	}
	report, err := os.ReadFile(filepath.Join(out, "de-families.report.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"links kept: 10", "source is a function word 1", "source is a single letter 1", "verb to its particle 1", "word not in the dictionary 1",
		"first unreadable lines", "- Fahrer: from fahren (5 words)", "- Kindergarten: from Garten (1 words)"} {
		if !strings.Contains(string(report), s) {
			t.Errorf("report lacks %q:\n%s", s, report)
		}
	}
	for _, name := range []string{"LICENSE", "ATTRIBUTION.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Error(err)
		}
	}
}

func TestCleanDropsStressAndModifiers(t *testing.T) {
	for in, want := range map[string]string{"учи́тель": "учитель", "fahren<t:to drive>": "fahren", "по̀лка": "полка"} {
		if got := clean(in); got != want {
			t.Errorf("clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRunRefusesBadArguments(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"build", "--extract", "testdata/kaikki-sample.jsonl", "--language", "xx", "--version", "2026-12-24", "--out", t.TempDir()},
		{"build", "--extract", "testdata/kaikki-sample.jsonl", "--language", "de", "--version", "today", "--out", t.TempDir()},
		{"build", "--extract", "testdata/kaikki-sample.jsonl", "--language", "es", "--version", "2026-12-24", "--out", t.TempDir()},
	} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("run %v: no error", args)
		}
	}
}
