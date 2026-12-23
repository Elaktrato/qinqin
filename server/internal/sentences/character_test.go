package sentences_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lang"
	"qinqin/internal/pack"
	"qinqin/internal/sentences"
)

// A group of kind "character" (zh-sentences-tatoeba-chars) files its
// sentences under the character entry of its word: CC-CEDICT lists 是 as a
// character, and a word group would never find it.
func TestCharacterGroupFilesUnderTheCharacter(t *testing.T) {
	lang.Register(lang.Zh{})
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	importDictionary(t, sqlDB, pack.Manifest{
		ID: "cedict", Name: "CC-CEDICT", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC BY-SA 4.0", Attribution: "MDBG", Format: "json",
	}, "dictionary.json", `{"entries":[
{"written":"是","kind":"character","readings":[{"type":"pinyin","value":"shì"}],"senses":[{"glosses":["to be"]}]},
{"written":"是不是","kind":"word","readings":[{"type":"pinyin","value":"shì bu shì"}],"senses":[{"glosses":["is or isn't"]}]}
]}`)
	char, word := lexID(t, sqlDB, "zh", "character", "是"), lexID(t, sqlDB, "zh", "word", "是不是")

	dir := t.TempDir()
	for name, b := range map[string]string{
		"manifest.json": `{"id":"zh-sentences-tatoeba-chars","name":"zh chars","version":"1","type":"sentences","language":"zh",` +
			`"license":"CC BY 2.0 FR","attribution":"Qinqin test fixtures","format":"json"}`,
		"sentences.json": `{"entries":[
{"word":"是","kind":"character","sentences":[{"id":31,"hanzi":"那是谁？","pinyin":"nà shì shéi?","translation":"Who is that?","tid":32}]},
{"word":"不","kind":"character","sentences":[{"id":33,"hanzi":"我不去。","translation":"I'm not going.","tid":34}]}]}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	res, err := sentences.ImportPack(ctx, sqlDB, pk)
	if err != nil || res.Sentences != 1 || len(res.Skipped) != 1 || res.Skipped[0] != "不" {
		t.Fatalf("import = %+v, %v; want 1 sentence and 不 skipped (no such character)", res, err)
	}
	got, err := sentences.ForEntry(ctx, sqlDB, char, 0)
	if err != nil || len(got) != 1 || got[0].Credit.ID != 31 {
		t.Errorf("是 (character) = %+v, %v; want sentence 31", got, err)
	}
	if got, _ := sentences.ForEntry(ctx, sqlDB, word, 0); len(got) != 0 {
		t.Errorf("是不是 = %+v, want none", got)
	}
}
