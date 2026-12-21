package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/pack"
	"qinqin/internal/sentences"
)

const (
	ruFixture = "testdata/russian"
	ruGolden  = "testdata/russian/golden"
)

// ruFixtureConfig is a russian run over the hand-made fixture files with the
// shipped rules.json.
func ruFixtureConfig(t *testing.T) russianConfig {
	t.Helper()
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := func(name string) string { return filepath.Join(ruFixture, name) }
	return russianConfig{
		Rules:     r,
		Sentences: []string{f("rus_sentences_detailed.tsv"), f("eng_sentences_detailed.tsv"), f("deu_sentences_detailed.tsv")},
		CC0:       []string{f("sentences_CC0.tsv")}, Links: []string{f("links.tsv")}, Tags: f("tags.tsv"),
		UserLanguages: f("user_languages.tsv"), Reviews: f("users_sentences.tsv"),
		Forms: []string{f("ru-forms")}, Words: []string{f("ru-words")}, Skip: f("skip-ru.tsv"),
		LicencePage: f("downloads.html"), ExportDate: "2026-12-21", Version: "tatoeba@2026-12-21+qinqin@fixture",
		OutDir: t.TempDir(), ReportDir: t.TempDir(), Log: io.Discard,
	}
}

func buildRuFixture(t *testing.T, mutate func(*russianConfig)) russianConfig {
	t.Helper()
	c := ruFixtureConfig(t)
	if mutate != nil {
		mutate(&c)
	}
	if err := buildRussian(c); err != nil {
		t.Fatalf("buildRussian: %v", err)
	}
	return c
}

// TestRussianMatchesGolden: the two packs and the reports built from the
// fixture are the committed golden files, byte for byte (UPDATE_GOLDEN=1
// rewrites them; the diff is then the review of a change).
func TestRussianMatchesGolden(t *testing.T) {
	c := buildRuFixture(t, nil)
	got := readTree(t, c.OutDir)
	for name, body := range readTree(t, c.ReportDir) {
		got["reports/"+name] = body
	}
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		os.RemoveAll(ruGolden)
		for rel, body := range got {
			writeFile(t, filepath.Join(ruGolden, rel), body)
		}
		t.Log("Russian golden files rewritten")
	}
	want := readTree(t, ruGolden)
	for rel := range want {
		if _, ok := got[rel]; !ok {
			t.Errorf("%s: in golden, not built", rel)
		}
	}
	for rel, body := range got {
		if want[rel] != body {
			t.Errorf("%s differs from %s (UPDATE_GOLDEN=1 go test ./tools/tatoeba -run TestRussianMatchesGolden)", rel, ruGolden)
		}
	}
}

