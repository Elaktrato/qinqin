package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/deckpacks"
)

// The committed ko-decks pack is what the decks command writes from
// theme-decks.json (K17): run
// `go run ./tools/koreanpacks decks --out ../plugins/data/ko-decks/decks.json --words <build>/ko-words`
// after changing the source.
func TestCommittedDecksFollowTheSource(t *testing.T) {
	want, err := themeDecksFile(themeDecksJSON)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../../plugins/data/ko-decks/decks.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("plugins/data/ko-decks/decks.json differs from theme-decks.json: run the decks command")
	}
	f, err := deckpacks.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if f.Language != "ko" {
		t.Errorf("language %q, want ko", f.Language)
	}
	sizes := map[string]int{}
	for _, d := range f.Decks {
		sizes[d.ID] = len(d.Entries)
		if d.Title["de"] == "" || d.Note["en"] == "" || d.Note["de"] == "" {
			t.Errorf("deck %s: a title or note without English or German", d.ID)
		}
		for _, e := range d.Entries {
			if !strings.HasPrefix(e.Key, keyPrefix) {
				t.Errorf("deck %s: %+v has no krdict key", d.ID, e)
			}
		}
	}
	// The eight decks of the plan (K17).
	for _, id := range []string{"survival", "numbers", "family", "food", "irregular", "particles", "loanwords", "false-friends"} {
		if sizes[id] == 0 {
			t.Errorf("no deck %s", id)
		}
	}
	if len(sizes) != 8 {
		t.Errorf("%d decks, want 8", len(sizes))
	}
}

// A deck word whose key is no ko-words word, or names another word (a
// homograph's key mistyped), stops the command; a word that is not
// "<form>|krdict:<id>" is refused.
func TestDeckKeysMustBeWords(t *testing.T) {
	words := map[string]string{"krdict:66371": "사과", "krdict:15830": "사과", "krdict:61117": "차"}
	lookup := func(k string) (string, bool) {
		w, ok := words[k]
		return w, ok
	}
	src := []byte(`{"decks":[{"id":"a","title":{"en":"A","de":"A"},"words":["사과|krdict:66371","배|krdict:31454","차|krdict:15830"]}]}`)
	err := checkDeckKeys(src, lookup)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"a: 배|krdict:31454", "a: 차|krdict:15830 is 사과"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want %s named", err, want)
		}
	}
	if err := checkDeckKeys([]byte(`{"decks":[{"id":"a","title":{"en":"A"},"words":["사과|krdict:66371","차|krdict:61117"]}]}`), lookup); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"사과", "사과|66371", "|krdict:66371", "사과|enwikt:사과|noun"} {
		if _, err := themeDecksFile([]byte(`{"decks":[{"id":"a","title":{"en":"A"},"words":["` + bad + `"]}]}`)); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	data, err := themeDecksFile([]byte(`{"decks":[{"id":"a","title":{"en":"A"},"words":["사과|krdict:66371"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `{"key":"krdict:66371","form":"사과"}`) {
		t.Fatalf("decks.json = %s", data)
	}
}

// With a ko-words build installed (plugins/data/ko-words, once the Korean
// packs are pinned remote packs), every deck word is checked against it.
func TestDeckWordsAgainstInstalledWords(t *testing.T) {
	dir := "../../../plugins/data/ko-words"
	if _, err := os.Stat(filepath.Join(dir, "dictionary.json")); err != nil {
		t.Skip("no ko-words pack installed")
	}
	var log bytes.Buffer
	if err := runDecks([]string{"--words", dir, "--out", filepath.Join(t.TempDir(), "decks.json")}, &log); err != nil {
		t.Fatal(err)
	}
}
