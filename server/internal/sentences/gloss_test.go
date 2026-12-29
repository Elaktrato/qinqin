package sentences_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/sentences"
)

// importSentencePack writes and imports a sentences pack from its manifest and sentences.json.
func importSentencePack(t *testing.T, sqlDB *sql.DB, manifest, data string) {
	t.Helper()
	dir := t.TempDir()
	for name, b := range map[string]string{"manifest.json": manifest, "sentences.json": data} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sentences.ImportPack(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
}

// Learner test 2026-12-29: a French learner who reads English meanings saw the German translations of maison's
// examples, because fr-sentences-tatoeba-de was installed before -en and the shared Tatoeba sentences kept the first
// copy. ForEntryIn puts the viewer's meaning language first and keeps its copy of a shared sentence.
func TestForEntryInPrefersTheMeaningLanguage(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	importDictionary(t, sqlDB, pack.Manifest{
		ID: "fr-words", Name: "French words", Version: "1", Type: "dictionary", Language: "fr",
		License: "CC BY-SA 4.0", Attribution: "Wiktionary", Format: "json",
	}, "dictionary.json", `{"entries":[{"written":"maison","kind":"word","pos":["noun"]}]}`)
	maison := lexID(t, sqlDB, "fr", "word", "maison")
	manifest := func(id, gloss string) string {
		return `{"id":"` + id + `","name":"fr sentences","version":"1","type":"sentences","language":"fr",` +
			`"glossLanguage":"` + gloss + `","license":"CC BY 2.0 FR","attribution":"Qinqin test fixtures","format":"json"}`
	}
	importSentencePack(t, sqlDB, manifest("fr-sentences-tatoeba-de", "de"), `{"entries":[{"word":"maison","sentences":[
{"id":1,"by":"a","hanzi":"C'est ma maison.","translation":"Das ist mein Haus.","tid":11,"tby":"b"},
{"id":2,"by":"a","hanzi":"Une grande maison.","translation":"Ein großes Haus.","tid":12,"tby":"b"}]}]}`)
	importSentencePack(t, sqlDB, manifest("fr-sentences-tatoeba-en", "en"), `{"entries":[{"word":"maison","sentences":[
{"id":1,"by":"a","hanzi":"C'est ma maison.","translation":"This is my house.","tid":21,"tby":"c"},
{"id":3,"by":"a","hanzi":"La maison est vide.","translation":"The house is empty.","tid":23,"tby":"c"}]}]}`)

	texts := func(gloss string) []string {
		got, err := sentences.ForEntryIn(ctx, sqlDB, maison, 0, gloss)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, s := range got {
			out = append(out, s.Translation)
		}
		return out
	}
	same := func(got, want []string) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}
	if got, want := texts("en"), []string{"This is my house.", "The house is empty.", "Ein großes Haus."}; !same(got, want) {
		t.Errorf("en = %q, want %q", got, want)
	}
	if got, want := texts("de-AT"), []string{"Das ist mein Haus.", "Ein großes Haus.", "The house is empty."}; !same(got, want) {
		t.Errorf("de-AT = %q, want %q", got, want)
	}
	// No preference: install order, the first copy of a shared sentence (ForEntry).
	if got, want := texts(""), []string{"Das ist mein Haus.", "Ein großes Haus.", "The house is empty."}; !same(got, want) {
		t.Errorf("no preference = %q, want %q", got, want)
	}
}
