package deckpacks_test

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/deckpacks"
	"qinqin/internal/pack"

	"golang.org/x/text/unicode/norm"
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

// The committed pt-decks pack (P17, #750) imports: its eight theme decks, the
// Portugal and Brazil deck in pairs, every deck titled in English and German.
func TestBundledPortugueseDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/pt-decks")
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
	got, err := deckpacks.Get(ctx, sqlDB, "pt-decks")
	if err != nil || got.File == nil || got.License != "CC-BY-SA-4.0" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, d := range got.File.Decks {
		if d.Title["en"] == "" || d.Title["de"] == "" {
			t.Errorf("deck %s: titles %v", d.ID, d.Title)
		}
		for _, e := range d.Entries {
			if e.Key == "" || e.Form == "" {
				t.Errorf("deck %s: %+v has no key or form", d.ID, e)
			}
		}
		if d.ID == "pt-br" && len(d.Entries)%2 != 0 {
			t.Errorf("pt-br deck: %d words, want pairs", len(d.Entries))
		}
	}
}

// The committed ms-decks pack (#210) imports: its seven theme decks, each
// titled in English and Malay, every word's key its written form.
func TestBundledMalayDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/ms-decks")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	r, err := deckpacks.Import(ctx, sqlDB, p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Decks != 7 {
		t.Fatalf("%d decks, want 7", r.Decks)
	}
	got, err := deckpacks.Get(ctx, sqlDB, "ms-decks")
	if err != nil || got.File == nil || got.License != "CC-BY-SA-4.0" || got.Language != "ms" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, d := range got.File.Decks {
		if d.Title["en"] == "" || d.Title["ms"] == "" || d.Note["en"] == "" || d.Note["ms"] == "" {
			t.Errorf("deck %s: titles %v, notes %d", d.ID, d.Title, len(d.Note))
		}
		for _, e := range d.Entries {
			if e.Key == "" || e.Key != e.Form {
				t.Errorf("deck %s: %+v: key is not its form", d.ID, e)
			}
		}
	}
}

// The committed es-decks pack (#207) imports: its eight theme decks for the
// Spanish of Spain, the Spain and Latin America deck in pairs, every deck
// titled and explained in English and German.
func TestBundledSpanishDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/es-decks")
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
	got, err := deckpacks.Get(ctx, sqlDB, "es-decks")
	if err != nil || got.File == nil || got.License != "CC-BY-SA-4.0" || got.Language != "es" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, d := range got.File.Decks {
		if d.Title["en"] == "" || d.Title["de"] == "" || d.Note["en"] == "" || d.Note["de"] == "" {
			t.Errorf("deck %s: titles %v, notes %d", d.ID, d.Title, len(d.Note))
		}
		for _, e := range d.Entries {
			if e.Key == "" || e.Form == "" || e.Reading != "" {
				t.Errorf("deck %s: %+v: want a key and a form, no reading", d.ID, e)
			}
		}
		if d.ID == "es-latam" && len(d.Entries)%2 != 0 {
			t.Errorf("es-latam deck: %d words, want pairs", len(d.Entries))
		}
	}
}

// The committed it-decks pack imports: its eight theme decks for standard
// Italian, every deck titled and explained in English and German, every
// word named by its it-words key with its written form and no reading.
func TestBundledItalianDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/it-decks")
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
	got, err := deckpacks.Get(ctx, sqlDB, "it-decks")
	if err != nil || got.File == nil || got.License != "CC-BY-SA-4.0" || got.Language != "it" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, d := range got.File.Decks {
		if d.Title["en"] == "" || d.Title["de"] == "" || d.Note["en"] == "" || d.Note["de"] == "" {
			t.Errorf("deck %s: titles %v, notes %d", d.ID, d.Title, len(d.Note))
		}
		for _, e := range d.Entries {
			if !strings.Contains(e.Key, "|") || e.Form == "" || e.Reading != "" {
				t.Errorf("deck %s: %+v: want a word|part-of-speech key and a form, no reading", d.ID, e)
			}
		}
	}
}

// The committed fr-decks pack imports: its eight theme decks for the French
// of France, every deck titled and explained in English and German, every
// word named by its fr-words key with its written form and no reading.
func TestBundledFrenchDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/fr-decks")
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
	got, err := deckpacks.Get(ctx, sqlDB, "fr-decks")
	if err != nil || got.File == nil || got.License != "CC-BY-SA-4.0" || got.Language != "fr" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, d := range got.File.Decks {
		if d.Title["en"] == "" || d.Title["de"] == "" || d.Note["en"] == "" || d.Note["de"] == "" {
			t.Errorf("deck %s: titles %v, notes %d", d.ID, d.Title, len(d.Note))
		}
		for _, e := range d.Entries {
			if !strings.Contains(e.Key, "|") || e.Form == "" || e.Reading != "" {
				t.Errorf("deck %s: %+v: want a word|part-of-speech key and a form, no reading", d.ID, e)
			}
		}
	}
}

