package starter_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// esFixture is the cut of the Spanish packs the Starter set is resolved against (testdata/es, #207): es-words is a
// remote pack, not repository content, so the test keeps every es-words entry of a written form the set uses (each one
// the resolver could choose between: café the adjective and the noun, helado the adjective and the ice cream), with
// only its `grammar` and `variety` attrs, and those entries' meanings in enwiktionary-es-en and dewiktionary-es-de.
var esFixture = filepath.Join("testdata", "es")

// esFixturePacks are the packs of the fixture, in import order: the language-only words first, then one meaning pack
// per language pair.
var esFixturePacks = []struct{ dir, file string }{
	{"es-words", "dictionary.json"},
	{"enwiktionary-es-en", "glosses.json"},
	{"dewiktionary-es-de", "glosses.json"},
}

// TestWriteSpanishFixture rewrites testdata/es from a build of the Spanish packs (the spanish-packs workflow's
// artifact or the release packs unzipped; QINQIN_ES_PACKS names the directory that holds es-words, enwiktionary-es-en
// and dewiktionary-es-de). It runs only with the variable; read the diff after it ran.
func TestWriteSpanishFixture(t *testing.T) {
	src := os.Getenv("QINQIN_ES_PACKS")
	if src == "" {
		t.Skip("QINQIN_ES_PACKS is not set")
	}
	writeFixture(t, src, shippedSet(t, "es"), esFixture, esFixturePacks, ptKeptAttrs)
}

// The Spanish set (#207) names every word by its es-words key and writes the form the key gives, promises the picture
// of that key, carries a German review gloss as well as the English one, each used once, and never names a Latin
// American word or an old spelling (the set teaches the Spanish of Spain: coche, zumo, móvil, ordenador, patata). Every
// noun has a gender in its grammar (the article el or la a Starter front can give it), and every word has a meaning in
// both meaning packs, so no Starter card of an English or a German Spanish workspace is without one.
func TestSpanishSetNamesItsKeysGendersAndBothGlosses(t *testing.T) {
	set := shippedSet(t, "es")
	raw, err := os.ReadFile(filepath.Join(esFixture, "es-words", "dictionary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var words struct {
		Entries []struct {
			Key   string            `json:"key"`
			Attrs map[string]string `json:"attrs"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &words); err != nil {
		t.Fatal(err)
	}
	attrs := map[string]map[string]string{}
	for _, e := range words.Entries {
		attrs[e.Key] = e.Attrs
	}
	meanings := map[string]map[string]bool{}
	for _, p := range esFixturePacks[1:] {
		raw, err := os.ReadFile(filepath.Join(esFixture, p.dir, p.file))
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			Entries []struct {
				Key    string     `json:"key"`
				Senses [][]string `json:"senses"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatal(err)
		}
		meanings[p.dir] = map[string]bool{}
		for _, e := range body.Entries {
			if len(e.Senses) > 0 {
				meanings[p.dir][e.Key] = true
			}
		}
	}
	// the homographs whose first entry is not the Starter word: the set names the noun
	wantKey := map[string]string{"café": "café|noun", "helado": "helado|noun", "chico": "chico|noun", "vestido": "vestido|noun", "cerdo": "cerdo|noun", "móvil": "móvil|noun", "naranja": "naranja|noun"}
	glossesDe := map[string]string{}
	for _, w := range set.Words {
		head, pos, ok := strings.Cut(w.Key, "|")
		if !ok || w.Form != head {
			t.Errorf("%s: key %q: want the form the key gives", w.Form, w.Key)
		}
		if want, ok := wantKey[w.Form]; ok && w.Key != want {
			t.Errorf("%s: key %q, want %q", w.Form, w.Key, want)
		}
		if w.Reading != "" {
			t.Errorf("%s: reading %q: a Spanish word names its entry by key, not by its IPA", w.Form, w.Reading)
		}
		if w.Picture.Target != w.Key {
			t.Errorf("%s: picture target %q, want the key %q", w.Form, w.Picture.Target, w.Key)
		}
		if w.GlossDe == "" {
			t.Errorf("%s: no German gloss", w.Form)
		} else if prev, ok := glossesDe[w.GlossDe]; ok {
			t.Errorf("%s and %s share the German gloss %q", prev, w.Form, w.GlossDe)
		}
		glossesDe[w.GlossDe] = w.Form
		a, found := attrs[w.Key]
		if !found {
			t.Errorf("%s: es-words has no %s", w.Form, w.Key)
			continue
		}
		if v := a["variety"]; v == "LatAm" || v == "old" {
			t.Errorf("%s: variety %s: the set teaches the words of Spain (Spanish plan §1)", w.Key, v)
		}
		var g struct {
			Gender string `json:"gender"`
		}
		if strings.HasPrefix(pos, "noun") && (json.Unmarshal([]byte(a["grammar"]), &g) != nil || g.Gender == "") {
			t.Errorf("%s: a noun without a gender (grammar %s)", w.Key, a["grammar"])
		}
		for _, p := range esFixturePacks[1:] {
			if !meanings[p.dir][w.Key] {
				t.Errorf("%s: no meaning in %s", w.Key, p.dir)
			}
		}
	}
}
