package offlinedict

import (
	"context"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
)

// docs/contracts/offline/search.json: the device's search (apps/web/src/lib/offline/search.ts) against the server's.
// plain holds SearchPlain cases produced by the language packs; cases are searches over the fixture lexicon with the
// hits lexicon.Store.Search gives ([id, source], best first). A case whose offline member is set is one where the
// device's whole-word prefix gloss tier (owner ruling 4) answers differently, by design: offline is what it answers.
// UPDATE_OFFLINE_SEARCH_FIXTURE=1 rewrites the file.

type searchCase struct {
	Name    string   `json:"name"`
	Lang    string   `json:"lang"`
	Query   string   `json:"query"`
	Kind    string   `json:"kind,omitempty"`
	Limit   int      `json:"limit,omitempty"`
	Expect  [][]any  `json:"expect"`
	Offline *[][]any `json:"offline,omitempty"`
}

var plainQueries = map[string][]string{
	"zh": {"zhongguo", "Zhōng Guó", "zhong1 guo2", "ZHONG", "nǚ'ér", "nü3", "nu:3", "lv4", "Xī'ān", "ê", "hǎo ", "", "ㄓㄨㄥ", "中国", "abc123", "zhōngwén"},
	"ja": {"taberu", "TABERU", "たべる", "タベル", "コーヒー", "koohii", "kōhī", "toukyou", "Tōkyō", "kitte", "matcha", "kanpai", "kampai", "shin'ya",
		"shinya", "nyuu", "konnichiwa", "KONBANWA", "konnichiha", "ﾄｳｷｮｳ", "まな.ぶ", "abc123", "", "n", "nn", "tsu", "fu", "ja", "wo", "di", "vu",
		"sempai", "senpai", "x", "  hon  ", "東京", "hon'ya", "chotto", "kyou", "ryokou", "fa"},
	"es": {"Árbol", "CASA", "niño"},
	"de": {"Haus", "STRASSE", "schön"},
	"ru": {"Молоко́", "ЕЩЁ", "за́мок", "ѐлка", "пя̀тидесятиле́тний"},
}

// spellingQueries are the written spellings cases (lang.WrittenSpellings, lang.WrittenPrefixes) per language.
var spellingQueries = map[string][]string{
	"de": {"haus", "Haus", "HAUS", "h", "Strasse", "straße", "schoen", "Fussgaenger", "aerger", "Ueberfall", "das Haus", "", "fussgaengerue", "schluesselstoessel", "İstanbul", "ΟΔΟΣ"},
	"es": {"casa", "Árbol"},
	"zh": {"zhong"},
	"ja": {"taberu"},
	"fr": {"maison"},
	"ru": {"еще", "ещё", "молоко́", "Москва", "ЁЛКА", "елка", "е", "ещё́", "перемещение", "все"},
}