// ruGroups reads a built pack's groups as entry key → sentence ids.
func ruGroups(t *testing.T, dir string) map[string][]int64 {
	t.Helper()
	var f struct {
		Entries []ruOutGroup `json:"entries"`
	}
	b, err := os.ReadFile(filepath.Join(dir, "sentences.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	out := map[string][]int64{}
	for _, g := range f.Entries {
		for _, s := range g.Sentences {
			out[g.Key] = append(out[g.Key], s.ID)
		}
	}
	return out
}

// TestRussianFiling: how the fixture's sentences are filed (russian_link.go).
func TestRussianFiling(t *testing.T) {
	c := buildRuFixture(t, nil)
	en := ruGroups(t, filepath.Join(c.OutDir, "ru-sentences-tatoeba-en"))
	de := ruGroups(t, filepath.Join(c.OutDir, "ru-sentences-tatoeba-de"))
	for _, tc := range []struct {
		key, why string
		want     []int64
	}{
		{"я|other", "at most five, shortest first, then a native owner, then the lower id", []int64{9000024, 9000033, 9000037, 9000025, 9000026}},
		{"том|noun", "том (volume) written small; Том, a name elsewhere, is not filed under it", []int64{9000005}},
		{"Москва́|noun", "a name is filed under a proper noun of the dictionary", []int64{9000032, 9000003}},
		{"всё|other", "всё as written prefers the lemma всё", []int64{9000010}},
		{"весь|other", "все is only a form of весь", []int64{9000011}},
		{"э́то|other", "это prefers the lemma это to the neuter of этот", []int64{9000029, 9000031, 9000012}},
		{"мой|other", "мой prefers the pronoun to the imperative of мыть", []int64{9000012, 9000007}},
		{"до́ма|other", "дома prefers the adverb to the genitive of дом", []int64{9000026}},
		{"ещё|other", "the skip list leaves out 9000014 (еще) in both packs", []int64{9000013}},
		{"ма́ма|noun", "9000027 is skipped in the English pack only; 9000018 has a deny tag", []int64{9000013}},
		{"вчера́|other", "a lemma without a ru-words entry (видеть) does not stop the rest of the sentence", []int64{9000028}},
	} {
		if got := en[tc.key]; !slices.Equal(got, tc.want) {
			t.Errorf("en %s = %v, want %v (%s)", tc.key, got, tc.want, tc.why)
		}
	}
	for _, key := range []string{"стать|verb", "сталь|noun", "мыть|verb", "э́тот|other", "за́мок|noun", "замо́к|noun"} {
		if got := en[key]; got != nil {
			t.Errorf("en %s = %v, want nothing (ambiguous form or homograph lemma)", key, got)
		}
	}
	if got := de["ма́ма|noun"]; !slices.Equal(got, []int64{9000027, 9000013}) {
		t.Errorf("de мама = %v, want 9000027 and 9000013 (the skip line names the English pack)", got)
	}
	if got := de["Москва́|noun"]; !slices.Equal(got, []int64{9000032}) {
		t.Errorf("de Москва = %v, want 9000032 (9000003 has no German translation)", got)
	}
	all := map[int64]bool{}
	for _, ids := range en {
		for _, id := range ids {
			all[id] = true
		}
	}
	for id, why := range map[int64]string{
		9000016: "Мэри is not in the form index", 9000023: "a Latin word", 9000017: "@needs native check", 9000018: "vulgar",
		9000019: "an orphan", 9000020: "a negative review", 9000021: "no translation", 9000022: "over 200 characters",
	} {
		if all[id] {
			t.Errorf("sentence %d is in the English pack; it must be dropped (%s)", id, why)
		}
	}
}

// TestRussianManifestsAndImport: the packs load as sentences packs (the
// German one with glossLanguage de, the one-pair rule), carry a valid
// notice, credit every sentence, and import into a lexicon of the fixture
// words with every group filed by its key.
func TestRussianManifestsAndImport(t *testing.T) {
	c := buildRuFixture(t, nil)
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	words, err := pack.LoadPack(filepath.Join(ruFixture, "ru-words"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(ctx, sqlDB, &words); err != nil {
		t.Fatal(err)
	}
	for id, gloss := range map[string]string{"ru-sentences-tatoeba-en": "", "ru-sentences-tatoeba-de": "de"} {
		p, err := pack.LoadPack(filepath.Join(c.OutDir, id))
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if p.Type != pack.TypeSentences || p.Language != "ru" || p.GlossLanguage != gloss || !strings.Contains(p.License, "CC BY 2.0 FR") {
			t.Errorf("%s: manifest %+v", id, p.Manifest)
		}
		if err := pack.ValidateNotice(p.Notice); err != nil {
			t.Errorf("%s: %v", id, err)
		}
		res, err := sentences.ImportPack(ctx, sqlDB, p)
		if err != nil {
			t.Fatalf("%s: import: %v", id, err)
		}
		if len(res.Skipped) != 0 || res.Sentences == 0 {
			t.Errorf("%s: import = %+v, want every group filed", id, res)
		}
		credits, err := os.ReadFile(filepath.Join(c.OutDir, id, "credits.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(credits), "9000025\thttps://tatoeba.org/en/sentences/show/9000025\tCC0 1.0\tivan") {
			t.Errorf("%s: credits.tsv does not mark 9000025 CC0 1.0", id)
		}
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM sentences s JOIN entries e ON e.id = s.entry_id
		WHERE s.source_pack = 'ru-sentences-tatoeba-en' AND e.ext_key = 'том|noun' AND s.deleted_at IS NULL`).Scan(&n); err != nil || n != 1 {
		t.Errorf("том (volume) sentences after import = %d, %v; want 1", n, err)
	}
}

// TestRussianRefusesAnotherLicence: a downloads page that does not state
// CC BY 2.0 FR stops the build before anything is written.
func TestRussianRefusesAnotherLicence(t *testing.T) {
	c := ruFixtureConfig(t)
	page := filepath.Join(t.TempDir(), "downloads.html")
	writeFile(t, page, "<p>These files are released under a new licence.</p>")
	c.LicencePage = page
	err := buildRussian(c)
	if err == nil || !strings.Contains(err.Error(), "CC BY 2.0 FR") {
		t.Fatalf("buildRussian = %v, want a licence error", err)
	}
	if entries, _ := os.ReadDir(c.OutDir); len(entries) != 0 {
		t.Errorf("wrote %d entries despite the licence", len(entries))
	}
}

// TestRussianSkipListLines: the skip list's format is checked line by line.
func TestRussianSkipListLines(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		"12\tя|other\ten\n",                                  // three columns
		"x\tя|other\ten\twhy\n",                              // not an id
		"12\t\ten\twhy\n",                                    // no key
		"12\tя|other\tfr\twhy\n",                             // a pack the rules do not build
		"12\tя|other\ten\t \n",                               // no reason
		"12\tя|other\t*\t" + strings.Repeat("x", 501) + "\n", // too long a reason
	} {
		file := filepath.Join(t.TempDir(), "skip.tsv")
		writeFile(t, file, "# comment\n"+bad)
		if _, err := readSkipList(file, r.Russian); err == nil {
			t.Errorf("readSkipList accepted %q", bad)
		}
	}
	got, err := readSkipList(filepath.Join(t.TempDir(), "none.tsv"), r.Russian)
	if err != nil || got != nil {
		t.Errorf("a missing skip list = %v, %v; want an empty list", got, err)
	}
	// The committed skip list reads.
	if _, err := readSkipList("skip-ru.tsv", r.Russian); err != nil {
		t.Errorf("skip-ru.tsv: %v", err)
	}
}

// TestRussianReadsCompressedFiles: the workflow may pass .bz2 or .gz files;
// a gzip file reads like the plain one.
func TestRussianReadsCompressedFiles(t *testing.T) {
	plain := buildRuFixture(t, nil)
	gz := buildRuFixture(t, func(c *russianConfig) {
		raw, err := os.ReadFile(c.Links[0])
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(t.TempDir(), "links.tsv.gz")
		f, err := os.Create(file)
		if err != nil {
			t.Fatal(err)
		}
		w := gzip.NewWriter(f)
		if _, err := w.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		f.Close()
		c.Links = []string{file}
	})
	a, b := readTree(t, plain.OutDir), readTree(t, gz.OutDir)
	for rel := range a {
		if a[rel] != b[rel] {
			t.Errorf("%s differs when the links are gzipped", rel)
		}
	}
}

// TestRussianRules: the shipped rules' Russian section passes its checks,
// and the checks refuse what the plan rules out.
func TestRussianRules(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	if r.Russian == nil || r.Russian.MaxRunes > 200 || r.MaxPerWord != 5 || len(r.Russian.Packs) != 2 {
		t.Fatalf("shipped Russian rules = %+v, max per word %d; want two packs, at most 200 characters, five a word", r.Russian, r.MaxPerWord)
	}
	for name, mutate := range map[string]func(*RussianRules){
		"over 200 characters":    func(x *RussianRules) { x.MaxRunes = 201 },
		"two packs of one gloss": func(x *RussianRules) { x.Packs[1].GlossLanguage = "" },
		"glossLanguage en":       func(x *RussianRules) { x.Packs[0].GlossLanguage = "en" },
		"no packs":               func(x *RussianRules) { x.Packs = nil },
		"coverage above 1":       func(x *RussianRules) { x.MinCoverage = 1.5 },
	} {
		x := *r.Russian
		x.Packs = slices.Clone(r.Russian.Packs)
		mutate(&x)
		if err := x.check(); err == nil {
			t.Errorf("%s: check passed", name)
		}
	}
}

// TestRussianReviewSkipList: the skip list the teacher review of the fixture
// wrote (testdata/russian/review, scripts/ru-sentence-review.mjs apply) takes
// effect: a sentence skipped as Russian leaves both packs, one skipped under
// a word leaves only that word's group.
func TestRussianReviewSkipList(t *testing.T) {
	c := buildRuFixture(t, func(c *russianConfig) { c.Skip = filepath.Join(ruFixture, "review", "skip-ru.tsv") })
	for _, id := range []string{"ru-sentences-tatoeba-en", "ru-sentences-tatoeba-de"} {
		g := ruGroups(t, filepath.Join(c.OutDir, id))
		for key, ids := range g {
			for _, s := range ids {
				if s == 9000037 || s == 9000005 {
					t.Errorf("%s: %d under %s; the review skipped the sentence", id, s, key)
				}
			}
		}
		if slices.Contains(g["он|other"], 9000036) || !slices.Contains(g["кот|noun"], 9000036) {
			t.Errorf("%s: 9000036 under он %v, under кот %v; want only the word skip", id, g["он|other"], g["кот|noun"])
		}
		if slices.Contains(g["и|other"], 9000030) || !slices.Contains(g["чита́ть|verb"], 9000030) {
			t.Errorf("%s: 9000030 under и %v, under читать %v; want only the word skip", id, g["и|other"], g["чита́ть|verb"])
		}
	}
}
