package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"qinqin/internal/deckpacks"
	"qinqin/tools/internal/packkit"
)

// The committed pt-decks pack is what the decks command writes from the reviewed theme-decks.json (P17, #750): run
// `go run ./tools/portuguesepacks decks --out ../plugins/data/pt-decks/decks.json --words <build>/pt-words` after
// changing the source.
func TestCommittedDecksFollowTheSource(t *testing.T) {
	want, err := themeDecksFile(themeDecksJSON)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../../plugins/data/pt-decks/decks.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("plugins/data/pt-decks/decks.json differs from theme-decks.json: run the decks command")
	}
	f, err := deckpacks.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if f.Language != "pt" {
		t.Errorf("language %q, want pt", f.Language)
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
	// The eight decks of the plan (P17).
	for _, id := range []string{"survival", "numbers", "family", "food", "pt-br", "address", "ff-en", "ff-de"} {
		if sizes[id] == 0 {
			t.Errorf("no deck %s", id)
		}
	}
	if len(sizes) != 8 {
		t.Errorf("%d decks, want 8", len(sizes))
	}
}

// A deck word that is no word of pt-words stops the command, and so does a Brazilian word outside the second place of
// a pair of the Portugal and Brazil deck.
func TestDeckKeysMustBeWordsOfPortugal(t *testing.T) {
	words := map[string]string{"sim|interjection": "", "autocarro|noun": "PT", "ônibus|noun": "BR"}
	lookup := func(k string) (string, bool) {
		v, ok := words[k]
		return v, ok
	}
	src := []byte(`{"decks":[{"id":"a","title":{"en":"A","de":"A"},"words":["sim|interjection","não|adverb","ônibus|noun"]},` +
		`{"id":"pt-br","title":{"en":"B","de":"B"},"words":["autocarro|noun","ônibus|noun","ônibus|noun","autocarro|noun"]}]}`)
	err := checkDeckKeys(src, lookup)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"a: não|adverb", "a: ônibus|noun", "pt-br: ônibus|noun"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want %s named", err, want)
		}
	}
	ok := []byte(`{"decks":[{"id":"pt-br","title":{"en":"B"},"words":["autocarro|noun","ônibus|noun"]}]}`)
	if err := checkDeckKeys(ok, lookup); err != nil {
		t.Fatal(err)
	}
}

// The source's words are keys, the Portugal and Brazil deck is pairs, and the written form follows from the key.
func TestThemeDecksFile(t *testing.T) {
	if _, err := themeDecksFile([]byte(`{"decks":[{"id":"a","title":{"en":"A"},"words":["não"]}]}`)); err == nil {
		t.Fatal("a word without a part of speech was accepted")
	}
	if _, err := themeDecksFile([]byte(`{"decks":[{"id":"pt-br","title":{"en":"A"},"words":["autocarro|noun"]}]}`)); err == nil {
		t.Fatal("half a pair was accepted")
	}
	data, err := themeDecksFile([]byte(`{"decks":[{"id":"a","title":{"en":"A"},"words":["sumo|noun|2","casa de banho|noun"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`{"key":"sumo|noun|2","form":"sumo"}`, `{"key":"casa de banho|noun","form":"casa de banho"}`} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("decks.json = %s, want %s", data, want)
		}
	}
	if _, err := packkit.ParseThemeDecks(themeDecksJSON); err != nil {
		t.Fatal(err)
	}
}
