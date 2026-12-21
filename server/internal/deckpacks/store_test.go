package deckpacks_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/deckpacks"
	"qinqin/internal/pack"
)

const smallDecks = `{"version":1,"language":"ru","decks":[` +
	`{"id":"numbers","title":{"en":"Numbers","de":"Zahlen"},"note":{"en":"N","de":"N"},"entries":[{"key":"оди́н|other","form":"один","reading":"оди́н"},{"form":"два"}]},` +
	`{"id":"family","title":{"en":"Family"},"entries":[{"form":"мать"}]}]}`

func deckPack(t *testing.T, id, language, decks string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"manifest.json": `{"id":"` + id + `","name":"Russian decks","version":"1","type":"decks","language":"` + language + `",` +
			`"license":"CC BY 4.0","attribution":"qinqin contributors","format":"decks-json"}`,
		"decks.json": decks,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// A deck pack imports, lists with its decks, is found by id, uninstalls, and a second uninstall is not found.
func TestImportListGetUninstall(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	r, err := deckpacks.Import(ctx, sqlDB, deckPack(t, "ru-decks", "ru", smallDecks))
	if err != nil || r.Decks != 2 || r.Entries != 3 {
		t.Fatalf("Import = %+v, %v", r, err)
	}
	list, err := deckpacks.List(ctx, sqlDB, "ru")
	if err != nil || len(list) != 1 || list[0].ID != "ru-decks" || list[0].License != "CC BY 4.0" || list[0].File == nil ||
		len(list[0].File.Decks) != 2 || list[0].File.Decks[0].Title["de"] != "Zahlen" {
		t.Fatalf("List = %+v, %v", list, err)
	}
	if other, _ := deckpacks.List(ctx, sqlDB, "de"); len(other) != 0 {
		t.Fatalf("List(de) = %+v", other)
	}
	p, err := deckpacks.Get(ctx, sqlDB, "ru-decks")
	if err != nil || p.File.Decks[1].ID != "family" || p.Hash != deckpacks.Hash([]byte(smallDecks)) {
		t.Fatalf("Get = %+v, %v", p, err)
	}
	if err := deckpacks.Uninstall(ctx, sqlDB, "ru-decks"); err != nil {
		t.Fatal(err)
	}
	if err := deckpacks.Uninstall(ctx, sqlDB, "ru-decks"); !errors.Is(err, pack.ErrNotFound) || !errors.Is(err, deckpacks.ErrNotFound) {
		t.Fatalf("second uninstall: %v", err)
	}
	if _, err := deckpacks.Get(ctx, sqlDB, "ru-decks"); !errors.Is(err, deckpacks.ErrNotFound) {
		t.Fatalf("Get after uninstall: %v", err)
	}
}

// A pack whose decks.json is of another language than its manifest, or is not a deck file, is refused.
func TestImportRefusesABadPack(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	for name, p := range map[string]pack.Pack{
		"another language": deckPack(t, "x", "de", smallDecks),
		"not a deck file":  deckPack(t, "y", "ru", `{"version":1,"language":"ru","decks":[]}`),
	} {
		if _, err := deckpacks.Import(ctx, sqlDB, p); !errors.Is(err, pack.ErrInvalidPack) {
			t.Errorf("%s: %v, want ErrInvalidPack", name, err)
		}
	}
}
