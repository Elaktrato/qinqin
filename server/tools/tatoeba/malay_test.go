package main

import (
	"io"
	"path/filepath"
	"slices"
	"testing"
)

const msFixture = "testdata/malay"

// The malay command files Tatoeba's Standard Malay sentences under the
// words their words are or are built on (dimakan under makan, buku-bukunya
// under buku), never an Indonesian (ind) sentence, and not a sentence with a
// word the form index does not know.
func TestMalayFiling(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := func(name string) string { return filepath.Join(msFixture, name) }
	c := filedConfig{
		Rules:     r,
		Sentences: []string{f("zsm_sentences_detailed.tsv"), f("eng_sentences_detailed.tsv")},
		CC0:       []string{f("sentences_CC0.tsv")}, Links: []string{f("links.tsv")}, Tags: f("tags.tsv"),
		UserLanguages: f("user_languages.tsv"), Reviews: f("users_sentences.tsv"),
		Forms: []string{f("ms-forms")}, Words: []string{f("enwiktionary-ms-en")}, Skip: f("skip-ms.tsv"),
		LicencePage: f("downloads.html"), ExportDate: "2026-12-23", Version: "tatoeba@2026-12-23+qinqin@fixture",
		OutDir: t.TempDir(), ReportDir: t.TempDir(), Log: io.Discard,
	}
	if err := buildMalay(c); err != nil {
		t.Fatalf("buildMalay: %v", err)
	}
	groups := ruGroups(t, filepath.Join(c.OutDir, "ms-sentences-tatoeba-en"))
	for key, want := range map[string][]int64{
		"makan": {9300001, 9300003}, "baca": {9300002}, "buku": {9300002, 9300006}, "nasi": {9300001, 9300003},
	} {
		got := groups[key]
		for _, id := range want {
			if !slices.Contains(got, id) {
				t.Errorf("%s: %v, want %d among them", key, got, id)
			}
		}
	}
	for key, ids := range groups {
		if slices.Contains(ids, 9300004) || slices.Contains(ids, 9300005) {
			t.Errorf("%s holds a sentence with an unknown word or an Indonesian one: %v", key, ids)
		}
	}
	if len(groups["bisa"]) > 0 {
		t.Errorf("bisa got the Indonesian sentence: %v", groups["bisa"])
	}
}
