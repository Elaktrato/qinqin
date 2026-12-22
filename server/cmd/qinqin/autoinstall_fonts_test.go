package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dbx"
	"qinqin/internal/fonts"
)

// writeFontPack writes a one-slice font pack of face/script into root/id.
func writeFontPack(t *testing.T, root, id, face, script string) {
	t.Helper()
	dir := filepath.Join(root, id)
	slice := []byte("wOF2\x00\x01\x00\x00" + id)
	sum := sha256.Sum256(slice)
	sha := hex.EncodeToString(sum[:])
	for name, body := range map[string]string{
		"manifest.json": `{"id":"` + id + `","name":"` + id + `","version":"1","type":"font","license":"OFL-1.1","attribution":"Tester","format":"font-slices"}`,
		"faces.json": `{"version":1,"faces":[{"face":"` + face + `","script":"` + script + `","original":"Test","weight":"400","style":"normal",
			"slices":[{"file":"slices/` + sha + `.woff2","unicodeRange":"U+20-7E"}]}]}`,
		"LICENSE":                  "SIL OPEN FONT LICENSE Version 1.1\n",
		"slices/" + sha + ".woff2": string(slice),
	} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func installedFontPacks(t *testing.T, ctx context.Context, q dbx.Querier) []string {
	t.Helper()
	list, err := fonts.Packs(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range list {
		ids = append(ids, p.PackID)
	}
	return ids
}

// serve installs the bundled Latin reading font packs (#234) and Cyrillic font
// packs (#713) whose id has no row yet: once, one log line each; a CJK font
// pack in a root is left to the administrator; an uninstalled one stays
// uninstalled.
func TestAutoInstallReadingFonts(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := openTestDB(t)
	root, data := t.TempDir(), t.TempDir()
	writeFontPack(t, root, "test-legible", "legible", "Latn")
	writeFontPack(t, root, "test-dyslexic", "dyslexic", "Latn")
	writeFontPack(t, root, "test-kai", "kai", "Hans")
	writeFontPack(t, root, "test-sans-sc", "sans", "Hans")
	writeFontPack(t, root, "test-hand", "hand", "Cyrl")
	writeFontPack(t, root, "test-ipa", "ipa", "Latn")
	missing := filepath.Join(t.TempDir(), "absent")
	store := filepath.Join(data, "fonts")

	var rec logRecorder
	if err := autoInstallReadingFonts(ctx, sqlDB, store, []string{missing, root}, rec.logf); err != nil {
		t.Fatalf("auto-install: %v", err)
	}
	if got := strings.Join(installedFontPacks(t, ctx, sqlDB), ","); got != "test-dyslexic,test-hand,test-ipa,test-legible" {
		t.Fatalf("installed %q, want the two Latin packs, the Cyrillic one and the IPA one only", got)
	}
	if len(rec.lines) != 4 || !strings.Contains(strings.Join(rec.lines, "\n"), "test-legible") {
		t.Fatalf("log %q, want one line per pack", rec.lines)
	}

	// Installed: nothing to do.
	rec.lines = nil
	if err := autoInstallReadingFonts(ctx, sqlDB, store, []string{root}, rec.logf); err != nil || len(rec.lines) != 0 {
		t.Fatalf("second start: %v %q", err, rec.lines)
	}

	// A restored server backup holds the rows but not fonts/: the next start writes the files back.
	if err := os.RemoveAll(store); err != nil {
		t.Fatal(err)
	}
	if n, err := fonts.MissingFiles(ctx, sqlDB, "test-legible", store); err != nil || n == 0 {
		t.Fatalf("missing after removing the store: %d %v", n, err)
	}
	rec.lines = nil
	if err := autoInstallReadingFonts(ctx, sqlDB, store, []string{root}, rec.logf); err != nil {
		t.Fatalf("start after a restore: %v", err)
	}
	if len(rec.lines) != 4 || !strings.Contains(strings.Join(rec.lines, "\n"), "wrote back") {
		t.Fatalf("log %q, want one write-back line per pack", rec.lines)
	}
	for _, id := range []string{"test-legible", "test-dyslexic", "test-hand", "test-ipa"} {
		if n, err := fonts.MissingFiles(ctx, sqlDB, id, store); err != nil || n != 0 {
			t.Fatalf("%s still misses %d file(s): %v", id, n, err)
		}
	}
	rec.lines = nil
	if err := autoInstallReadingFonts(ctx, sqlDB, store, []string{root}, rec.logf); err != nil || len(rec.lines) != 0 {
		t.Fatalf("start after the write-back: %v %q", err, rec.lines)
	}

	// An administrator's uninstall stays, also with the files gone.
	if err := fonts.Uninstall(ctx, sqlDB, "test-legible", store); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(store); err != nil {
		t.Fatal(err)
	}
	if n, err := fonts.MissingFiles(ctx, sqlDB, "test-legible", store); err != nil || n != 0 {
		t.Fatalf("an uninstalled pack misses %d file(s): %v", n, err)
	}
	if err := autoInstallReadingFonts(ctx, sqlDB, store, []string{root}, rec.logf); err != nil || len(rec.lines) != 3 || strings.Contains(strings.Join(rec.lines, "\n"), "test-legible") {
		t.Fatalf("after uninstall: %v %q, want only the installed packs written back", err, rec.lines)
	}
	if got := strings.Join(installedFontPacks(t, ctx, sqlDB), ","); got != "test-dyslexic,test-hand,test-ipa" {
		t.Fatalf("installed %q after the uninstall", got)
	}
}

// The committed packs (plugins/data) are the Latin reading faces, the Cyrillic faces (#713) and the IPA face (#739), and
// install as such.
func TestAutoInstallReadingFontsCommitted(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := openTestDB(t)
	var rec logRecorder
	if err := autoInstallReadingFonts(ctx, sqlDB, filepath.Join(t.TempDir(), "fonts"), []string{committedPacks}, rec.logf); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(installedFontPacks(t, ctx, sqlDB), ","); got != "atkinson-hyperlegible,marck-script,opendyslexic,pt-sans,pt-serif,noto-sans-ipa" {
		t.Fatalf("installed %q", got)
	}
	faces, err := fonts.Faces(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, f := range faces {
		keys = append(keys, f.PackID+" "+f.Key())
	}
	want := "pt-sans sans/Cyrl 400 normal,pt-sans sans/Cyrl 700 normal,pt-sans sans/Cyrl 400 italic,pt-sans sans/Cyrl 700 italic," +
		"pt-serif serif/Cyrl 400 normal,pt-serif serif/Cyrl 400 italic," +
		"atkinson-hyperlegible legible/Latn 400 normal,atkinson-hyperlegible legible/Latn 700 normal," +
		"atkinson-hyperlegible legible/Latn 400 italic,atkinson-hyperlegible legible/Latn 700 italic," +
		"opendyslexic dyslexic/Latn 400 normal,opendyslexic dyslexic/Latn 800 normal," +
		"opendyslexic dyslexic/Latn 400 italic,opendyslexic dyslexic/Latn 800 italic," +
		"marck-script hand/Cyrl 400 normal," +
		"noto-sans-ipa ipa/Latn 100 900 normal"
	if got := strings.Join(keys, ","); got != want {
		t.Fatalf("faces\n%s\nwant\n%s", got, want)
	}
}
