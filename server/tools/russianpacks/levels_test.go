package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

const (
	sampleLevels          = "testdata/levels/openrussian-levels/words-levels.csv"
	sampleLevelsPin       = "testdata/levels/levels-pin.json"
	sampleLevelsOverrides = "testdata/levels/levels-overrides.tsv"
	levelsGold            = "testdata/golden-levels"
)

// buildLevelsSample builds the sample's ru-words and, from it, ru-levels with
// the fixture export; it returns the packs' directory and the report.
func buildLevelsSample(t *testing.T, overrides string) (string, string) {
	t.Helper()
	out, _ := buildSample(t, sampleOverrides)
	var log bytes.Buffer
	err := run([]string{"levels", "--words", filepath.Join(out, idWords), "--openrussian-words", sampleLevels,
		"--levels-pin", sampleLevelsPin, "--overrides", overrides, "--version", "openrussian-levels@2026-12-21", "--out", out}, &log)
	if err != nil {
		t.Fatalf("levels: %v\n%s", err, log.String())
	}
	return out, log.String()
}

// TestLevelsGolden: the sample's ru-levels is testdata/golden-levels, file
// for file (LICENSE apart).
func TestLevelsGolden(t *testing.T) {
	out, _ := buildLevelsSample(t, sampleLevelsOverrides)
	for _, rel := range []string{"REPORT-levels.md", idLevels + "/manifest.json", idLevels + "/levels.json", idLevels + "/ATTRIBUTION.md"} {
		got, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(levelsGold, rel)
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
	b, err := os.ReadFile(filepath.Join(out, idLevels, "LICENSE"))
	if err != nil || !strings.Contains(string(b), "Attribution-ShareAlike 4.0 International") {
		t.Errorf("LICENSE: %v", err)
	}
	p, err := pack.LoadPack(filepath.Join(out, idLevels))
	if err != nil {
		t.Fatal(err)
	}
	m := p.Manifest
	if m.Type != pack.TypeLevels || m.Language != "ru" || m.GlossLanguage != "" || m.License != "CC BY-SA 4.0" || m.Name != levelsName ||
		!strings.Contains(m.Notice, "not the official ТРКИ") || !strings.Contains(m.Notice, "holds 17 words") || !strings.Contains(m.Notice, "level of 4 of them") {
		t.Errorf("manifest = %+v", m)
	}
}

// levelWords reads the built levels.json as level -> stressed forms, in order.
func levelWords(t *testing.T, dir string) map[string][]string {
	t.Helper()
	f, err := os.ReadFile(filepath.Join(dir, idLevels, "levels.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lj struct {
		Unit   string
		Levels []struct {
			Name    string
			Entries []levelsEntry
		}
	}
	if err := json.Unmarshal(f, &lj); err != nil {
		t.Fatal(err)
	}
	if lj.Unit != "word" {
		t.Errorf("unit %q", lj.Unit)
	}
	out := map[string][]string{}
	var names []string
	for _, l := range lj.Levels {
		names = append(names, l.Name)
		out[l.Name] = []string{}
		for _, e := range l.Entries {
			if plain(e.Reading) != e.Form {
				t.Errorf("%s: form %q, reading %q", l.Name, e.Form, e.Reading)
			}
			out[l.Name] = append(out[l.Name], e.Reading)
		}
	}
	if !slices.Equal(names, levelNames) {
		t.Errorf("levels %v", names)
	}
	return out
}

// The words of each level: matched by the stressed form (or by the written
// form when the export's stress differs: ма́ркер), ordered by OpenRussian's
// rank; the placements move быть and молоко́ to A1, place учи́тель and take
// гла́вный out; мем, not a ru-words word, is reported.
func TestLevelsPlacement(t *testing.T) {
	out, report := buildLevelsSample(t, sampleLevelsOverrides)
	got := levelWords(t, out)
	want := map[string][]string{
		"A1": {"и", "быть", "челове́к", "говори́ть", "ко́фе", "молоко́"},
		"A2": {"за", "вре́мя", "хоро́ший", "ребёнок", "учи́тель"},
		"B1": {"стать"},
		"B2": {"за́мок"},
		"C1": {"замо́к", "но́жницы"},
		"C2": {"давны́м-давно́", "ма́ркер"},
	}
	for _, name := range levelNames {
		if !slices.Equal(got[name], want[name]) {
			t.Errorf("%s = %v, want %v", name, got[name], want[name])
		}
	}
	for _, s := range []string{
		"by the stressed form: 16",
		"by the written form (one stressed form of it in ru-words): 1",
		"no word of ru-words (left out): 1 мем A2",
		"applied: 4 (added 1, removed 1)",
		"быть: B1 → A1", "молоко́: B2 → A1", "учи́тель: - → A2", "гла́вный: B1 → -",
		"lines that set the level the word had: 1 ко́фе A1",
		"- за́мок B2, замо́к C1",
	} {
		if !strings.Contains(report, s) {
			t.Errorf("the report lacks %q:\n%s", s, report)
		}
	}
	// Without the placements the levels are OpenRussian's.
	out, _ = buildLevelsSample(t, "")
	got = levelWords(t, out)
	if !slices.Contains(got["B1"], "быть") || !slices.Contains(got["B1"], "гла́вный") || slices.Contains(got["A2"], "учи́тель") {
		t.Errorf("without placements: %v", got)
	}
}

// The level decks: with ru-words and ru-levels installed, the server's level
// import (unchanged) gives a Russian scheme whose levels hold the ru-words
// entries; a written form of two words resolves to the first (замо́к, by
// homograph-order.tsv) at the lower of their levels, and стать to the verb.
func TestLevelsImport(t *testing.T) {
	out, _ := buildLevelsSample(t, sampleLevelsOverrides)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	p, err := pack.LoadPack(filepath.Join(out, idWords))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
		t.Fatal(err)
	}
	lp, err := pack.LoadPack(filepath.Join(out, idLevels))
	if err != nil {
		t.Fatal(err)
	}
	res, err := levels.Import(ctx, sqlDB, lp)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Skipped) != 0 || res.Derived != 0 {
		t.Errorf("import: %+v", res)
	}
	schemes, err := levels.List(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if len(schemes) != 1 || schemes[0].Language != "ru" || schemes[0].Name != levelsName || schemes[0].Unit != "word" {
		t.Fatalf("schemes %+v", schemes)
	}
	lx := lexicon.Store{DB: sqlDB}
	got := map[string][]string{}
	for _, name := range levelNames {
		ids, err := levels.EntryIDs(ctx, sqlDB, schemes[0].ID, name)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range ids {
			e, err := lx.Get(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			got[name] = append(got[name], e.Key)
		}
		slices.Sort(got[name])
	}
	want := map[string][]string{
		"A1": {"быть|verb", "говори́ть|verb", "и|other", "ко́фе|noun", "молоко́|noun", "челове́к|noun"},
		"A2": {"вре́мя|noun", "за|other", "ребёнок|noun", "учи́тель|noun", "хоро́ший|adjective"},
		"B1": {"стать|verb"},
		"B2": {"замо́к|noun"},
		"C1": {"но́жницы|noun"},
		"C2": {"давны́м-давно́|other", "ма́ркер|noun"},
	}
	for _, name := range levelNames {
		if !slices.Equal(got[name], want[name]) {
			t.Errorf("%s = %v, want %v", name, got[name], want[name])
		}
	}
}

// writeLevelsFixture copies the fixture export with body as the CSV and
// returns the paths of its pin (rewritten for body) and CSV.
func writeLevelsFixture(t *testing.T, body string, rows int, licence string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "openrussian-levels"), 0o755); err != nil {
		t.Fatal(err)
	}
	csvPath := filepath.Join(dir, levelsCSVKey)
	lic := []byte("x")
	if err := os.WriteFile(csvPath, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, levelsLicenceKey), lic, 0o644); err != nil {
		t.Fatal(err)
	}
	pin := levelsPinJSON(t, []byte(body), lic, rows, licence)
	path := filepath.Join(dir, "levels-pin.json")
	if err := os.WriteFile(path, pin, 0o644); err != nil {
		t.Fatal(err)
	}
	return path, csvPath
}

