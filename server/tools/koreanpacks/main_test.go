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
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

var update = flag.Bool("update", false, "rewrite testdata/golden from the build")

const (
	samplePin = "testdata/pin.json"
	// sampleOverrides is the excerpt's own overrides file: none (the real overrides.tsv names entries it lacks).
	sampleOverrides = "testdata/overrides.tsv"
	sampleExport    = "testdata/krdict"
)

func buildSample(t *testing.T) (string, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	if err := run([]string{"build", "--krdict", sampleExport, "--version", "krdict@42c0d01", "--out", out, "--pin", samplePin, "--overrides", sampleOverrides}, &log, &log); err != nil {
		t.Fatalf("build: %v\n%s", err, log.String())
	}
	return out, log.String()
}

func readLines[T any](t *testing.T, path string) []T {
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

// TestGolden: the build of the excerpt is testdata/golden, file for file
// (the LICENSE files are the CC BY-SA 2.0 KR text, checked apart).
func TestGolden(t *testing.T) {
	out, _ := buildSample(t)
	compareGolden(t, out, "testdata/golden")
	for _, id := range []string{idWords, idMeaningEN, idMeaningES} {
		b, err := os.ReadFile(filepath.Join(out, id, "LICENSE"))
		if err != nil || !strings.Contains(string(b), "저작자표시-동일조건변경허락 2.0") || !strings.Contains(string(b), "Applies to:") {
			t.Errorf("%s/LICENSE: %v", id, err)
		}
	}
}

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
			t.Errorf("%s differs from the golden file (run with -update after a deliberate change)", rel)
		}
	}
}

// TestWords: what the rules made of the excerpt's entries.
func TestWords(t *testing.T) {
	out, report := buildSample(t)
	lines := readLines[dictLine](t, filepath.Join(out, idWords, "dictionary.json"))
	byKey := map[string]dictLine{}
	var bae []string
	for _, l := range lines {
		if _, dup := byKey[l.Key]; dup {
			t.Errorf("key %s twice", l.Key)
		}
		byKey[l.Key] = l
		if l.Written == "배" {
			bae = append(bae, l.Key)
		}
		if l.Kind != "word" || len(l.POS) != 1 {
			t.Errorf("%s: kind %q pos %v", l.Key, l.Kind, l.POS)
		}
	}
	if len(lines) != 31 {
		t.Errorf("%d entries, want the excerpt's 31", len(lines))
	}
	if len(bae) != 5 {
		t.Errorf("배 entries = %v, want five homonyms apart", bae)
	}
	get := func(k string) dictLine {
		l, ok := byKey[k]
		if !ok {
			t.Fatalf("no entry %s", k)
		}
		return l
	}
	if l := get("krdict:31454"); l.Attrs["homonym"] != "3" || l.Attrs["level"] != "beginner" || l.Attrs["category"] != "식생활 > 과일" {
		t.Errorf("배 pear attrs = %v", l.Attrs)
	}
	if l := get("krdict:66341"); l.POS[0] != "particle" || !strings.Contains(l.Attrs["usage"], "받침 없는") {
		t.Errorf("가 particle = %+v", l)
	}
	if l := get("krdict:80220"); l.Written != "-아서" || l.POS[0] != "ending" {
		t.Errorf("-아서 = %+v", l)
	}
	if l := get("krdict:66503"); l.POS[0] != "grammar" || l.Attrs["unit"] != "grammar" {
		t.Errorf("-거든요 = %+v", l)
	}
	// Idioms and proverbs listed under 가다's id are entries of their own.
	if l := get("krdict:27500/갈수록 태산"); l.POS[0] != "proverb" {
		t.Errorf("갈수록 태산 = %+v", l)
	}
	if l := get("krdict:27500"); l.Written != "가다" || l.POS[0] != "verb" || !strings.Contains(l.Attrs["forms"], `"w":"갑니다","p":"감니다"`) {
		t.Errorf("가다 = %+v", l)
	}
	for _, l := range lines {
		switch l.Written {
		case "값":
			if len(l.Readings) != 1 || l.Readings[0] != (dictReading{readingPron, "갑"}) {
				t.Errorf("값 readings = %v", l.Readings)
			}
		case "맛있다":
			if len(l.Readings) != 2 {
				t.Errorf("맛있다 readings = %v, want both standard pronunciations", l.Readings)
			}
		case "텔레비전":
			if l.Attrs["origin"] != "television" || l.Attrs["originKind"] != "loan" {
				t.Errorf("텔레비전 origin = %v", l.Attrs)
			}
		case "가감하다":
			if l.Attrs["origin"] != "加減하다" || l.Attrs["originKind"] != "hanja-mixed" {
				t.Errorf("가감하다 origin = %v", l.Attrs)
			}
		case "학교":
			if l.Attrs["origin"] != "學校" || l.Attrs["originKind"] != "hanja" {
				t.Errorf("학교 origin = %v", l.Attrs)
			}
		}
		for _, r := range l.Readings {
			if strings.ContainsAny(r.Value, "ː:") {
				t.Errorf("%s: reading %q keeps a length mark", l.Key, r.Value)
			}
		}
	}
	if !strings.Contains(report, "control characters removed: 1") {
		t.Errorf("report does not count the stray control character:\n%s", report)
	}
	for _, id := range []string{idWords, idMeaningEN, idMeaningES} {
		for _, f := range []string{"manifest.json", "LICENSE", "ATTRIBUTION.md"} {
			b, err := os.ReadFile(filepath.Join(out, id, f))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), "dicmedia") {
				t.Errorf("%s/%s links krdict's media", id, f)
			}
		}
	}
	for _, f := range []string{"ko-words/dictionary.json", "krdict-en/glosses.json", "krdict-es/glosses.json"} {
		b, err := os.ReadFile(filepath.Join(out, f))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(b, []byte("dicmedia")) || bytes.Contains(b, []byte(".wav")) || bytes.Contains(b, []byte(".jpg")) {
			t.Errorf("%s holds krdict media", f)
		}
	}
}

