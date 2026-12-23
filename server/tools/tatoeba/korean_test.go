package main

import (
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const koFixture = "testdata/korean"

// buildKoFixture builds the Korean packs of the fixture, its words led by
// the shipped ko-lemma rules.
func buildKoFixture(t *testing.T) filedConfig {
	t.Helper()
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := func(name string) string { return filepath.Join(koFixture, name) }
	c := filedConfig{
		Rules: r,
		Sentences: []string{
			f("kor_sentences_detailed.tsv"), f("eng_sentences_detailed.tsv"), f("deu_sentences_detailed.tsv"),
		},
		CC0: []string{f("sentences_CC0.tsv")}, Links: []string{f("links.tsv")}, Tags: f("tags.tsv"),
		UserLanguages: f("user_languages.tsv"), Reviews: f("users_sentences.tsv"),
		Words: []string{f("ko-words")}, Skip: f("skip-ko.tsv"), Lemma: filepath.Join("..", "..", "..", "plugins", "data", "ko-lemma"),
		LicencePage: f("downloads.html"), ExportDate: "2026-12-23", Version: "tatoeba@2026-12-23+qinqin@fixture",
		OutDir: t.TempDir(), ReportDir: t.TempDir(), Log: io.Discard,
	}
	if err := buildKorean(c); err != nil {
		t.Fatalf("buildKorean: %v", err)
	}
	return c
}

// The korean command files Tatoeba's Korean sentences under the ko-words
// entries their words are led to by the ko-lemma rules (갔어요 under 가다,
// 학교에 under 학교), the entry of the most basic level among homographs
// (사과 "apple", not "apology"), a main verb before its auxiliary (봤어요),
// a preferLemmas form under its lemma (가요 under 가다), never a sentence
// with a word no rule leads to a dictionary word (커피를), and a word read
// two ways equally (있어요: the verb and the adjective 있다) under neither.
func TestKoreanFiling(t *testing.T) {
	c := buildKoFixture(t)
	en := ruGroups(t, filepath.Join(c.OutDir, "ko-sentences-tatoeba-en"))
	de := ruGroups(t, filepath.Join(c.OutDir, "ko-sentences-tatoeba-de"))
	for key, want := range map[string][]int64{
		"krdict:fx-na":          {9500001},
		"krdict:fx-hakgyo":      {9500003, 9500001}, // shortest first
		"krdict:fx-gada":        {9500003, 9500001},
		"krdict:fx-sagwa-apple": {9500002},
		"krdict:fx-meokda":      {9500002},
		"krdict:fx-chingu":      {9500006, 9500004},
		"krdict:fx-yeonghwa":    {9500004},
		"krdict:fx-boda":        {9500004},
	} {
		if got := en[key]; !slices.Equal(got, want) {
			t.Errorf("en %s: %v, want %v", key, got, want)
		}
	}
	for _, key := range []string{"krdict:fx-sagwa-apology", "krdict:fx-gayo", "krdict:fx-boda-aux", "krdict:fx-gada-aux", "krdict:fx-itda-v", "krdict:fx-itda-a", "krdict:fx-nada"} {
		if len(en[key]) > 0 {
			t.Errorf("en %s holds %v, want none", key, en[key])
		}
	}
	for key, ids := range en {
		if slices.Contains(ids, 9500005) {
			t.Errorf("en %s holds the sentence with a word no rule leads to a dictionary word: %v", key, ids)
		}
	}
	// The German pack holds only the sentences with a German translation.
	if got := de["krdict:fx-hakgyo"]; !slices.Equal(got, []int64{9500001}) {
		t.Errorf("de 학교: %v, want [9500001]", got)
	}
	if len(de["krdict:fx-chingu"]) != 1 {
		t.Errorf("de 친구: %v, want only 9500004", de["krdict:fx-chingu"])
	}
}

// runFiled refuses a form index for Korean and needs --words.
func TestKoreanFlags(t *testing.T) {
	common := []string{"--sentences", "a", "--links", "b", "--tags", "c", "--user-languages", "d", "--reviews", "e",
		"--licence-page", "f", "--export-date", "2026-12-23", "--version", "v", "--out", "o", "--reports", "r"}
	if err := runKorean(append(slices.Clone(common), "--forms", "x", "--words", "w"), io.Discard); err == nil || !strings.Contains(err.Error(), "no form index") {
		t.Errorf("with --forms: %v", err)
	}
	if err := runKorean(common, io.Discard); err == nil || !strings.Contains(err.Error(), "--words") {
		t.Errorf("without --words: %v", err)
	}
}
