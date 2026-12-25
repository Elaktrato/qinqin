package sayings_test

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
	"qinqin/internal/sayings"
)

// writeSayingPack writes a saying pack directory with the given sayings and loads it.
func writeSayingPack(t *testing.T, id, language string, list []sayings.Saying) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	m, _ := json.Marshal(map[string]string{
		"id": id, "name": "Test sayings " + id, "version": "1", "type": "sayings", "language": language,
		"license": "CC BY-SA 4.0", "attribution": "Test fixture", "format": "sayings-jsonl",
	})
	var data strings.Builder
	if err := sayings.Write(&data, list); err != nil {
		t.Fatal(err)
	}
	for n, body := range map[string]string{"manifest.json": string(m), sayings.File: data.String()} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(body), 0o644); err != nil {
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

// searchFixture is docs/contracts/sayings/search.json.
type searchFixture struct {
	Packs []struct {
		ID       string           `json:"id"`
		Language string           `json:"language"`
		Sayings  []sayings.Saying `json:"sayings"`
	} `json:"packs"`
	Lists []struct {
		Name     string         `json:"name"`
		Language string         `json:"language"`
		Kind     string         `json:"kind"`
		Q        string         `json:"q"`
		Offset   int            `json:"offset"`
		Limit    int            `json:"limit"`
		Texts    []string       `json:"texts"`
		Total    int            `json:"total"`
		Kinds    map[string]int `json:"kinds"`
	} `json:"lists"`
	Containing []struct {
		Name     string   `json:"name"`
		Language string   `json:"language"`
		Word     string   `json:"word"`
		Texts    []string `json:"texts"`
	} `json:"containing"`
}

func texts(items []sayings.Item) []string {
	out := []string{}
	for _, it := range items {
		out = append(out, it.Text)
	}
	return out
}

func TestSearchFixture(t *testing.T) {
	var fx searchFixture
	readJSON(t, "../../../docs/contracts/sayings/search.json", &fx)
	db := dbtest.Open(t)
	ctx := context.Background()
	for _, p := range fx.Packs {
		if _, err := sayings.Import(ctx, db, writeSayingPack(t, p.ID, p.Language, p.Sayings)); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range fx.Lists {
		page, err := sayings.Search(ctx, db, sayings.Query{Language: c.Language, Kind: c.Kind, Q: c.Q, Offset: c.Offset, Limit: c.Limit})
		if err != nil {
			t.Fatal(err)
		}
		if got := texts(page.Items); !reflect.DeepEqual(got, c.Texts) || page.Total != c.Total || !reflect.DeepEqual(page.Kinds, c.Kinds) {
			t.Errorf("%s: %v total %d kinds %v, want %v total %d kinds %v", c.Name, got, page.Total, page.Kinds, c.Texts, c.Total, c.Kinds)
		}
	}
	for _, c := range fx.Containing {
		items, err := sayings.Containing(ctx, db, c.Language, c.Word, 12)
		if err != nil {
			t.Fatal(err)
		}
		if got := texts(items); !reflect.DeepEqual(got, c.Texts) {
			t.Errorf("%s: %v, want %v", c.Name, got, c.Texts)
		}
	}
	// The fields come back as imported.
	page, err := sayings.Search(ctx, db, sayings.Query{Language: "de", Q: "baby"})
	if err != nil || len(page.Items) != 1 {
		t.Fatal(page, err)
	}
	if want := fx.Packs[1].Sayings[1]; !reflect.DeepEqual(page.Items[0].Saying, want) || page.Items[0].PackID != "de-sayings" || page.Items[0].Ord != 1 {
		t.Errorf("item = %+v, want %+v at de-sayings:1", page.Items[0], want)
	}
}

func TestImportReimportUninstall(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	list := []sayings.Saying{{Text: "meter la pata", Kind: "idiom", Meanings: []string{"to mess up"}}}
	p := writeSayingPack(t, "es-sayings", "es", list)
	if r, err := sayings.Import(ctx, db, p); err != nil || r.Sayings != 1 {
		t.Fatal(r, err)
	}
	if r, err := sayings.Import(ctx, db, p); err != nil || r.Sayings != 1 {
		t.Fatal(r, err)
	}
	if n := count(t, db, `SELECT count(*) FROM sayings WHERE pack_id = 'es-sayings'`); n != 1 {
		t.Errorf("rows after a re-import = %d", n)
	}
	packs, err := sayings.List(ctx, db)
	if err != nil || len(packs) != 1 || packs[0].Language != "es" {
		t.Fatal(packs, err)
	}
	if err := sayings.Uninstall(ctx, db, "es-sayings"); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, `SELECT count(*) FROM sayings`); n != 0 {
		t.Errorf("rows after uninstall = %d", n)
	}
	if err := sayings.Uninstall(ctx, db, "es-sayings"); !errors.Is(err, sayings.ErrNotFound) {
		t.Errorf("second uninstall = %v", err)
	}
	bad := writeSayingPack(t, "es-bad", "es", list)
	bad.Manifest.Format = "families-tsv"
	if _, err := sayings.Import(ctx, db, bad); !errors.Is(err, pack.ErrInvalidPack) {
		t.Errorf("wrong format = %v", err)
	}
}
