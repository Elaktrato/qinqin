package origins_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/origins"
	"qinqin/internal/pack"
)

// goldenPack is the converter's golden pack (#202): a valid origins pack.
const goldenPack = "../../tools/wiktionary/testdata/golden/han-origins-wiktionary"

// writeOriginsPack writes an origins pack directory and loads it.
func writeOriginsPack(t *testing.T, id, language, body string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	m, _ := json.Marshal(map[string]string{
		"id": id, "name": "Origins " + id, "version": "1", "type": "origins", "language": language,
		"license": "CC BY-SA 4.0", "attribution": "Test fixture", "format": "origins-jsonl", "notice": "From a test.",
	})
	for name, data := range map[string]string{"manifest.json": string(m), origins.File: body} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func loadGolden(t *testing.T) pack.Pack {
	t.Helper()
	p, err := pack.LoadPack(goldenPack)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func count(t *testing.T, db *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTypeAndFormatAreThePackSystems(t *testing.T) {
	if origins.Type != pack.TypeOrigins || origins.Format != pack.FormatOriginsJSONL {
		t.Fatalf("origins %s/%s, pack %s/%s", origins.Type, origins.Format, pack.TypeOrigins, pack.FormatOriginsJSONL)
	}
}

func TestImportTheGoldenPack(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	r, err := origins.Import(ctx, db, loadGolden(t))
	if err != nil {
		t.Fatal(err)
	}
	if r.Records != 11 {
		t.Fatalf("records = %d, want 11", r.Records)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM origins WHERE pack_id = 'han-origins-wiktionary'`); n != 11 {
		t.Fatalf("rows = %d", n)
	}
	list, err := origins.List(ctx, db)
	if err != nil || len(list) != 1 || list[0].PackID != "han-origins-wiktionary" || list[0].Language != "zh" ||
		list[0].License != "CC BY-SA 4.0" || !strings.Contains(list[0].Notice, "Wiktionary") {
		t.Fatalf("list = %+v, %v", list, err)
	}

	found, err := origins.Lookup(ctx, db, "zh", []string{"媽", "门", "猫"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := found["猫"]; ok || len(found) != 2 {
		t.Fatalf("found = %+v", found)
	}
	m := found["媽"]
	if m.Kind != "phono-semantic-compound" || len(m.Components) != 2 || m.Components[1].Char != "馬" ||
		m.Components[1].Role != "phonetic" || m.Pack.PackID != "han-origins-wiktionary" || m.Pack.Language != "zh" {
		t.Fatalf("媽 = %+v", m)
	}
}

// A re-import of the unchanged pack writes nothing; a changed record is stored.
func TestReimport(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	body := `{"char":"日","kind":"pictogram","text":"Pictogram (象形) – the sun."}` + "\n"
	if _, err := origins.Import(ctx, db, writeOriginsPack(t, "o", "zh", body)); err != nil {
		t.Fatal(err)
	}
	before := count(t, db, `SELECT total_changes()`)
	if _, err := origins.Import(ctx, db, writeOriginsPack(t, "o", "zh", body)); err != nil {
		t.Fatal(err)
	}
	if after := count(t, db, `SELECT total_changes()`); after != before {
		t.Fatalf("unchanged re-import changed %d rows", after-before)
	}
	changed := `{"char":"日","kind":"pictogram","text":"Pictogram (象形) of the sun."}` + "\n"
	if _, err := origins.Import(ctx, db, writeOriginsPack(t, "o", "zh", changed)); err != nil {
		t.Fatal(err)
	}
	found, _ := origins.Lookup(ctx, db, "zh", []string{"日"})
	if found["日"].Text != "Pictogram (象形) of the sun." {
		t.Fatalf("after change: %+v", found["日"])
	}
}

func TestImportRefusesABadPack(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	_, err := origins.Import(ctx, db, writeOriginsPack(t, "bad", "zh", `{"char":"日","kind":"sun","text":"x"}`+"\n"))
	if !errors.Is(err, pack.ErrInvalidPack) {
		t.Fatalf("err = %v, want ErrInvalidPack", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM origin_packs`); n != 0 {
		t.Fatalf("registry rows = %d", n)
	}
	other := writeOriginsPack(t, "fmt", "zh", "")
	other.Manifest.Format = "json"
	if _, err := origins.Import(ctx, db, other); !errors.Is(err, pack.ErrInvalidPack) {
		t.Fatalf("wrong format err = %v", err)
	}
}

// The packs of the asked language come first, then the others, each by pack id.
func TestLookupPrefersTheLanguage(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	for _, p := range []struct{ id, lang, text string }{
		{"a-zh", "zh", "Chinese text."},
		{"b-ja", "ja", "Japanese text."},
		{"c-zh", "zh-TW", "Another Chinese text."},
	} {
		body := `{"char":"日","kind":"pictogram","text":"` + p.text + `"}` + "\n"
		if _, err := origins.Import(ctx, db, writeOriginsPack(t, p.id, p.lang, body)); err != nil {
			t.Fatal(err)
		}
	}
	for language, want := range map[string]string{"ja": "Japanese text.", "zh": "Chinese text.", "ko": "Chinese text."} {
		found, err := origins.Lookup(ctx, db, language, []string{"日"})
		if err != nil || found["日"].Text != want {
			t.Errorf("%s: %+v %v, want %q", language, found["日"], err, want)
		}
	}
	list, _ := origins.List(ctx, db)
	if len(list) != 3 || list[2].Language != "zh" {
		t.Fatalf("languages are stored as the primary subtag: %+v", list)
	}
}

func TestUninstall(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	if _, err := origins.Import(ctx, db, loadGolden(t)); err != nil {
		t.Fatal(err)
	}
	if err := origins.Uninstall(ctx, db, "han-origins-wiktionary"); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM origins`); n != 0 {
		t.Fatalf("rows left = %d", n)
	}
	found, err := origins.Lookup(ctx, db, "zh", []string{"媽"})
	if err != nil || len(found) != 0 {
		t.Fatalf("after uninstall: %+v %v", found, err)
	}
	if list, _ := origins.List(ctx, db); len(list) != 0 {
		t.Fatalf("list = %+v", list)
	}
	err = origins.Uninstall(ctx, db, "han-origins-wiktionary")
	if !errors.Is(err, origins.ErrNotFound) || !errors.Is(err, pack.ErrNotFound) {
		t.Fatalf("second uninstall = %v", err)
	}
}

// docs/contracts/origins/answer.json: the sections, and every decoded origin
// is a valid record.
func TestAnswerFixture(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/origins/answer.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Sections []struct{ Language, Section string } `json:"sections"`
		Answers  []struct {
			Name   string          `json:"name"`
			Origin *origins.Record `json:"origin"`
			Page   string          `json:"page"`
		} `json:"answers"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Sections) == 0 || len(fx.Answers) == 0 {
		t.Fatal("empty fixture")
	}
	for _, s := range fx.Sections {
		if got := origins.Section(s.Language); got != s.Section {
			t.Errorf("Section(%q) = %q, fixture %q", s.Language, got, s.Section)
		}
	}
	for _, a := range fx.Answers {
		if a.Origin == nil {
			continue
		}
		if err := a.Origin.Validate(); err != nil {
			t.Errorf("%s: %v", a.Name, err)
		}
		if got := origins.PageURL(a.Origin.Char, "Chinese"); got != a.Page {
			t.Errorf("%s: page %q, fixture %q", a.Name, got, a.Page)
		}
	}
}

func TestSection(t *testing.T) {
	for language, want := range map[string]string{"zh": "Chinese", "zh-TW": "Chinese", "ja": "Japanese", "ko": "Korean", "vi": "Vietnamese", "es": "Translingual", "": "Translingual"} {
		if got := origins.Section(language); got != want {
			t.Errorf("Section(%q) = %q, want %q", language, got, want)
		}
	}
}
