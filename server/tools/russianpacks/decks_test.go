package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"qinqin/internal/deckpacks"
	"qinqin/tools/internal/packkit"
)

// The committed ru-decks pack is what the decks command writes from the
// reviewed theme-decks.json (R17, #726): run
// `go run ./tools/russianpacks decks --out ../plugins/data/ru-decks/decks.json --words <dir>/ru-words`
// after changing the source.
func TestCommittedDecksFollowTheSource(t *testing.T) {
	want, err := themeDecksFile(themeDecksJSON)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../../plugins/data/ru-decks/decks.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("plugins/data/ru-decks/decks.json differs from theme-decks.json: run the decks command")
	}
	f, err := deckpacks.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	sizes := map[string]int{}
	for _, d := range f.Decks {
		sizes[d.ID] = len(d.Entries)
		if d.Title["de"] == "" {
			t.Errorf("deck %s has no German title", d.ID)
		}
		if d.Note != nil && d.Note["de"] == "" {
			t.Errorf("deck %s has a note without German", d.ID)
		}
	}
	// The eight decks of the plan (R17); the aspect deck is exactly 100 pairs.
	for _, id := range []string{"survival", "numbers", "family", "food", "motion", "aspect", "ff-de", "ff-en"} {
		if sizes[id] == 0 {
			t.Errorf("no deck %s", id)
		}
	}
	if sizes["aspect"] != 200 {
		t.Errorf("aspect deck: %d words, want 100 pairs", sizes["aspect"])
	}
}

// The aspect deck lists each pair imperfective first, as two verbs.
func TestAspectDeckIsPairs(t *testing.T) {
	td, err := packkit.ParseThemeDecks(themeDecksJSON)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range td.Decks {
		if d.ID != "aspect" {
			continue
		}
		for _, k := range d.Words {
			if !strings.HasSuffix(k, "|verb") {
				t.Errorf("aspect deck: %s is no verb", k)
			}
		}
		return
	}
	t.Fatal("no aspect deck")
}

// A deck word that is no word of ru-words stops the command.
func TestDeckKeysMustBeWords(t *testing.T) {
	src := []byte(`{"decks":[{"id":"a","title":{"en":"A","de":"A"},"words":["да|other","нет|other"]}]}`)
	if err := checkDeckKeys(src, func(k string) bool { return k == "да|other" }); err == nil || !strings.Contains(err.Error(), "нет|other") {
		t.Fatalf("err = %v, want нет|other named", err)
	}
	if _, err := themeDecksFile([]byte(`{"decks":[{"id":"a","title":{"en":"A"},"words":["нет"]}]}`)); err == nil {
		t.Fatal("a word without a part of speech was accepted")
	}
	data, err := themeDecksFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `{"key":"да|other","form":"да","reading":"да"}`) {
		t.Fatalf("decks.json = %s", data)
	}
}
