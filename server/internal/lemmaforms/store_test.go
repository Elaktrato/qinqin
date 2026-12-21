package lemmaforms_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/pack"
)

// writePack writes a lemma-forms pack of language with the files and loads it.
func writePack(t *testing.T, id, language string, files map[string][]byte) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	m, err := json.Marshal(pack.Manifest{ID: id, Name: "Forms", Version: "1", Type: lemmaforms.Type, Language: language,
		License: "CC BY-SA 4.0", Attribution: "test", Format: lemmaforms.Format})
	if err != nil {
		t.Fatal(err)
	}
	files["manifest.json"] = m
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func gz(t *testing.T, s string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write([]byte(s)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

const forms = "книги\tкнига\tnoun\tNOUN,sing,gent\tкни́ги\n" +
	"книги\tкнига\tnoun\tNOUN,plur,nomn\tкни́ги\n" +
	"книги\tкнига\tnoun\tNOUN,plur,nomn\tкни́ги\n" + // a repeated line is stored once
	"ещё\tещё\tother\tADVB\n" +
	"стали\tсталь\tnoun\tNOUN,sing,gent\n" +
	"стали\tстать\tverb\tVERB,past,plur\tста́ли\n"

// The import keeps the folded key, the written form where it differs, the
// stress and the order of the file; an unchanged re-import writes nothing; an
// uninstall removes the rows and the language from the live set.
func TestImportLookupUninstall(t *testing.T) {
	t.Cleanup(func() { lemmaforms.SetLive() })
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	p := writePack(t, "ru-forms", "ru", map[string][]byte{lemmaforms.FileGz: gz(t, forms)})
	res, err := lemmaforms.Import(ctx, sqlDB, p)
	if err != nil {
		t.Fatal(err)
	}
	if res.Forms != 6 || res.Lemmas != 4 {
		t.Errorf("Import = %+v, want 6 forms of 4 lemmas", res)
	}
	if !lemmaforms.Live("ru") || !lemmaforms.Live("RU") || lemmaforms.Live("de") {
		t.Errorf("Live after the import: ru %v, de %v", lemmaforms.Live("ru"), lemmaforms.Live("de"))
	}
	var rows int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM lemma_forms`).Scan(&rows); err != nil || rows != 5 {
		t.Errorf("lemma_forms rows = %d (%v), want 5", rows, err)
	}
	got, err := lemmaforms.ByKeys(ctx, sqlDB, "ru", []string{"книги", "еще", "стали", "дом"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("ByKeys = %+v, want three keys", got)
	}
	if k := got["книги"]; len(k) != 1 || k[0].Lemma != "книга" || k[0].POS != "noun" || len(k[0].Forms) != 2 ||
		k[0].Forms[0].Stressed != "кни́ги" || strings.Join(k[0].Forms[0].Tags, ",") != "NOUN,sing,gent" ||
		strings.Join(k[0].Forms[1].Tags, ",") != "NOUN,plur,nomn" {
		t.Errorf("книги = %+v", k)
	}
	if k := got["еще"]; len(k) != 1 || k[0].Forms[0].Form != "ещё" || k[0].Forms[0].Stressed != "" {
		t.Errorf("еще = %+v, want ещё as written", k)
	}
	if k := got["стали"]; len(k) != 2 || k[0].Lemma != "сталь" || k[1].Lemma != "стать" || k[1].POS != "verb" {
		t.Errorf("стали = %+v, want сталь, then стать (verb)", k)
	}
	if other, err := lemmaforms.ByKeys(ctx, sqlDB, "uk", []string{"книги"}); err != nil || len(other) != 0 {
		t.Errorf("another language = %+v, %v; want nothing", other, err)
	}

	var stamp string
	if err := sqlDB.QueryRow(`SELECT updated_at FROM lemma_form_packs`).Scan(&stamp); err != nil {
		t.Fatal(err)
	}
	if _, err := lemmaforms.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	var again string
	if err := sqlDB.QueryRow(`SELECT updated_at FROM lemma_form_packs`).Scan(&again); err != nil || again != stamp {
		t.Errorf("an unchanged re-import wrote the registry row: %q, %q (%v)", stamp, again, err)
	}

	if err := lemmaforms.Uninstall(ctx, sqlDB, "ru-forms"); err != nil {
		t.Fatal(err)
	}
	if lemmaforms.Live("ru") {
		t.Error("ru is live after the uninstall")
	}
	for _, table := range []string{"lemma_forms", "lemma_form_lemmas", "lemma_form_tags"} {
		if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&rows); err != nil || rows != 0 {
			t.Errorf("%s keeps %d rows (%v) after the uninstall", table, rows, err)
		}
	}
	if err := lemmaforms.Uninstall(ctx, sqlDB, "ru-forms"); !errors.Is(err, lemmaforms.ErrNotFound) || !errors.Is(err, pack.ErrNotFound) {
		t.Errorf("a second uninstall = %v, want ErrNotFound", err)
	}
}

// A malformed file refuses the whole pack and writes nothing, even after
// good lines.
func TestImportRefusesABadFile(t *testing.T) {
	t.Cleanup(func() { lemmaforms.SetLive() })
	sqlDB := dbtest.Open(t)
	p := writePack(t, "ru-forms", "ru", map[string][]byte{lemmaforms.File: []byte(forms + "плохо\n")})
	_, err := lemmaforms.Import(context.Background(), sqlDB, p)
	if !errors.Is(err, pack.ErrInvalidPack) || !strings.Contains(err.Error(), "line 7") {
		t.Fatalf("Import = %v, want an invalid pack naming line 7", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT (SELECT COUNT(*) FROM lemma_form_packs) + (SELECT COUNT(*) FROM lemma_forms)`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d rows (%v) after a refused import", n, err)
	}
	if lemmaforms.Live("ru") {
		t.Error("ru is live after a refused import")
	}
	if _, _, err := lemmaforms.CheckPack(writePack(t, "x", "ru", map[string][]byte{})); !errors.Is(err, pack.ErrInvalidPack) {
		t.Errorf("a pack without its file = %v, want an invalid pack", err)
	}
}

// Reload reads the languages of the live packs from the database, so a
// pack another process installed is seen.
func TestReload(t *testing.T) {
	t.Cleanup(func() { lemmaforms.SetLive() })
	sqlDB := dbtest.Open(t)
	if _, err := lemmaforms.Import(context.Background(), sqlDB, writePack(t, "de-forms", "de", map[string][]byte{lemmaforms.File: []byte("Häuser\tHaus\tnoun\tplur\n")})); err != nil {
		t.Fatal(err)
	}
	lemmaforms.SetLive()
	if lemmaforms.Live("de") {
		t.Fatal("SetLive() kept de")
	}
	if err := lemmaforms.Reload(context.Background(), sqlDB); err != nil {
		t.Fatal(err)
	}
	if !lemmaforms.Live("de") {
		t.Error("Reload did not find de")
	}
	got, err := lemmaforms.ByKeys(context.Background(), sqlDB, "de", []string{"häuser"})
	if err != nil || len(got["häuser"]) != 1 || got["häuser"][0].Forms[0].Form != "Häuser" {
		t.Errorf("häuser = %+v, %v", got, err)
	}
}
