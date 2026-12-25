package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/tools/internal/packkit"
)

// levelsInput writes a de-frequency pack, a dictionary pack and a
// placements file into a temporary directory.
func levelsInput(t *testing.T, placements string) (freq, dict, place string) {
	t.Helper()
	dir := t.TempDir()
	freq = filepath.Join(dir, idFrequency)
	dict = filepath.Join(dir, idDictionary)
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fm, err := frequencyManifest("2026-12-18").Encode()
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(freq, "manifest.json"), string(fm))
	write(filepath.Join(freq, "freq.csv"), "term,reading,rank\nich,,1\nsein,,2\nHaus,,3\ngehen,,4\nzeit,,2\nZeit,,6\nVoraussetzung,,7\n")
	dm, err := dictionaryManifest("2026-12-18").Encode()
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dict, "manifest.json"), string(dm))
	var lines []dictLine
	for _, w := range []string{"ich", "sein", "Haus", "gehen", "Zeit", "Voraussetzung", "Fahrplan"} {
		lines = append(lines, dictLine{Written: w, Kind: "word", Glosses: []string{"x"}})
	}
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dict, "dictionary.json"), string(data))
	place = filepath.Join(dir, "levels-placements.tsv")
	write(place, placements)
	return freq, dict, place
}

func runLevelsFor(t *testing.T, placements string) (string, error) {
	t.Helper()
	freq, dict, place := levelsInput(t, placements)
	out := t.TempDir()
	var log bytes.Buffer
	err := run([]string{"levels", "--frequency", freq, "--dict", dict, "--placements", place, "--version", "2026-12-22", "--out", out}, &log)
	return out, err
}

// TestLevels: every placed word gets its level; each level lists its
// words by de-frequency rank, unranked ones last; the manifest says the
// levels are an estimate.
func TestLevels(t *testing.T) {
	out, err := runLevelsFor(t, "# comment\nHaus\tA1\nich\tA1\nFahrplan\tA2\ngehen\tA2\nZeit\tA1\nVoraussetzung\tB2\n")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(out, idLevels)
	b, err := os.ReadFile(filepath.Join(dir, "levels.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Unit   string
		Levels []struct {
			Name    string
			Entries []packkit.LevelsEntry
		}
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("levels.json: %v\n%s", err, b)
	}
	var got []string
	for _, lv := range f.Levels {
		var ws []string
		for _, e := range lv.Entries {
			ws = append(ws, e.Form)
		}
		got = append(got, lv.Name+": "+strings.Join(ws, " "))
	}
	// Fahrplan has no rank: last in A2. Zeit is ranked by its own row (6),
	// not by the wrong-case zeit (2), so it comes after Haus (3).
	want := []string{"≈ A1: ich Haus Zeit", "≈ A2: gehen Fahrplan", "≈ B1: ", "≈ B2: Voraussetzung"}
	if f.Unit != "word" || !slices.Equal(got, want) {
		t.Errorf("levels = %q (unit %q), want %q", got, f.Unit, want)
	}
	mb, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m packkit.Manifest
	if err := json.Unmarshal(mb, &m); err != nil {
		t.Fatal(err)
	}
	if m.ID != idLevels || m.Type != "levels" || m.Language != "de" || m.License != "CC BY-SA 4.0" ||
		!strings.Contains(m.Notice, "not the official Goethe-Institut levels") || !strings.Contains(m.Notice, "holds 6 words") {
		t.Errorf("manifest = %+v", m)
	}
	for _, name := range []string{"LICENSE", "ATTRIBUTION.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Error(err)
		}
	}
}

// TestLevelsRefuses: a placement naming no dictionary word, a word placed
// twice and an unknown level stop the build.
func TestLevelsRefuses(t *testing.T) {
	for _, c := range []struct{ placements, want string }{
		{"Haus\tA1\nAbendessen\tA1\n", "Abendessen (line 2)"},
		{"Haus\tA1\nHaus\tA2\n", "Haus is on line 1 too"},
		{"Haus\tC1\n", `level "C1"`},
		{"Haus A1\n", "tab-separated"},
	} {
		if _, err := runLevelsFor(t, c.placements); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("placements %q: err = %v, want %q", c.placements, err, c.want)
		}
	}
}

// TestCommittedLevelsPlacements: the committed placements file reads
// cleanly, and the bundled pack holds exactly its words at its levels.
func TestCommittedLevelsPlacements(t *testing.T) {
	f, err := os.Open("levels-placements.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ps, err := packkit.ReadPlacements(f, "levels-placements.tsv")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, p := range ps {
		want[p.Word] = packkit.LevelDeckNames[p.Level]
	}
	b, err := os.ReadFile("../../../plugins/data/de-levels/levels.json")
	if err != nil {
		t.Fatal(err)
	}
	var lf struct {
		Levels []struct {
			Name    string
			Entries []packkit.LevelsEntry
		}
	}
	if err := json.Unmarshal(b, &lf); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, lv := range lf.Levels {
		for _, e := range lv.Entries {
			got[e.Form] = lv.Name
		}
	}
	if len(got) != len(want) {
		t.Errorf("de-levels holds %d words, levels-placements.tsv %d: rebuild the pack (go run ./tools/germanpacks levels)", len(got), len(want))
	}
	for w, lv := range want {
		if got[w] != lv {
			t.Errorf("%s: de-levels has %q, levels-placements.tsv %q: rebuild the pack", w, got[w], lv)
		}
	}
}
