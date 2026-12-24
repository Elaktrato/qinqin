package courses

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lexicon"
)

// A listed word that names its entry key resolves to that entry among several with the spelling; a key no live word
// has, or one whose entry is another word, falls back to the spelling's best entry, as an unkeyed word does.
func TestListedWordKey(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	res, err := db.Exec(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at) VALUES ('d','d','1','x','x','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	dict, _ := res.LastInsertId()
	st := lexicon.Store{DB: db}
	put := func(key, form, gloss string) int64 {
		t.Helper()
		id, err := st.Put(ctx, &lexicon.Entry{Language: "ko", Kind: "word", Key: key, Forms: []lexicon.Form{{Text: form}},
			Senses: []lexicon.Sense{{Glosses: []string{gloss}}}}, dict)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	anger := put("krdict:14292", "약", "anger")
	medicine := put("krdict:72379", "약", "medicine")
	apple := put("krdict:66371", "사과", "apple")
	pear := put("krdict:70001", "배", "pear")

	raw := []byte(`{"version": 1, "language": "ko", "title": {"en": "T"}, "kind": "special", "checkpoints": {"lesson": {"questions": 5}, "unit": {"questions": 10}},
		"sections": [{"id": "s", "level": null, "title": {"en": "S"}, "units": [{"id": "u", "title": {"en": "U"}, "words": [
			{"word": "약", "key": "krdict:72379", "meaning": {"en": "medicine"}},
			{"word": "사과", "key": "krdict:404"},
			{"word": "배", "key": "krdict:72379"}]}]}]}`)
	c, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	in := Input{}
	if _, err := resolveListed(ctx, st, c, &in); err != nil {
		t.Fatal(err)
	}
	if got := in.Listed["약"].EntryID; got != medicine {
		t.Errorf("약 with key krdict:72379 = entry %d, want medicine (%d)", got, medicine)
	}
	if got := in.Listed["사과"].EntryID; got != apple {
		t.Errorf("사과 with a key no word has = entry %d, want the spelling's entry %d", got, apple)
	}
	if got := in.Listed["배"].EntryID; got != pear {
		t.Errorf("배 with the key of another word = entry %d, want the spelling's entry %d", got, pear)
	}
	if in.Listed["약"].EntryID == anger {
		t.Error("약 resolved to the anger entry")
	}
	f := Fill(c, in)
	w := f.Sections[0].Units[0].Words[0]
	if w.EntryID != medicine || w.Meaning["en"] != "medicine" {
		t.Errorf("filled word = %+v, want the medicine entry with its meaning", w)
	}
}
