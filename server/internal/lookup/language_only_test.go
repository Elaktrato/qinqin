package lookup_test

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/pack"
)

// #710: a word of a language-only dictionary (ru-words: stress, part of
// speech, tables, no meanings) is found by a lookup with no meaning pack
// installed, keeps being found when its meaning pack is uninstalled, and is
// gone once its own pack is.
func TestLookupLanguageOnlyWords(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "xr-words", Name: "words", Version: "1", Type: "dictionary", Language: "xr",
		License: "CC BY-SA 4.0", Attribution: "test", Format: "json",
	}, "dictionary.json", `{"entries":[
 {"written":"дом","key":"дом|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"дом"}]},
 {"written":"замок","key":"за́мок|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"за́мок"}]},
 {"written":"замок","key":"замо́к|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"замо́к"}]}
]}`)
	s := service(sqlDB)
	rs := run(t, s, "xr", "мой дом", 4)
	if len(rs) != 1 || rs[0].Term != "дом" || len(rs[0].Senses) != 1 || len(rs[0].Senses[0].Glosses) != 0 {
		t.Fatalf("дом without meanings = %+v, want the word with its gloss-less sense", rs)
	}
	// Homographs: both entries, each with its stress.
	rs = run(t, s, "xr", "замок", 0)
	if len(rs) != 2 || rs[0].Reading == rs[1].Reading {
		t.Errorf("замок = %+v, want за́мок and замо́к", rs)
	}

	importPack(t, sqlDB, pack.Manifest{
		ID: "xr-de", Name: "meanings", Version: "1", Type: "dictionary", Language: "xr", GlossLanguage: "de",
		License: "CC BY-SA 4.0", Attribution: "test", Format: "glosses-json",
	}, "glosses.json", `{"entries":[{"word":"дом","reading":"дом","key":"дом|noun","senses":[["Haus"],["Heim"]]}]}`)
	s = service(sqlDB)
	if rs := run(t, s, "xr", "дом", 0); len(rs) != 1 || len(rs[0].Senses) != 3 || rs[0].Senses[1].GlossLanguage != "de" {
		t.Errorf("дом with German meanings = %+v", rs)
	}

	uninstall := func(packID string) {
		t.Helper()
		var id int64
		if err := sqlDB.QueryRow(`SELECT id FROM dictionaries WHERE pack_id = ?`, packID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if err := dict.Uninstall(context.Background(), sqlDB, id); err != nil {
			t.Fatal(err)
		}
	}
	uninstall("xr-de")
	if rs := run(t, service(sqlDB), "xr", "дом", 0); len(rs) != 1 {
		t.Errorf("дом after the meaning pack's uninstall = %+v, want the word", rs)
	}
	uninstall("xr-words")
	if rs := run(t, service(sqlDB), "xr", "дом", 0); len(rs) != 0 {
		t.Errorf("дом after its own pack's uninstall = %+v, want nothing", rs)
	}
}
