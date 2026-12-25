package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/sayings"
)

// build runs the tool on the sample extract for one language and returns
// the pack's sayings by text and the report.
func build(t *testing.T, language string) (map[string]sayings.Saying, []sayings.Saying, string) {
	t.Helper()
	out := t.TempDir()
	var log bytes.Buffer
	err := run([]string{"build", "--extract", "testdata/kaikki-sample.jsonl", "--language", language, "--version", "2026-12-25", "--out", out}, &log)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(out, language+"-sayings", sayings.File))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	list, err := sayings.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]sayings.Saying{}
	for _, s := range list {
		by[s.Text] = s
	}
	report, err := os.ReadFile(filepath.Join(out, language+"-sayings.report.md"))
	if err != nil {
		t.Fatal(err)
	}
	return by, list, string(report)
}

func TestChineseSayings(t *testing.T) {
	minSayingsWas := minSayings
	t.Cleanup(func() { minSayings = minSayingsWas })
	minSayings = 1
	by, list, report := build(t, "zh")
	s, ok := by["画蛇添足"]
	if !ok {
		t.Fatalf("no 画蛇添足 (simplified from the redirect): %v", list)
	}
	if s.Kind != sayings.KindChengyu || s.Reading != "huàshétiānzú" || len(s.Variants) != 1 || s.Variants[0] != "畫蛇添足" {
		t.Errorf("画蛇添足 = %+v", s)
	}
	if !strings.Contains(s.Origin, "Warring States") || !strings.Contains(s.Origin, "snake") {
		t.Errorf("画蛇添足 origin = %q, want the source and its story", s.Origin)
	}
	// Two redirects: the simplified spelling differs in more characters than the other traditional one.
	if c, ok := by["唇亡齿寒"]; !ok || !strings.Contains(strings.Join(c.Variants, " "), "脣亡齒寒") {
		t.Errorf("唇亡齿寒 = %+v (ok %v), want the simplified spelling with the traditional ones as variants", c, ok)
	}
	// A proverb's reading joins its clauses.
	if p := by["千里之行，始于足下"]; p.Kind != sayings.KindProverb || !strings.Contains(p.Reading, ", ") {
		t.Errorf("千里之行 = %+v", p)
	}
	if _, ok := by["学生"]; ok {
		t.Error("a plain word became a saying")
	}
	if !strings.Contains(report, "chengyu 2") {
		t.Errorf("report:\n%s", report)
	}
}

func TestJapaneseSayings(t *testing.T) {
	minSayingsWas := minSayings
	t.Cleanup(func() { minSayings = minSayingsWas })
	minSayings = 1
	by, _, _ := build(t, "ja")
	s := by["一石二鳥"]
	if s.Kind != sayings.KindYojijukugo || s.Reading != "いっせきにちょう" || s.Literal != "one stone, two birds" {
		t.Errorf("一石二鳥 = %+v", s)
	}
	if strings.Contains(s.Origin, "Literally") || strings.Contains(s.Origin, "Yojijukugo") {
		t.Errorf("一石二鳥 origin keeps a label or the literal meaning: %q", s.Origin)
	}
	if by["猿も木から落ちる"].Kind != sayings.KindProverb || by["気になる"].Kind != sayings.KindIdiom {
		t.Errorf("kinds: %+v %+v", by["猿も木から落ちる"], by["気になる"])
	}
}

func TestGermanSayings(t *testing.T) {
	minSayingsWas := minSayings
	t.Cleanup(func() { minSayings = minSayingsWas })
	minSayings = 1
	by, list, _ := build(t, "de")
	s := by["nicht die Bohne"]
	if s.Kind != sayings.KindIdiom || s.Literal == "" || len(s.Examples) == 0 || s.Examples[0].Translation == "" {
		t.Errorf("nicht die Bohne = %+v", s)
	}
	if by["Ende gut, alles gut"].Kind != sayings.KindProverb {
		t.Errorf("Ende gut = %+v", by["Ende gut, alles gut"])
	}
	if _, ok := by["Haus"]; ok {
		t.Error("a plain word became a saying")
	}
	rude := by["jemanden am Arsch lecken"]
	if !rude.Rude || list[len(list)-1].Text != rude.Text {
		t.Errorf("the vulgar idiom is not labelled rude and last: %+v, last %q", rude, list[len(list)-1].Text)
	}
}

func TestTooFewSayingsIsAnError(t *testing.T) {
	err := run([]string{"build", "--extract", "testdata/kaikki-sample.jsonl", "--language", "es", "--version", "2026-12-25", "--out", t.TempDir()}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "want at least") {
		t.Errorf("err = %v", err)
	}
}
