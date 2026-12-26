package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"qinqin/internal/deckpacks"
)

// The committed it-decks and fr-decks packs are what the decks command writes from theme-decks-<code>.json: run
// `go run ./tools/romancepacks decks --language <code> --out ../plugins/data/<code>-decks/decks.json --words <build>/<code>-words`
// after changing the source.
func TestCommittedItalianDecksFollowTheSource(t *testing.T) {
	committedDecksFollowTheSource(t, "it", []string{"survival", "numbers-time", "family", "food-bar", "address", "getting-around", "false-friends-en", "false-friends-de"})
}

func TestCommittedFrenchDecksFollowTheSource(t *testing.T) {
	committedDecksFollowTheSource(t, "fr", []string{"survival", "numbers-time", "family", "food-cafe", "address", "getting-around", "false-friends-en", "false-friends-de"})
}

func committedDecksFollowTheSource(t *testing.T, code string, ids []string) {
	t.Helper()
	src, err := themeDecksSource(code)
	if err != nil {
		t.Fatal(err)
	}
	want, err := themeDecksFile(code, src)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../../plugins/data/" + code + "-decks/decks.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("plugins/data/%s-decks/decks.json differs from theme-decks-%s.json: run the decks command", code, code)
	}
	f, err := deckpacks.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if f.Language != code {
		t.Errorf("language %q, want %s", f.Language, code)
	}
	sizes := map[string]int{}
	for _, d := range f.Decks {
		sizes[d.ID] = len(d.Entries)
		if d.Title["en"] == "" || d.Title["de"] == "" {
			t.Errorf("deck %s: titles %v", d.ID, d.Title)
		}
		if d.Note != nil && (d.Note["en"] == "" || d.Note["de"] == "") {
			t.Errorf("deck %s has a note without English or German", d.ID)
		}
	}
	for _, id := range ids {
		if sizes[id] == 0 {
			t.Errorf("no deck %s", id)
		}
	}
	if len(sizes) != len(ids) {
		t.Errorf("%d decks, want %d", len(sizes), len(ids))
	}
}

// A deck word that is no word of the build stops the command, and so do a regional word, an obsolete word and another
// spelling.
func TestDeckKeysMustBeStandardHeadwords(t *testing.T) {
	words := map[string]deckWord{
		"ciao|interjection": {}, "babbo|noun": {variety: "regional"}, "pria|adverb": {variety: varietyOld},
		"menù|noun": {spelling: "menu"},
	}
	look := func(k string) (deckWord, bool) { w, ok := words[k]; return w, ok }
	ok := []byte(`{"decks":[{"id":"a","title":{"en":"A","de":"A"},"words":["ciao|interjection"]}]}`)
	if err := checkDeckKeys(ok, "regional", look); err != nil {
		t.Fatalf("clean decks: %v", err)
	}
	bad := []byte(`{"decks":[{"id":"a","title":{"en":"A","de":"A"},"words":["babbo|noun","pria|adverb","menù|noun","nulla|noun"]}]}`)
	err := checkDeckKeys(bad, "regional", look)
	if err == nil {
		t.Fatal("bad decks passed")
	}
	for _, want := range []string{"a regional word: a: babbo|noun", "obsolete word: a: pria|adverb", "a: menù|noun (of menu)", "no word of the build: a: nulla|noun"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}
