package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// The web app names its resolved interface language (which may be a
// workspace's own) in X-Qinqin-Interface-Language; the server answers
// that pick one gloss of a word prefer the dictionaries glossed in it
// (glossPreference).

// getWithLanguage requests path with the interface-language header (and
// the token when given).
func getWithLanguage(t *testing.T, tsURL, path, token, language string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, tsURL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Qinqin-Interface-Language", language)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return resp, body
}

// wantVaryOnLanguage: an answer whose glosses follow glossPreference says
// so in Vary, so no cache hands one language's body to another.
func wantVaryOnLanguage(t *testing.T, what string, resp *http.Response) {
	t.Helper()
	vary := strings.Join(resp.Header.Values("Vary"), ", ")
	for _, h := range []string{"X-Qinqin-Interface-Language", "Accept-Language"} {
		if !strings.Contains(vary, h) {
			t.Errorf("%s: Vary %q lacks %s", what, vary, h)
		}
	}
}

func TestCharactersFollowInterfaceLanguageHeader(t *testing.T) {
	ts, sqlDB := newServer(t)
	ids := seedCharacters(t, sqlDB)
	var es int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language)
		VALUES ('d-es', 'd es', '1', 'x', 'x', '2026-01-01T00:00:00Z', 'es') RETURNING id`).Scan(&es); err != nil {
		t.Fatal(err)
	}
	st := lexicon.Store{DB: sqlDB}
	e, err := st.Get(context.Background(), ids.nichi)
	if err != nil {
		t.Fatal(err)
	}
	e.Senses = []lexicon.Sense{{Glosses: []string{"sol"}}}
	if _, err := st.Put(context.Background(), e, es); err != nil {
		t.Fatal(err)
	}
	meaning := func(language string) (string, string) {
		resp, body := getWithLanguage(t, ts.URL, "/api/characters?language=ja", readerToken(t, ts.URL), language)
		var got struct {
			Chars []struct {
				I int64  `json:"i"`
				M string `json:"m"`
			} `json:"chars"`
		}
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		for _, c := range got.Chars {
			if c.I == ids.nichi {
				return c.M, resp.Header.Get("ETag")
			}
		}
		t.Fatalf("%s: 日 missing from %s", language, body)
		return "", ""
	}
	enGloss, enTag := meaning("en")
	esGloss, esTag := meaning("es")
	if enGloss != "day" || esGloss != "sol" {
		t.Errorf("日 = %q (en), %q (es); want day, sol", enGloss, esGloss)
	}
	if enTag == esTag {
		t.Errorf("en and es share the ETag %s", enTag)
	}
	if fr, _ := meaning("fr"); fr != "day" {
		t.Errorf("an unknown language: 日 = %q, want day", fr)
	}
}

func TestFrequencyTopFollowsInterfaceLanguageHeader(t *testing.T) {
	tsURL, sqlDB, packID := seedRanks(t)
	alice := registerUser(t, tsURL, "alice", "")
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "jmdict-es-test", Name: "JMdict es test", Version: "1", Type: "dictionary", Language: "ja",
		License: "CC BY-SA 4.0", Attribution: "EDRDG", Format: "jmdict", GlossLanguage: "es",
	}, "jmdict.xml", `<?xml version="1.0" encoding="UTF-8"?>
<JMdict>
<entry>
<ent_seq>1157170</ent_seq>
<k_ele><keb>為る</keb></k_ele>
<r_ele><reb>する</reb></r_ele>
<sense><gloss xml:lang="spa">hacer</gloss></sense>
</entry>
</JMdict>
`)
	path := fmt.Sprintf("/api/frequency-packs/%d/top?size=500", packID)
	gloss := func(language string) (string, string) {
		resp, body := getWithLanguage(t, tsURL, path, alice, language)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", language, resp.StatusCode)
		}
		wantVaryOnLanguage(t, "frequency top", resp)
		var got struct {
			Entries []struct {
				Rank  int    `json:"rank"`
				Gloss string `json:"gloss"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(body, &got); err != nil || len(got.Entries) == 0 || got.Entries[0].Rank != 1 {
			t.Fatalf("%s: top = %s (%v)", language, body, err)
		}
		return got.Entries[0].Gloss, string(body)
	}
	enGloss, enBody := gloss("en")
	esGloss, esBody := gloss("es")
	if enGloss != "to do" || esGloss != "hacer" {
		t.Errorf("する = %q (en), %q (es); want to do, hacer", enGloss, esGloss)
	}
	if enBody == esBody {
		t.Error("the en and es answers are the same body")
	}
	// The kept bodies are per gloss language: en again is the en body.
	if again, _ := gloss("en"); again != "to do" {
		t.Errorf("en again: する = %q", again)
	}
}