// TestMeanings: the English and Spanish lines, keyed to ko-words.
func TestMeanings(t *testing.T) {
	out, _ := buildSample(t)
	en := map[string]glossLine{}
	for _, l := range readLines[glossLine](t, filepath.Join(out, idMeaningEN, "glosses.json")) {
		en[l.Key] = l
	}
	if got := en["krdict:31454"].Senses; len(got) != 1 || !slices.Equal(got[0], []string{"pear"}) {
		t.Errorf("배 pear senses = %v (the stray control character stripped)", got)
	}
	if got := en["krdict:29729"].Senses; len(got) != 1 || !slices.Equal(got[0], []string{"boat", "ship", "vessel"}) {
		t.Errorf("배 ship senses = %v", got)
	}
	if got := en["krdict:27500"].Senses; len(got) == 0 || got[0][0] != "go" {
		t.Errorf("가다 senses = %v", got)
	}
	if l, ok := en["krdict:27500/갈수록 태산"]; !ok || len(l.Senses) != 1 {
		t.Errorf("갈수록 태산 = %+v", l)
	}
	es := readLines[glossLine](t, filepath.Join(out, idMeaningES, "glosses.json"))
	if len(es) == 0 {
		t.Fatal("no Spanish lines")
	}
	var m struct {
		GlossLanguage string `json:"glossLanguage"`
	}
	b, _ := os.ReadFile(filepath.Join(out, idMeaningES, "manifest.json"))
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != "es" {
		t.Errorf("krdict-es glossLanguage = %q, %v", m.GlossLanguage, err)
	}
}

// TestImport: the packs load and import as the server reads them; every
// meaning line finds its word, and 배's homonyms stay five entries.
func TestImport(t *testing.T) {
	importBuilt(t, buildSample)
}

func importBuilt(t *testing.T, buildFn func(*testing.T) (string, string)) {
	out, _ := buildFn(t)
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	for _, id := range []string{idWords, idMeaningEN, idMeaningES} {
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
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM entries WHERE language = 'ko' AND deleted_at IS NULL AND ext_key LIKE 'krdict:%'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no Korean entries imported")
	}
	store := lexicon.Store{DB: sqlDB}
	for word, want := range map[string]int{"배": 5, "사랑": 2, "가다": 1} {
		hits, err := store.Search(ctx, lexicon.SearchQuery{Text: word, Lang: "ko"})
		if err != nil {
			t.Fatal(err)
		}
		exact := 0
		for _, h := range hits {
			for _, f := range h.Entry.Forms {
				if f.Text == word {
					exact++
					if len(h.Entry.Senses) == 0 {
						t.Errorf("%s (%d): no senses", word, h.Entry.ID)
					}
					break
				}
			}
		}
		if exact < want {
			t.Errorf("search %s: %d entries written so, want %d", word, exact, want)
		}
	}
}