// TestLevelsPin: the export and its LICENSE must be the pinned files, and
// the committed pin is the real export's, as docs/sources.md records it.
func TestLevelsPin(t *testing.T) {
	words, _ := buildSample(t, sampleOverrides)
	runLv := func(pin, export string) error {
		return run([]string{"levels", "--words", filepath.Join(words, idWords), "--openrussian-words", export, "--levels-pin", pin,
			"--overrides", "", "--version", "v", "--out", t.TempDir()}, &bytes.Buffer{})
	}
	b, err := os.ReadFile(sampleLevels)
	if err != nil {
		t.Fatal(err)
	}
	changed := filepath.Join(t.TempDir(), "words-levels.csv")
	if err := os.WriteFile(changed, append(b, "21,да,да,38,A1\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runLv(sampleLevelsPin, changed); err == nil || !strings.Contains(err.Error(), "the pin says") ||
		!strings.Contains(err.Error(), "download https://example.invalid/words-levels.csv") {
		t.Errorf("a changed export: %v, want the pin to refuse it and name the URL", err)
	}
	// A pin whose LICENSE does not match.
	pin, export := writeLevelsFixture(t, string(b), 20, "CC BY-SA 4.0")
	if err := os.WriteFile(filepath.Join(filepath.Dir(pin), levelsLicenceKey), []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runLv(pin, export); err == nil || !strings.Contains(err.Error(), "LICENSE") {
		t.Errorf("a changed LICENSE: %v", err)
	}
	// Another licence, or a row count that differs.
	pin, export = writeLevelsFixture(t, string(b), 20, "CC BY 4.0")
	if err := runLv(pin, export); err == nil || !strings.Contains(err.Error(), "CC BY-SA 4.0") {
		t.Errorf("another licence: %v", err)
	}
	pin, export = writeLevelsFixture(t, string(b), 21, "CC BY-SA 4.0")
	if err := runLv(pin, export); err == nil || !strings.Contains(err.Error(), "20 rows; the pin says 21") {
		t.Errorf("a row count: %v", err)
	}
	// The committed pin.
	var real levelsPin
	raw, err := os.ReadFile("levels-pin.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &real); err != nil {
		t.Fatal(err)
	}
	f := real.Files[levelsCSVKey]
	if real.Rows != 90586 || real.Licence != "CC BY-SA 4.0" || f.Bytes != 4921364 ||
		f.SHA256 != "5ac61b7673c5a8deef2767dd4671a87aeb8df52d3eb0a700ac4d852dee9412eb" ||
		f.URL != "https://github.com/Elaktrato/qinqin/releases/download/data-2026-12-21/words-levels.csv" {
		t.Errorf("levels-pin.json = %+v", real)
	}
	if err := fileMatches(filepath.Join("openrussian-levels", "LICENSE"), real.Files[levelsLicenceKey]); err != nil {
		t.Error(err)
	}
}

// The export is read with limits: its header, five fields, a numeric id and
// rank, a known level, and no field over maxLevelsField bytes.
func TestLevelsExportLimits(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"header", "id,bare,accented,level,rank\n", "the header"},
		{"fields", levelsHeader + "\n1,и,и,1\n", "wrong number of fields"},
		{"id", levelsHeader + "\nx,и,и,1,A1\n", `id "x"`},
		{"rank", levelsHeader + "\n1,и,и,-3,A1\n", `rank "-3"`},
		{"level", levelsHeader + "\n1,и,и,1,D1\n", `level "D1"`},
		{"word", levelsHeader + "\n1,,,1,A1\n", "a level without a word"},
		{"long", levelsHeader + "\n1," + strings.Repeat("а", 101) + ",и,1,A1\n", "over 200 bytes"},
		{"utf8", levelsHeader + "\n1,\xff,и,1,A1\n", "not UTF-8"},
	} {
		_, _, err := readLevelsExport(strings.NewReader(tc.body))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.want)
		}
	}
	rows, n, err := readLevelsExport(strings.NewReader(levelsHeader + "\n1,и,и,1,A1\n2,он,он,,\n3,дом,дом,86,\n"))
	if err != nil || n != 3 || len(rows) != 1 || rows[0].bare != "и" || rows[0].level != 0 || rows[0].rank != 1 {
		t.Errorf("rows %+v, %d, %v", rows, n, err)
	}
}