// The committed ko-decks pack (#209, K17) imports: its eight theme decks,
// each titled and explained in English and German, every word named by its
// ko-words key (krdict:<id>) with its written form.
func TestBundledKoreanDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/ko-decks")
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
	got, err := deckpacks.Get(ctx, sqlDB, "ko-decks")
	if err != nil || got.File == nil || got.License != "CC-BY-SA-4.0" || got.Language != "ko" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, d := range got.File.Decks {
		if d.Title["en"] == "" || d.Title["de"] == "" || d.Note["en"] == "" || d.Note["de"] == "" {
			t.Errorf("deck %s: titles %v, notes %d", d.ID, d.Title, len(d.Note))
		}
		for _, e := range d.Entries {
			if !strings.HasPrefix(e.Key, "krdict:") || e.Form == "" {
				t.Errorf("deck %s: %+v has no krdict key or form", d.ID, e)
			}
		}
	}
}

// The committed lt-decks pack (#206) imports: its seven theme decks, each
// titled and noted in English and German, every word keyed
// "<word>|<part of speech>" with that word as its form and, when it has one,
// a reading that is the form with accent marks.
func TestBundledLithuanianDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/lt-decks")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	r, err := deckpacks.Import(ctx, sqlDB, p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Decks != 7 {
		t.Fatalf("%d decks, want 7", r.Decks)
	}
	got, err := deckpacks.Get(ctx, sqlDB, "lt-decks")
	if err != nil || got.File == nil || got.License != "CC-BY-SA-4.0" || got.Language != "lt" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	unaccent := strings.NewReplacer("\u0300", "", "\u0301", "", "\u0303", "")
	for _, d := range got.File.Decks {
		if d.Title["en"] == "" || d.Title["de"] == "" || d.Note["en"] == "" || d.Note["de"] == "" {
			t.Errorf("deck %s: titles %v, notes %d", d.ID, d.Title, len(d.Note))
		}
		for _, e := range d.Entries {
			word, _, ok := strings.Cut(e.Key, "|")
			if !ok || word != e.Form {
				t.Errorf("deck %s: %+v: key is not <form>|<part of speech>", d.ID, e)
			}
			if e.Reading != "" && norm.NFC.String(unaccent.Replace(norm.NFD.String(e.Reading))) != e.Form {
				t.Errorf("deck %s: %+v: reading is not the form with accent marks", d.ID, e)
			}
		}
	}
}

// The committed en-decks pack imports: its ten theme decks of British English, each titled and explained in English,
// German and Croatian, every word named by its en-words key (<word>|<part of speech>) with that word as its form.
func TestBundledEnglishDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/en-decks")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	r, err := deckpacks.Import(ctx, sqlDB, p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Decks != 10 {
		t.Fatalf("%d decks, want 10", r.Decks)
	}
	got, err := deckpacks.Get(ctx, sqlDB, "en-decks")
	if err != nil || got.File == nil || got.License != "CC-BY-SA-4.0" || got.Language != "en" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, d := range got.File.Decks {
		for _, l := range []string{"en", "de", "hr"} {
			if d.Title[l] == "" || d.Note[l] == "" {
				t.Errorf("deck %s: no %s title or note", d.ID, l)
			}
		}
		for _, e := range d.Entries {
			if word, _, ok := strings.Cut(e.Key, "|"); !ok || word != e.Form || e.Reading != "" {
				t.Errorf("deck %s: %+v: want the key's word as the form, no reading", d.ID, e)
			}
		}
	}
}

// The committed ja-decks pack (#1041) imports: the Kansai-ben and Kyoto decks,
// every deck titled in English and German, every word a JMdict entry key.
func TestBundledJapaneseDecksImport(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/ja-decks")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	r, err := deckpacks.Import(ctx, sqlDB, p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Decks != 2 {
		t.Fatalf("%d decks, want 2", r.Decks)
	}
	got, err := deckpacks.Get(ctx, sqlDB, "ja-decks")
	if err != nil || got.File == nil || got.License != "CC-BY-SA-4.0" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, d := range got.File.Decks {
		if d.Title["en"] == "" || d.Title["de"] == "" || d.Note["en"] == "" || d.Note["de"] == "" {
			t.Errorf("deck %s: titles %v, notes %v", d.ID, d.Title, d.Note)
		}
		for _, e := range d.Entries {
			if !strings.HasPrefix(e.Key, "j:") || e.Form == "" {
				t.Errorf("deck %s: %+v has no JMdict key or form", d.ID, e)
			}
		}
	}
}