var searchQueries = []searchCase{
	{Name: "zh: an exact written form", Lang: "zh", Query: "中国"},
	{Name: "zh: toneless pinyin, exact then prefix", Lang: "zh", Query: "zhongguo"},
	{Name: "zh: one syllable: exact readings by rank, then longer ones", Lang: "zh", Query: "zhong"},
	{Name: "zh: tone marks and capitals normalise", Lang: "zh", Query: "Zhōng"},
	{Name: "zh: tone numbers normalise", Lang: "zh", Query: "zhong1guo2"},
	{Name: "zh: ü written v", Lang: "zh", Query: "nv"},
	{Name: "zh: a tone ranks the readings with it first", Lang: "zh", Query: "hao4"},
	{Name: "zh: a tone mark ranks the same", Lang: "zh", Query: "hào"},
	{Name: "zh: a toned syllable then an open one, exact and prefix", Lang: "zh", Query: "zhong1guo"},
	{Name: "zh: a tone no reading has ranks as a toneless query", Lang: "zh", Query: "zhong4"},
	{Name: "zh: a syllable without a tone takes any", Lang: "zh", Query: "nv3er"},
	{Name: "zh: tone 5 is the neutral tone", Lang: "zh", Query: "wo3men5"},
	{Name: "zh: tone 0 is the neutral tone too", Lang: "zh", Query: "wo3men0"},
	{Name: "zh: a tone ranks an erhua reading in the prefix tier", Lang: "zh", Query: "na3"},
	{Name: "zh: the same syllables without a tone rank by priority", Lang: "zh", Query: "na"},
	{Name: "zh: marks run together need no split", Lang: "zh", Query: "nǎr"},
	{Name: "zh: u: is ü", Lang: "zh", Query: "nu:3"},
	{Name: "zh: bopomofo prefix", Lang: "zh", Query: "ㄓㄨㄥ"},
	{Name: "zh: a traditional form", Lang: "zh", Query: "書店"},
	{Name: "zh: kind character", Lang: "zh", Query: "zhong", Kind: "character"},
	{Name: "zh: kind word", Lang: "zh", Query: "zhong", Kind: "word"},
	{Name: "zh: a limit", Lang: "zh", Query: "zhong", Limit: 2},
	{Name: "zh: a gloss word", Lang: "zh", Query: "book"},
	{Name: "zh: a gloss word prefix", Lang: "zh", Query: "Chin"},
	{Name: "zh: a gloss of two words", Lang: "zh", Query: "Chinese person"},
	{Name: "zh: a gloss substring inside a word (the device finds none)", Lang: "zh", Query: "ookstore"},
	{Name: "zh: nothing", Lang: "zh", Query: "xyzzy"},
	{Name: "ja: an exact written form", Lang: "ja", Query: "食べる"},
	{Name: "ja: kana reading", Lang: "ja", Query: "たべる"},
	{Name: "ja: katakana folds to hiragana", Lang: "ja", Query: "タベ"},
	{Name: "ja: romaji", Lang: "ja", Query: "taberu"},
	{Name: "ja: romaji prefix", Lang: "ja", Query: "tabe"},
	{Name: "ja: a long vowel mark matches spelled out", Lang: "ja", Query: "koohii"},
	{Name: "ja: konnichiwa", Lang: "ja", Query: "konnichiwa"},
	{Name: "ja: hon: exact before prefix", Lang: "ja", Query: "hon"},
	{Name: "ja: m before p", Lang: "ja", Query: "sempai"},
	{Name: "ja: one reading, three entries: by rank", Lang: "ja", Query: "あめ"},
	{Name: "ja: a kanji's kun reading", Lang: "ja", Query: "た.べる"},
	{Name: "ja: a gloss word", Lang: "ja", Query: "drink"},
	{Name: "ja: a gloss phrase", Lang: "ja", Query: "to see"},
	{Name: "ja: a gloss prefix of several words", Lang: "ja", Query: "book"},
	{Name: "ja: a gloss substring inside a word (the device finds none)", Lang: "ja", Query: "ink"},
	{Name: "ja: kind character", Lang: "ja", Query: "食", Kind: "character"},
	{Name: "de: an exact written form", Lang: "de", Query: "Haus"},
	{Name: "de: lower case finds the capitalised noun", Lang: "de", Query: "haus"},
	{Name: "de: the form as typed before its other case", Lang: "de", Query: "weg"},
	{Name: "de: capitalised finds the lower-case word", Lang: "de", Query: "Weg"},
	{Name: "de: ss for ß", Lang: "de", Query: "Strasse"},
	{Name: "de: ae, oe, ue for the umlauts", Lang: "de", Query: "fussgaenger"},
	{Name: "de: a capital umlaut spelled out", Lang: "de", Query: "aerger"},
	{Name: "de: a prefix, the shortest forms first", Lang: "de", Query: "hau"},
	{Name: "de: one letter is no prefix", Lang: "de", Query: "h"},
	{Name: "de: an article line reading", Lang: "de", Query: "das Haus"},
	{Name: "de: a gloss word", Lang: "de", Query: "kuća"},
	{Name: "ru: an exact written form", Lang: "ru", Query: "молоко"},
	{Name: "ru: a stressed query finds the form", Lang: "ru", Query: "молоко́"},
	{Name: "ru: capitalised finds the lower-case word", Lang: "ru", Query: "Молоко"},
	{Name: "ru: е for ё finds the ё form", Lang: "ru", Query: "еще"},
	{Name: "ru: the form as typed before its ё spelling", Lang: "ru", Query: "все"},
	{Name: "ru: ё typed finds the е form after it", Lang: "ru", Query: "всё"},
	{Name: "ru: homographs, both, by rank", Lang: "ru", Query: "замок"},
	{Name: "ru: a stressed homograph finds both forms", Lang: "ru", Query: "замо́к"},
	{Name: "ru: a prefix with е for ё", Lang: "ru", Query: "ел"},
	{Name: "ru: a gloss word", Lang: "ru", Query: "milk"},
}