// TestFrequencyTopKeepsPersonalGlossesOut: the deck body is kept for every
// user, so it is built from the server dictionaries only. Alice's personal
// Spanish dictionary glosses the top word; her request comes first, and
// neither her answer nor Bob's (the kept body) carries that gloss.
func TestFrequencyTopKeepsPersonalGlossesOut(t *testing.T) {
	tsURL, sqlDB, packID := seedRanks(t)
	alice := registerUser(t, tsURL, "alice", "")
	bob := registerUser(t, tsURL, "bob", alice)
	var aliceID int64
	if err := sqlDB.QueryRow(`SELECT id FROM users WHERE username = 'alice'`).Scan(&aliceID); err != nil {
		t.Fatal(err)
	}
	// A server Spanish dictionary (no sense on the word) keeps es as the
	// deck's gloss language.
	if _, err := sqlDB.Exec(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language)
		VALUES ('d-es', 'd es', '1', 'x', 'x', '2026-01-01T00:00:00Z', 'es')`); err != nil {
		t.Fatal(err)
	}
	var personal int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language,
		scope, owner_user_id, local) VALUES ('p-es', 'p es', '1', 'x', 'x', '2026-01-01T00:00:00Z', 'es', 'personal', ?, 1)
		RETURNING id`, aliceID).Scan(&personal); err != nil {
		t.Fatal(err)
	}
	var suru int64
	if err := sqlDB.QueryRow(`SELECT e.id FROM entries e JOIN forms f ON f.entry_id = e.id
		WHERE f.text = '為る' AND e.deleted_at IS NULL LIMIT 1`).Scan(&suru); err != nil {
		t.Fatal(err)
	}
	st := lexicon.Store{DB: sqlDB}
	e, err := st.Get(context.Background(), suru)
	if err != nil {
		t.Fatal(err)
	}
	e.Senses = []lexicon.Sense{{Glosses: []string{"hacer de alice"}}}
	if _, err := st.Put(context.Background(), e, personal); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/frequency-packs/%d/top?size=500", packID)
	for _, who := range []struct{ name, token string }{{"alice", alice}, {"bob", bob}} {
		resp, body := getWithLanguage(t, tsURL, path, who.token, "es")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", who.name, resp.StatusCode)
		}
		if strings.Contains(string(body), "hacer de alice") {
			t.Errorf("%s: the deck carries the personal gloss: %s", who.name, body)
		}
		var got struct {
			Entries []struct {
				Rank  int    `json:"rank"`
				Gloss string `json:"gloss"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(body, &got); err != nil || len(got.Entries) == 0 || got.Entries[0].Gloss != "to do" {
			t.Errorf("%s: top = %s (%v), want する glossed to do", who.name, body, err)
		}
	}
}

// TestSpanishOnlyLookup: a Spanish JMdict installed alone, its senses
// shaped like the real file (no <pos> of their own), still deinflects
// (the senses carry the entry's parts of speech) and names the senses'
// gloss language.
func TestSpanishOnlyLookup(t *testing.T) {
	lang.Register(lang.Ja{})
	ts, sqlDB := newServer(t)
	xml, err := os.ReadFile("../dict/testdata/jmdict-langsenses.xml")
	if err != nil {
		t.Fatal(err)
	}
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "jmdict-es-test", Name: "JMdict es test", Version: "1", Type: "dictionary", Language: "ja",
		License: "CC BY-SA 4.0", Attribution: "EDRDG", Format: "jmdict", GlossLanguage: "es",
	}, "jmdict.xml", string(xml))
	var got struct {
		Results []struct {
			Term    string   `json:"term"`
			Reasons []string `json:"reasons"`
			Senses  []struct {
				Glosses       []string `json:"glosses"`
				GlossLanguage string   `json:"glossLanguage"`
			} `json:"senses"`
		} `json:"results"`
	}
	decodeJSON(t, doJSON(t, http.MethodGet, ts.URL, lookupPath("ja", "食べた", "0"), readerToken(t, ts.URL), nil), &got)
	if len(got.Results) == 0 || got.Results[0].Term != "食べる" || len(got.Results[0].Reasons) == 0 {
		t.Fatalf("lookup 食べた = %+v, want 食べる deinflected", got.Results)
	}
	s := got.Results[0].Senses
	if len(s) != 2 || s[0].Glosses[0] != "comer" || s[0].GlossLanguage != "es" || s[1].GlossLanguage != "es" {
		t.Errorf("食べる senses = %+v, want the Spanish ones, glossLanguage es", s)
	}
}

// TestEntrySensesNameTheirGlossLanguage: GET /api/entries/{id} names each
// sense's gloss language, per dictionary.
func TestEntrySensesNameTheirGlossLanguage(t *testing.T) {
	tsURL, sqlDB, _ := seedRanks(t)
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "jmdict-es-test", Name: "JMdict es test", Version: "1", Type: "dictionary", Language: "ja",
		License: "CC BY-SA 4.0", Attribution: "EDRDG", Format: "jmdict", GlossLanguage: "es",
	}, "jmdict.xml", `<?xml version="1.0" encoding="UTF-8"?>
<JMdict>
<entry>
<ent_seq>1157170</ent_seq>
<k_ele><keb>為る</keb></k_ele>
<r_ele><reb>する</reb></r_ele>
<sense><gloss xml:lang="spa">hacer</gloss></sense>
</entry>
</JMdict>
`)
	id := lexID(t, sqlDB, "ja", "word", "j:1157170")
	var got struct {
		Senses []struct {
			Gloss         string `json:"gloss"`
			GlossLanguage string `json:"glossLanguage"`
		} `json:"senses"`
		SenseGroups []struct {
			Glosses       []string `json:"glosses"`
			GlossLanguage string   `json:"glossLanguage"`
		} `json:"senseGroups"`
	}
	resp, body := getWithLanguage(t, tsURL, fmt.Sprintf("/api/entries/%d", id), readerToken(t, tsURL), "es")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("entry: status %d: %s", resp.StatusCode, body)
	}
	wantVaryOnLanguage(t, "entry", resp)
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	langs := map[string]string{}
	for _, s := range got.Senses {
		langs[s.Gloss] = s.GlossLanguage
	}
	for _, g := range got.SenseGroups {
		if g.GlossLanguage != langs[g.Glosses[0]] {
			t.Errorf("sense group %v: glossLanguage %q, its gloss rows %q", g.Glosses, g.GlossLanguage, langs[g.Glosses[0]])
		}
	}
	if langs["hacer"] != "es" || langs["to do"] != "en" {
		t.Errorf("gloss languages = %v, want hacer es, to do en", langs)
	}
}

// TestSearchAndStarterSetVaryOnLanguage: the search hits' first glosses
// and a starter set's glosses follow glossPreference, so both answers name
// it in Vary (this test checks the header only; the starter glosses
// themselves: TestStarterSetGlossFollowsInterfaceLanguage).
func TestSearchAndStarterSetVaryOnLanguage(t *testing.T) {
	ts, _, _ := newServerWithDir(t)
	token := registerUser(t, ts.URL, "alice", "")
	resp, body := getWithLanguage(t, ts.URL, "/api/search?q=hao&lang=zh", token, "es")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("search: status %d: %s", resp.StatusCode, body)
	}
	wantVaryOnLanguage(t, "search", resp)
	resp, body = getWithLanguage(t, ts.URL, "/api/starter-sets/starter-ja", token, "es")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("starter set: status %d: %s", resp.StatusCode, body)
	}
	wantVaryOnLanguage(t, "starter set", resp)
}

// TestStarterSetGlossFollowsInterfaceLanguage: a starter set's one gloss
// comes from the reader's gloss language first: an English short sense
// (ja-glosses-openjlpt) does not beat a Spanish reader's everyday Spanish
// sense, and an English reader still gets the short one.
func TestStarterSetGlossFollowsInterfaceLanguage(t *testing.T) {
	ts, sqlDB, _ := newServerWithDir(t)
	token := registerUser(t, ts.URL, "alice", "")
	dictionary := func(packID, glossLanguage string) int64 {
		var id int64
		if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language)
			VALUES (?, ?, '1', 'x', 'x', '2026-01-01T00:00:00Z', ?) RETURNING id`, packID, packID, glossLanguage).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	en, short, es := dictionary("jmdict", "en"), dictionary("ja-glosses-openjlpt", "en"), dictionary("jmdict-es", "es")
	st := lexicon.Store{DB: sqlDB}
	e := &lexicon.Entry{Language: "ja", Kind: "word", Key: "j:1", Forms: []lexicon.Form{{Text: "犬"}},
		Readings: []lexicon.Reading{{Type: "kana", Value: "いぬ", Plain: "いぬ"}}}
	for _, d := range []struct {
		id    int64
		sense lexicon.Sense
	}{
		{es, lexicon.Sense{Glosses: []string{"perro"}}},
		{en, lexicon.Sense{Glosses: []string{"dog (Canis familiaris)"}}},
		{short, lexicon.Sense{Tags: []string{lexicon.TagShort}, Glosses: []string{"dog"}}},
	} {
		e.Senses = []lexicon.Sense{d.sense}
		if _, err := st.Put(context.Background(), e, d.id); err != nil {
			t.Fatal(err)
		}
	}
	gloss := func(language string) string {
		resp, body := getWithLanguage(t, ts.URL, "/api/starter-sets/starter-ja", token, language)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d: %s", language, resp.StatusCode, body)
		}
		var got struct {
			Entries []struct {
				Written string `json:"written"`
				Gloss   string `json:"gloss"`
			} `json:"entries"`
		}
		if err := json.Unmarshal(body, &got); err != nil || len(got.Entries) != 1 || got.Entries[0].Written != "犬" {
			t.Fatalf("%s: body %s (%v)", language, body, err)
		}
		return got.Entries[0].Gloss
	}
	if got := gloss("es"); got != "perro" {
		t.Errorf("es: 犬 = %q, want perro", got)
	}
	if got := gloss("en"); got != "dog" {
		t.Errorf("en: 犬 = %q, want the short dog", got)
	}
}

