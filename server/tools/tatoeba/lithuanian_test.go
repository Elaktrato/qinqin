package main

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const (
	ltFixture = "testdata/lithuanian"
	ltGolden  = "testdata/lithuanian/golden"
)

// buildLtFixture is a lithuanian run over the hand-made fixture files with
// the shipped rules.json.
func buildLtFixture(t *testing.T) filedConfig {
	t.Helper()
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := func(name string) string { return filepath.Join(ltFixture, name) }
	c := filedConfig{
		Rules:     r,
		Sentences: []string{f("lit_sentences_detailed.tsv"), f("eng_sentences_detailed.tsv"), f("deu_sentences_detailed.tsv")},
		CC0:       []string{f("sentences_CC0.tsv")}, Links: []string{f("links.tsv")}, Tags: f("tags.tsv"),
		UserLanguages: f("user_languages.tsv"), Reviews: f("users_sentences.tsv"),
		Forms: []string{f("lt-forms"), f("lt-forms-ai")}, Words: []string{f("lt-words"), f("lt-words-ai")}, Skip: f("skip-lt.tsv"),
		LicencePage: f("downloads.html"), ExportDate: "2026-12-23", Version: "tatoeba@2026-12-23+qinqin@fixture",
		OutDir: t.TempDir(), ReportDir: t.TempDir(), Log: io.Discard,
	}
	if err := buildLithuanian(c); err != nil {
		t.Fatalf("buildLithuanian: %v", err)
	}
	return c
}

// TestLithuanianMatchesGolden: the packs and reports built from the fixture
// are the committed golden files (UPDATE_GOLDEN=1 rewrites them).
func TestLithuanianMatchesGolden(t *testing.T) {
	c := buildLtFixture(t)
	got := readTree(t, c.OutDir)
	for name, body := range readTree(t, c.ReportDir) {
		got["reports/"+name] = body
	}
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		os.RemoveAll(ltGolden)
		for rel, body := range got {
			writeFile(t, filepath.Join(ltGolden, rel), body)
		}
		t.Log("Lithuanian golden files rewritten")
	}
	want := readTree(t, ltGolden)
	for rel := range want {
		if _, ok := got[rel]; !ok {
			t.Errorf("%s: in golden, not built", rel)
		}
	}
	for rel, body := range got {
		if want[rel] != body {
			t.Errorf("%s differs from %s (UPDATE_GOLDEN=1 go test ./tools/tatoeba -run TestLithuanianMatchesGolden)", rel, ltGolden)
		}
	}
}

// TestLithuanianFiling: forms lead to their words through lt-forms, a word
// spelled like a headword is a form of it, and homographs (antis) are not
// filed.
func TestLithuanianFiling(t *testing.T) {
	c := buildLtFixture(t)
	en := ruGroups(t, filepath.Join(c.OutDir, "lt-sentences-tatoeba-en"))
	// pamiršau is only in lt-forms-ai, na only an lt-words-ai headword; Vaĩkas skaĩto knỹgą is written with accents.
	for key, id := range map[string]int64{"pamiršti|verb": 9000009, "na|particle": 9000009, "vaikas|noun": 9000010, "knyga|noun": 9000001, "skaityti|verb": 9000002, "būti|verb": 9000003, "namas|noun": 9000003, "didelis|adjective": 9000006, "aš|pronoun": 9000001} {
		if !slices.Contains(en[key], id) {
			t.Errorf("%s: sentences %v, want %d among them", key, en[key], id)
		}
	}
	for _, key := range []string{"antis|noun", "antis|noun|2"} {
		if len(en[key]) > 0 {
			t.Errorf("%s filed (%v): antis has two entries", key, en[key])
		}
	}
	for key, ids := range en {
		if slices.Contains(ids, 9000007) {
			t.Errorf("flagged sentence 9000007 filed under %s", key)
		}
	}
	de := ruGroups(t, filepath.Join(c.OutDir, "lt-sentences-tatoeba-de"))
	if len(de["knyga|noun"]) == 0 || slices.Contains(de["knyga|noun"], 9000008) {
		t.Errorf("German pack knyga: %v, want the sentences with a German translation only", de["knyga|noun"])
	}
}