// offlineDiffers are the device answers of the cases its gloss tier answers differently (owner ruling 4).
var offlineDiffers = map[string][][]any{
	"zh: a gloss substring inside a word (the device finds none)": {},
	"ja: a gloss substring inside a word (the device finds none)": {},
	// telephone holds "hon" inside a word: the server's gloss tier adds 電話.
	"ja: hon: exact before prefix": {{18, "kana"}, {19, "kana"}},
	// China holds "na" inside a word: the server's gloss tier adds 中国.
	"zh: the same syllables without a tone rank by priority": {{36, "pinyin"}, {37, "pinyin"}, {38, "pinyin"}},
}

func TestSearchFixture(t *testing.T) {
	w, lines := fixtureWorld(t)
	addGermanFixture(t, w, lines)
	addRussianFixture(t, w, lines)
	store := lexicon.Store{DB: w.db}
	var plains []map[string]string
	for _, l := range []string{"zh", "ja", "es", "de", "ru"} {
		for _, q := range plainQueries[l] {
			plains = append(plains, map[string]string{"lang": l, "query": q, "plain": lang.For(l).SearchPlain(q)})
		}
	}
	spellings := []map[string]any{}
	for _, l := range []string{"de", "es", "zh", "ja", "fr", "ru"} {
		for _, q := range spellingQueries[l] {
			sp, pre := lang.WrittenSpellings(l, q), lang.WrittenPrefixes(l, q)
			if sp == nil {
				sp = []string{}
			}
			if pre == nil {
				pre = []string{}
			}
			spellings = append(spellings, map[string]any{"lang": l, "query": q, "spellings": sp, "prefixes": pre})
		}
	}
	cases := make([]searchCase, 0, len(searchQueries))
	for _, c := range searchQueries {
		hits, err := store.Search(context.Background(), lexicon.SearchQuery{Text: c.Query, Lang: c.Lang, Kind: c.Kind, Limit: c.Limit})
		if err != nil {
			t.Fatal(err)
		}
		c.Expect = [][]any{}
		for _, h := range hits {
			c.Expect = append(c.Expect, []any{h.Entry.ID, h.Source})
		}
		if off, ok := offlineDiffers[c.Name]; ok {
			if len(c.Expect) == 0 {
				t.Errorf("%s: the server finds nothing either", c.Name)
			}
			if off == nil {
				off = [][]any{}
			}
			c.Offline = &off
		}
		cases = append(cases, c)
	}
	checkFixture(t, "search.json", "UPDATE_OFFLINE_SEARCH_FIXTURE", map[string]any{
		"version": 1,
		"rule":    "offline/search",
		"_doc": "The device's search over the kept dictionaries (README.md, Device search) against the server's GET /api/search " +
			"(lexicon.Store.Search). plain: the query normalisation of each language pack (SearchPlain; generic: lower case, in Russian also without stress marks and ё as е: " +
			"languages/stress.json). " +
			"dictionaries: the offline files of a small lexicon (every line, revision 1). cases: a search and its hits [entryId, source] " +
			"best first; offline, when present, is the device's answer where its whole-word prefix gloss tier differs by design " +
			"(owner ruling 4). spellings: the other written spellings an alphabetic language's query tries after the form as typed " +
			"(lang.WrittenSpellings: lower case, capitalised, in German ae/oe/ue/ss as ä/ö/ü/ß and ß as ss, in Russian without stress " +
			"marks and each е also as ё and ё as е) and the spellings whose " +
			"forms it may begin (lang.WrittenPrefixes, from 2 code points; ranked by rank, then the shortest form). Go: server/internal/offlinedict/search_fixture_test.go (UPDATE_OFFLINE_SEARCH_FIXTURE=1); " +
			"web: apps/web/src/lib/offline/search.test.ts.",
		"plain":     plains,
		"spellings": spellings,
		"dictionaries": append(fixtureDictionaries(lines),
			map[string]any{"id": fixtureDeDict, "language": "de", "lines": lines[dictionarySubject(fixtureDeDict).String()]},
			map[string]any{"id": fixtureRuDict, "language": "ru", "lines": lines[dictionarySubject(fixtureRuDict).String()]}),
		"cases": cases,
	})
}

