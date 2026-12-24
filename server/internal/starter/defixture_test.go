package starter_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

// deFixture is the cut of the German packs the Starter set is resolved against (testdata/de): enwiktionary-de-en,
// dewiktionary-hr and de-hr-ai are remote packs, not repository content, so the test keeps every entry of a written
// form the set uses (each one the resolver could choose between), without its attrs (the inflection tables).
var deFixture = filepath.Join("testdata", "de")

// deFixturePacks are the packs of the fixture, in import order: the English meanings, then the Croatian ones (German
// Wiktionary, then the AI-written meanings of the frequent words it lacks).
var deFixturePacks = []struct{ dir, file string }{
	{"enwiktionary-de-en", "dictionary.json"},
	{"dewiktionary-hr", "dictionary.json"},
	{"de-hr-ai", "dictionary.json"},
}

// TestWriteGermanFixture rewrites testdata/de from the German packs (the release zips unpacked, or plugins/data after
// `go run ./tools/datapacks fetch -languages de -meanings hr`; QINQIN_DE_PACKS names the directory that holds the
// three packs). It runs only with the variable; read the diff after it ran.
func TestWriteGermanFixture(t *testing.T) {
	src := os.Getenv("QINQIN_DE_PACKS")
	if src == "" {
		t.Skip("QINQIN_DE_PACKS is not set")
	}
	forms := map[string]bool{}
	for _, w := range shippedSet(t, "de").Words {
		forms[w.Form] = true
	}
	for _, p := range deFixturePacks {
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
			delete(e, "attrs")
			var b bytes.Buffer
			enc := json.NewEncoder(&b)
			enc.SetEscapeHTML(false)
			if err := enc.Encode(e); err != nil {
				t.Fatal(err)
			}
			kept = append(kept, strings.TrimSuffix(b.String(), "\n"))
		}
		dir := filepath.Join(deFixture, p.dir)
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

// The German set names every word by its key, which is the form it writes (German entries are keyed by their written
// form, so the noun Essen and the verb essen stay apart), promises the picture of that key, carries an English and a
// Croatian review gloss (German is learnt with either) and no reading, uses each gloss once, and every word has a
// meaning in the English pack and in a Croatian one. Every noun (a capitalised form) has an article line in the English
// pack and in a Croatian one, and its first article, the one a Starter front shows (der Hund), is the same in every pack.
func TestGermanSetNamesItsKeysArticlesAndBothMeanings(t *testing.T) {
	set := shippedSet(t, "de")
	type line struct {
		Written  string   `json:"written"`
		Glosses  []string `json:"glosses"`
		Readings []struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"readings"`
	}
	meaning := map[string]map[string]bool{}
	article := map[string]map[string]bool{}
	lined := map[string]map[string]bool{} // pack -> forms with an article line
	for _, p := range deFixturePacks {
		raw, err := os.ReadFile(filepath.Join(deFixture, p.dir, p.file))
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			Entries []line `json:"entries"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatal(err)
		}
		meaning[p.dir] = map[string]bool{}
		lined[p.dir] = map[string]bool{}
		for _, e := range body.Entries {
			if len(e.Glosses) > 0 {
				meaning[p.dir][e.Written] = true
			}
			for _, r := range e.Readings {
				if r.Type != "article" {
					continue
				}
				// The web's articlesOf: the line's head split on "/", its first part that is der, die or das.
				head, _, _ := strings.Cut(strings.TrimSpace(r.Value), " ")
				first := ""
				for _, a := range strings.Split(strings.ToLower(head), "/") {
					if a == "der" || a == "die" || a == "das" {
						first = a
						break
					}
				}
				// Only the form's first line with an article: the entry keeps its readings in line order, so the
				// first line's article reading is the one a Starter front shows (a later meaning of a homograph, das
				// Tee the golf tee, carries its own line).
				if !lined[p.dir][e.Written] {
					if article[e.Written] == nil {
						article[e.Written] = map[string]bool{}
					}
					article[e.Written][first] = true
				}
				lined[p.dir][e.Written] = true
				break
			}
		}
	}
	glosses, glossesHr := map[string]string{}, map[string]string{}
	for _, w := range set.Words {
		if w.Key != w.Form || w.Picture.Target != w.Key {
			t.Errorf("%s: key %q, picture target %q: want the form", w.Form, w.Key, w.Picture.Target)
		}
		if w.Reading != "" || w.GlossDe != "" {
			t.Errorf("%s: a German word has no reading and no German gloss", w.Form)
		}
		if w.Gloss == "" || w.GlossHr == "" {
			t.Errorf("%s: wants an English and a Croatian gloss", w.Form)
		}
		if prev, ok := glosses[w.Gloss]; ok {
			t.Errorf("%s and %s share the gloss %q", prev, w.Form, w.Gloss)
		}
		glosses[w.Gloss] = w.Form
		if prev, ok := glossesHr[w.GlossHr]; ok {
			t.Errorf("%s and %s share the Croatian gloss %q", prev, w.Form, w.GlossHr)
		}
		glossesHr[w.GlossHr] = w.Form
		if !meaning["enwiktionary-de-en"][w.Form] {
			t.Errorf("%s: no English meaning", w.Form)
		}
		if !meaning["dewiktionary-hr"][w.Form] && !meaning["de-hr-ai"][w.Form] {
			t.Errorf("%s: no Croatian meaning", w.Form)
		}
		if !unicode.IsUpper([]rune(w.Form)[0]) {
			continue
		}
		if len(article[w.Form]) != 1 || article[w.Form][""] {
			t.Errorf("%s: first articles %v, want one of der, die, das", w.Form, article[w.Form])
		}
		// A workspace may have only the English or only the Croatian meanings installed: each must give the article.
		if !lined["enwiktionary-de-en"][w.Form] || (!lined["dewiktionary-hr"][w.Form] && !lined["de-hr-ai"][w.Form]) {
			t.Errorf("%s: wants an article line in the English pack and in a Croatian one", w.Form)
		}
	}
}
