package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"qinqin/tools/internal/packkit"
)

// levelsFixture builds the fixture's packs and lt-frequency (ir 1, vaikas 2, eiti 3) and returns their directory.
func levelsFixture(t *testing.T) string {
	t.Helper()
	out := buildFixture(t)
	dir := t.TempDir()
	list := filepath.Join(dir, "lt_full.txt")
	if err := os.WriteFile(list, []byte("ir 100\nvaiko 40\nvaikas 30\nnėjo 20\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	size, sum, err := packkit.FileSHA256(list)
	if err != nil {
		t.Fatal(err)
	}
	pin := filepath.Join(dir, "pin.json")
	pinJSON := `{"repository":"r","commit":"0123456789","path":"p","bytes":` + strconv.FormatInt(size, 10) + `,"sha256":"` + sum + `","licence":"CC BY-SA 4.0"}`
	if err := os.WriteFile(pin, []byte(pinJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"frequency", "--packs", out, "--list", list, "--list-pin", pin, "--version", "test", "--out", out}, io.Discard); err != nil {
		t.Fatal(err)
	}
	return out
}

func writePlacements(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "levels-placements.tsv")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestLevels: each level lists its words by lt-frequency rank, unranked words last, each with its accented spelling;
// labai is placed as the adverb labaĩ, not the adjective lãbai.
func TestLevels(t *testing.T) {
	packs := levelsFixture(t)
	out := t.TempDir()
	pl := writePlacements(t, "# word\taccented\tlevel\nlabai\tlabaĩ\tA1\neiti\teĩti\tA1\nir\tir̃\tA1\nvaikas\tvaĩkas\tB1\n")
	if err := run([]string{"levels", "--packs", packs, "--placements", pl, "--version", "2026-12-23", "--out", out}, io.Discard); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, idLevels, "levels.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Unit   string `json:"unit"`
		Levels []struct {
			Name    string        `json:"name"`
			Entries []levelsEntry `json:"entries"`
		} `json:"levels"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, lv := range f.Levels {
		var es []string
		for _, e := range lv.Entries {
			es = append(es, e.Form+"/"+e.Reading)
		}
		got = append(got, lv.Name+": "+strings.Join(es, " "))
	}
	want := []string{"≈ A1: ir/ir̃ eiti/eĩti labai/labaĩ", "≈ A2: ", "≈ B1: vaikas/vaĩkas", "≈ B2: "}
	if f.Unit != "word" || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("levels.json (unit %q):\n%s\nwant:\n%s", f.Unit, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	mb, err := os.ReadFile(filepath.Join(out, idLevels, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m packkit.Manifest
	if err := json.Unmarshal(mb, &m); err != nil {
		t.Fatal(err)
	}
	if m.Type != "levels" || m.Language != "lt" || m.License != "CC BY-SA 4.0" || !strings.Contains(m.Notice, "not official levels") ||
		!strings.Contains(m.Notice, "holds 4 words") {
		t.Errorf("manifest: %+v", m)
	}
}

// TestLevelsRefusesBadPlacements: an accented spelling no word has, an unknown level, a repeated line and a short
// line are refused.
func TestLevelsRefusesBadPlacements(t *testing.T) {
	packs := levelsFixture(t)
	for name, text := range map[string]string{
		"accent":   "labai\tlàbai\tA1\n",
		"word":     "šuo\tšuõ\tA1\n",
		"level":    "ir\tir̃\tC1\n",
		"repeated": "ir\tir̃\tA1\nir\tir̃\tA2\n",
		"columns":  "ir\tA1\n",
	} {
		pl := writePlacements(t, text)
		if err := run([]string{"levels", "--packs", packs, "--placements", pl, "--version", "2026-12-23", "--out", t.TempDir()}, io.Discard); err == nil {
			t.Errorf("%s: placements %q were accepted", name, text)
		}
	}
}

// TestLevelsNeedsDateVersion: the committed pack's version is a date.
func TestLevelsNeedsDateVersion(t *testing.T) {
	pl := writePlacements(t, "ir\tir̃\tA1\n")
	if err := run([]string{"levels", "--packs", t.TempDir(), "--placements", pl, "--version", "test", "--out", t.TempDir()}, io.Discard); err == nil ||
		!strings.Contains(err.Error(), "YYYY-MM-DD") {
		t.Errorf("--version test: %v", err)
	}
}
