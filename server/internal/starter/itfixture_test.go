package starter_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// itFixture is the cut of the Italian packs the Starter set is resolved against (testdata/it, Italian plan I7):
// it-words is a remote pack, not repository content, so the test keeps every it-words entry of a written form the set
// uses (each one the resolver could choose between: riso the laughter and the rice, rosa the flower and the colour),
// with only its `grammar` and `variety` attrs, and those entries' meanings in enwiktionary-it-en and dewiktionary-it-de
// (as the build that made it wrote them: the Starter words' meaning fixes reach it when it is rewritten from the next
// build).
var itFixture = filepath.Join("testdata", "it")

// itFixturePacks are the packs of the fixture, in import order: the language-only words first, then one meaning pack
// per language pair.
var itFixturePacks = []struct{ dir, file string }{
	{"it-words", "dictionary.json"},
	{"enwiktionary-it-en", "glosses.json"},
	{"dewiktionary-it-de", "glosses.json"},
}

// TestWriteItalianFixture rewrites testdata/it from a build of the Italian packs (the romance-packs workflow's
// artifact or the release packs unzipped; QINQIN_IT_PACKS names the directory that holds it-words, enwiktionary-it-en
// and dewiktionary-it-de). It runs only with the variable; read the diff after it ran.
func TestWriteItalianFixture(t *testing.T) {
	src := os.Getenv("QINQIN_IT_PACKS")
	if src == "" {
		t.Skip("QINQIN_IT_PACKS is not set")
	}
	writeFixture(t, src, shippedSet(t, "it"), itFixture, itFixturePacks, ptKeptAttrs)
}

// The Italian set (Italian plan I7) names every word by its it-words key and writes the form the key gives, promises
// the picture of that key, carries a German review gloss as well as the English one, each used once, and never names
// a regional word or an old spelling. Every noun has a gender in its grammar (the article a Starter front gives it),
// and every word has a meaning in both meaning packs, so no Starter card of an English or a German Italian workspace
// is without one.
func TestItalianSetNamesItsKeysGendersAndBothGlosses(t *testing.T) {
	set := shippedSet(t, "it")
	raw, err := os.ReadFile(filepath.Join(itFixture, "it-words", "dictionary.json"))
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
	for _, p := range itFixturePacks[1:] {
		raw, err := os.ReadFile(filepath.Join(itFixture, p.dir, p.file))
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
	wantKey := map[string]string{"riso": "riso|noun|2", "rosa": "rosa|adjective", "moto": "moto|noun"}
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
			t.Errorf("%s: reading %q: an Italian word names its entry by key, not by its IPA", w.Form, w.Reading)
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
			t.Errorf("%s: it-words has no %s", w.Form, w.Key)
			continue
		}
		if v := a["variety"]; v == "regional" || v == "old" {
			t.Errorf("%s: variety %s: the set teaches standard Italian", w.Key, v)
		}
		var g struct {
			Gender string `json:"gender"`
			Number string `json:"number"`
		}
		if strings.HasPrefix(pos, "noun") && (json.Unmarshal([]byte(a["grammar"]), &g) != nil || g.Gender == "") {
			t.Errorf("%s: a noun without a gender (grammar %s)", w.Key, a["grammar"])
		}
		// A noun written as a plural (-i) takes the plural article only when the data says plural-only (i pantaloni):
		// soldi without it would be shown as "il soldi".
		if strings.HasPrefix(pos, "noun") && strings.HasSuffix(w.Form, "i") && g.Number != "plural-only" {
			t.Errorf("%s: a plural-looking noun not marked plural-only (grammar %s)", w.Key, a["grammar"])
		}
		for _, p := range itFixturePacks[1:] {
			if !meanings[p.dir][w.Key] {
				t.Errorf("%s: no meaning in %s", w.Key, p.dir)
			}
		}
	}
}
