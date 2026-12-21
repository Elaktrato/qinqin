package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/pack"
)

var update = flag.Bool("update", false, "rewrite testdata/golden from the build")

const (
	samplePin       = "testdata/pin.json"
	sampleExport    = "testdata/openrussian"
	sampleOverrides = "testdata/stress-overrides.tsv"
)

func buildSample(t *testing.T, overrides string) (string, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	err := run([]string{"build", "--openrussian", sampleExport, "--version", "openrussian@50e210c", "--out", out,
		"--pin", samplePin, "--overrides", overrides}, &log)
	if err != nil {
		t.Fatalf("build: %v\n%s", err, log.String())
	}
	return out, log.String()
}

func readEntries[T any](t *testing.T, path string) []T {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f struct{ Entries []T }
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return f.Entries
}

// TestGolden: the build of the sample is testdata/golden, file for file (the
// LICENSE files are the CC BY-SA 4.0 text, checked apart).
func TestGolden(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	compareGolden(t, out, "testdata/golden")
	for _, id := range []string{idWords, idMeaningEN, idMeaningDE} {
		b, err := os.ReadFile(filepath.Join(out, id, "LICENSE"))
		if err != nil || !strings.Contains(string(b), "Attribution-ShareAlike 4.0 International") {
			t.Errorf("%s/LICENSE: %v", id, err)
		}
	}
}

// The sample's words in order, as key and the first meanings, and what the
// rules made of the sample's difficult lines.
func TestWords(t *testing.T) {
	out, report := buildSample(t, "")
	lines := readEntries[dictLine](t, filepath.Join(out, idWords, "dictionary.json"))
	keys := map[string]dictLine{}
	var order []string
	for _, l := range lines {
		if _, dup := keys[l.Key]; dup {
			t.Errorf("key %s twice", l.Key)
		}
		keys[l.Key] = l
		order = append(order, l.Key)
		if len(l.Readings) != 1 || l.Readings[0].Type != readingStress || l.Readings[0].Value+"|"+l.POS[0] != l.Key {
			t.Errorf("%s: readings %v, pos %v", l.Key, l.Readings, l.POS)
		}
		if plain(l.Readings[0].Value) != l.Written {
			t.Errorf("%s: written %q is not its stress without marks", l.Key, l.Written)
		}
		if l.Attrs["grammar"] == "" {
			t.Errorf("%s: no grammar", l.Key)
		}
	}
	for _, k := range []string{
		"за́мок|noun", "замо́к|noun", // homographs
		"стать|noun", "стать|verb", // a noun and a verb of one stressed form
		"ребёнок|noun",         // ё, no mark
		"падёж|noun",           // ё put back from the bare form; its second line is the same key
		"маркёр|noun",          // the columns disagree (ма'ркер): no mark
		"конфере́нц-за́л|noun", // two marks in a compound
		"давны́м-давно́|other",
		"поднакопи́ть|verb", // a combining grave accent as the stress
		"идти́|verb", "хоро́ший|adjective", "ещё|other",
	} {
		if _, ok := keys[k]; !ok {
			t.Errorf("no word %s (have %v)", k, order)
		}
	}
	for _, k := range []string{"Kалькутта|noun", "Kалькутта|noun"} {
		if _, ok := keys[k]; ok {
			t.Errorf("%s: a Latin look-alike letter is left out", k)
		}
	}
	for _, want := range []string{
		"left out, not Russian letters: 1 (Kалькутта)",
		"a second line with a key already taken: 3",
		"rare (*)",
		"lines with more fields than the header (joined into the last): 1",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("REPORT.md lacks %q:\n%s", want, report)
		}
	}
	var g grammar
	if err := json.Unmarshal([]byte(keys["сказа́ть|verb"].Attrs["grammar"]), &g); err != nil || g.Aspect != "perfective" || !slices.Equal(g.AspectPartners, []string{"говори́ть"}) {
		t.Errorf("сказать grammar = %+v (%v), want perfective, partner говори́ть (the stressed form of the one verb говорить)", g, err)
	}
	if err := json.Unmarshal([]byte(keys["ко́фе|noun"].Attrs["grammar"]), &g); err != nil || !g.Indeclinable || keys["ко́фе|noun"].Attrs["declension"] != "" {
		t.Errorf("кофе = %v, want indeclinable and no table", keys["ко́фе|noun"].Attrs)
	}
}

