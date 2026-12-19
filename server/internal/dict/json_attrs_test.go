package dict_test

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/pack"
)

var deAttrsManifest = pack.Manifest{
	ID: "de-attrs", Name: "German attrs", Version: "1.0", Type: "dictionary", Language: "de",
	License: "CC0", Attribution: "t", Format: "json",
}

func TestJSONPackAttrs(t *testing.T) {
	sqlDB := dbtest.Open(t)
	// The first line that has an attr gives it; a later line's value for the same key does not replace it.
	importLexiconPack(t, sqlDB, lexPack(t, deAttrsManifest, "dictionary.json", `{"entries": [
		{"written": "Haus", "kind": "word", "glosses": ["kuća"], "attrs": {"declension": "{\"singular\":{}}"}},
		{"written": "Haus", "kind": "word", "glosses": ["dinastija"], "attrs": {"declension": "later", "other": "x"}},
		{"written": "gut", "kind": "word", "glosses": ["dobar"]}]}`))
	haus := lexByKey(t, sqlDB, "de", "word", "Haus")
	if haus.Attrs["declension"] != `{"singular":{}}` || haus.Attrs["other"] != "x" || len(haus.Attrs) != 2 {
		t.Errorf("Haus attrs = %v", haus.Attrs)
	}
	if gut := lexByKey(t, sqlDB, "de", "word", "gut"); len(gut.Attrs) != 0 {
		t.Errorf("gut attrs = %v, want none", gut.Attrs)
	}
	// A refreshed pack replaces the value.
	m := deAttrsManifest
	m.Version = "1.1"
	importLexiconPack(t, sqlDB, lexPack(t, m, "dictionary.json", `{"entries": [
		{"written": "Haus", "kind": "word", "glosses": ["kuća"], "attrs": {"declension": "new"}}]}`))
	if got := lexByKey(t, sqlDB, "de", "word", "Haus").Attrs["declension"]; got != "new" {
		t.Errorf("Haus declension after a refresh = %q, want new", got)
	}
}

func TestJSONPackEmptyAttrIsInvalid(t *testing.T) {
	for _, attrs := range []string{`{"": "x"}`, `{"declension": " "}`} {
		sqlDB := dbtest.Open(t)
		pk := lexPack(t, deAttrsManifest, "dictionary.json", `{"entries": [
			{"written": "Haus", "kind": "word", "glosses": ["kuća"], "attrs": `+attrs+`}]}`)
		if _, err := dict.ImportLexicon(context.Background(), sqlDB, pk); err == nil {
			t.Errorf("attrs %s: import succeeded", attrs)
		}
		assertNoLexiconRows(t, sqlDB)
	}
}
