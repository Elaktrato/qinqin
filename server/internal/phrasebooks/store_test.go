package phrasebooks_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/phrasebooks"
)

const sample = `{"version":1,"language":"es","translations":["en"],"situations":[` +
	`{"id":"essentials","phrases":[{"text":"Hola.","reading":"","translation":{"en":"Hello."}},` +
	`{"text":"¿Qué desea?","reading":"","translation":{"en":"What would you like?"},"hear":true}]}]}`

func samplePack(t *testing.T, language, body string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	for name, b := range map[string]string{
		"manifest.json": `{"id":"es-phrasebook","name":"Spanish phrasebook","version":"1","type":"phrasebook","language":"` + language + `",` +
			`"license":"CC-BY-SA-4.0","attribution":"qinqin contributors","format":"phrasebook-json"}`,
		"phrasebook.json": body,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Import stores the phrasebook, List and Get read it, Uninstall hides it and a re-import revives it.
func TestImportListGetUninstall(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	r, err := phrasebooks.Import(ctx, sqlDB, samplePack(t, "es", sample))
	if err != nil {
		t.Fatal(err)
	}
	if r.Situations != 1 || r.Phrases != 2 {
		t.Fatalf("Import = %+v", r)
	}
	list, err := phrasebooks.List(ctx, sqlDB, "es")
	if err != nil || len(list) != 1 || list[0].ID != "es-phrasebook" || list[0].Hash != phrasebooks.Hash([]byte(sample)) {
		t.Fatalf("List = %+v, %v", list, err)
	}
	if l := list[0]; l.Phrases != 2 || l.File != nil || len(l.Translations) == 0 || l.Translations[0] != "en" {
		t.Errorf("List meta = %+v, want 2 phrases and the translations, no file", l)
	}
	if other, _ := phrasebooks.List(ctx, sqlDB, "ja"); len(other) != 0 {
		t.Errorf("List(ja) = %+v, want none", other)
	}
	got, err := phrasebooks.Get(ctx, sqlDB, "es-phrasebook")
	if err != nil || got.File == nil || !got.File.Situations[0].Phrases[1].Hear {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	if err := phrasebooks.Uninstall(ctx, sqlDB, "es-phrasebook"); err != nil {
		t.Fatal(err)
	}
	if _, err := phrasebooks.Get(ctx, sqlDB, "es-phrasebook"); !errors.Is(err, phrasebooks.ErrNotFound) {
		t.Errorf("Get after uninstall: %v, want ErrNotFound", err)
	}
	if err := phrasebooks.Uninstall(ctx, sqlDB, "es-phrasebook"); !errors.Is(err, phrasebooks.ErrNotFound) {
		t.Errorf("second Uninstall: %v, want ErrNotFound", err)
	}
	if _, err := phrasebooks.Import(ctx, sqlDB, samplePack(t, "es", sample)); err != nil {
		t.Fatal(err)
	}
	if _, err := phrasebooks.Get(ctx, sqlDB, "es-phrasebook"); err != nil {
		t.Errorf("Get after re-import: %v", err)
	}
}

// A phrasebook of another language than the manifest's, or a file the format refuses, is an invalid pack.
func TestCheckPackRefuses(t *testing.T) {
	if _, _, err := phrasebooks.CheckPack(samplePack(t, "pt", sample)); !errors.Is(err, pack.ErrInvalidPack) {
		t.Errorf("language mismatch: %v, want ErrInvalidPack", err)
	}
	if _, _, err := phrasebooks.CheckPack(samplePack(t, "es", `{"version":1}`)); !errors.Is(err, pack.ErrInvalidPack) {
		t.Errorf("bad file: %v, want ErrInvalidPack", err)
	}
}
