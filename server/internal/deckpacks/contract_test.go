package deckpacks_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/deckpacks"
	"qinqin/internal/dict"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

const contracts = "../../../docs/contracts/deck-packs/"

// pack.json: the decks.json files a deck pack may hold and those Parse refuses.
func TestPackContract(t *testing.T) {
	b, err := os.ReadFile(contracts + "pack.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []struct {
			Name  string
			Valid bool
			File  string
		}
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Cases {
		_, err := deckpacks.Parse([]byte(c.File))
		if c.Valid && err != nil {
			t.Errorf("%s: refused: %v", c.Name, err)
		}
		if !c.Valid && err == nil {
			t.Errorf("%s: accepted", c.Name)
		}
	}
}

// The limits of the README: 64 decks, 1000 words a deck, 200 bytes a title, form, reading or key, 600 a note.
func TestParseLimits(t *testing.T) {
	deck := func(id string, words int, title, note, form string) map[string]any {
		es := make([]map[string]string, words)
		for i := range es {
			es[i] = map[string]string{"form": form}
		}
		d := map[string]any{"id": id, "title": map[string]string{"en": title}, "entries": es}
		if note != "" {
			d["note"] = map[string]string{"en": note}
		}
		return d
	}
	file := func(decks ...map[string]any) []byte {
		b, _ := json.Marshal(map[string]any{"version": 1, "language": "ru", "decks": decks})
		return b
	}
	many := func(n int) []map[string]any {
		out := make([]map[string]any, n)
		for i := range out {
			out[i] = deck("d"+strings.Repeat("x", i%30)+string(rune('a'+i%26))+string(rune('a'+i/26)), 1, "T", "", "да")
		}
		return out
	}
	for _, c := range []struct {
		name string
		raw  []byte
		ok   bool
	}{
		{"64 decks", file(many(64)...), true},
		{"65 decks", file(many(65)...), false},
		{"1000 words", file(deck("a", 1000, "T", "", "да")), true},
		{"1001 words", file(deck("a", 1001, "T", "", "да")), false},
		{"a title of 200 bytes", file(deck("a", 1, strings.Repeat("t", 200), "", "да")), true},
		{"a title of 201 bytes", file(deck("a", 1, strings.Repeat("t", 201), "", "да")), false},
		{"a note of 600 bytes", file(deck("a", 1, "T", strings.Repeat("n", 600), "да")), true},
		{"a note of 601 bytes", file(deck("a", 1, "T", strings.Repeat("n", 601), "да")), false},
		{"a form of 200 bytes", file(deck("a", 1, "T", "", strings.Repeat("f", 200))), true},
		{"a form of 201 bytes", file(deck("a", 1, "T", "", strings.Repeat("f", 201))), false},
		{"an id of 41 characters", file(deck(strings.Repeat("a", 41), 1, "T", "", "да")), false},
		{"larger than 1 MiB", append(file(deck("a", 1, "T", "", "да")), make([]byte, deckpacks.MaxFileBytes)...), false},
		{"not UTF-8", []byte("{\"version\":1,\"language\":\"ru\",\"decks\":[{\"id\":\"a\",\"title\":{\"en\":\"\xff\"},\"entries\":[{\"form\":\"x\"}]}]}"), false},
	} {
		if _, err := deckpacks.Parse(c.raw); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok %v", c.name, err, c.ok)
		}
	}
}

// resolution.json: a deck's words resolve by key, then form and reading; unresolved and repeated words go.
func TestResolutionContract(t *testing.T) {
	b, err := os.ReadFile(contracts + "resolution.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Words []struct{ Written, Key, Reading string }
		Cases []struct {
			Name    string
			Entries []deckpacks.Entry
			Want    []string
		}
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	var lines []string
	for _, w := range f.Words {
		pos := w.Key[strings.Index(w.Key, "|")+1:]
		lines = append(lines, `{"written":"`+w.Written+`","key":"`+w.Key+`","kind":"word","pos":["`+pos+`"],"readings":[{"type":"stress","value":"`+w.Reading+`"}]}`)
	}
	importWords(t, sqlDB, `{"entries":[`+strings.Join(lines, ",\n")+`]}`)
	keyOf := map[int64]string{}
	for _, w := range f.Words {
		var id int64
		if err := sqlDB.QueryRow(`SELECT id FROM entries WHERE ext_key = ?`, w.Key).Scan(&id); err != nil {
			t.Fatal(err)
		}
		keyOf[id] = w.Key
	}
	for _, c := range f.Cases {
		file := &deckpacks.File{Version: 1, Language: "ru", Decks: []deckpacks.Deck{{ID: "d", Title: deckpacks.Title{"en": "D"}, Entries: c.Entries}}}
		ids, err := deckpacks.Resolve(ctx, lexicon.Store{DB: sqlDB}, file)
		if err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		got := []string{}
		for _, id := range ids[0] {
			got = append(got, keyOf[id])
		}
		if !slices.Equal(got, c.Want) {
			t.Errorf("%s: %v, want %v", c.Name, got, c.Want)
		}
	}
}

// importWords imports a language-only Russian dictionary (the format of ru-words).
func importWords(t *testing.T, sqlDB *sql.DB, dictionary string) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"manifest.json": `{"id":"ru-words","name":"Russian words","version":"1","type":"dictionary","language":"ru",` +
			`"license":"CC BY-SA 4.0","attribution":"OpenRussian","format":"json"}`,
		"dictionary.json": dictionary,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(context.Background(), sqlDB, &p); err != nil {
		t.Fatal(err)
	}
}
