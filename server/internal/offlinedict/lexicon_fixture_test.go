package offlinedict

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/pinyin"
)

// The small lexicon the device-side fixtures run on (search.json, longest-match.json): a Chinese and a Japanese
// server dictionary written with the lexicon store, so their offline files carry exactly what an import would. The
// web installs the same lines into its device database and must answer as the server functions do.

func init() {
	lang.Register(lang.Zh{})
	lang.Register(lang.Ja{})
}

const (
	fixtureZhDict = 1
	fixtureJaDict = 2
)

type fxForm struct {
	text  string
	flags []string
}

type lexSense struct {
	pos, tags, glosses []string
}

type fxEntry struct {
	lang, kind, key string
	pri             int
	uk              bool
	forms           []fxForm
	readings        [][2]string // type, value; plain is the language pack's NormalizeReading
	senses          []lexSense
}

func fxF(text string, flags ...string) fxForm { return fxForm{text: text, flags: flags} }

func fxS(pos string, glosses ...string) lexSense {
	var p []string
	if pos != "" {
		p = []string{pos}
	}
	return lexSense{pos: p, glosses: glosses}
}

func fxST(pos, tag string, glosses ...string) lexSense {
	out := fxS(pos, glosses...)
	out.tags = []string{tag}
	return out
}

func zhWord(key, form, py string, pri int, glosses ...string) fxEntry {
	bopo, err := pinyin.ToBopomofo(py)
	if err != nil {
		panic(err)
	}
	return fxEntry{lang: "zh", kind: "word", key: key, pri: pri, forms: []fxForm{fxF(form)},
		readings: [][2]string{{"pinyin", py}, {"bopomofo", bopo}}, senses: []lexSense{fxS("", glosses...)}}
}

func jaWord(key string, pri int, uk bool, forms []fxForm, kana string, senses ...lexSense) fxEntry {
	return fxEntry{lang: "ja", kind: "word", key: key, pri: pri, uk: uk, forms: forms, readings: [][2]string{{"kana", kana}}, senses: senses}
}

func fxForms(fs ...fxForm) []fxForm { return fs }

// fixtureLexicon lists the entries, in id order (the store assigns ids 1, 2, ... in this order).
func fixtureLexicon() []fxEntry {
	zhChar := zhWord("c:中", "中", "zhōng", 0, "middle", "centre")
	zhChar.kind = "character"
	trad := zhWord("w:书店", "书店", "shū diàn", 0, "bookstore")
	trad.forms = append(trad.forms, fxF("書店", "trad"))
	// CC-CEDICT's erhua: the importer keeps "na3 r5" as written (ToMarked refuses r5), with no bopomofo.
	erhua := fxEntry{lang: "zh", kind: "word", key: "w:哪儿", forms: []fxForm{fxF("哪儿")},
		readings: [][2]string{{"pinyin", "na3 r5"}}, senses: []lexSense{fxS("", "where")}}
	kanji := fxEntry{lang: "ja", kind: "character", key: "k:食", forms: fxForms(fxF("食")),
		readings: [][2]string{{"on", "ショク"}, {"kun", "た.べる"}}, senses: []lexSense{fxS("", "eat", "food")}}
	return []fxEntry{
		zhWord("w:中国", "中国", "zhōng guó", 20, "China"),
		zhChar,
		zhWord("w:中国人", "中国人", "zhōng guó rén", 0, "Chinese person"),
		zhWord("w:钟", "钟", "zhōng", 0, "clock", "bell"),
		zhWord("w:好", "好", "hǎo", 50, "good", "well"),
		zhWord("w:号", "号", "hào", 0, "number", "day of a month"),
		trad,
		zhWord("w:书", "书", "shū", 40, "book", "letter"),
		zhWord("w:图书馆", "图书馆", "tú shū guǎn", 0, "library"),
		zhWord("w:女儿", "女儿", "nǚ ér", 0, "daughter"),
		zhWord("w:人", "人", "rén", 60, "person", "people"),
		zhWord("w:中文", "中文", "Zhōng wén", 30, "Chinese language"),

		jaWord("j:食べる", 92, false, fxForms(fxF("食べる")), "たべる", fxS("v1", "to eat")),
		jaWord("j:食べ物", 60, false, fxForms(fxF("食べ物")), "たべもの", fxS("n", "food")),
		jaWord("j:東京", 60, false, fxForms(fxF("東京")), "とうきょう", fxS("n", "Tokyo")),
		jaWord("j:コーヒー", 60, false, nil, "コーヒー", fxS("n", "coffee")),
		jaWord("j:今日は", 60, true, fxForms(fxF("今日は")), "こんにちは", fxST("exp", "uk", "hello", "good day")),
		jaWord("j:本", 92, false, fxForms(fxF("本")), "ほん", fxS("n", "book")),
		jaWord("j:本屋", 60, false, fxForms(fxF("本屋")), "ほんや", fxS("n", "bookstore", "bookshop")),
		jaWord("j:新聞", 92, false, fxForms(fxF("新聞")), "しんぶん", fxS("n", "newspaper")),
		jaWord("j:先輩", 60, false, fxForms(fxF("先輩")), "せんぱい", fxS("n", "senior (at work or school)")),
		jaWord("j:為る", 92, true, fxForms(fxF("為る", "rK")), "する", fxST("vs-i", "uk", "to do")),
		jaWord("j:勉強", 92, false, fxForms(fxF("勉強")), "べんきょう", lexSense{pos: []string{"n", "vs"}, glosses: []string{"study"}}),
		jaWord("j:高い", 92, false, fxForms(fxF("高い")), "たかい", fxS("adj-i", "high", "expensive")),
		jaWord("j:飲む", 92, false, fxForms(fxF("飲む")), "のむ", fxS("v5m", "to drink")),
		jaWord("j:見る", 92, false, fxForms(fxF("見る")), "みる", fxS("v1", "to see", "to look")),
		jaWord("j:雨", 92, false, fxForms(fxF("雨")), "あめ", fxS("n", "rain")),
		jaWord("j:飴", 60, false, fxForms(fxF("飴")), "あめ", fxS("n", "candy")),
		jaWord("j:アメ", 0, false, nil, "アメ", fxS("n", "America (abbr.)")),
		jaWord("j:来る", 92, false, fxForms(fxF("来る")), "くる", fxS("vk", "to come")),
		jaWord("j:を", 92, true, fxForms(fxF("乎", "oK")), "を", fxST("prt", "uk", "object marker")),
		jaWord("j:仕事", 92, false, fxForms(fxF("仕事")), "しごと", fxS("n", "work", "job")),
		jaWord("j:電話", 92, false, fxForms(fxF("電話")), "でんわ", lexSense{pos: []string{"n", "vs"}, glosses: []string{"telephone"}}),
		kanji,
		// Appended after the ja entries so their ids stay: the tone ranking cases (contract 195).
		zhWord("w:我们", "我们", "wǒ men", 70, "we", "us"),
		zhWord("w:拿", "拿", "ná", 60, "to take"),
		zhWord("w:哪", "哪", "nǎ", 0, "which"),
		erhua,
	}
}

