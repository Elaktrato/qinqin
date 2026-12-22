package deckpacks_test

import (
	"testing"

	"qinqin/internal/deckpacks"
)

// FuzzParse: no input makes the decks.json reader panic, and every file it
// accepts keeps the format's rules (1 to 64 decks of 1 to 1000 words, each
// with a form, every deck with an English title).
func FuzzParse(f *testing.F) {
	for _, s := range []string{
		smallDecks,
		`{"version":1,"language":"ru","decks":[{"id":"a","title":{"en":"A"},"entries":[{"form":"да"}]}]}`,
		`{"version":1,"language":"ru","decks":[]}`,
		`{"version":1}`,
		`[]`,
		``,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		file, err := deckpacks.Parse(raw)
		if err != nil {
			return
		}
		if len(file.Decks) == 0 || len(file.Decks) > deckpacks.MaxDecks {
			t.Fatalf("accepted %d decks", len(file.Decks))
		}
		for _, d := range file.Decks {
			if d.Title["en"] == "" || len(d.Entries) == 0 || len(d.Entries) > deckpacks.MaxEntries {
				t.Fatalf("accepted deck %+v", d)
			}
			for _, e := range d.Entries {
				if e.Form == "" {
					t.Fatalf("accepted a word without a form: %+v", e)
				}
			}
		}
	})
}