// levels-overrides.tsv: a stressed form as ru-words writes it, a level or -,
// and a reason; the committed file reads, and every line names a word.
func TestLevelOverridesFile(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ name, body, want string }{
		{"columns", "быть\tA1\n", "want the stressed form"},
		{"level", "быть\tA0\tr\n", `level "A0"`},
		{"apostrophe", "молоко'\tA1\tr\n", "U+0301"},
		{"twice", "быть\tA1\tr\nбыть\tA2\tr\n", "on line 1 too"},
	} {
		p := filepath.Join(dir, tc.name+".tsv")
		if err := os.WriteFile(p, []byte(tc.body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readLevelOverrides(p); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.want)
		}
	}
	// A line naming no word of ru-words stops the build.
	p := filepath.Join(dir, "unknown.tsv")
	if err := os.WriteFile(p, []byte("кни́га\tA1\tnot in the sample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	words, _ := buildSample(t, sampleOverrides)
	err := run([]string{"levels", "--words", filepath.Join(words, idWords), "--openrussian-words", sampleLevels, "--levels-pin", sampleLevelsPin,
		"--overrides", p, "--version", "v", "--out", t.TempDir()}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "кни́га is no stressed form of ru-words") {
		t.Errorf("an unknown word: %v", err)
	}
	ov, err := readLevelOverrides("levels-overrides.tsv")
	if err != nil || len(ov) == 0 {
		t.Errorf("levels-overrides.tsv: %d lines, %v", len(ov), err)
	}
}

// levelsPinJSON is a levels-pin.json for a CSV and a LICENSE.
func levelsPinJSON(t *testing.T, csvBody, licence []byte, rows int, licenceName string) []byte {
	t.Helper()
	sum := func(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
	p := levelsPin{Source: "s", LicenceStatement: "l", ExportDate: "2026-12-21", Licence: licenceName, Rows: rows,
		Files: map[string]levelsPinFile{
			levelsCSVKey:     {Bytes: int64(len(csvBody)), SHA256: sum(csvBody)},
			levelsLicenceKey: {Bytes: int64(len(licence)), SHA256: sum(licence)},
		}}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
