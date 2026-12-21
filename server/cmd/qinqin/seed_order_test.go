package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/strokes"
)

// seedOrder is the seed order the owner pinned for #192: dictionaries first
// (the other packs refer to their entries), then frequency, levels,
// sentences, grammar, audio, components, strokes, lemma-rules, theme,
// font and images (appended last by #216, so no other type moved), then course (appended by #221), origins (appended by #230), pitch (appended by #182), speech (appended by the natural voice), glyph-forms (appended by #312), lemma-forms (appended by #716) and decks (appended by #726); within a type, path order. It is written out here on purpose, not
// read from the pack-type table: a change of the table's order must fail
// this test.
var seedOrder = []string{
	"dictionary", "frequency", "levels", "sentences", "grammar", "audio",
	"components", "strokes", "lemma-rules", "theme", "font", "images", "course", "origins", "pitch", "speech", "glyph-forms", "lemma-forms", "decks",
}

// writeOrderPack writes a pack directory root/dir from its files.
func writeOrderPack(t *testing.T, root, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(root, dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// One pack of every type in one root, their directories named so that path
// order is the reverse of the type order: only the type order can put the
// seed log in the pinned order. Two types have two packs each, which pins
// path order within a type.
func TestSeedOrderIsPinned(t *testing.T) {
	sqlDB, _ := openTestDB(t)
	root := smallPacks(t) // es-demo, ja-mini, zh-mini dictionaries; hsk-mini, jlpt-mini levels
	manifest := func(id, typ, lang, format string) string {
		l := `"language":"` + lang + `",`
		if lang == "" {
			l = ""
		}
		return `{"id":"` + id + `","name":"` + id + `","version":"1","type":"` + typ + `",` + l +
			`"license":"CC0-1.0","attribution":"Qinqin test fixtures","format":"` + format + `"}`
	}
	slice := "wOF2\x00\x01\x00\x00order"
	sum := sha256.Sum256([]byte(slice))
	sha := hex.EncodeToString(sum[:])
	writeOrderPack(t, root, "a-font", map[string]string{
		"manifest.json": manifest("order-font", "font", "", "font-slices"),
		"faces.json": `{"version":1,"faces":[{"face":"serif","script":"Hant","original":"Test Serif","weight":"400","style":"normal",
			"slices":[{"file":"slices/` + sha + `.woff2","unicodeRange":"U+4E00-9FFF"}]}]}`,
		"slices/" + sha + ".woff2": slice,
	})
	writeOrderPack(t, root, "a-images", map[string]string{
		"manifest.json":  `{"id":"order-images","name":"order-images","version":"1","type":"images","languages":["zh"],"license":"CC0-1.0","attribution":"Qinqin test fixtures","format":"images-svg"}`,
		"pictures.tsv":   "concept\tfile\tlabel\tcredit\nA\tpictures/A.svg\ta\tb\n",
		"pictures/A.svg": `<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>`,
		"map.tsv":        "language\ttarget\tsense\tconcept\tscore\tbasis\tnote\nzh\t好\t0\tA\t90\tname\t\n",
	})
	writeOrderPack(t, root, "0-course", map[string]string{
		"manifest.json": manifest("order-course", "course", "zh", "course-json"),
		"course.json":   `{"version":1,"language":"zh","title":{"en":"C"},"sections":[{"id":"s","level":1,"title":{"en":"S"},"units":[{"id":"u","title":{"en":"U"}}]}]}`,
	})
	writeOrderPack(t, root, "0-origins", map[string]string{
		"manifest.json": manifest("order-origins", "origins", "zh", "origins-jsonl"),
		"origins.jsonl": `{"char":"日","kind":"pictogram","text":"Pictogram – the sun."}` + "\n",
	})
	writeOrderPack(t, root, "0-glyph-forms", map[string]string{
		"manifest.json": `{"id":"order-glyph-forms","name":"order-glyph-forms","version":"1","type":"glyph-forms","license":"Per file",` +
			`"attribution":"Qinqin test fixtures","format":"glyph-forms-svg"}`,
		"forms.tsv": "char\tscript\tfile\tof\tauthor\tlicense\tpage\trevised\n" +
			"日\toracle\tforms/65e5-oracle.svg\t日\tSomeone\tPublic domain\thttps://commons.wikimedia.org/wiki/File:%E6%97%A5-oracle.svg\t2024-05-01T12:00:00Z\n",
		"forms/65e5-oracle.svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0L5 5"/></svg>`,
	})
	writeOrderPack(t, root, "0-lemma-forms", map[string]string{
		"manifest.json": manifest("order-lemma-forms", "lemma-forms", "ru", "forms-tsv"),
		"forms.tsv":     "книги\tкнига\tnoun\tNOUN,plur,nomn\n",
	})
	writeOrderPack(t, root, "0-decks", map[string]string{
		"manifest.json": manifest("order-decks", "decks", "zh", "decks-json"),
		"decks.json":    `{"version":1,"language":"zh","decks":[{"id":"d","title":{"en":"D"},"entries":[{"form":"好"}]}]}`,
	})
	writeOrderPack(t, root, "0-pitch", map[string]string{
		"manifest.json": manifest("order-pitch", "pitch", "ja", "pitch-tsv"),
		"pitch.tsv":     "橋\tはし\t2\n",
	})
	speechFiles := map[string]string{"m.onnx": "model", "f.bin": "female", "m.bin": "male", "tokenizer.json": "{}"}
	shaOf := func(body string) string { s := sha256.Sum256([]byte(body)); return hex.EncodeToString(s[:]) }
	speech := map[string]string{
		"manifest.json": `{"id":"order-speech","name":"order-speech","version":"1","type":"speech","language":"zh",
			"license":"CC0-1.0","attribution":"Qinqin test fixtures","format":"kokoro-onnx-1","files":[
			{"name":"m.onnx","role":"model","bytes":5,"sha256":"` + shaOf("model") + `"},
			{"name":"f.bin","role":"voice","voice":"female","bytes":6,"sha256":"` + shaOf("female") + `"},
			{"name":"m.bin","role":"voice","voice":"male","bytes":4,"sha256":"` + shaOf("male") + `"},
			{"name":"tokenizer.json","role":"tokenizer","bytes":2,"sha256":"` + shaOf("{}") + `"}]}`,
	}
	for name, body := range speechFiles {
		speech[name] = body
	}
	writeOrderPack(t, root, "0-speech", speech)
	writeOrderPack(t, root, "b-theme", map[string]string{
		"manifest.json": manifest("order-theme", "theme", "", "themes-json"),
		"themes.json": `[{"id":"order-dark","name":"Order dark","scheme":"dark",
 "colors":{"chrome":"#11111b","panel":"#1e1e2e","raised":"#313244","line":"#45475a","text":"#cdd6f4","muted":"#a6adc8",
  "good":"#a6e3a1","warn":"#f9e2af","bad":"#f38ba8","gradeAgain":"#f38ba8","gradeHard":"#fab387","gradeGood":"#a6e3a1","gradeEasy":"#89b4fa"},
 "accents":{"mauve":"#cba6f7"},"defaultAccent":"mauve"}]`,
	})
	writeOrderPack(t, root, "c-lemma", map[string]string{
		"manifest.json": manifest("order-lemma", "lemma-rules", "es", "rules-json"),
		"rules.json":    lemmaTable("es", "1"),
	})
	writeOrderPack(t, root, "d-strokes", map[string]string{
		"manifest.json": `{"id":"order-strokes","name":"order-strokes","version":"1","type":"strokes","languages":["zh"],
			"license":"CC0-1.0","attribution":"Qinqin test fixtures","format":"hanzi-writer-jsonl-gz"}`,
	})
	if err := os.Rename(filepath.Join(writeStrokesPack(t, t.TempDir()), strokes.DataFile), filepath.Join(root, "d-strokes", strokes.DataFile)); err != nil {
		t.Fatal(err)
	}
	writeOrderPack(t, root, "e-components", map[string]string{
		"manifest.json":  manifest("order-components", "components", "zh", "components-tsv"),
		"components.tsv": "好\t女 子\n",
	})
	audioPackDir(t, root, "f-audio")
	copyTree(t, grammarFixture, filepath.Join(root, "g-grammar"))
	copyTree(t, "../../internal/sentences/testdata/zh-mini", filepath.Join(root, "h-sentences"))
	writeFreqPack(t, root, "i-frequency", "学校,がっこう,1\n")
	// A second dictionary, by path before the others.
	writeOrderPack(t, root, "0-dictionary", map[string]string{
		"manifest.json":   manifest("order-dictionary", "dictionary", "es", "json"),
		"dictionary.json": `{"entries":[{"written":"agua","kind":"word","readings":[{"type":"latin","value":"agua"}],"glosses":["water"]}]}`,
	})

	// #373: a glosses-json dictionary attaches to the other dictionaries'
	// words, so it imports after them, whatever its path.
	writeOrderPack(t, root, "0-glosses", map[string]string{
		"manifest.json": manifest("order-glosses", "dictionary", "ja", "glosses-json"),
		"glosses.json":  `{"entries":[{"word":"学校","reading":"がっこう","glosses":["school"]}]}`,
	})

	var out strings.Builder
	if err := seed(context.Background(), sqlDB, t.TempDir(), []string{root}, &out); err != nil {
		t.Fatalf("seed: %v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "order-glosses  dictionary 1 entries, 1 senses\n") {
		t.Errorf("the glosses dictionary did not attach to 学校:\n%s", out.String())
	}
	var got []string
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && slices.Contains(seedOrder, f[1]) {
			got = append(got, f[0]+" "+f[1])
		}
	}
	want := []string{
		"order-dictionary dictionary", "es-demo dictionary", "ja-mini dictionary", "zh-mini dictionary", "order-glosses dictionary",
		"i-frequency frequency",
		"hsk-mini levels", "jlpt-mini levels",
		"zh-mini sentences",
		"zh-grammar-mini grammar",
		"f-audio audio",
		"order-components components",
		"order-strokes strokes",
		"order-lemma lemma-rules",
		"order-theme theme",
		"order-font font",
		"order-images images",
		"order-course course",
		"order-origins origins",
		"order-pitch pitch",
		"order-speech speech",
		"order-glyph-forms glyph-forms",
		"order-lemma-forms lemma-forms",
		"order-decks decks",
	}
	if !slices.Equal(got, want) {
		t.Errorf("seed order\n%s\nwant\n%s\nfull output:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"), out.String())
	}
	// The pinned list names every type, in the order the lines show.
	var types []string
	for _, w := range want {
		if typ := strings.Fields(w)[1]; !slices.Contains(types, typ) {
			types = append(types, typ)
		}
	}
	if !slices.Equal(types, seedOrder) {
		t.Errorf("types in the pinned lines %v, want %v", types, seedOrder)
	}
	for i, typ := range seedOrder {
		if importRank(typ) != i {
			t.Errorf("importRank(%s) = %d, want %d", typ, importRank(typ), i)
		}
	}
}

// With several roots, a type's packs are in the order of their full paths,
// not in the order the roots are given: the second root's pack, whose path
// sorts first, imports first.
func TestSeedOrderAcrossRootsIsByPath(t *testing.T) {
	sqlDB, _ := openTestDB(t)
	parent := t.TempDir()
	dict := func(root, dir, id string) {
		writeOrderPack(t, filepath.Join(parent, root), dir, map[string]string{
			"manifest.json": `{"id":"` + id + `","name":"` + id + `","version":"1","type":"dictionary","language":"es",
				"license":"CC0-1.0","attribution":"Qinqin test fixtures","format":"json"}`,
			"dictionary.json": `{"entries":[{"written":"agua","kind":"word","readings":[{"type":"latin","value":"agua"}],"glosses":["water"]}]}`,
		})
	}
	dict("z-root", "a-dict", "from-z-root")
	dict("a-root", "z-dict", "from-a-root")
	writeFreqPack(t, filepath.Join(parent, "a-root"), "a-frequency", "agua,,1\n")
	var out strings.Builder
	roots := []string{filepath.Join(parent, "z-root"), filepath.Join(parent, "a-root")}
	if err := seed(context.Background(), sqlDB, t.TempDir(), roots, &out); err != nil {
		t.Fatalf("seed: %v\n%s", err, out.String())
	}
	var got []string
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if f := strings.Fields(line); len(f) >= 2 && slices.Contains(seedOrder, f[1]) {
			got = append(got, f[0])
		}
	}
	if want := []string{"from-a-root", "from-z-root", "a-frequency"}; !slices.Equal(got, want) {
		t.Errorf("seed order %v, want %v\n%s", got, want, out.String())
	}
}