// TestGlossPreferenceFallsBackToEnglishWithoutADictionary: on a server
// whose dictionaries are all English, a Spanish reader gets the English
// payload itself (one cached body and ETag, not one per interface
// language); once a Spanish dictionary is installed, the Spanish one.
func TestGlossPreferenceFallsBackToEnglishWithoutADictionary(t *testing.T) {
	ts, sqlDB := newServer(t)
	ids := seedCharacters(t, sqlDB)
	etag := func(language string) (string, string) {
		resp, body := getWithLanguage(t, ts.URL, "/api/characters?language=ja", readerToken(t, ts.URL), language)
		var got struct {
			Chars []struct {
				I int64  `json:"i"`
				M string `json:"m"`
			} `json:"chars"`
		}
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		for _, c := range got.Chars {
			if c.I == ids.nichi {
				return c.M, resp.Header.Get("ETag")
			}
		}
		t.Fatalf("%s: 日 missing from %s", language, body)
		return "", ""
	}
	_, enTag := etag("en")
	if _, esTag := etag("es"); esTag != enTag {
		t.Errorf("English-only server: es ETag %s, en %s; want one payload", esTag, enTag)
	}
	// A personal (local) Spanish dictionary never glosses the shared list:
	// the anonymous ETag must not reveal it.
	var personal int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language, scope, local)
		VALUES ('p-es', 'p es', '1', 'x', 'x', '2026-01-01T00:00:00Z', 'es', 'personal', 1) RETURNING id`).Scan(&personal); err != nil {
		t.Fatal(err)
	}
	pe, err := lexicon.Store{DB: sqlDB}.Get(context.Background(), ids.nichi)
	if err != nil {
		t.Fatal(err)
	}
	pe.Senses = []lexicon.Sense{{Glosses: []string{"sol privado"}}}
	if _, err := (lexicon.Store{DB: sqlDB}).Put(context.Background(), pe, personal); err != nil {
		t.Fatal(err)
	}
	_, enTag = etag("en")
	if esGloss, esTag := etag("es"); esTag != enTag || esGloss != "day" {
		t.Errorf("a personal Spanish dictionary: es %q %s, en %s; want day and one payload", esGloss, esTag, enTag)
	}
	var es int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language)
		VALUES ('d-es', 'd es', '1', 'x', 'x', '2026-01-01T00:00:00Z', 'es') RETURNING id`).Scan(&es); err != nil {
		t.Fatal(err)
	}
	st := lexicon.Store{DB: sqlDB}
	e, err := st.Get(context.Background(), ids.nichi)
	if err != nil {
		t.Fatal(err)
	}
	e.Senses = []lexicon.Sense{{Glosses: []string{"sol"}}}
	if _, err := st.Put(context.Background(), e, es); err != nil {
		t.Fatal(err)
	}
	esGloss, esTag := etag("es")
	enGloss, enTag := etag("en")
	if esGloss != "sol" || enGloss != "day" || esTag == enTag {
		t.Errorf("with a Spanish dictionary: es %q %s, en %q %s; want sol and day, two ETags", esGloss, esTag, enGloss, enTag)
	}
	if _, deTag := etag("de"); deTag != enTag {
		t.Errorf("no German dictionary: de ETag %s, en %s", deTag, enTag)
	}
}

