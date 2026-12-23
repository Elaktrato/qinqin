package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"qinqin/internal/deckpacks"
)

// The committed es-decks pack is what the decks command writes from theme-decks.json (#207): run
// `go run ./tools/spanishpacks decks --out ../plugins/data/es-decks/decks.json --words <build>/es-words` after changing
// the source.
func TestCommittedDecksFollowTheSource(t *testing.T) {
	want, err := themeDecksFile(themeDecksJSON)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../../plugins/data/es-decks/decks.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("plugins/data/es-decks/decks.json differs from theme-decks.json: run the decks command")
	}
	f, err := deckpacks.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if f.Language != "es" {
		t.Errorf("language %q, want es", f.Language)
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
	for _, id := range []string{"survival", "numbers", "family", "food", esLatamDeck, "address", "ff-en", "ff-de"} {
		if sizes[id] == 0 {
			t.Errorf("no deck %s", id)
		}
	}
	if len(sizes) != 8 {
		t.Errorf("%d decks, want 8", len(sizes))
	}
}

// A deck word that is no word of es-words stops the command, and so do a Latin American word outside the second place
// of a pair of the Spain and Latin America deck, an obsolete word and another spelling.
func TestDeckKeysMustBeWordsOfSpain(t *testing.T) {
	words := map[string]deckWord{
		"hola|interjection": {}, "coche|noun": {}, "carro|noun": {}, "vale|interjection": {variety: varietyES},
		"computadora|noun": {variety: varietyLatAm}, "vos|pronoun|3": {variety: varietyOld}, "quizás|adverb": {spelling: "quizá"},
	}
	lookup := func(k string) (deckWord, bool) {
		w, ok := words[k]
		return w, ok
	}
	src := []byte(`{"decks":[{"id":"a","title":{"en":"A","de":"A"},"words":["hola|interjection","adiós|interjection","computadora|noun","vos|pronoun|3","quizás|adverb"]},` +
		`{"id":"es-latam","title":{"en":"B","de":"B"},"words":["coche|noun","computadora|noun","computadora|noun","coche|noun"]}]}`)
	err := checkDeckKeys(src, lookup)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"a: adiós|interjection", "a: computadora|noun", "es-latam: computadora|noun", "a: vos|pronoun|3", "a: quizás|adverb (of quizá)"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want %s named", err, want)
		}
	}
	ok := []byte(`{"decks":[{"id":"es-latam","title":{"en":"B"},"words":["coche|noun","carro|noun","coche|noun","computadora|noun"]},` +
		`{"id":"survival","title":{"en":"S"},"words":["vale|interjection"]}]}`)
	if err := checkDeckKeys(ok, lookup); err != nil {
		t.Fatal(err)
	}
}

// The source's words are keys, the Spain and Latin America deck is pairs, a word comes once per deck, and the written
// form follows from the key.
func TestThemeDecksFile(t *testing.T) {
	for name, src := range map[string]string{
		"a word without a part of speech": `{"decks":[{"id":"a","title":{"en":"A"},"words":["hola"]}]}`,
		"half a pair":                     `{"decks":[{"id":"es-latam","title":{"en":"A"},"words":["coche|noun"]}]}`,
		"a word twice":                    `{"decks":[{"id":"a","title":{"en":"A"},"words":["hola|interjection","hola|interjection"]}]}`,
	} {
		if _, err := themeDecksFile([]byte(src)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	data, err := themeDecksFile([]byte(`{"decks":[{"id":"a","title":{"en":"A"},"words":["papa|noun|2","cajero automático|noun"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"language": "es"`, `{"key":"papa|noun|2","form":"papa"}`, `{"key":"cajero automático|noun","form":"cajero automático"}`} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("decks.json = %s, want %s", data, want)
		}
	}
}
