package main

import (
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/deckpacks"
)

// TestThemeDecksFile: each word takes its written form and accents from the
// dictionary (no reading when it has none), and a word the dictionary lacks,
// one with two spellings or one listed twice in a deck fails.
func TestThemeDecksFile(t *testing.T) {
	heads := map[string]map[string]bool{
		"vaikas|noun":     {"vaikas\tvaĩkas": true},
		"ir|particle":     {"ir\tir": true},
		"kaimas|noun":     {"kaimas\tkaĩmas": true, "kaimas\tkáimas": true},
		"labas|adjective": {"labas\tlãbas": true},
	}
	src := `{"decks":[{"id":"a","title":{"en":"A","de":"A"},"words":["vaikas|noun","ir|particle"]}]}`
	data, words, err := themeDecksFile([]byte(src), heads)
	if err != nil {
		t.Fatal(err)
	}
	if words != 2 || !strings.Contains(string(data), `{"key":"vaikas|noun","form":"vaikas","reading":"vaĩkas"}`) ||
		!strings.Contains(string(data), `{"key":"ir|particle","form":"ir"}`) {
		t.Fatalf("%d words:\n%s", words, data)
	}
	f, err := deckpacks.Parse(data)
	if err != nil || f.Language != "lt" || len(f.Decks) != 1 {
		t.Fatalf("Parse = %+v, %v", f, err)
	}
	for words, want := range map[string]string{
		`"šuo|noun"`:                          "šuo|noun is no word of the dictionary packs",
		`"kaimas|noun"`:                       "kaimas|noun has 2 spellings",
		`"labas|adjective","labas|adjective"`: "labas|adjective twice",
	} {
		src := `{"decks":[{"id":"a","title":{"en":"A"},"words":[` + words + `]}]}`
		if _, _, err := themeDecksFile([]byte(src), heads); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", words, err, want)
		}
	}
}

// TestDecksCheck: the command reads lt-words and lt-words-ai, and --check
// passes on the file it wrote and fails once it differs.
func TestDecksCheck(t *testing.T) {
	packs := levelsFixture(t)
	saved := themeDecksJSON
	t.Cleanup(func() { themeDecksJSON = saved })
	themeDecksJSON = []byte(`{"decks":[{"id":"a","title":{"en":"A"},"words":["vaikas|noun","eiti|verb","pamiršti|verb"]}]}`)
	out := filepath.Join(t.TempDir(), "decks.json")
	if err := run([]string{"decks", "--packs", packs, "--out", out}, io.Discard); err != nil {
		t.Fatal(err)
	}
	// pamiršti is a word of lt-words-ai, which has no accent marks.
	if b, err := os.ReadFile(out); err != nil || !strings.Contains(string(b), `{"key":"pamiršti|verb","form":"pamiršti"}`) {
		t.Fatalf("decks.json without the lt-words-ai word: %s, %v", b, err)
	}
	if err := run([]string{"decks", "--packs", packs, "--out", out, "--check"}, io.Discard); err != nil {
		t.Fatalf("--check on the written file: %v", err)
	}
	if err := os.WriteFile(out, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"decks", "--packs", packs, "--out", out, "--check"}, io.Discard); err == nil || !strings.Contains(err.Error(), "line 2: committed , packs give \"version\": 1,") {
		t.Fatalf("--check on a changed file: %v", err)
	}
	// Without lt-words-ai its word does not resolve.
	if err := os.RemoveAll(filepath.Join(packs, "lt-words-ai")); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"decks", "--packs", packs, "--out", out}, io.Discard); err == nil || !strings.Contains(err.Error(), "pamiršti|verb is no word") {
		t.Fatalf("without lt-words-ai: %v", err)
	}
	if err := run([]string{"decks"}, io.Discard); err == nil {
		t.Fatal("decks without --packs passed")
	}
}

// TestCommittedDecksFollowThemeDecks: the committed decks.json lists the
// decks and words of theme-decks.json in its order (the workflow's --check
// also compares the forms and accents with a dictionary build).
func TestCommittedDecksFollowThemeDecks(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "plugins", "data", "lt-decks", "decks.json"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := deckpacks.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	var td themeDecks
	if err := json.Unmarshal(themeDecksJSON, &td); err != nil {
		t.Fatal(err)
	}
	if len(f.Decks) != len(td.Decks) {
		t.Fatalf("%d decks, theme-decks.json %d", len(f.Decks), len(td.Decks))
	}
	for i, d := range f.Decks {
		var keys []string
		for _, e := range d.Entries {
			keys = append(keys, e.Key)
		}
		if d.ID != td.Decks[i].ID || !slices.Equal(keys, td.Decks[i].Words) || !maps.Equal(d.Title, deckpacks.Title(td.Decks[i].Title)) ||
			!maps.Equal(d.Note, deckpacks.Title(td.Decks[i].Note)) {
			t.Errorf("deck %d (%s) is not theme-decks.json's %s: rerun the decks command", i, d.ID, td.Decks[i].ID)
		}
	}
}
