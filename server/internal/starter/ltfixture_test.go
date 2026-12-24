package starter_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ltFixture is the cut of the Lithuanian packs the Starter set is resolved against (testdata/lt, #206): the packs are
// remote packs, not repository content, so the test keeps every lt-words and lt-words-ai entry of a written form the
// set uses (each one the resolver could choose between), without its tables, and those entries' meanings in the
// English and German meaning packs.
var ltFixture = filepath.Join("testdata", "lt")

// ltFixturePacks are the packs of the fixture, in import order: the language-only words first (Wiktionary's, then the
// AI-written ones), then the meaning packs.
var ltFixturePacks = []struct{ dir, file string }{
	{"lt-words", "dictionary.json"},
	{"lt-words-ai", "dictionary.json"},
	{"enwiktionary-lt-en", "glosses.json"},
	{"lt-en-ai", "glosses.json"},
	{"dewiktionary-lt-de", "glosses.json"},
	{"lt-de-ai", "glosses.json"},
}

// ltEnglishPacks are the meaning packs of ltFixturePacks in English; the others are German.
var ltEnglishPacks = map[string]bool{"enwiktionary-lt-en": true, "lt-en-ai": true}

// TestWriteLithuanianFixture rewrites testdata/lt from a build of the Lithuanian packs (the lithuanian-packs
// workflow's `lithuanian-packs` artifact, or the release zips unpacked; QINQIN_LT_PACKS names the directory that holds the packs of
// ltFixturePacks). It runs only with the variable; read the diff after it ran.
func TestWriteLithuanianFixture(t *testing.T) {
	src := os.Getenv("QINQIN_LT_PACKS")
	if src == "" {
		t.Skip("QINQIN_LT_PACKS is not set")
	}
	set := shippedSet(t, "lt")
	forms := map[string]bool{}
	for _, w := range set.Words {
		forms[w.Form] = true
	}
	keys := map[string]bool{}
	for _, p := range ltFixturePacks {
		raw, err := os.ReadFile(filepath.Join(src, p.dir, p.file))
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			Entries []map[string]any `json:"entries"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("%s: %v", p.dir, err)
		}
		var kept []string
		for _, e := range body.Entries {
			key, _ := e["key"].(string)
			if p.file == "dictionary.json" {
				written, _ := e["written"].(string)
				if !forms[written] {
					continue
				}
				keys[key] = true
				delete(e, "attrs") // the tables: not read by the Starter tests, and most of the size
			} else if !keys[key] {
				continue
			}
			var b bytes.Buffer
			enc := json.NewEncoder(&b)
			enc.SetEscapeHTML(false)
			if err := enc.Encode(e); err != nil {
				t.Fatal(err)
			}
			kept = append(kept, strings.TrimSuffix(b.String(), "\n"))
		}
		dir := filepath.Join(ltFixture, p.dir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		out := "{\n  \"entries\": [\n    " + strings.Join(kept, ",\n    ") + "\n  ]\n}\n"
		if err := os.WriteFile(filepath.Join(dir, p.file), []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
		manifest, err := os.ReadFile(filepath.Join(src, p.dir, "manifest.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), manifest, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d entries", p.dir, len(kept))
	}
}

// The Lithuanian set (#206) names every word by its lt-words (or lt-words-ai) key, "<form>|<part of speech>", writes
// the accented reading that entry gives (none when the dictionary has no accent marks for it), promises the picture of
// that key, and carries an English and a German review gloss, each used once. Every word has an English meaning
// (enwiktionary-lt-en or lt-en-ai) and a German one (dewiktionary-lt-de or lt-de-ai), but for the few the packs lack
// until their next refresh (sets/REVIEW.md), so a gap cannot grow unnoticed.
func TestLithuanianSetNamesItsKeysAndMeanings(t *testing.T) {
	set := shippedSet(t, "lt")
	stress := map[string]string{}
	entries := map[string]bool{}
	english, german := map[string]bool{}, map[string]bool{}
	noEnglish := map[string]bool{"berniukas|noun": true}
	noGerman := map[string]bool{"nulis|numeral": true, "sūris|noun": true, "dviratis|noun": true, "lietus|noun": true}
	for _, p := range ltFixturePacks {
		raw, err := os.ReadFile(filepath.Join(ltFixture, p.dir, p.file))
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			Entries []struct {
				Key      string `json:"key"`
				Readings []struct {
					Type  string `json:"type"`
					Value string `json:"value"`
				} `json:"readings"`
				Senses [][]string `json:"senses"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatal(err)
		}
		for _, e := range body.Entries {
			if p.file == "dictionary.json" {
				entries[e.Key] = true
				for _, r := range e.Readings {
					if r.Type == "stress" {
						stress[e.Key] = r.Value
					}
				}
			} else if len(e.Senses) > 0 && ltEnglishPacks[p.dir] {
				english[e.Key] = true
			} else if len(e.Senses) > 0 {
				german[e.Key] = true
			}
		}
	}
	glosses, glossesDe := map[string]string{}, map[string]string{}
	for _, w := range set.Words {
		if form, _, _ := strings.Cut(w.Key, "|"); form != w.Form || !entries[w.Key] {
			t.Errorf("%s: key %q: want an entry <form>|<part of speech>", w.Form, w.Key)
		}
		if w.Reading != stress[w.Key] {
			t.Errorf("%s: reading %q, the entry's is %q", w.Form, w.Reading, stress[w.Key])
		}
		if w.Picture.Target != w.Key {
			t.Errorf("%s: picture target %q, want the key", w.Form, w.Picture.Target)
		}
		if w.Gloss == "" || w.GlossDe == "" {
			t.Errorf("%s: an English and a German gloss are wanted", w.Form)
		}
		if prev, ok := glosses[w.Gloss]; ok {
			t.Errorf("%s and %s share the gloss %q", prev, w.Form, w.Gloss)
		}
		glosses[w.Gloss] = w.Form
		if prev, ok := glossesDe[w.GlossDe]; ok {
			t.Errorf("%s and %s share the German gloss %q", prev, w.Form, w.GlossDe)
		}
		glossesDe[w.GlossDe] = w.Form
		if english[w.Key] == noEnglish[w.Key] {
			t.Errorf("%s: English meaning %v, but the list of words without one says %v", w.Key, english[w.Key], noEnglish[w.Key])
		}
		if german[w.Key] == noGerman[w.Key] {
			t.Errorf("%s: German meaning %v, but the list of words without one says %v", w.Key, german[w.Key], noGerman[w.Key])
		}
	}
}
