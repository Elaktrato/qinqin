package dict_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// #710: a language-only dictionary (ru-words) gives the words, their stress,
// part of speech and tables, and no meanings; one glosses-json pack per
// language pair (openrussian-en, openrussian-de) adds the meanings.

var ruWordsManifest = pack.Manifest{
	ID: "ru-words", Name: "Russian words", Version: "1", Type: "dictionary", Language: "ru",
	License: "CC BY-SA 4.0", Attribution: "OpenRussian", Format: "json",
}

// Homographs (за́мок castle, замо́к lock) are two entries by their keys; the
// noun and the verb стать are two entries although their stressed forms agree.
const ruWordsBody = `{"entries":[
{"written":"замок","key":"за́мок|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"за́мок"}],"glosses":[],"attrs":{"grammar":"{\"gender\":\"m\",\"pos\":\"noun\"}"}},
{"written":"замок","key":"замо́к|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"замо́к"}],"attrs":{"grammar":"{\"gender\":\"m\",\"pos\":\"noun\"}"}},
{"written":"стать","key":"стать|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"стать"}]},
{"written":"стать","key":"стать|verb","kind":"word","pos":["verb"],"readings":[{"type":"stress","value":"стать"}]},
{"written":"ещё","key":"ещё|other","kind":"word","pos":["other"],"readings":[{"type":"stress","value":"ещё"}]}
]}`

func ruGlossesManifest(id, gloss string) pack.Manifest {
	return pack.Manifest{
		ID: id, Name: id, Version: "1", Type: "dictionary", Language: "ru", GlossLanguage: gloss,
		License: "CC BY-SA 4.0", Attribution: "OpenRussian", Format: "glosses-json",
	}
}

const ruGlossesDE = `{"entries":[
{"word":"замок","reading":"за́мок","key":"за́мок|noun","senses":[["Schloss","Burg"]]},
{"word":"замок","reading":"замо́к","key":"замо́к|noun","senses":[["Schloss","Verschluss"],["Vorhängeschloss"]]},
{"word":"стать","reading":"стать","key":"стать|verb","senses":[["werden"],["sich stellen"]]},
{"word":"ещё","reading":"ещё","senses":[["noch"]]},
{"word":"кот","reading":"ко́т","key":"ко́т|noun","senses":[["Kater"]]}
]}`

