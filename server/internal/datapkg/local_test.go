package datapkg_test

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/datapkg"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/yomitan"
)

// importFixtureYomitan installs the Yomitan fixture dictionary (a local
// pack) as an upload stages it: manifest.json beside dictionary.zip.
func importFixtureYomitan(t *testing.T, s seeded) pack.Manifest {
	t.Helper()
	src := filepath.Join("..", "yomitan", "testdata", "fixture")
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, yomitan.ZipName))
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		w, _ := zw.Create(filepath.ToSlash(rel))
		data, _ := os.ReadFile(p)
		w.Write(data)
		return nil
	})
	zw.Close()
	f.Close()
	raw, _ := os.ReadFile(filepath.Join(src, "index.json"))
	ix, err := yomitan.ParseIndex(raw)
	if err != nil {
		t.Fatal(err)
	}
	m, err := yomitan.ManifestFor(ix, "")
	if err != nil {
		t.Fatal(err)
	}
	mj, _ := json.Marshal(m)
	os.WriteFile(filepath.Join(dir, "manifest.json"), mj, 0o644)
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := packs.Import(context.Background(), s.db, pk); err != nil {
		t.Fatal(err)
	}
	return m
}

// A local dictionary (#299) is never in a data package: not its senses,
// not the headwords it made, not its row, and its frequency pack builds no
// package.
func TestLocalYomitanDictionaryIsInNoPackage(t *testing.T) {
	s := seedAll(t)
	m := importFixtureYomitan(t, s)
	specs, err := datapkg.Plan(context.Background(), s.db)
	if err != nil {
		t.Fatal(err)
	}
	for _, sp := range specs {
		if strings.Contains(sp.ID, m.ID) {
			t.Errorf("package %s is built from the local pack", sp.ID)
		}
		for _, src := range sp.Sources {
			if src.PackID == m.ID {
				t.Errorf("package %s credits the local pack", sp.ID)
			}
		}
	}
	b := build(t, s, "lexicon.ja", 1)
	p := openPackage(t, b.Path)
	if n := p.count(t, `SELECT COUNT(*) FROM dictionaries WHERE pack_id = ?`, m.ID); n != 0 {
		t.Errorf("%d dictionary rows of the local pack", n)
	}
	if n := p.count(t, `SELECT COUNT(*) FROM entries WHERE ext_key LIKE 'y:%'`); n != 0 {
		t.Errorf("%d headwords the local pack made", n)
	}
	// 猫 is a character only the local file's kanji bank has: no entry for it.
	if n := p.count(t, `SELECT COUNT(*) FROM entries e JOIN forms f ON f.entry_id = e.id WHERE e.kind = 'character' AND f.text = '猫'`); n != 0 {
		t.Errorf("%d character entries only the local pack made", n)
	}
	if n := p.count(t, `SELECT COUNT(*) FROM senses WHERE glosses LIKE '%nekomata%' OR glosses LIKE '%schoolhouse%' OR glosses LIKE '%cat%'`); n != 0 {
		t.Errorf("%d senses of the local pack", n)
	}
	if n := p.count(t, `SELECT COUNT(*) FROM entries WHERE ext_key = '水道'`) + p.count(t, `SELECT COUNT(*) FROM senses`); n == 0 {
		t.Error("the other dictionaries' senses are still there")
	}
}
