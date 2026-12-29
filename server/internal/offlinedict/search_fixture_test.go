package offlinedict

import (
	"context"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
)

// docs/contracts/offline/search.json: the device's search (apps/web/src/lib/offline/search.ts) against the server's.
// plain holds SearchPlain cases produced by the language packs; cases are searches over the fixture lexicon with the
// hits lexicon.Store.Search gives ([id, source], best first; [id, source, mark] for a gloss hit found only by rude
// meanings, #789). A case whose offline member is set is one where the
// device's whole-word prefix gloss tier (owner ruling 4) answers differently, by design: offline is what it answers.
// UPDATE_OFFLINE_SEARCH_FIXTURE=1 rewrites the file.

type searchCase struct {
	Name    string   `json:"name"`
	Lang    string   `json:"lang"`
	Query   string   `json:"query"`
	Kind    string   `json:"kind,omitempty"`
	Limit   int      `json:"limit,omitempty"`
	Dicts   []int64  `json:"dicts,omitempty"`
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
	"pt": {"Café", "AÇÃO", "pôr"},
}

// spellingQueries are the written spellings cases (lang.WrittenSpellings, lang.WrittenPrefixes) per language.
var spellingQueries = map[string][]string{
	"de": {"haus", "Haus", "HAUS", "h", "Strasse", "straße", "schoen", "Fussgaenger", "aerger", "Ueberfall", "das Haus", "", "fussgaengerue", "schluesselstoessel", "İstanbul", "ΟΔΟΣ"},
	"es": {"casa", "Árbol"},
	"zh": {"zhong"},
	"ja": {"taberu"},
	"fr": {"maison"},
	"ru": {"еще", "ещё", "молоко́", "Москва", "ЁЛКА", "елка", "е", "ещё́", "перемещение", "все"},
	"pt": {"cafe", "Café", "acção", "AVÓ", "lisboa"},
}

