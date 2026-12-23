package starter_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// msFixture is the cut of the Malay packs the Starter set is resolved against (testdata/ms, #210): enwiktionary-ms-en
// and ms-en-ai are remote packs, not repository content, so the test keeps every entry of a written form the set uses
// (each one the resolver could choose between) from both.
var msFixture = filepath.Join("testdata", "ms")

// msFixturePacks are the packs of the fixture, in import order: the Wiktionary dictionary, then the AI-written
// meanings of the frequent words Wiktionary lacks.
var msFixturePacks = []struct{ dir, file string }{
	{"enwiktionary-ms-en", "dictionary.json"},
	{"ms-en-ai", "dictionary.json"},
}

// TestWriteMalayFixture rewrites testdata/ms from a build of the Malay packs (the malay-packs workflow's
// "malay-packs" artifact, or the release zips unpacked; QINQIN_MS_PACKS names the directory that holds
// enwiktionary-ms-en and ms-en-ai). It runs only with the variable; read the diff after it ran.
func TestWriteMalayFixture(t *testing.T) {
	src := os.Getenv("QINQIN_MS_PACKS")
	if src == "" {
		t.Skip("QINQIN_MS_PACKS is not set")
	}
	set := shippedSet(t, "ms")
	forms := map[string]bool{}
	for _, w := range set.Words {
		forms[w.Form] = true
	}
	for _, p := range msFixturePacks {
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
			if written, _ := e["written"].(string); !forms[written] {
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
		dir := filepath.Join(msFixture, p.dir)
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

// The Malay set (#210) names every word by its key, which is the form it writes, promises the picture of that key,
// carries no reading (Malay has none) and no German gloss (no Malay pack has German meanings), uses each English gloss
// once, and every word has a meaning in one of the two meaning packs.
func TestMalaySetNamesItsKeysAndMeanings(t *testing.T) {
	set := shippedSet(t, "ms")
	meaning := map[string]bool{}
	for _, p := range msFixturePacks {
		raw, err := os.ReadFile(filepath.Join(msFixture, p.dir, p.file))
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			Entries []struct {
				Key     string   `json:"key"`
				Glosses []string `json:"glosses"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatal(err)
		}
		for _, e := range body.Entries {
			if len(e.Glosses) > 0 {
				meaning[e.Key] = true
			}
		}
	}
	glosses := map[string]string{}
	for _, w := range set.Words {
		if w.Key != w.Form {
			t.Errorf("%s: key %q: want the form", w.Form, w.Key)
		}
		if w.Reading != "" || w.GlossDe != "" {
			t.Errorf("%s: a Malay word has no reading and no German gloss", w.Form)
		}
		if w.Picture.Target != w.Key {
			t.Errorf("%s: picture target %q, want the key", w.Form, w.Picture.Target)
		}
		if prev, ok := glosses[w.Gloss]; ok {
			t.Errorf("%s and %s share the gloss %q", prev, w.Form, w.Gloss)
		}
		glosses[w.Gloss] = w.Form
		if !meaning[w.Key] {
			t.Errorf("%s: no meaning in the Malay packs", w.Key)
		}
	}
}