// fixtureDeDict is the German dictionary of the search fixture only (the other device fixtures keep zh and ja).
const fixtureDeDict = 3

// addGermanFixture writes a small German dictionary after the zh and ja ones (ids follow theirs) and builds its
// offline file into lines.
func addGermanFixture(t *testing.T, w *world, lines map[string][]string) {
	t.Helper()
	w.dictionary(fixtureDeDict, "de-fixture", "de", "server", 0)
	store := lexicon.Store{DB: w.db}
	words := []struct{ form, article, gloss string }{
		{"Haus", "das Haus, die Häuser", "kuća"},
		{"Hauptbahnhof", "der Hauptbahnhof, die Hauptbahnhöfe", "glavni kolodvor"},
		{"Haut", "die Haut, die Häute", "koža"},
		{"Straße", "die Straße, die Straßen", "ulica"},
		{"Fußgänger", "der Fußgänger, die Fußgänger", "pješak"},
		{"weg", "", "odsutan"},
		{"Weg", "der Weg, die Wege", "put"},
		{"Ärger", "der Ärger", "ljutnja"},
		{"schön", "", "lijep"},
	}
	p := lang.For("de")
	for _, wd := range words {
		le := &lexicon.Entry{Language: "de", Kind: "word", Key: "w:" + wd.form, Forms: []lexicon.Form{{Text: wd.form}},
			Senses: []lexicon.Sense{{Glosses: []string{wd.gloss}}}}
		if wd.article != "" {
			le.Readings = []lexicon.Reading{{Type: "article", Value: wd.article, Plain: p.NormalizeReading("article", wd.article)}}
		}
		if _, err := store.Put(context.Background(), le, fixtureDeDict); err != nil {
			t.Fatal(err)
		}
	}
	sub := dictionarySubject(fixtureDeDict)
	w.build(sub)
	lines[sub.String()] = w.lines(sub, 1)
}

// fixtureRuDict is the Russian dictionary of the search fixture only (#709).
const fixtureRuDict = 4

// addRussianFixture writes a small Russian dictionary after the German one: bare written forms (ё kept) and the
// stressed form as the reading type stress, as the ru-words pack has them (plan R2), and builds its offline file.
func addRussianFixture(t *testing.T, w *world, lines map[string][]string) {
	t.Helper()
	w.dictionary(fixtureRuDict, "ru-fixture", "ru", "server", 0)
	store := lexicon.Store{DB: w.db}
	words := []struct {
		key, form, stress, gloss string
		pri                      int
	}{
		{"молоко", "молоко", "молоко́", "milk", 0},
		{"ещё", "ещё", "ещё", "still", 0},
		{"всё", "всё", "всё", "everything", 0},
		{"все", "все", "все", "everyone", 0},
		{"замок-1", "замок", "за́мок", "castle", 10},
		{"замок-2", "замок", "замо́к", "lock", 20},
		{"ёлка", "ёлка", "ёлка", "fir tree", 0},
		{"еда", "еда", "еда́", "food", 0},
	}
	p := lang.For("ru")
	for _, wd := range words {
		le := &lexicon.Entry{Language: "ru", Kind: "word", Key: "w:" + wd.key, Pri: wd.pri, Forms: []lexicon.Form{{Text: wd.form}},
			Readings: []lexicon.Reading{{Type: "stress", Value: wd.stress, Plain: p.NormalizeReading("stress", wd.stress)}},
			Senses:   []lexicon.Sense{{Glosses: []string{wd.gloss}}}}
		if _, err := store.Put(context.Background(), le, fixtureRuDict); err != nil {
			t.Fatal(err)
		}
	}
	sub := dictionarySubject(fixtureRuDict)
	w.build(sub)
	lines[sub.String()] = w.lines(sub, 1)
}