// preReformQueries are the pre-1918 Russian spelling cases (lang.PreReformSearchSpellings) per language.
var preReformQueries = map[string][]string{
	"ru": {"хлѣбъ", "Хлѣбъ", "ХЛѢБЪ", "хлѣ́бъ", "Россія", "Россiя", "міръ", "каѳедра", "Ѳедоръ", "мѵро", "новаго", "Новаго", "синяго", "новыя",
		"синія", "здания", "возка", "разсказаннаго", "iюня", "Iюня", "какъ-то", "какъ‑то", "онѣ", "ОНѢ", "Ея", "обезпеченіе", "небезпокойный",
		"черезчуръ", "безопасный", "саго", "Живаго", "Київ", "дом", "хлеб", "съ", "ъ", "Thomas", ""},
	"pt": {"pharmacia", "хлѣбъ"},
	"de": {"хлѣбъ"},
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
	{Name: "ru: a word found only by a vulgar meaning ranks after the plain one, marked (#789)", Lang: "ru", Query: "come"},
	{Name: "ru: a slur ranks after the plain meaning, marked slur (#789)", Lang: "ru", Query: "russian"},
	{Name: "ru: a German vulgar label ranks last too (#789)", Lang: "ru", Query: "kommen"},
	{Name: "ru: a plain meaning found too: no mark, by rank (#789)", Lang: "ru", Query: "end"},
	{Name: "ru: slang is a normal meaning (owner, 2026-12-21)", Lang: "ru", Query: "money"},
	{Name: "ru: a word printed before 1918 finds today's spelling", Lang: "ru", Query: "хлѣбъ"},
	{Name: "ru: an older word capitalised", Lang: "ru", Query: "Хлѣбъ"},
	{Name: "ru: an older word with a stress mark", Lang: "ru", Query: "хлѣ́бъ"},
	{Name: "ru: і for и", Lang: "ru", Query: "міръ"},
	{Name: "ru: an older ending", Lang: "ru", Query: "новаго"},
	{Name: "ru: зс is сс", Lang: "ru", Query: "разсказъ"},
	{Name: "ru: без before a voiceless consonant", Lang: "ru", Query: "безполезный"},
	{Name: "ru: онѣ is они", Lang: "ru", Query: "онѣ"},
	{Name: "ru: an older prefix and letter together", Lang: "ru", Query: "Обезпеченіе"},
	{Name: "ru: today's spelling as typed comes first", Lang: "ru", Query: "хлеб"},
	{Name: "ru: a word found as typed reads no older spelling", Lang: "ru", Query: "Живаго"},
	{Name: "ru: a capitalised older ending with nothing found as typed", Lang: "ru", Query: "Новаго"},
	{Name: "ru: an older spelling of no word finds nothing", Lang: "ru", Query: "домъ"},
	{Name: "pt: an exact written form", Lang: "pt", Query: "café"},
	{Name: "pt: no accent finds the accented form", Lang: "pt", Query: "cafe"},
	{Name: "pt: no tilde and no cedilla", Lang: "pt", Query: "acao"},
	{Name: "pt: a capital and no accent", Lang: "pt", Query: "CAFE"},
	{Name: "pt: a minimal pair: both words, by rank", Lang: "pt", Query: "avo"},
	{Name: "pt: the form as typed before the other marks", Lang: "pt", Query: "avó"},
	{Name: "pt: e before é", Lang: "pt", Query: "e", Limit: 2},
	{Name: "pt: por before pôr", Lang: "pt", Query: "por"},
	{Name: "pt: a prefix without accents, the shortest forms first", Lang: "pt", Query: "caf"},
	{Name: "pt: capitalised finds the place name", Lang: "pt", Query: "lisboa"},
	{Name: "pt: a spelling from before 1990", Lang: "pt", Query: "acção"},
	{Name: "pt: a spelling from before 1990 with a capital", Lang: "pt", Query: "Óptimo"},
	{Name: "pt: an old spelling typed without marks", Lang: "pt", Query: "accao"},
	{Name: "pt: recepção is receção", Lang: "pt", Query: "recepção"},
	{Name: "pt: a word as typed is no old spelling", Lang: "pt", Query: "pacto"},
	{Name: "pt: facto stays facto", Lang: "pt", Query: "facto"},
	{Name: "pt: a pronounced consonant stays: opção", Lang: "pt", Query: "opção"},
	{Name: "pt: a pronounced consonant stays: secção", Lang: "pt", Query: "secção"},
	{Name: "pt: apto never becomes ato", Lang: "pt", Query: "apto"},
	{Name: "pt: rapto never becomes rato", Lang: "pt", Query: "rapto"},
	{Name: "pt: a plural no entry has finds no fato", Lang: "pt", Query: "factos"},
	{Name: "pt: a plural no entry has finds no pato", Lang: "pt", Query: "pactos"},
	{Name: "pt: a plural no entry has finds no contato", Lang: "pt", Query: "contactos"},
	{Name: "pt: a plural no entry has finds no rato", Lang: "pt", Query: "raptos"},
	{Name: "pt: a gloss word", Lang: "pt", Query: "coffee"},
	{Name: "es: no accent finds the accented form", Lang: "es", Query: "arbol"},
	{Name: "es: n finds ñ", Lang: "es", Query: "nino"},
	{Name: "es: ano before año", Lang: "es", Query: "ano"},
	{Name: "es: año as typed before ano", Lang: "es", Query: "año"},
	{Name: "es: si before sí", Lang: "es", Query: "si"},
	{Name: "es: ü typed u", Lang: "es", Query: "pinguino"},
	{Name: "ko: an exact written form", Lang: "ko", Query: "사람"},
	{Name: "ko: conjoining jamo are the syllable blocks", Lang: "ko", Query: "\u1109\u1161\u1105\u1161\u11b7"},
	{Name: "ko: the romanization finds the word", Lang: "ko", Query: "saram"},
	{Name: "ko: the romanization with a space and a capital", Lang: "ko", Query: "Gongbu hada"},
	{Name: "ko: a romanization prefix", Lang: "ko", Query: "sar"},
	{Name: "ko: initial consonants", Lang: "ko", Query: "ㅅㄹ"},
	{Name: "ko: a word being typed: a syllable and an initial", Lang: "ko", Query: "사ㄹ"},
	{Name: "ko: a cluster as a desktop IME joins two initials", Lang: "ko", Query: "ㅄ"},
	{Name: "ko: a Hangul prefix finds no romanization", Lang: "ko", Query: "한국"},
	{Name: "ko: a gloss word", Lang: "ko", Query: "love"},
	{Name: "ko: a whole meaning, then whole words, then a substring (eat, eat out, heat)", Lang: "ko", Query: "eat"},
	// The person's dictionary order (dicts): among words a meaning finds equally well, an earlier dictionary's first.
	{Name: "ru: two whole meanings, by rank without a dictionary order", Lang: "ru", Query: "cash"},
	{Name: "ru: two whole meanings in the dictionary order", Lang: "ru", Query: "cash", Dicts: []int64{fixturePreReformDict, fixtureRudeDict}},
	{Name: "ru: a dictionary the order leaves out comes after", Lang: "ru", Query: "cash", Dicts: []int64{fixturePreReformDict}},
}

