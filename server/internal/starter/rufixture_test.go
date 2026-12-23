package starter_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/starter"
)

// ruFixture is the cut of the Russian packs the Starter set is resolved against (testdata/ru, #724): ru-words is a
// remote pack, not repository content, so the test keeps every ru-words entry of a written form the set uses (each
// one the resolver could choose between), without its tables, and those entries' meanings in openrussian-en and
// openrussian-de.
var ruFixture = filepath.Join("testdata", "ru")

// ruFixturePacks are the packs of the fixture, in import order: the language-only words first, then one meaning pack
// per language pair (ruling 8.1 of the Russian plan).
var ruFixturePacks = []struct{ dir, file string }{
	{"ru-words", "dictionary.json"},
	{"openrussian-en", "glosses.json"},
	{"openrussian-de", "glosses.json"},
}

// TestWriteRussianFixture rewrites testdata/ru from a build of the Russian packs (go run ./tools/russianpacks build;
// QINQIN_RU_PACKS names the directory that holds ru-words, openrussian-en and openrussian-de). It runs only with the
// variable; read the diff after it ran.
func TestWriteRussianFixture(t *testing.T) {
	src := os.Getenv("QINQIN_RU_PACKS")
	if src == "" {
		t.Skip("QINQIN_RU_PACKS is not set")
	}
	set := shippedSet(t, "ru")
	forms := map[string]bool{}
	for _, w := range set.Words {
		forms[w.Form] = true
	}
	keys := map[string]bool{}
	for _, p := range ruFixturePacks {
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
			if p.dir == "ru-words" {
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
		dir := filepath.Join(ruFixture, p.dir)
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

// shippedSet is the shipped set of language.
func shippedSet(t *testing.T, language string) starter.Set {
	t.Helper()
	sets, err := starter.Sets()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(sets, func(s starter.Set) bool { return s.Language == language })
	if i < 0 {
		t.Fatalf("no shipped set for %s", language)
	}
	return sets[i]
}

// The Russian set (#724) names every word by its ru-words key, writes the form and the stressed reading the key
// gives (ruling 8.4: ё is a letter, stress a reading), promises the picture of that key, and carries a German
// review gloss as well as the English one, each used once. Every word has a meaning in both meaning packs, so no
// Starter card of an English or a German Russian workspace is without one.
func TestRussianSetNamesItsKeysAndBothGlosses(t *testing.T) {
	set := shippedSet(t, "ru")
	meanings := map[string]map[string]bool{}
	for _, p := range ruFixturePacks[1:] {
		raw, err := os.ReadFile(filepath.Join(ruFixture, p.dir, p.file))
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
	glossesDe := map[string]string{}
	for _, w := range set.Words {
		stressed, _, ok := strings.Cut(w.Key, "|")
		if !ok || w.Reading != stressed || w.Form != strings.ReplaceAll(stressed, "\u0301", "") {
			t.Errorf("%s: key %q, reading %q: want the form and reading the key gives", w.Form, w.Key, w.Reading)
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
		for _, p := range ruFixturePacks[1:] {
			if !meanings[p.dir][w.Key] {
				t.Errorf("%s: no meaning in %s", w.Key, p.dir)
			}
		}
	}
}
