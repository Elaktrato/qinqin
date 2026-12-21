package sentences_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/sentences"
)

// #720: a Russian sentences pack files its groups by the ru-words entry key,
// as a meaning pack does (#710): the noun and the verb стать share their
// written and stressed form, and за́мок and замо́к their written form, so
// neither the form nor the reading can tell them apart.
func TestGroupKeyPicksTheKeyedWord(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	importDictionary(t, sqlDB, pack.Manifest{
		ID: "ru-words", Name: "Russian words", Version: "1", Type: "dictionary", Language: "ru",
		License: "CC BY-SA 4.0", Attribution: "OpenRussian", Format: "json",
	}, "dictionary.json", `{"entries":[
{"written":"стать","key":"стать|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"стать"}]},
{"written":"стать","key":"стать|verb","kind":"word","pos":["verb"],"readings":[{"type":"stress","value":"стать"}]},
{"written":"замок","key":"за́мок|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"за́мок"}]},
{"written":"замок","key":"замо́к|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"замо́к"}]}
]}`)
	noun, verb := lexID(t, sqlDB, "ru", "word", "стать|noun"), lexID(t, sqlDB, "ru", "word", "стать|verb")
	castle, lock := lexID(t, sqlDB, "ru", "word", "за́мок|noun"), lexID(t, sqlDB, "ru", "word", "замо́к|noun")

	dir := t.TempDir()
	for name, b := range map[string]string{
		"manifest.json": `{"id":"ru-sentences-tatoeba-de","name":"ru sentences","version":"1","type":"sentences","language":"ru",` +
			`"glossLanguage":"de","license":"CC BY 2.0 FR","attribution":"Qinqin test fixtures","format":"json"}`,
		"sentences.json": `{"entries":[
{"word":"стать","reading":"стать","key":"стать|verb","sentences":[{"id":21,"hanzi":"Он хочет стать врачом.","translation":"Er will Arzt werden.","tid":22}]},
{"word":"замок","reading":"замо́к","key":"замо́к|noun","sentences":[{"id":23,"hanzi":"Замок сломан.","translation":"Das Schloss ist kaputt.","tid":24}]},
{"word":"замок","reading":"за́мок","key":"за́мок|other","sentences":[{"id":25,"hanzi":"Это старый замок.","translation":"Das ist eine alte Burg.","tid":26}]}]}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if res, err := sentences.ImportPack(ctx, sqlDB, pk); err != nil || res.Sentences != 3 || len(res.Skipped) != 0 {
		t.Fatalf("import = %+v, %v", res, err)
	}
	ids := func(entry int64) []int64 {
		got, err := sentences.ForEntry(ctx, sqlDB, entry, 0)
		if err != nil {
			t.Fatal(err)
		}
		var out []int64
		for _, s := range got {
			out = append(out, s.Credit.ID)
		}
		return out
	}
	if got := ids(verb); len(got) != 1 || got[0] != 21 {
		t.Errorf("стать (verb) = %v, want sentence 21", got)
	}
	if got := ids(noun); len(got) != 0 {
		t.Errorf("стать (noun) = %v, want none: the group names the verb's key", got)
	}
	if got := ids(lock); len(got) != 1 || got[0] != 23 {
		t.Errorf("замо́к = %v, want sentence 23", got)
	}
	// A key no entry has falls back to the form and reading.
	if got := ids(castle); len(got) != 1 || got[0] != 25 {
		t.Errorf("за́мок = %v, want sentence 25 (unknown key: form and reading)", got)
	}
}