// offlineDiffers are the device answers of the cases its gloss tier answers differently (owner ruling 4).
var offlineDiffers = map[string][][]any{
	"zh: a gloss substring inside a word (the device finds none)": {},
	"ja: a gloss substring inside a word (the device finds none)": {},
	// telephone holds "hon" inside a word: the server's gloss tier adds 電話.
	"ja: hon: exact before prefix": {{18, "kana"}, {19, "kana"}},
	// China holds "na" inside a word: the server's gloss tier adds 中国.
	"zh: the same syllables without a tone rank by priority": {{36, "pinyin"}, {37, "pinyin"}, {38, "pinyin"}},
	// heat holds "eat" inside a word: the server's gloss tier adds 가열하다, last.
	"ko: a whole meaning, then whole words, then a substring (eat, eat out, heat)": {{113, "gloss"}, {112, "gloss"}},
}

func TestSearchFixture(t *testing.T) {
	w, lines := fixtureWorld(t)
	addGermanFixture(t, w, lines)
	addRussianFixture(t, w, lines)
	addPortugueseFixture(t, w, lines)
	addRudeFixture(t, w, lines)
	addPreReformFixture(t, w, lines)
	addSpanishFixture(t, w, lines)
	addKoreanFixture(t, w, lines)
	addDictOrderFixture(t, w, lines)
	store := lexicon.Store{DB: w.db}
	var plains []map[string]string
	for _, l := range []string{"zh", "ja", "es", "de", "ru", "pt"} {
		for _, q := range plainQueries[l] {
			plains = append(plains, map[string]string{"lang": l, "query": q, "plain": lang.For(l).SearchPlain(q)})
		}
	}
	spellings := []map[string]any{}
	for _, l := range []string{"de", "es", "zh", "ja", "fr", "ru", "pt"} {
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
	preReform := []map[string]any{}
	for _, l := range []string{"ru", "pt", "de"} {
		for _, q := range preReformQueries[l] {
			sp := lang.PreReformSearchSpellings(l, q)
			if sp == nil {
				sp = []string{}
			}
			preReform = append(preReform, map[string]any{"lang": l, "query": q, "spellings": sp})
		}
	}
	cases := make([]searchCase, 0, len(searchQueries))
	for _, c := range searchQueries {
		hits, err := store.Search(context.Background(), lexicon.SearchQuery{Text: c.Query, Lang: c.Lang, Kind: c.Kind, Limit: c.Limit, DictOrder: c.Dicts})
		if err != nil {
			t.Fatal(err)
		}
		c.Expect = [][]any{}
		for _, h := range hits {
			hit := []any{h.Entry.ID, h.Source}
			if h.Mark != "" {
				hit = append(hit, h.Mark)
			}
			c.Expect = append(c.Expect, hit)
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
		"version": 2,
		"rule":    "offline/search",
		"_doc": "The device's search over the kept dictionaries (README.md, Device search) against the server's GET /api/search " +
			"(lexicon.Store.Search). plain: the query normalisation of each language pack (SearchPlain; generic: lower case, in Russian also without stress marks and ё as е: " +
			"languages/stress.json). " +
			"dictionaries: the offline files of a small lexicon (every line, revision 1). cases: a search and its hits [entryId, source] " +
			"best first ([entryId, source, mark] for a gloss hit found only by rude meanings, ranked after the other gloss hits: " +
			"senses/README.md, #789); offline, when present, is the device's answer where its whole-word prefix gloss tier differs by design " +
			"(owner ruling 4). spellings: the other written spellings an alphabetic language's query tries after the form as typed " +
			"(lang.WrittenSpellings: lower case, capitalised, in German ae/oe/ue/ss as ä/ö/ü/ß and ß as ss, in Russian without stress " +
			"marks and each е also as ё and ё as е) and the spellings whose " +
			"forms it may begin (lang.WrittenPrefixes, from 2 code points; ranked by rank, then the shortest form). Portuguese (#735, " +
			"languages/diacritics.json): after the spellings, the forms whose key (lower case without accents, tilde or cedilla: " +
			"lang.FormFold) is the query's (Spanish too since #207, the tilde of ñ included: nino finds niño, ano finds ano before año), and with the prefixes the forms whose key the query's begins; then, only when no tier so far " +
			"found a word, the forms whose key is that of a current spelling of the query as one from before 1990 (lang.CurrentSpellings: " +
			"acção finds ação, pacto never pato). Russian: then, only when no tier so far found a word, the forms written as a spelling of " +
			"today of the query as one printed before the 1918 reform (preReform: lang.PreReformSearchSpellings, the query without stress " +
			"marks, as typed and in lower case, through the Reader's lang.OlderSpellings, then their written spellings in turns: хлѣбъ finds хлеб). " +
			"Korean (#209, languages/hangul.json): the query in NFC; after the spellings, the forms whose key (their Revised Romanization, " +
			"lang.FormKey) is a Latin query's (lang.QueryFold: saram finds 사람), then the forms an initial-consonant query stands for " +
			"(lang.HangulInitialQuery: ㅅㄹ finds 사랑, 사ㄹ 사랑, the cluster ㅄ as ㅂㅅ 버스; the forms as long as the query first, then by rank, then the shortest), and " +
			"with the prefixes the forms whose key a Latin query's begins. Go: server/internal/offlinedict/search_fixture_test.go (UPDATE_OFFLINE_SEARCH_FIXTURE=1); " +
			"web: apps/web/src/lib/offline/search.test.ts.",
		"plain":     plains,
		"spellings": spellings,
		"preReform": preReform,
		"dictionaries": append(fixtureDictionaries(lines),
			map[string]any{"id": fixtureDeDict, "language": "de", "lines": lines[dictionarySubject(fixtureDeDict).String()]},
			map[string]any{"id": fixtureRuDict, "language": "ru", "lines": lines[dictionarySubject(fixtureRuDict).String()]},
			map[string]any{"id": fixturePtDict, "language": "pt", "lines": lines[dictionarySubject(fixturePtDict).String()]},
			map[string]any{"id": fixtureRudeDict, "language": "ru", "lines": lines[dictionarySubject(fixtureRudeDict).String()]},
			map[string]any{"id": fixturePreReformDict, "language": "ru", "lines": lines[dictionarySubject(fixturePreReformDict).String()]},
			map[string]any{"id": fixtureEsDict, "language": "es", "lines": lines[dictionarySubject(fixtureEsDict).String()]},
			map[string]any{"id": fixtureKoDict, "language": "ko", "lines": lines[dictionarySubject(fixtureKoDict).String()]}),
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

// fixturePtDict is the Portuguese dictionary of the search fixture only (#735).
const fixturePtDict = 5

// addPortugueseFixture writes a small European Portuguese dictionary after the Russian one: minimal pairs that differ
// only in their marks (avô/avó, e/é, por/pôr), words a learner types without them (café, ação), current spellings an
// older one stands for (ação, ótimo, receção) and words Portugal writes with a pronounced c or p that a dropped one
// would turn into another word (facto/fato, pacto/pato, apto/ato, rapto/rato; opção, secção, contacto: the teachers'
// regression cases, docs/contracts/languages/REVIEW.md).
func addPortugueseFixture(t *testing.T, w *world, lines map[string][]string) {
	t.Helper()
	w.dictionary(fixturePtDict, "pt-fixture", "pt", "server", 0)
	store := lexicon.Store{DB: w.db}
	words := []struct {
		form, gloss string
		pri         int
	}{
		{"café", "coffee", 30},
		{"cafeteira", "coffee pot", 0},
		{"cafetaria", "café; coffee shop", 0},
		{"ação", "action", 0},
		{"avô", "grandfather", 10},
		{"avó", "grandmother", 20},
		{"e", "and", 50},
		{"é", "is", 40},
		{"por", "by; through", 30},
		{"pôr", "to put", 20},
		{"ótimo", "excellent", 0},
		{"receção", "reception", 0},
		{"facto", "fact", 0},
		{"fato", "suit", 0},
		{"pacto", "pact", 0},
		{"pato", "duck", 0},
		{"Lisboa", "Lisbon", 0},
		{"contacto", "contact", 0},
		{"opção", "option", 0},
		{"secção", "section", 0},
		{"apto", "fit; able", 0},
		{"ato", "act", 0},
		{"rapto", "kidnapping", 0},
		{"rato", "mouse", 0},
	}
	for _, wd := range words {
		le := &lexicon.Entry{Language: "pt", Kind: "word", Key: "w:" + wd.form, Pri: wd.pri, Forms: []lexicon.Form{{Text: wd.form}},
			Senses: []lexicon.Sense{{Glosses: []string{wd.gloss}}}}
		if _, err := store.Put(context.Background(), le, fixturePtDict); err != nil {
			t.Fatal(err)
		}
	}
	sub := dictionarySubject(fixturePtDict)
	w.build(sub)
	lines[sub.String()] = w.lines(sub, 1)
}

// fixtureRudeDict is a second Russian dictionary of the search fixture (#789): meanings labelled as the Wiktionary
// meaning packs label them (#783), English and German, so a search from a meaning ranks the rude ones last. A
// dictionary of its own, after the Portuguese one, keeps the other dictionaries' entry ids.
const fixtureRudeDict = 6

func addRudeFixture(t *testing.T, w *world, lines map[string][]string) {
	t.Helper()
	w.dictionary(fixtureRudeDict, "ru-rude-fixture", "ru", "server", 0)
	store := lexicon.Store{DB: w.db}
	words := []struct {
		form   string
		pri    int
		senses [][]string
	}{
		{"кончать", 50, [][]string{{"to finish, to end"}, {"(vulgar, slang) to come, to cum"}, {"(vulgär) kommen (einen Orgasmus haben)"}}},
		{"приходить", 10, [][]string{{"to come, to arrive"}, {"kommen, ankommen"}}},
		{"москаль", 40, [][]string{{"(derogatory, ethnic slur) Russian (person), Muscovite"}}},
		{"русский", 5, [][]string{{"Russian"}}},
		{"бабки", 1, [][]string{{"(slang) money, dough"}, {"grandmothers"}}},
		{"деньги", 0, [][]string{{"money"}}},
	}
	for _, wd := range words {
		le := &lexicon.Entry{Language: "ru", Kind: "word", Key: "w:" + wd.form, Pri: wd.pri, Forms: []lexicon.Form{{Text: wd.form}}}
		for _, g := range wd.senses {
			le.Senses = append(le.Senses, lexicon.Sense{Glosses: g})
		}
		if _, err := store.Put(context.Background(), le, fixtureRudeDict); err != nil {
			t.Fatal(err)
		}
	}
	sub := dictionarySubject(fixtureRudeDict)
	w.build(sub)
	lines[sub.String()] = w.lines(sub, 1)
}

// fixturePreReformDict is a third Russian dictionary of the search fixture: words a text printed before the 1918
// reform writes otherwise (хлѣбъ, міръ, новаго, разсказъ, безполезный, онѣ).
const fixturePreReformDict = 7

func addPreReformFixture(t *testing.T, w *world, lines map[string][]string) {
	t.Helper()
	w.dictionary(fixturePreReformDict, "ru-pre1918-fixture", "ru", "server", 0)
	store := lexicon.Store{DB: w.db}
	for _, wd := range [][2]string{{"хлеб", "bread"}, {"мир", "world; peace"}, {"нового", "new (genitive)"}, {"рассказ", "story"},
		{"бесполезный", "useless"}, {"они", "they"}, {"Живаго", "Zhivago"}, {"живого", "alive (genitive)"}, {"обеспечение", "provision"}} {
		le := &lexicon.Entry{Language: "ru", Kind: "word", Key: "w:" + wd[0], Forms: []lexicon.Form{{Text: wd[0]}},
			Senses: []lexicon.Sense{{Glosses: []string{wd[1]}}}}
		if _, err := store.Put(context.Background(), le, fixturePreReformDict); err != nil {
			t.Fatal(err)
		}
	}
	sub := dictionarySubject(fixturePreReformDict)
	w.build(sub)
	lines[sub.String()] = w.lines(sub, 1)
}

// addDictOrderFixture adds a word glossed "cash" to each of two Russian dictionaries, the rude fixture's ranked
// higher: the search's dictionary order (dicts) decides between them.
func addDictOrderFixture(t *testing.T, w *world, lines map[string][]string) {
	t.Helper()
	store := lexicon.Store{DB: w.db}
	for _, wd := range []struct {
		form string
		pri  int
		dict int64
	}{{"наличные", 5, fixtureRudeDict}, {"нал", 0, fixturePreReformDict}} {
		le := &lexicon.Entry{Language: "ru", Kind: "word", Key: "w:" + wd.form, Pri: wd.pri, Forms: []lexicon.Form{{Text: wd.form}},
			Senses: []lexicon.Sense{{Glosses: []string{"cash"}}}}
		if _, err := store.Put(context.Background(), le, wd.dict); err != nil {
			t.Fatal(err)
		}
	}
	// Built again: the fixture carries the second revision, with the new words.
	for _, id := range []int64{fixtureRudeDict, fixturePreReformDict} {
		sub := dictionarySubject(id)
		w.build(sub)
		lines[sub.String()] = w.lines(sub, 2)
	}
}

// fixtureKoDict is the Korean dictionary of the search fixture (#209): words found by their romanization and by
// their initial consonants.
const fixtureKoDict = 9

func addKoreanFixture(t *testing.T, w *world, lines map[string][]string) {
	t.Helper()
	w.dictionary(fixtureKoDict, "ko-fixture", "ko", "server", 0)
	store := lexicon.Store{DB: w.db}
	words := []struct {
		form, gloss string
		pri         int
	}{
		{"사람", "person", 40},
		{"사랑", "love", 30},
		{"서랍", "drawer", 0},
		{"사과", "apple", 20},
		{"한국", "Korea", 10},
		{"한국어", "Korean (language)", 5},
		{"공부하다", "to study", 0},
		{"꽃", "flower", 0},
		{"버스", "bus", 0},
		{"가열하다", "heat", 50},
		{"외식하다", "eat out", 20},
		{"먹다", "eat", 0},
	}
	for _, wd := range words {
		le := &lexicon.Entry{Language: "ko", Kind: "word", Key: "w:" + wd.form, Pri: wd.pri, Forms: []lexicon.Form{{Text: wd.form}},
			Senses: []lexicon.Sense{{Glosses: []string{wd.gloss}}}}
		if _, err := store.Put(context.Background(), le, fixtureKoDict); err != nil {
			t.Fatal(err)
		}
	}
	sub := dictionarySubject(fixtureKoDict)
	w.build(sub)
	lines[sub.String()] = w.lines(sub, 1)
}

// fixtureEsDict is the Spanish dictionary of the search fixture (#207): words a learner types without their marks
// (árbol, niño, pingüino) and pairs the marks tell apart (año/ano, sí/si).
const fixtureEsDict = 8

func addSpanishFixture(t *testing.T, w *world, lines map[string][]string) {
	t.Helper()
	w.dictionary(fixtureEsDict, "es-fixture", "es", "server", 0)
	store := lexicon.Store{DB: w.db}
	words := []struct {
		form, gloss string
		pri         int
	}{
		{"árbol", "tree", 0},
		{"niño", "child; boy", 20},
		{"año", "year", 40},
		{"ano", "anus", 0},
		{"sí", "yes", 50},
		{"si", "if", 40},
		{"pingüino", "penguin", 0},
	}
	for _, wd := range words {
		le := &lexicon.Entry{Language: "es", Kind: "word", Key: "w:" + wd.form, Pri: wd.pri, Forms: []lexicon.Form{{Text: wd.form}},
			Senses: []lexicon.Sense{{Glosses: []string{wd.gloss}}}}
		if _, err := store.Put(context.Background(), le, fixtureEsDict); err != nil {
			t.Fatal(err)
		}
	}
	sub := dictionarySubject(fixtureEsDict)
	w.build(sub)
	lines[sub.String()] = w.lines(sub, 1)
}
