package pitch_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/pitch"
)

// writePitchPack writes a pitch pack directory with the given rows and loads it.
func writePitchPack(t *testing.T, id, name, language, license string, rows []string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	m, _ := json.Marshal(map[string]string{
		"id": id, "name": name, "version": "1", "type": "pitch", "language": language,
		"license": license, "attribution": "Test fixture", "format": "pitch-tsv",
	})
	body := strings.Join(rows, "\n") + "\n"
	for n, data := range map[string]string{"manifest.json": string(m), pitch.File: body} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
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
	if pitch.Type != pack.TypePitch || pitch.Format != pack.FormatPitchTSV {
		t.Fatalf("pitch %s/%s, pack %s/%s", pitch.Type, pitch.Format, pack.TypePitch, pack.FormatPitchTSV)
	}
}

// answerFixture is docs/contracts/pitch/answer.json.
type answerFixture struct {
	Lookups []struct {
		Name  string `json:"name"`
		Packs []struct {
			PackID, Name, Language, License string
			Rows                            []string
		} `json:"packs"`
		Entry struct {
			Language string   `json:"language"`
			Forms    []string `json:"forms"`
			Readings []struct {
				Value string   `json:"value"`
				Flags []string `json:"flags"`
			} `json:"readings"`
			UK bool `json:"uk"`
		} `json:"entry"`
		Pitch []struct {
			Reading string             `json:"reading"`
			Morae   []string           `json:"morae"`
			Accents []pitch.AccentInfo `json:"accents"`
			Source  struct{ PackID, Name, License string }
		} `json:"pitch"`
	} `json:"lookups"`
}

