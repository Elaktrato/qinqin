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

// ptFixture is the cut of the Portuguese packs the Starter set is resolved against (testdata/pt, #748): pt-words is a
// remote pack, not repository content, so the test keeps every pt-words entry of a written form the set uses (each one
// the resolver could choose between: colher the noun and the verb, sumo the summit and the juice), with only its
// `grammar` and `variety` attrs (the tables are most of the size and no Starter test reads them), and those entries'
// meanings in enwiktionary-pt-en and dewiktionary-pt-de.
var ptFixture = filepath.Join("testdata", "pt")

// ptFixturePacks are the packs of the fixture, in import order: the language-only words first, then one meaning pack
// per language pair.
var ptFixturePacks = []struct{ dir, file string }{
	{"pt-words", "dictionary.json"},
	{"enwiktionary-pt-en", "glosses.json"},
	{"dewiktionary-pt-de", "glosses.json"},
}

// ptKeptAttrs are the pt-words attrs the fixture keeps: the grammar gives a noun its article, the variety says the
// word is not Brazilian.
var ptKeptAttrs = []string{"grammar", "variety"}

// TestWritePortugueseFixture rewrites testdata/pt from a build of the Portuguese packs (the portuguese-packs
// workflow's "portuguese-packs" artifact; QINQIN_PT_PACKS names the directory that holds pt-words,
// enwiktionary-pt-en and dewiktionary-pt-de). It runs only with the variable; read the diff after it ran.
func TestWritePortugueseFixture(t *testing.T) {
	src := os.Getenv("QINQIN_PT_PACKS")
	if src == "" {
		t.Skip("QINQIN_PT_PACKS is not set")
	}
	writeFixture(t, src, shippedSet(t, "pt"), ptFixture, ptFixturePacks, ptKeptAttrs)
}

// writeFixture writes the cut of a language's packs a Starter set is resolved against (testdata/pt, testdata/es): every
// entry of the first pack (the language-only words) whose written form the set uses, with only the attrs kept, then
// those entries' meanings in each meaning pack, one entry per line, and each pack's manifest as it is.
func writeFixture(t *testing.T, src string, set starter.Set, fixture string, packs []struct{ dir, file string }, keptAttrs []string) {
	t.Helper()
	forms := map[string]bool{}
	for _, w := range set.Words {
		forms[w.Form] = true
	}
	keys := map[string]bool{}
	for i, p := range packs {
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
			if i == 0 {
				written, _ := e["written"].(string)
				if !forms[written] {
					continue
				}
				keys[key] = true
				if attrs, ok := e["attrs"].(map[string]any); ok {
					for k := range attrs {
						if !slices.Contains(keptAttrs, k) {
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
		dir := filepath.Join(fixture, p.dir)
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

// ptArticle is the definite article the Starter front gives a noun of the set (#748), reviewed with the set
// (sets/REVIEW.md): o and a by gender, os and as for a plural-only noun (grammar-overrides.tsv marks óculos and
// calças). Every noun of the set has one; the web rule is apps/web/src/lib/starter/starter.ts withArticle.
func ptArticle(grammar string) string {
	var g struct {
		Pos    string `json:"pos"`
		Gender string `json:"gender"`
		Number string `json:"number"`
	}
	if json.Unmarshal([]byte(grammar), &g) != nil || g.Pos != "noun" {
		return ""
	}
	a := map[string]string{"m": "o", "f": "a"}[g.Gender]
	if a != "" && g.Number == "plural-only" {
		a += "s"
	}
	return a
}

// The Portuguese set (#748) names every word by its pt-words key and writes the form the key gives, promises the
// picture of that key, carries a German review gloss as well as the English one, each used once, and never names a
// Brazilian word or a spelling from before 1990. Every noun gets its article from its grammar (the Starter front
// shows "o gato", "os óculos"), and every word has a meaning in both meaning packs, so no Starter card of an English
// or a German Portuguese workspace is without one.
func TestPortugueseSetNamesItsKeysArticlesAndBothGlosses(t *testing.T) {
	set := shippedSet(t, "pt")
	raw, err := os.ReadFile(filepath.Join(ptFixture, "pt-words", "dictionary.json"))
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
	for _, p := range ptFixturePacks[1:] {
		raw, err := os.ReadFile(filepath.Join(ptFixture, p.dir, p.file))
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
	wantArticle := map[string]string{"óculos": "os", "calças": "as", "bebé": "o", "mãe": "a", "gato": "o"}
	glossesDe := map[string]string{}
	for _, w := range set.Words {
		head, pos, ok := strings.Cut(w.Key, "|")
		if !ok || w.Form != head {
			t.Errorf("%s: key %q: want the form the key gives", w.Form, w.Key)
		}
		if w.Reading != "" {
			t.Errorf("%s: reading %q: a Portuguese word names its entry by key, not by its IPA", w.Form, w.Reading)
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
			t.Errorf("%s: pt-words has no %s", w.Form, w.Key)
			continue
		}
		if v := a["variety"]; v == "BR" || v == "pre1990" {
			t.Errorf("%s: variety %s: the set teaches the words of Portugal (Portuguese plan §4)", w.Key, v)
		}
		article := ptArticle(a["grammar"])
		if strings.HasPrefix(pos, "noun") && article == "" {
			t.Errorf("%s: a noun without an article (grammar %s)", w.Key, a["grammar"])
		}
		if want, ok := wantArticle[w.Form]; ok && article != want {
			t.Errorf("%s: article %q, want %q", w.Form, article, want)
		}
		for _, p := range ptFixturePacks[1:] {
			if !meanings[p.dir][w.Key] {
				t.Errorf("%s: no meaning in %s", w.Key, p.dir)
			}
		}
	}
}
