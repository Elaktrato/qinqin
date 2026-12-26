package starter_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// frFixture is the cut of the French packs the Starter set is resolved against (testdata/fr): fr-words is a remote
// pack, not repository content, so the test keeps every fr-words entry of a written form the set uses (each one the
// resolver could choose between: livre the book and the pound, souris the mouse and the smile, rose the flower and the
// colour), with only its `grammar` and `variety` attrs, and those entries' meanings in enwiktionary-fr-en and
// dewiktionary-fr-de (as the build that made it wrote them: the Starter words' meaning fixes reach it when it is
// rewritten from the next build).
var frFixture = filepath.Join("testdata", "fr")

// frFixturePacks are the packs of the fixture, in import order: the language-only words first, then one meaning pack
// per language pair.
var frFixturePacks = []struct{ dir, file string }{
	{"fr-words", "dictionary.json"},
	{"enwiktionary-fr-en", "glosses.json"},
	{"dewiktionary-fr-de", "glosses.json"},
}

// TestWriteFrenchFixture rewrites testdata/fr from a build of the French packs (the romance-packs workflow's artifact,
// the release packs unzipped or the installed plugins/data; QINQIN_FR_PACKS names the directory that holds fr-words,
// enwiktionary-fr-en and dewiktionary-fr-de). It runs only with the variable; read the diff after it ran.
func TestWriteFrenchFixture(t *testing.T) {
	src := os.Getenv("QINQIN_FR_PACKS")
	if src == "" {
		t.Skip("QINQIN_FR_PACKS is not set")
	}
	writeFixture(t, src, shippedSet(t, "fr"), frFixture, frFixturePacks, ptKeptAttrs)
}

// The French set names every word by its fr-words key and writes the form the key gives, promises the picture of that
// key, carries a German review gloss as well as the English one, each used once, and never names a regional word or an
// old spelling. Every noun has a gender, masculine or feminine, in its grammar (the article a Starter front gives it;
// a noun of common gender, enfant or médecin, would stand bare), and every word has a meaning in both meaning packs,
// so no Starter card of an English or a German French workspace is without one.
func TestFrenchSetNamesItsKeysGendersAndBothGlosses(t *testing.T) {
	set := shippedSet(t, "fr")
	raw, err := os.ReadFile(filepath.Join(frFixture, "fr-words", "dictionary.json"))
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
	for _, p := range frFixturePacks[1:] {
		raw, err := os.ReadFile(filepath.Join(frFixture, p.dir, p.file))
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
	// the homographs whose other entry is not the Starter word: the set names the one it means
	wantKey := map[string]string{"livre": "livre|noun", "souris": "souris|noun", "rose": "rose|adjective", "neuf": "neuf|numeral"}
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
			t.Errorf("%s: reading %q: a French word names its entry by key, not by its IPA", w.Form, w.Reading)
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
			t.Errorf("%s: fr-words has no %s", w.Form, w.Key)
			continue
		}
		if v := a["variety"]; v == "regional" || v == "old" {
			t.Errorf("%s: variety %s: the set teaches the French of France", w.Key, v)
		}
		var g struct {
			Gender string `json:"gender"`
		}
		if strings.HasPrefix(pos, "noun") && (json.Unmarshal([]byte(a["grammar"]), &g) != nil || (g.Gender != "m" && g.Gender != "f")) {
			t.Errorf("%s: a noun without a gender of its own (grammar %s)", w.Key, a["grammar"])
		}
		for _, p := range frFixturePacks[1:] {
			if !meanings[p.dir][w.Key] {
				t.Errorf("%s: no meaning in %s", w.Key, p.dir)
			}
		}
	}
}