func TestLookupFollowsTheContract(t *testing.T) {
	var f answerFixture
	load(t, "answer.json", &f)
	if len(f.Lookups) == 0 {
		t.Fatal("no cases")
	}
	ctx := context.Background()
	for _, c := range f.Lookups {
		db := dbtest.Open(t)
		for _, p := range c.Packs {
			if _, err := pitch.Import(ctx, db, writePitchPack(t, p.PackID, p.Name, p.Language, p.License, p.Rows)); err != nil {
				t.Fatalf("%s: %v", c.Name, err)
			}
		}
		w := pitch.Word{Language: c.Entry.Language, Forms: c.Entry.Forms, UK: c.Entry.UK}
		for _, r := range c.Entry.Readings {
			if !contains(r.Flags, "sk") {
				w.Readings = append(w.Readings, r.Value)
			}
		}
		got, err := pitch.Lookup(ctx, db, w)
		if err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		if len(got) != len(c.Pitch) {
			t.Errorf("%s: %d readings %+v, want %d", c.Name, len(got), got, len(c.Pitch))
			continue
		}
		for i, want := range c.Pitch {
			g := got[i]
			if g.Reading != want.Reading || !reflect.DeepEqual(g.Morae, want.Morae) || !reflect.DeepEqual(g.Accents, want.Accents) ||
				g.Pack.PackID != want.Source.PackID || g.Pack.Name != want.Source.Name || g.Pack.License != want.Source.License {
				t.Errorf("%s: reading %d = %+v, want %+v", c.Name, i, g, want)
			}
		}
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestImportReimportAndUninstall(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	p := writePitchPack(t, "t-pitch", "Test", "ja", "CC0-1.0", []string{"橋\tはし\t2", "言論機関\tげんろんきかん\t8,7", "ボージョレ・ヌーボー\t\t5"})
	r, err := pitch.Import(ctx, db, p)
	if err != nil || r.Rows != 1 || r.Skipped != 2 {
		t.Fatalf("import = %+v, %v", r, err)
	}
	stamp := func() string {
		var s string
		if err := db.QueryRow(`SELECT updated_at FROM pitch_packs WHERE pack_id = 't-pitch'`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := stamp()
	if _, err := pitch.Import(ctx, db, p); err != nil {
		t.Fatal(err)
	}
	if stamp() != before {
		t.Fatal("an unchanged re-import wrote the registry row")
	}
	if err := pitch.Uninstall(ctx, db, "t-pitch"); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM pitch_accents`); n != 0 {
		t.Fatalf("rows after uninstall = %d", n)
	}
	if err := pitch.Uninstall(ctx, db, "t-pitch"); !errors.Is(err, pitch.ErrNotFound) || !errors.Is(err, pack.ErrNotFound) {
		t.Fatalf("second uninstall = %v", err)
	}
	list, err := pitch.List(ctx, db)
	if err != nil || len(list) != 0 {
		t.Fatalf("list = %+v, %v", list, err)
	}
}

func TestImportReadsTheGzipFileAndRefusesABadPack(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	bad := writePitchPack(t, "bad", "Bad", "ja", "CC0-1.0", []string{"橋\tはし"})
	if _, err := pitch.Import(ctx, db, bad); !errors.Is(err, pack.ErrInvalidPack) || !strings.Contains(err.Error(), "line 1") {
		t.Fatalf("bad pack = %v", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM pitch_packs`); n != 0 {
		t.Fatalf("a refused pack left %d registry rows", n)
	}
	// The bundled pack is gzipped; its file must import.
	p, err := pack.LoadPack("../../../plugins/data/unidic-pitch")
	if err != nil {
		t.Skip("bundled pack not built yet:", err)
	}
	r, err := pitch.Import(ctx, db, p)
	if err != nil || r.Rows < 100000 {
		t.Fatalf("bundled pack = %+v, %v", r, err)
	}
	got, err := pitch.Lookup(ctx, db, pitch.Word{Language: "ja", Forms: []string{"箸"}, Readings: []string{"はし"}})
	if err != nil || len(got) != 1 || got[0].Accents[0].Downstep != 1 {
		t.Fatalf("箸 = %+v, %v", got, err)
	}
}

// TestUniDicFirstWiktionaryFillsTheGaps: the bundled unidic-pitch and the
// generated wiktionary-pitch (#451) combine by the entry rule (contract 128,
// #182 Ruling 9): per reading the first pack by id with a match wins, whole,
// so UniDic's accents are served where it has the reading (also when
// Wiktionary disagrees) and Wiktionary fills the readings UniDic lacks,
// whatever order they were installed in. Each reading names its own pack.
func TestUniDicFirstWiktionaryFillsTheGaps(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	wikt := writePitchPack(t, "wiktionary-pitch", "Wiktionary pitch accents", "ja", "CC BY-SA 4.0",
		[]string{"今日\tきょう\t0", "今日\tこんにち\t0", "珈琲\tこーひー\t3"})
	unidic := writePitchPack(t, "unidic-pitch", "UniDic accent types", "ja", "BSD-3-Clause",
		[]string{"今日\tきょう\t1"})
	for _, p := range []pack.Pack{wikt, unidic} { // Wiktionary installed first on purpose
		if _, err := pitch.Import(ctx, db, p); err != nil {
			t.Fatal(err)
		}
	}
	type got struct {
		Reading string
		Downs   []int
		Pack    string
	}
	lookup := func(w pitch.Word) []got {
		t.Helper()
		rs, err := pitch.Lookup(ctx, db, w)
		if err != nil {
			t.Fatal(err)
		}
		out := []got{}
		for _, r := range rs {
			g := got{Reading: r.Reading, Pack: r.Pack.PackID}
			for _, a := range r.Accents {
				g.Downs = append(g.Downs, a.Downstep)
			}
			out = append(out, g)
		}
		return out
	}
	kyou := pitch.Word{Language: "ja", Forms: []string{"今日"}, Readings: []string{"きょう", "こんにち"}}
	want := []got{{"きょう", []int{1}, "unidic-pitch"}, {"こんにち", []int{0}, "wiktionary-pitch"}}
	if g := lookup(kyou); !reflect.DeepEqual(g, want) {
		t.Fatalf("今日 = %+v, want %+v", g, want)
	}
	// A word only Wiktionary has.
	if g := lookup(pitch.Word{Language: "ja", Forms: []string{"珈琲"}, Readings: []string{"コーヒー"}}); !reflect.DeepEqual(g, []got{{"コーヒー", []int{3}, "wiktionary-pitch"}}) {
		t.Fatalf("珈琲 = %+v", g)
	}
	// Without UniDic, Wiktionary's own accent shows.
	if err := pitch.Uninstall(ctx, db, "unidic-pitch"); err != nil {
		t.Fatal(err)
	}
	want = []got{{"きょう", []int{0}, "wiktionary-pitch"}, {"こんにち", []int{0}, "wiktionary-pitch"}}
	if g := lookup(kyou); !reflect.DeepEqual(g, want) {
		t.Fatalf("今日 without UniDic = %+v, want %+v", g, want)
	}
}
