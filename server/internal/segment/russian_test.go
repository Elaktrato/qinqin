package segment_test

import (
	"context"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/pack"
)

// TestSegmentRussianForms (#716): with a live form index a Russian sentence
// is read word by word, each word led to its lemma through the index
// (детьми → ребёнок, пошла → пойти, лучше → хороший), an ambiguous form
// (стали) with every lemma among its entries; a capital at the start folds.
// Prefetching the whole text gives what one lookup per word gives.
func TestSegmentRussianForms(t *testing.T) {
	t.Cleanup(func() { lemmaforms.SetLive() })
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{ID: "xr-words", Name: "words", Version: "1", Type: "dictionary", Language: "ru",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", `{"entries": [
	 {"written": "она", "kind": "word", "pos": ["other"], "glosses": ["she"]},
	 {"written": "пойти", "kind": "word", "pos": ["verb"], "glosses": ["to go"]},
	 {"written": "с", "kind": "word", "pos": ["other"], "glosses": ["with"]},
	 {"written": "ребёнок", "kind": "word", "pos": ["noun"], "glosses": ["child"]},
	 {"written": "за", "kind": "word", "pos": ["other"], "glosses": ["for"]},
	 {"written": "книга", "kind": "word", "pos": ["noun"], "glosses": ["book"]},
	 {"written": "день", "kind": "word", "pos": ["noun"], "glosses": ["day"]},
	 {"written": "сталь", "kind": "word", "pos": ["noun"], "glosses": ["steel"]},
	 {"written": "стать", "key": "стать|verb", "kind": "word", "pos": ["verb"], "glosses": ["to become"]},
	 {"written": "хороший", "kind": "word", "pos": ["adjective"], "glosses": ["good"]}]}`)
	importPack(t, sqlDB, pack.Manifest{ID: "xr-forms", Name: "forms", Version: "1", Type: lemmaforms.Type, Language: "ru",
		License: "CC0-1.0", Attribution: "test", Format: lemmaforms.Format}, lemmaforms.File,
		"пошла\tпойти\tverb\tVERB,past,femn,sing\n"+
			"детьми\tребёнок\tnoun\tNOUN,plur,ablt\n"+
			"книгами\tкнига\tnoun\tNOUN,plur,ablt\n"+
			"дни\tдень\tnoun\tNOUN,plur,nomn\n"+
			"стали\tсталь\tnoun\tNOUN,sing,gent\n"+
			"стали\tстать\tverb\tVERB,past,plur\n"+
			"лучше\tхороший\tadjective\tCOMP\n")
	svc := service(sqlDB)
	text := "Она пошла с детьми за книгами. Дни стали лучше."
	got, err := svc.Segment(context.Background(), "ru", text)
	if err != nil {
		t.Fatal(err)
	}
	type tok struct{ surface, lemma, reason string }
	want := []tok{{"Она", "она", ""}, {"пошла", "пойти", "past feminine singular"}, {"с", "с", ""},
		{"детьми", "ребёнок", "instrumental plural"}, {"за", "за", ""}, {"книгами", "книга", "instrumental plural"},
		{"Дни", "день", "nominative plural"}, {"стали", "сталь", "genitive singular"}, {"лучше", "хороший", "comparative"}}
	var toks []tok
	for _, m := range got {
		toks = append(toks, tok{m.Surface, m.Lemma, m.Reason})
	}
	if !slices.Equal(toks, want) {
		t.Fatalf("Segment =\n%v\nwant\n%v", toks, want)
	}
	if st := got[7]; len(st.Entries) != 2 {
		t.Errorf("стали has %d entries, want сталь and стать", len(st.Entries))
	}
	for _, m := range got {
		at, err := svc.MatchAt(context.Background(), "ru", text, m.Start)
		if err != nil || at == nil || at.Lemma != m.Lemma || at.Start != m.Start || at.End != m.End || len(at.Entries) != len(m.Entries) {
			t.Errorf("MatchAt(%d) = %+v, %v; Segment gave %+v", m.Start, at, err, m)
		}
	}
}
