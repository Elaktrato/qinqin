package families_test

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
	"qinqin/internal/families"
	"qinqin/internal/pack"
)

// writeFamilyPack writes a family pack directory with the given links and loads it.
func writeFamilyPack(t *testing.T, id, language string, links [][2]string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	m, _ := json.Marshal(map[string]string{
		"id": id, "name": "Test families " + id, "version": "1", "type": "families", "language": language,
		"license": "CC BY-SA 4.0", "attribution": "Test fixture", "format": "families-tsv",
	})
	var lines []string
	for _, l := range links {
		lines = append(lines, l[0]+"\t"+l[1])
	}
	for n, data := range map[string]string{"manifest.json": string(m), families.File: strings.Join(lines, "\n") + "\n"} {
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

// lookupFixture is docs/contracts/families/lookup.json.
type lookupFixture struct {
	Links         [][2]string `json:"links"`
	OtherLanguage struct {
		Language string      `json:"language"`
		Links    [][2]string `json:"links"`
	} `json:"otherLanguage"`
	Cases []struct {
		Name     string `json:"name"`
		Word     string `json:"word"`
		Language string `json:"language"`
		Families []struct {
			Root string            `json:"root"`
			Raw  []json.RawMessage `json:"members"`
		} `json:"families"`
	} `json:"cases"`
}

func TestLookupFollowsTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/families/lookup.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx lookupFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	db := dbtest.Open(t)
	ctx := context.Background()
	if _, err := families.Import(ctx, db, writeFamilyPack(t, "de-families", "de", fx.Links)); err != nil {
		t.Fatal(err)
	}
	if _, err := families.Import(ctx, db, writeFamilyPack(t, "ru-families", fx.OtherLanguage.Language, fx.OtherLanguage.Links)); err != nil {
		t.Fatal(err)
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			got, err := families.Lookup(ctx, db, c.Language, c.Word)
			if err != nil {
				t.Fatal(err)
			}
			type fam struct {
				Root    string
				Members []families.Member
			}
			want := []fam{}
			for _, f := range c.Families {
				w := fam{Root: f.Root, Members: []families.Member{}}
				for _, m := range f.Raw {
					var row []any
					if err := json.Unmarshal(m, &row); err != nil {
						t.Fatal(err)
					}
					w.Members = append(w.Members, families.Member{Word: row[0].(string), From: row[1].(string), Depth: int(row[2].(float64))})
				}
				want = append(want, w)
			}
			gotF := []fam{}
			for _, f := range got {
				gotF = append(gotF, fam{Root: f.Root, Members: f.Members})
			}
			if !reflect.DeepEqual(gotF, want) {
				t.Fatalf("families\n got %+v\nwant %+v", gotF, want)
			}
		})
	}
}

func TestImportIsIdempotentAndUninstallRemovesTheLinks(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	p := writeFamilyPack(t, "de-families", "de-DE", [][2]string{{"Fahrer", "fahren"}, {"Fahrt", "fahren"}})
	if r, err := families.Import(ctx, db, p); err != nil || r.Links != 2 {
		t.Fatalf("import: %+v, %v", r, err)
	}
	stamp := func() string {
		var s string
		if err := db.QueryRow(`SELECT updated_at FROM family_packs WHERE pack_id = 'de-families'`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := stamp()
	if _, err := families.Import(ctx, db, p); err != nil {
		t.Fatal(err)
	}
	if stamp() != before {
		t.Fatal("an unchanged re-import wrote the registry row")
	}
	list, err := families.List(ctx, db)
	if err != nil || len(list) != 1 || list[0].Language != "de" || list[0].License != "CC BY-SA 4.0" {
		t.Fatalf("list %+v, %v", list, err)
	}
	if err := families.Uninstall(ctx, db, "de-families"); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM family_links`); n != 0 {
		t.Fatalf("%d links left after the uninstall", n)
	}
	if err := families.Uninstall(ctx, db, "de-families"); !errors.Is(err, families.ErrNotFound) || !errors.Is(err, pack.ErrNotFound) {
		t.Fatalf("second uninstall: %v", err)
	}
	if got, err := families.Lookup(ctx, db, "de", "Fahrer"); err != nil || len(got) != 0 {
		t.Fatalf("lookup after uninstall: %+v, %v", got, err)
	}
}

func TestImportRefusesAMalformedPack(t *testing.T) {
	db := dbtest.Open(t)
	p := writeFamilyPack(t, "bad", "de", [][2]string{{"fahren", "fahren"}})
	if _, err := families.Import(context.Background(), db, p); !errors.Is(err, pack.ErrInvalidPack) {
		t.Fatalf("import: %v, want ErrInvalidPack", err)
	}
	if n := count(t, db, `SELECT COUNT(*) FROM family_packs`); n != 0 {
		t.Fatalf("%d registry rows after a refused import", n)
	}
}