// TestPinCheck: a changed or an extra export file is refused.
func TestPinCheck(t *testing.T) {
	dir := t.TempDir()
	b, err := os.ReadFile(filepath.Join(sampleExport, "001.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "001.xml"), append(b, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	err = run([]string{"build", "--krdict", dir, "--version", "v", "--out", t.TempDir(), "--pin", samplePin, "--overrides", sampleOverrides}, &log, &log)
	if err == nil || !strings.Contains(err.Error(), "001.xml: sha256") {
		t.Errorf("changed file: err = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "001.xml"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "012.xml"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	err = run([]string{"build", "--krdict", dir, "--version", "v", "--out", t.TempDir(), "--pin", samplePin, "--overrides", sampleOverrides}, &log, &log)
	if err == nil || !strings.Contains(err.Error(), "012.xml is not in the pin") {
		t.Errorf("extra file: err = %v", err)
	}
}

func TestOverrides(t *testing.T) {
	ovs, err := readOverrides("krdict-en\tkrdict:31454\t1\tpear | Korean pear\nkrdict-en\tkrdict:29729\t1\t-\n")
	if err != nil {
		t.Fatal(err)
	}
	lines := []glossLine{
		{Word: "배", Key: "krdict:31454", Senses: [][]string{{"pear"}}},
		{Word: "배", Key: "krdict:29729", Senses: [][]string{{"boat"}}},
	}
	got, applied := applyOverrides(idMeaningEN, lines, ovs)
	if applied != 2 || len(got) != 1 || !slices.Equal(got[0].Senses[0], []string{"pear", "Korean pear"}) {
		t.Errorf("applied %d, lines %+v", applied, got)
	}
	if stale := unusedOverrides(ovs); len(stale) != 0 {
		t.Errorf("stale = %v", stale)
	}
	for _, bad := range []string{
		"krdict-de\tkrdict:1\t1\tx\n",
		"krdict-en\t1\t1\tx\n",
		"krdict-en\tkrdict:1\t0\tx\n",
		"krdict-en\tkrdict:1\t1\n",
		"krdict-en\tkrdict:1\t1\tx\nkrdict-en\tkrdict:1\t1\ty\n",
	} {
		if _, err := readOverrides(bad); err == nil {
			t.Errorf("readOverrides(%q) accepted", bad)
		}
	}
	if _, err := readOverrides(overridesTSV); err != nil {
		t.Errorf("overrides.tsv: %v", err)
	}
}

func TestSplitGlosses(t *testing.T) {
	var st meaningStats
	for in, want := range map[string][]string{
		"boat, ship; vessel":           {"boat", "ship", "vessel"},
		"go (to a place), travel":      {"go (to a place)", "travel"},
		"pear,  pear, ":                {"pear"},
		"[go, come] together; join in": {"[go, come] together", "join in"},
		`say "pil, pil"; chirp`:        {`say "pil, pil"`, "chirp"},
		`12" screen, monitor; display`: {`12" screen`, "monitor", "display"},
	} {
		if got := splitGlosses(in, &st); !slices.Equal(got, want) {
			t.Errorf("splitGlosses(%q) = %q, want %q", in, got, want)
		}
	}
	if got := firstClause("a thing that grows. More text."); got != "a thing that grows" {
		t.Errorf("firstClause = %q", got)
	}
}

func TestCleanPronAndOrigin(t *testing.T) {
	for in, want := range map[string]string{"가ː": "가", "화:학쩍": "화학쩍", " 실쌍 ": "실쌍"} {
		if got := cleanPron(in); got != want {
			t.Errorf("cleanPron(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"學校": "hanja", "加減하다": "hanja-mixed", "가나다順": "hanja-mixed", "television": "loan", "gossip거리": "loan"} {
		if got := originKind(in); got != want {
			t.Errorf("originKind(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestRealExport is opt-in: QINQIN_KRDICT names a clone's krdict folder
// (pin.json's commit); the full build must import with every meaning line
// finding its word.
func TestRealExport(t *testing.T) {
	dir := os.Getenv("QINQIN_KRDICT")
	if dir == "" {
		t.Skip("set QINQIN_KRDICT to the krdict folder of a clone at pin.json's commit")
	}
	importBuilt(t, func(t *testing.T) (string, string) {
		out := filepath.Join(t.TempDir(), "packs")
		var log bytes.Buffer
		if err := run([]string{"build", "--krdict", dir, "--version", "real", "--out", out, "--pin", "pin.json"}, &log, &log); err != nil {
			t.Fatalf("build: %v\n%s", err, log.String())
		}
		return out, log.String()
	})
}
