package starter_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// enFixture is the cut of the English packs the Starter set is resolved against (testdata/en): en-words and its
// meaning packs are remote packs, not repository content, so the test keeps every en-words entry of a written form the
// set uses (each one the resolver could choose between: cat the noun, the verb and the adjective), with only its
// `variety` attr, and those entries' meanings in the English, German and Croatian packs.
var enFixture = filepath.Join("testdata", "en")

// enFixturePacks are the packs of the fixture, in import order: the language-only words first, then the English
// definitions and one meaning pack per language (Croatian: Wiktionary, then the AI-written meanings of the frequent
// words it lacks).
var enFixturePacks = []struct{ dir, file string }{
	{"en-words", "dictionary.json"},
	{"enwiktionary-en-en", "glosses.json"},
	{"dewiktionary-en-de", "glosses.json"},
	{"enwiktionary-en-hr", "glosses.json"},
	{"en-hr-ai", "glosses.json"},
}

// enKeptAttrs are the en-words attrs the fixture keeps: the variety says a word is American (variety US).
var enKeptAttrs = []string{"variety"}

// TestWriteEnglishFixture rewrites testdata/en from a build of the English packs (the english-packs workflow's
// artifact or the release packs unzipped; QINQIN_EN_PACKS names the directory that holds the five packs). It runs only
// with the variable; read the diff after it ran.
func TestWriteEnglishFixture(t *testing.T) {
	src := os.Getenv("QINQIN_EN_PACKS")
	if src == "" {
		t.Skip("QINQIN_EN_PACKS is not set")
	}
	writeFixture(t, src, shippedSet(t, "en"), enFixture, enFixturePacks, enKeptAttrs)
}

// The English set teaches British English to learners with German or Croatian meanings: it names every word by its
// en-words key and writes the form the key gives, promises the picture of that key, carries a German and a Croatian
// review gloss beside the English note, each used once, never names an American word (variety US), and every word has
// an English definition, a German meaning and a Croatian one, so no Starter card of a German or a Croatian English
// workspace is without one.
func TestEnglishSetNamesItsKeysAndAllMeanings(t *testing.T) {
	set := shippedSet(t, "en")
	raw, err := os.ReadFile(filepath.Join(enFixture, "en-words", "dictionary.json"))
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
	for _, p := range enFixturePacks[1:] {
		raw, err := os.ReadFile(filepath.Join(enFixture, p.dir, p.file))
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
	glossesDe, glossesHr := map[string]string{}, map[string]string{}
	for _, w := range set.Words {
		if head, _, ok := strings.Cut(w.Key, "|"); !ok || w.Form != head {
			t.Errorf("%s: key %q: want the form the key gives", w.Form, w.Key)
		}
		if w.Reading != "" {
			t.Errorf("%s: reading %q: an English word names its entry by key, not by its IPA", w.Form, w.Reading)
		}
		if w.Picture.Target != w.Key {
			t.Errorf("%s: picture target %q, want the key %q", w.Form, w.Picture.Target, w.Key)
		}
		if w.GlossDe == "" || w.GlossHr == "" {
			t.Errorf("%s: wants a German and a Croatian gloss", w.Form)
		}
		if prev, ok := glossesDe[w.GlossDe]; ok {
			t.Errorf("%s and %s share the German gloss %q", prev, w.Form, w.GlossDe)
		}
		glossesDe[w.GlossDe] = w.Form
		if prev, ok := glossesHr[w.GlossHr]; ok {
			t.Errorf("%s and %s share the Croatian gloss %q", prev, w.Form, w.GlossHr)
		}
		glossesHr[w.GlossHr] = w.Form
		a, found := attrs[w.Key]
		if !found {
			t.Errorf("%s: en-words has no %s", w.Form, w.Key)
			continue
		}
		if a["variety"] == "US" {
			t.Errorf("%s: variety US: the set teaches British English", w.Key)
		}
		if !meanings["enwiktionary-en-en"][w.Key] {
			t.Errorf("%s: no English definition", w.Key)
		}
		if !meanings["dewiktionary-en-de"][w.Key] {
			t.Errorf("%s: no German meaning", w.Key)
		}
		if !meanings["enwiktionary-en-hr"][w.Key] && !meanings["en-hr-ai"][w.Key] {
			t.Errorf("%s: no Croatian meaning", w.Key)
		}
	}
}
