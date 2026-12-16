package packs_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// glyphFormsIndex is a small forms.tsv (docs/contracts/glyph-forms/): 马 and
// 馬 share the drawing of 馬.
const glyphFormsIndex = "char\tscript\tfile\tof\tauthor\tlicense\tpage\trevised\n" +
	"馬\toracle\tforms/99ac-oracle.svg\t馬\tAncient Chinese characters project contributors\tPublic domain\thttps://commons.wikimedia.org/wiki/File:%E9%A6%AC-oracle.svg\t2024-05-01T12:00:00Z\n" +
	"馬\tseal\tforms/99ac-seal.svg\t馬\tEx\tCC BY-SA 4.0\thttps://commons.wikimedia.org/wiki/File:%E9%A6%AC-seal.svg\t2020-01-02T03:04:05Z\n" +
	"马\toracle\tforms/99ac-oracle.svg\t馬\tAncient Chinese characters project contributors\tPublic domain\thttps://commons.wikimedia.org/wiki/File:%E9%A6%AC-oracle.svg\t2024-05-01T12:00:00Z\n"

const glyphDrawing = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" fill="currentColor"><path d="M0 0L5 5"/></svg>`

func glyphFormsPack(t *testing.T) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "forms"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"manifest.json": `{"id":"test-glyph-forms","name":"Test forms","version":"1.0","type":"glyph-forms","license":"Per file",
			"attribution":"Qinqin test fixtures","format":"glyph-forms-svg","notice":"A notice."}`,
		"forms.tsv":             glyphFormsIndex,
		"forms/99ac-oracle.svg": glyphDrawing,
		"forms/99ac-seal.svg":   glyphDrawing,
		"LICENSE":               "Per file (test stand-in)\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatalf("LoadPack: %v", err)
	}
	return p
}

func TestGlyphFormsPackImportsAndUninstalls(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	got, err := packs.Import(ctx, sqlDB, glyphFormsPack(t))
	if err != nil {
		t.Fatal(err)
	}
	if got != "3 historical forms, 2 drawings" {
		t.Fatalf("import = %q", got)
	}
	var rows, svgs int
	if err := sqlDB.QueryRow(`SELECT (SELECT COUNT(*) FROM glyph_forms), (SELECT COUNT(*) FROM glyph_form_svgs)`).Scan(&rows, &svgs); err != nil {
		t.Fatal(err)
	}
	if rows != 3 || svgs != 2 {
		t.Fatalf("rows %d, drawings %d", rows, svgs)
	}
	if err := packs.Uninstall(ctx, sqlDB, pack.TypeGlyphForms, "test-glyph-forms"); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.QueryRow(`SELECT (SELECT COUNT(*) FROM glyph_forms), (SELECT COUNT(*) FROM glyph_form_svgs)`).Scan(&rows, &svgs); err != nil {
		t.Fatal(err)
	}
	if rows != 0 || svgs != 0 {
		t.Fatalf("after uninstall: rows %d, drawings %d", rows, svgs)
	}
}
