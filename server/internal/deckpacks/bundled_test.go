package deckpacks_test

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/deckpacks"
	"qinqin/internal/pack"
)

// The committed ru-decks pack (R17, #726) imports: its eight theme decks, the
// aspect deck exactly 100 pairs, every deck titled in English and German.
func TestBundledRussianDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/ru-decks")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	r, err := deckpacks.Import(ctx, sqlDB, p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Decks != 8 {
		t.Fatalf("%d decks, want 8", r.Decks)
	}
	got, err := deckpacks.Get(ctx, sqlDB, "ru-decks")
	if err != nil || got.File == nil {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, d := range got.File.Decks {
		if d.Title["en"] == "" || d.Title["de"] == "" {
			t.Errorf("deck %s: titles %v", d.ID, d.Title)
		}
		for _, e := range d.Entries {
			if e.Key == "" || e.Reading == "" {
				t.Errorf("deck %s: %+v has no key or stressed form", d.ID, e)
			}
		}
		if d.ID == "aspect" && len(d.Entries) != 200 {
			t.Errorf("aspect deck: %d verbs, want 100 pairs", len(d.Entries))
		}
	}
}