// senseRows is an entry's live senses per dictionary pack: pos, tags and glosses.
func senseRows(t *testing.T, sqlDB *sql.DB, e lexicon.Entry) map[string][][3][]string {
	t.Helper()
	out := map[string][][3][]string{}
	for _, s := range e.Senses {
		var id string
		if err := sqlDB.QueryRow(`SELECT pack_id FROM dictionaries WHERE id = ?`, s.DictionaryID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		out[id] = append(out[id], [3][]string{s.POS, s.Tags, s.Glosses})
	}
	return out
}

func TestLanguageOnlyWordsAndOnePairMeanings(t *testing.T) {
	sqlDB := dbtest.Open(t)
	res := importLexiconPack(t, sqlDB, lexPack(t, ruWordsManifest, "dictionary.json", ruWordsBody))
	if res.Entries != 5 || res.Senses != 5 {
		t.Errorf("ru-words result = %+v, want 5 entries with a sense each (their part of speech, no glosses)", res)
	}
	castle := lexByKey(t, sqlDB, "ru", "word", "за́мок|noun")
	lock := lexByKey(t, sqlDB, "ru", "word", "замо́к|noun")
	if castle.ID == lock.ID {
		t.Fatal("за́мок and замо́к are one entry; their keys keep them apart")
	}
	if got := formList(castle); !reflect.DeepEqual(got, []string{"замок|"}) {
		t.Errorf("за́мок forms = %v, want the bare written form", got)
	}
	if got := readingList(lock); !reflect.DeepEqual(got, []string{"stress|замо́к|замок"}) { // plain: the stress marks stripped (#709)
		t.Errorf("замо́к readings = %v", got)
	}
	if castle.Attrs["grammar"] != `{"gender":"m","pos":"noun"}` {
		t.Errorf("за́мок attrs = %v", castle.Attrs)
	}
	want := map[string][][3][]string{"ru-words": {{{"noun"}, {"reading:за́мок"}, {}}}}
	if got := senseRows(t, sqlDB, castle); !reflect.DeepEqual(got, want) {
		t.Errorf("за́мок senses = %v, want %v", got, want)
	}

	de := importLexiconPack(t, sqlDB, lexPack(t, ruGlossesManifest("openrussian-de", "de"), "glosses.json", ruGlossesDE))
	if de.Entries != 4 || de.Senses != 6 || de.Unknown != 1 {
		t.Errorf("openrussian-de result = %+v, want 4 words, 6 senses and кот unknown", de)
	}
	var gloss string
	if err := sqlDB.QueryRow(`SELECT gloss_language FROM dictionaries WHERE pack_id = 'openrussian-de'`).Scan(&gloss); err != nil || gloss != "de" {
		t.Errorf("openrussian-de gloss language = %q (%v), want de", gloss, err)
	}
	lock = lexByKey(t, sqlDB, "ru", "word", "замо́к|noun")
	want = map[string][][3][]string{
		"ru-words":       {{{"noun"}, {"reading:замо́к"}, {}}},
		"openrussian-de": {{{}, {"reading:замо́к"}, {"Schloss", "Verschluss"}}, {{}, {"reading:замо́к"}, {"Vorhängeschloss"}}},
	}
	if got := senseRows(t, sqlDB, lock); !reflect.DeepEqual(got, want) {
		t.Errorf("замо́к senses = %v, want %v (several senses, not short)", got, want)
	}
	// The key picks the verb, not the noun with the same form and stress.
	if got := senseRows(t, sqlDB, lexByKey(t, sqlDB, "ru", "word", "стать|noun"))["openrussian-de"]; got != nil {
		t.Errorf("the noun стать got the verb's meanings: %v", got)
	}
	if got := senseRows(t, sqlDB, lexByKey(t, sqlDB, "ru", "word", "стать|verb"))["openrussian-de"]; len(got) != 2 {
		t.Errorf("the verb стать meanings = %v, want 2 senses", got)
	}
	// A line without a key finds its word by form and reading.
	if got := senseRows(t, sqlDB, lexByKey(t, sqlDB, "ru", "word", "ещё|other"))["openrussian-de"]; len(got) != 1 || got[0][2][0] != "noch" {
		t.Errorf("ещё meanings = %v", got)
	}

	// Removing the meaning pack leaves the words: their own pack still holds them.
	if err := dict.Uninstall(context.Background(), sqlDB, dictionaryID(t, sqlDB, "openrussian-de")); err != nil {
		t.Fatal(err)
	}
	lock = lexByKey(t, sqlDB, "ru", "word", "замо́к|noun")
	if got := senseRows(t, sqlDB, lock); len(got["ru-words"]) != 1 || len(got) != 1 {
		t.Errorf("замо́к after the meaning pack's uninstall = %v, want ru-words' sense", got)
	}
}

// A line of a glosses-json pack gives glosses (one short sense) or senses, not both, and never neither; a
// language-only line's part of speech must not be blank.
func TestGlossesAndWordsLineChecks(t *testing.T) {
	for name, body := range map[string]string{
		"both":          `{"entries":[{"word":"кот","glosses":["cat"],"senses":[["tomcat"]]}]}`,
		"neither":       `{"entries":[{"word":"кот"}]}`,
		"empty sense":   `{"entries":[{"word":"кот","senses":[[]]}]}`,
		"blank gloss":   `{"entries":[{"word":"кот","senses":[["cat"," "]]}]}`,
		"blank key":     `{"entries":[{"word":"кот","key":" ","senses":[["cat"]]}]}`,
		"too many":      `{"entries":[{"word":"кот","senses":[` + strings.Repeat(`["a"],`, 32) + `["b"]]}]}`,
		"control":       "{\"entries\":[{\"word\":\"кот\",\"senses\":[[\"c\\u0007at\"]]}]}",
		"not an object": `[]`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := dict.ParseGlosses([]byte(body)); !errors.Is(err, pack.ErrInvalidPack) {
				t.Errorf("ParseGlosses = %v, want ErrInvalidPack", err)
			}
		})
	}
	for name, body := range map[string]string{
		"blank pos": `{"entries":[{"written":"кот","kind":"word","pos":[" "]}]}`,
		"blank key": `{"entries":[{"written":"кот","key":"  ","kind":"word"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			sqlDB := dbtest.Open(t)
			_, err := dict.ImportLexicon(context.Background(), sqlDB, lexPack(t, ruWordsManifest, "dictionary.json", body))
			if !errors.Is(err, pack.ErrInvalidPack) {
				t.Errorf("ImportLexicon = %v, want ErrInvalidPack", err)
			}
		})
	}
}
