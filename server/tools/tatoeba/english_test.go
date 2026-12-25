package main

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const (
	enFixture = "testdata/english"
	enGolden  = "testdata/english/golden"
)

// buildEnFixture is an english run over the hand-made fixture files with the
// shipped rules.json.
func buildEnFixture(t *testing.T) filedConfig {
	t.Helper()
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := func(name string) string { return filepath.Join(enFixture, name) }
	c := filedConfig{
		Rules:     r,
		Sentences: []string{f("eng_sentences_detailed.tsv"), f("deu_sentences_detailed.tsv"), f("hrv_sentences_detailed.tsv")},
		CC0:       []string{f("sentences_CC0.tsv")}, Links: []string{f("links.tsv")}, Tags: f("tags.tsv"),
		UserLanguages: f("user_languages.tsv"), Reviews: f("users_sentences.tsv"),
		Forms: []string{f("en-forms")}, Words: []string{f("en-words")}, Skip: f("skip-en.tsv"),
		LicencePage: f("downloads.html"), ExportDate: "2026-12-25", Version: "tatoeba@2026-12-25+qinqin@fixture",
		OutDir: t.TempDir(), ReportDir: t.TempDir(), Log: io.Discard,
	}
	if err := buildEnglish(c); err != nil {
		t.Fatalf("buildEnglish: %v", err)
	}
	return c
}

// TestEnglishMatchesGolden: the packs and reports built from the fixture are
// the committed golden files (UPDATE_GOLDEN=1 rewrites them).
func TestEnglishMatchesGolden(t *testing.T) {
	c := buildEnFixture(t)
	got := readTree(t, c.OutDir)
	for name, body := range readTree(t, c.ReportDir) {
		got["reports/"+name] = body
	}
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		os.RemoveAll(enGolden)
		for rel, body := range got {
			writeFile(t, filepath.Join(enGolden, rel), body)
		}
		t.Log("English golden files rewritten")
	}
	want := readTree(t, enGolden)
	for rel := range want {
		if _, ok := got[rel]; !ok {
			t.Errorf("%s: in golden, not built", rel)
		}
	}
	for rel, body := range got {
		if want[rel] != body {
			t.Errorf("%s differs from %s (UPDATE_GOLDEN=1 go test ./tools/tatoeba -run TestEnglishMatchesGolden)", rel, enGolden)
		}
	}
}

// TestEnglishFiling: forms lead to their words through en-forms (went: go,
// children: child), a word spelled like a headword is a form of it, a
// negative contraction is its verb (don't: do) and another clitic no word
// (he's: he), a preferLemmas form its lemma (am: be, not the adverb a.m.),
// and each pack holds only the sentences with its translation.
func TestEnglishFiling(t *testing.T) {
	c := buildEnFixture(t)
	de := ruGroups(t, filepath.Join(c.OutDir, "en-sentences-tatoeba-de"))
	for key, id := range map[string]int64{"book|noun": 9000001, "read|verb": 9000002, "go|verb": 9000008, "child|noun": 9000008, "big|adjective": 9000006, "do|verb": 9000009, "he|pronoun": 9000010, "be|verb": 9000001} {
		if !slices.Contains(de[key], id) {
			t.Errorf("de %s: sentences %v, want %d among them", key, de[key], id)
		}
	}
	for _, key := range []string{"don|verb", "s|noun", "am|adverb"} {
		if len(de[key]) > 0 {
			t.Errorf("%s filed (%v): don't is do, he's is he, am is be (preferLemmas)", key, de[key])
		}
	}
	hr := ruGroups(t, filepath.Join(c.OutDir, "en-sentences-tatoeba-hr"))
	if !slices.Contains(hr["house|noun"], 9000005) || slices.Contains(hr["book|noun"], 9000002) {
		t.Errorf("hr: house %v, book %v; want the sentences with a Croatian translation only", hr["house|noun"], hr["book|noun"])
	}
	for key, ids := range hr {
		if slices.Contains(ids, 9000007) {
			t.Errorf("flagged sentence 9000007 filed under %s", key)
		}
	}
}
