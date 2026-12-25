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

// levelsInput writes an ms-frequency pack, a dictionary pack and a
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
	fm, err := frequencyManifest("2026-12-23").Encode()
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(freq, "manifest.json"), string(fm))
	write(filepath.Join(freq, "freq.csv"), "term,reading,rank\nsaya,,1\nmakan,,2\nrumah,,3\npergi,,4\nmasyarakat,,7\n")
	dm, err := dictionaryManifest("2026-12-23").Encode()
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dict, "manifest.json"), string(dm))
	var lines []dictLine
	for _, w := range []string{"saya", "makan", "rumah", "pergi", "masyarakat", "jambatan"} {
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
	err := run([]string{"levels", "--frequency", freq, "--dict", dict, "--placements", place, "--version", "2026-12-23", "--out", out}, &log)
	return out, err
}

// TestLevels: every placed word gets its level; each level lists its
// words by ms-frequency rank, unranked ones last; the manifest says the
// levels are an estimate.
func TestLevels(t *testing.T) {
	out, err := runLevelsFor(t, "# comment\nrumah\tA1\nsaya\tA1\njambatan\tA2\npergi\tA2\nmakan\tA1\nmasyarakat\tB2\n")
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
	// jambatan has no rank: last in A2.
	want := []string{"≈ A1: saya makan rumah", "≈ A2: pergi jambatan", "≈ B1: ", "≈ B2: masyarakat"}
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
	if m.ID != idLevels || m.Type != "levels" || m.Language != "ms" || m.License != "CC BY-SA 4.0" ||
		!strings.Contains(m.Notice, "not an official list") || !strings.Contains(m.Notice, "holds 6 words") {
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
		{"rumah\tA1\nkereta\tA1\n", "kereta (line 2)"},
		{"rumah\tA1\nrumah\tA2\n", "rumah is on line 1 too"},
		{"rumah\tC1\n", `level "C1"`},
		{"rumah A1\n", "tab-separated"},
	} {
		if _, err := runLevelsFor(t, c.placements); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("placements %q: err = %v, want %q", c.placements, err, c.want)
		}
	}
}

// TestCommittedLevelsPlacements: the committed placements file reads
// cleanly. (The bundled ms-levels pack comes with the pins of the
// dictionary packs its words resolve against.)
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
	var counts [4]int
	for _, p := range ps {
		counts[p.Level]++
	}
	for i, n := range counts {
		if n < 300 {
			t.Errorf("%s holds %d words", packkit.LevelCodes[i], n)
		}
	}
}
