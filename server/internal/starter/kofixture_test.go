package starter_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// koFixture is the cut of the Korean packs the Starter set is resolved against (testdata/ko, #209): ko-words is a
// remote pack, not repository content, so the test keeps every ko-words entry of a written form the set uses (each one
// the resolver could choose between: 사과 the apple and the apology, 차 the tea and the car), with only its `homonym`
// and `level` attrs (the related words, forms and grammar notes are most of the size and no Starter test reads them),
// and those entries' meanings in krdict-en.
var koFixture = filepath.Join("testdata", "ko")

// koFixturePacks are the packs of the fixture, in import order: the language-only words first, then the meaning pack.
// There is no German meaning pack for Korean yet; the set's German review glosses are checked for themselves.
var koFixturePacks = []struct{ dir, file string }{
	{"ko-words", "dictionary.json"},
	{"krdict-en", "glosses.json"},
}

// koKeptAttrs are the ko-words attrs the fixture keeps: the homograph number and the learner level the set was
// chosen by.
var koKeptAttrs = []string{"homonym", "level"}

// TestWriteKoreanFixture rewrites testdata/ko from a build of the Korean packs (QINQIN_KO_PACKS names the directory
// that holds ko-words and krdict-en). It runs only with the variable; read the diff after it ran.
func TestWriteKoreanFixture(t *testing.T) {
	src := os.Getenv("QINQIN_KO_PACKS")
	if src == "" {
		t.Skip("QINQIN_KO_PACKS is not set")
	}
	set := shippedSet(t, "ko")
	forms := map[string]bool{}
	for _, w := range set.Words {
		forms[w.Form] = true
	}
	keys := map[string]bool{}
	for _, p := range koFixturePacks {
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
			if p.dir == "ko-words" {
				written, _ := e["written"].(string)
				if !forms[written] {
					continue
				}
				keys[key] = true
				if attrs, ok := e["attrs"].(map[string]any); ok {
					for k := range attrs {
						if !slices.Contains(koKeptAttrs, k) {
							delete(attrs, k)
						}
					}
				}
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
		dir := filepath.Join(koFixture, p.dir)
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

// The Korean set (#209) names every word by its ko-words key (homographs are common: 사과 the apple, not the
// apology) and writes the form the key gives, promises the picture of that key, carries no reading (the key tells the
// homographs apart; the front takes the standard pronunciation from the entry), and carries a German review gloss as
// well as the English one, each used once. Every word is a beginner or intermediate word of the Basic Korean
// Dictionary or one it gives no level, never an advanced one, and has a meaning in krdict-en, so no Starter card of an
// English Korean workspace is without one.
func TestKoreanSetNamesItsKeysAndGlosses(t *testing.T) {
	set := shippedSet(t, "ko")
	raw, err := os.ReadFile(filepath.Join(koFixture, "ko-words", "dictionary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var words struct {
		Entries []struct {
			Written string            `json:"written"`
			Key     string            `json:"key"`
			Attrs   map[string]string `json:"attrs"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &words); err != nil {
		t.Fatal(err)
	}
	written, levels := map[string]string{}, map[string]string{}
	for _, e := range words.Entries {
		written[e.Key], levels[e.Key] = e.Written, e.Attrs["level"]
	}
	raw, err = os.ReadFile(filepath.Join(koFixture, "krdict-en", "glosses.json"))
	if err != nil {
		t.Fatal(err)
	}
	var glosses struct {
		Entries []struct {
			Key    string     `json:"key"`
			Senses [][]string `json:"senses"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &glosses); err != nil {
		t.Fatal(err)
	}
	meanings := map[string]bool{}
	for _, e := range glosses.Entries {
		meanings[e.Key] = len(e.Senses) > 0
	}
	glossesDe := map[string]string{}
	for _, w := range set.Words {
		if !strings.HasPrefix(w.Key, "krdict:") {
			t.Errorf("%s: key %q: want a ko-words key", w.Form, w.Key)
		}
		if form, ok := written[w.Key]; !ok {
			t.Errorf("%s: ko-words has no %s", w.Form, w.Key)
		} else if form != w.Form {
			t.Errorf("%s: %s is %s", w.Form, w.Key, form)
		}
		if w.Reading != "" {
			t.Errorf("%s: reading %q: a Korean word names its entry by key", w.Form, w.Reading)
		}
		if levels[w.Key] == "advanced" {
			t.Errorf("%s (%s): an advanced word", w.Form, w.Key)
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
		if !meanings[w.Key] {
			t.Errorf("%s: no meaning in krdict-en", w.Key)
		}
	}
}