// fixtureWorld writes the fixture lexicon into a new world and builds both offline files (revision 1); the map
// holds each file's lines by subject.
func fixtureWorld(t *testing.T) (*world, map[string][]string) {
	t.Helper()
	w := newWorld(t)
	w.dictionary(fixtureZhDict, "zh-fixture", "zh", "server", 0)
	w.dictionary(fixtureJaDict, "ja-fixture", "ja", "server", 0)
	store := lexicon.Store{DB: w.db}
	for i, e := range fixtureLexicon() {
		le := &lexicon.Entry{Language: e.lang, Kind: e.kind, Key: e.key, Pri: e.pri, UK: e.uk}
		p := lang.For(e.lang)
		for _, fm := range e.forms {
			le.Forms = append(le.Forms, lexicon.Form{Text: fm.text, Flags: fm.flags})
		}
		for _, r := range e.readings {
			le.Readings = append(le.Readings, lexicon.Reading{Type: r[0], Value: r[1], Plain: p.NormalizeReading(r[0], r[1])})
		}
		for _, sn := range e.senses {
			le.Senses = append(le.Senses, lexicon.Sense{POS: sn.pos, Tags: sn.tags, Glosses: sn.glosses})
		}
		dict := int64(fixtureZhDict)
		if e.lang == "ja" {
			dict = fixtureJaDict
		}
		id, err := store.Put(context.Background(), le, dict)
		if err != nil {
			t.Fatal(err)
		}
		if id != int64(i+1) {
			t.Fatalf("entry %s has id %d, want %d", e.key, id, i+1)
		}
	}
	lines := map[string][]string{}
	for _, d := range []int64{fixtureZhDict, fixtureJaDict} {
		sub := dictionarySubject(d)
		w.build(sub)
		lines[sub.String()] = w.lines(sub, 1)
	}
	return w, lines
}

// fixtureDictionaries is the dictionaries member of a device fixture: id, language and the file's lines.
func fixtureDictionaries(lines map[string][]string) []map[string]any {
	return []map[string]any{
		{"id": fixtureZhDict, "language": "zh", "lines": lines[dictionarySubject(fixtureZhDict).String()]},
		{"id": fixtureJaDict, "language": "ja", "lines": lines[dictionarySubject(fixtureJaDict).String()]},
	}
}

// checkFixture writes v to the fixture file when env is "1", else compares it with the committed file.
func checkFixture(t *testing.T, name, env string, v any) {
	t.Helper()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	if os.Getenv(env) == "1" {
		if err := os.WriteFile(fixtures+name, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	committed, err := os.ReadFile(fixtures + name)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(committed, raw) {
		t.Errorf("%s differs from what the server functions give (%s=1 rewrites it)", name, env)
	}
}
