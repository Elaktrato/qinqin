package levels_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/levels"
	"qinqin/internal/pack"
)

// labaiDictionary: two Lithuanian words spelt labai whose stressed readings
// fold to one plain reading (the adjective lãbai, the adverb labaĩ).
const labaiDictionary = `{"entries":[
{"written":"labai","key":"labai|adjective","kind":"word","pos":["adjective"],"readings":[{"type":"stress","value":"lãbai"}]},
{"written":"labai","key":"labai|adverb","kind":"word","pos":["adverb"],"readings":[{"type":"stress","value":"labaĩ"}]},
{"written":"vaikas","key":"vaikas|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"vaĩkas"}]}]}`

// TestEntryWithKey: an entry's key picks its word, which the form and the
// folded reading cannot (the adverb is the later entry: by form it loses);
// an unknown key falls back to the form and reading (vaikas).
func TestEntryWithKey(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	importDictionary(t, sqlDB, pack.Manifest{
		ID: "lt-test", Name: "lt test", Version: "1", Type: "dictionary", Language: "lt",
		License: "CC BY-SA 4.0", Attribution: "test", Format: "json",
	}, "dictionary.json", labaiDictionary)
	id := func(key string) int64 {
		t.Helper()
		var id int64
		if err := sqlDB.QueryRow(`SELECT id FROM entries WHERE language = 'lt' AND ext_key = ?`, key).Scan(&id); err != nil {
			t.Fatalf("entry %s: %v", key, err)
		}
		return id
	}
	adjective, adverb, vaikas := id("labai|adjective"), id("labai|adverb"), id("vaikas|noun")

	dir := t.TempDir()
	files := map[string]string{
		"manifest.json": `{"id":"lt-keyed","name":"lt levels test","version":"1","type":"levels","language":"lt",` +
			`"license":"CC0-1.0","attribution":"test","format":"json"}`,
		"levels.json": `{"unit":"word","levels":[
			{"name":"A1","entries":[{"form":"labai","reading":"labaĩ","key":"labai|adverb"}]},
			{"name":"A2","entries":[{"form":"vaikas","reading":"vaĩkas","key":"vaikas|nothing"}]}]}`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if res, err := levels.Import(ctx, sqlDB, pk); err != nil || res.Members != 2 {
		t.Fatalf("import = %+v, %v; want 2 members", res, err)
	}
	for _, c := range []struct {
		name  string
		id    int64
		level string
	}{{"labai|adverb", adverb, "A1"}, {"vaikas|noun", vaikas, "A2"}} {
		got, err := levels.ForEntry(ctx, sqlDB, c.id)
		if err != nil || len(got) != 1 || got[0].LevelName != c.level {
			t.Errorf("badges of %s = %+v (err %v), want only %s", c.name, got, err, c.level)
		}
	}
	if got, err := levels.ForEntry(ctx, sqlDB, adjective); err != nil || len(got) != 0 {
		t.Errorf("badges of labai|adjective = %+v (err %v), want none", got, err)
	}
}