// The meaning packs: one language each, senses on ";" and glosses on ","
// outside brackets, keyed to ru-words.
func TestMeanings(t *testing.T) {
	out, _ := buildSample(t, "")
	words := map[string]bool{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idWords, "dictionary.json")) {
		words[l.Key] = true
	}
	for _, id := range []string{idMeaningEN, idMeaningDE} {
		for _, l := range readEntries[glossLine](t, filepath.Join(out, id, "glosses.json")) {
			if !words[l.Key] {
				t.Errorf("%s: %s has no ru-words entry", id, l.Key)
			}
		}
	}
	de := map[string][][]string{}
	for _, l := range readEntries[glossLine](t, filepath.Join(out, idMeaningDE, "glosses.json")) {
		de[l.Key] = l.Senses
	}
	if got := de["рука́|noun"]; !slices.EqualFunc(got, [][]string{{"Hand"}, {"Arm"}}, slices.Equal) {
		t.Errorf("рука (de) = %v", got)
	}
	// A comma inside brackets stays in its gloss.
	if got := de["за|other"]; len(got) == 0 || !slices.Contains(got[0], "an / bei / hinter / nach + Dat.") {
		t.Errorf("за (de) = %v", got)
	}
	var m struct {
		GlossLanguage, Format, Language string
	}
	b, _ := os.ReadFile(filepath.Join(out, idMeaningDE, "manifest.json"))
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != "de" || m.Format != "glosses-json" || m.Language != "ru" {
		t.Errorf("openrussian-de manifest = %+v (%v)", m, err)
	}
}

// The packs import: every meaning line finds its word, by key.
func TestPacksImport(t *testing.T) {
	out, _ := buildSample(t, "")
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, id := range []string{idWords, idMeaningEN, idMeaningDE} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatal(err)
		}
		res, err := dict.ImportLexicon(ctx, sqlDB, &p)
		if err != nil {
			t.Fatalf("import %s: %v", id, err)
		}
		if res.Unknown != 0 {
			t.Errorf("%s: %d lines found no word", id, res.Unknown)
		}
	}
}

func TestPinAndLicenceChecks(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"LICENSE", "nouns.csv", "verbs.csv", "adjectives.csv", "others.csv"} {
		b, err := os.ReadFile(filepath.Join(sampleExport, f))
		if err != nil {
			t.Fatal(err)
		}
		if f == "verbs.csv" {
			b = append(b, []byte("x\tx\n")...)
		}
		if err := os.WriteFile(filepath.Join(dir, f), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	err := run([]string{"build", "--openrussian", dir, "--version", "v", "--out", t.TempDir(), "--pin", samplePin, "--overrides", ""}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "verbs.csv: sha256") {
		t.Errorf("a changed file: %v, want the pin to refuse it", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("All rights reserved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkLicence(dir); err == nil {
		t.Error("checkLicence accepted another licence")
	}
}

func TestTemplateMatchesGermanpacks(t *testing.T) {
	a, _ := os.ReadFile("templates/CC-BY-SA-4.0.txt")
	b, _ := os.ReadFile("../germanpacks/templates/CC-BY-SA-4.0.txt")
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Error("templates/CC-BY-SA-4.0.txt differs from germanpacks' copy")
	}
}

// compareGolden compares the build in out with the golden directory, file
// for file but the LICENSE files (-update rewrites it).
func compareGolden(t *testing.T, out, golden string) {
	t.Helper()
	var files []string
	err := filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == "LICENSE" {
			return err
		}
		rel, _ := filepath.Rel(out, path)
		files = append(files, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	if *update {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range files {
		got, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(golden, rel)
		if *update {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v (run with -update after a deliberate change)", rel, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the golden file (run with -update after a deliberate change, and read the diff)", rel)
		}
	}
}
