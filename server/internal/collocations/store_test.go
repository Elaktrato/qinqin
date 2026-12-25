package collocations_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/collocations"
	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
)

func writePack(t *testing.T, id, language, data string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	m, _ := json.Marshal(map[string]string{"id": id, "name": id, "version": "1", "type": "collocations", "language": language,
		"license": "CC BY-SA 4.0", "attribution": "Test", "format": "collocations-tsv"})
	for n, b := range map[string]string{"manifest.json": string(m), collocations.File: data} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// A word is found by its spelling in any pack before its lower case in any; a re-import of the same rows writes
// nothing; an uninstall removes the rows.
func TestLookupImportAndUninstall(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	a := writePack(t, "ru-a", "ru", "ёлка\tновогодняя ёлка\tновогодняя\t\t\n")
	b := writePack(t, "ru-b", "ru-RU", "Ёлка\tЁлка горит\tгорит\t\t\nдом\tбольшой дом\tбольшой\t\tbig house\n")
	for _, p := range []pack.Pack{a, b} {
		if r, err := collocations.Import(ctx, db, p); err != nil || r.Rows == 0 {
			t.Fatalf("import %s: %+v %v", p.Manifest.ID, r, err)
		}
	}
	found, ok, err := collocations.Lookup(ctx, db, "ru", "Ёлка")
	if err != nil || !ok || found.Pack.PackID != "ru-b" || len(found.Rows) != 1 || found.Rows[0].Phrase != "Ёлка горит" {
		t.Fatalf("by spelling: %+v %v %v", found, ok, err)
	}
	found, ok, err = collocations.Lookup(ctx, db, "ru", "Елка")
	if err != nil || !ok || found.Pack.PackID != "ru-a" {
		t.Fatalf("by key (ё as е): %+v %v %v", found, ok, err)
	}
	if found, ok, _ = collocations.Lookup(ctx, db, "de", "дом"); ok {
		t.Fatalf("another language: %+v", found)
	}
	if r, err := collocations.Import(ctx, db, b); err != nil || r.Rows != 2 {
		t.Fatalf("re-import: %+v %v", r, err)
	}
	if err := collocations.Uninstall(ctx, db, "ru-b"); err != nil {
		t.Fatal(err)
	}
	if err := collocations.Uninstall(ctx, db, "ru-b"); err != collocations.ErrNotFound {
		t.Fatalf("second uninstall: %v", err)
	}
	if _, ok, _ = collocations.Lookup(ctx, db, "ru", "дом"); ok {
		t.Fatal("rows left after the uninstall")
	}
	rows, err := collocations.DrillPool(ctx, db, "ru-a", collocations.DrillPoolSize)
	if err != nil || len(rows) != 1 {
		t.Fatalf("pack rows: %v %v", rows, err)
	}
	list, err := collocations.List(ctx, db)
	if err != nil || len(list) != 1 || list[0].Language != "ru" {
		t.Fatalf("list: %+v %v", list, err)
	}
}