// scopedTop is the first word and its gloss of the Top 500 deck of the
// frequency pack the fixture Yomitan upload made under packID, as token
// gets it (status, and "" "" unless 200).
func scopedTop(t *testing.T, e *scopeEnv, packID, token string) (status int, written, gloss string) {
	t.Helper()
	var id int64
	if err := e.db.QueryRow(`SELECT id FROM frequency_packs WHERE pack_id = ?`, packID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	resp, body := getWithLanguage(t, e.ts.URL, fmt.Sprintf("/api/frequency-packs/%d/top?size=500", id), token, "en")
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, "", ""
	}
	var got struct {
		Entries []struct {
			Written string `json:"written"`
			Gloss   string `json:"gloss"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(body, &got); err != nil || len(got.Entries) == 0 {
		t.Fatalf("top = %s (%v), want words", body, err)
	}
	return resp.StatusCode, got.Entries[0].Written, got.Entries[0].Gloss
}

// TestPersonalFrequencyTopUsesItsScope: a personal Yomitan upload makes a
// personal frequency pack whose top word (学校) only the same upload's
// personal dictionary has; its deck is built in the owner's scope, so it
// carries the word and that dictionary's gloss. No one else gets it.
func TestPersonalFrequencyTopUsesItsScope(t *testing.T) {
	e := newScopeEnv(t)
	if code, b := e.upload(t, "/api/account/dictionaries", e.cat); code != 201 {
		t.Fatalf("import = %d %s", code, b)
	}
	packID := "~u" + itoa(e.catID) + ".yomitan-qinqin-fixture-yomitan-dictionary"
	if status, written, gloss := scopedTop(t, e, packID, e.cat); status != 200 || written != "学校" || gloss != "school" {
		t.Errorf("cat's deck: %d %q %q, want 学校 glossed school", status, written, gloss)
	}
	if status, _, _ := scopedTop(t, e, packID, e.ann); status != http.StatusNotFound {
		t.Errorf("ann gets cat's deck: %d", status)
	}
}

// TestGroupFrequencyTopUsesItsScope: a group's Yomitan upload makes a group
// frequency pack; a member's deck carries the group dictionary's word and
// gloss, and an outsider gets none.
func TestGroupFrequencyTopUsesItsScope(t *testing.T) {
	e := newScopeEnv(t)
	if code, b := e.upload(t, "/api/groups/"+e.group+"/dictionaries", e.ann); code != 201 {
		t.Fatalf("import = %d %s", code, b)
	}
	packID := "~g" + e.group + ".yomitan-qinqin-fixture-yomitan-dictionary"
	if status, written, gloss := scopedTop(t, e, packID, e.ben); status != 200 || written != "学校" || gloss != "school" {
		t.Errorf("ben's deck: %d %q %q, want 学校 glossed school", status, written, gloss)
	}
	if status, _, _ := scopedTop(t, e, packID, e.cat); status != http.StatusNotFound {
		t.Errorf("cat gets the group's deck: %d", status)
	}
}
