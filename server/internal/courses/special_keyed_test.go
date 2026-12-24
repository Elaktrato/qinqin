package courses

import (
	"context"
	"encoding/json"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lexicon"
)

// A listed word that names its entry key resolves to that entry among several with the spelling; a key no live word
// has (or a deleted one), or one whose entry is another word, falls back to the spelling's best entry, as an unkeyed word does.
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
	eye := put("krdict:1", "눈", "eye")
	put("krdict:2", "눈", "snow")
	if _, err := db.Exec(`UPDATE entries SET deleted_at = '2026-01-02T00:00:00Z' WHERE ext_key = 'krdict:2'`); err != nil {
		t.Fatal(err)
	}

	raw := []byte(`{"version": 1, "language": "ko", "title": {"en": "T"}, "kind": "special", "checkpoints": {"lesson": {"questions": 5}, "unit": {"questions": 10}},
		"sections": [{"id": "s", "level": null, "title": {"en": "S"}, "units": [{"id": "u", "title": {"en": "U"}, "words": [
			{"word": "약", "key": "krdict:72379", "meaning": {"en": "medicine"}},
			{"word": "사과", "key": "krdict:404"},
			{"word": "배", "key": "krdict:72379"},
			{"word": "눈", "key": "krdict:2"}]}]}]}`)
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
	if got := in.Listed["눈"].EntryID; got != eye {
		t.Errorf("눈 with the key of a deleted word = entry %d, want the spelling's entry %d", got, eye)
	}
	if in.Listed["약"].EntryID == anger {
		t.Error("약 resolved to the anger entry")
	}
	f := Fill(c, in)
	w := f.Sections[0].Units[0].Words[0]
	if w.EntryID != medicine || w.Meaning["en"] != "medicine" {
		t.Errorf("filled word = %+v, want the medicine entry with its meaning", w)
	}
	if w := f.Sections[0].Units[0].Words[1]; w.Meaning != nil {
		t.Errorf("a word with a key and no meaning is served with %v", w.Meaning)
	}
}

// A word is written back as course.json spells it: a plain word as a string, a word with a key or a meaning as an
// object that reads back the same.
func TestWordJSON(t *testing.T) {
	for _, w := range []Word{{Spelling: "약"}, {Spelling: "약", Meaning: Title{}}, {Spelling: "약", Key: "krdict:72379"},
		{Spelling: "talão", Meaning: Title{"en": "receipt"}}} {
		data, err := json.Marshal(w)
		if err != nil {
			t.Fatal(err)
		}
		if (w.Key == "" && len(w.Meaning) == 0) != (data[0] == '"') {
			t.Errorf("%+v is written %s", w, data)
		}
		var back Word
		if err := json.Unmarshal(data, &back); err != nil {
			t.Errorf("%s: %v", data, err)
			continue
		}
		if back.Spelling != w.Spelling || back.Key != w.Key || len(back.Meaning) != len(w.Meaning) || back.Meaning["en"] != w.Meaning["en"] {
			t.Errorf("%s reads back as %+v, want %+v", data, back, w)
		}
	}
}

// A keyed word that names a reading (form|reading) takes the keyed entry only when it has that reading.
func TestListedWordKeyReading(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	res, err := db.Exec(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at) VALUES ('d','d','1','x','x','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	dict, _ := res.LastInsertId()
	st := lexicon.Store{DB: db}
	put := func(key, reading string) int64 {
		t.Helper()
		id, err := st.Put(ctx, &lexicon.Entry{Language: "ja", Kind: "word", Key: key, Forms: []lexicon.Form{{Text: "上手"}},
			Readings: []lexicon.Reading{{Type: "kana", Value: reading, Plain: reading}}, Senses: []lexicon.Sense{{Glosses: []string{reading}}}}, dict)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	jouzu := put("j:1", "じょうず")
	uwate := put("j:2", "うわて")
	raw := []byte(`{"version": 1, "language": "ja", "title": {"en": "T"}, "kind": "special", "checkpoints": {"lesson": {"questions": 5}, "unit": {"questions": 10}},
		"sections": [{"id": "s", "level": null, "title": {"en": "S"}, "units": [{"id": "u", "title": {"en": "U"}, "words": [
			{"word": "上手|じょうず", "key": "j:2"}]}]}]}`)
	c, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	in := Input{}
	if _, err := resolveListed(ctx, st, c, &in); err != nil {
		t.Fatal(err)
	}
	if got := in.Listed["上手|じょうず"].EntryID; got != jouzu {
		t.Errorf("上手|じょうず keyed to the うわて entry = %d, want the じょうず entry %d (not %d)", got, jouzu, uwate)
	}
}
