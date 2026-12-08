package api_test

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/deckexport"
	"qinqin/internal/lexicon"
	"qinqin/internal/study/rows"
)

// The Anki import (#60, docs/contracts/anki-import/): the routes against a
// package #141's export writes, the answers' shapes (preview.json,
// result.json), re-import, two users, refusals.

type ankiEnv struct {
	url, dataDir string
	db           *sql.DB
	alice, bob   string
	wsA, wsB     int64
	xuexi, shui  int64
	pkg, csvFile []byte
}

func newAnkiEnv(t *testing.T) *ankiEnv {
	t.Helper()
	ts, sqlDB, dataDir := newServerWithDir(t)
	e := &ankiEnv{url: ts.URL, db: sqlDB, dataDir: dataDir}
	e.alice = registerUser(t, ts.URL, "alice", "")
	e.bob = registerUser(t, ts.URL, "bob", e.alice)
	e.wsA = newWorkspace(t, ts.URL, e.alice, "zh", "Chinese")
	e.wsB = newWorkspace(t, ts.URL, e.bob, "zh", "Chinese")
	var dict int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('d', 'd', '1', 'x', 'x', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
		t.Fatal(err)
	}
	st := lexicon.Store{DB: sqlDB}
	put := func(word, pinyin, plain string) int64 {
		id, err := st.Put(context.Background(), &lexicon.Entry{Language: "zh", Kind: "word", Key: "z:" + word, Forms: []lexicon.Form{{Text: word}},
			Readings: []lexicon.Reading{{Type: "pinyin", Value: pinyin, Plain: plain}}, Senses: []lexicon.Sense{{Glosses: []string{"g"}}}}, dict)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	e.xuexi, e.shui = put("学习", "xué xí", "xuexi"), put("水", "shuǐ", "shui")
	e.pkg = ankiPackage(t)
	e.csvFile = []byte("Word,Reading,Meaning\n水,shuǐ,water\n龘,dá,dragons\n")
	return e
}

// ankiPackage is #141's export of 学习 (vocab with two reviews, a suspended
// reverse card), 水 and 龘 (no entry here) in the deck HSK.
func ankiPackage(t *testing.T) []byte {
	t.Helper()
	at := func(s string) time.Time { v, _ := time.Parse(time.RFC3339, s); return v }
	last := at("2026-11-20T09:00:00Z")
	card := func(id, kind string, entry int64, extra string) rows.Card {
		return rows.Card{ID: id, Kind: kind, EntryID: entry, DeckIDs: []string{"d1"}, CreatedAt: "2026-11-01T10:00:00Z", Extra: json.RawMessage(extra)}
	}
	x := &deckexport.Export{
		Cards: []rows.Card{
			card("c-vocab-1", "vocab", 1, `{"tags":["hsk1"]}`),
			card("c-reverse-1", "reverse", 1, `{"suspended":{"at":"2026-11-25T00:00:00Z","reason":"manual"}}`),
			card("c-vocab-2", "vocab", 2, `{}`),
			card("c-vocab-3", "vocab", 3, `{}`),
		},
		Options: deckexport.Options{Scheduling: true, GeneralDeck: "General", Decks: map[string]string{"d1": "HSK"},
			Schedules: map[string]*deckexport.Schedule{"c-vocab-1": {State: 2, Due: at("2026-12-01T09:00:00Z"), Stability: 10, Difficulty: 5, LastReview: &last, Reviews: 2}}},
		Reviews: map[string][]deckexport.Review{"c-vocab-1": {{TS: at("2026-11-10T09:00:00Z"), Grade: 3, DurationMs: 4000}, {TS: last, Grade: 4, DurationMs: 2000}}},
		Now:     time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC),
		Load: func(context.Context, []rows.Card) (deckexport.Book, error) {
			return deckexport.Book{Entries: map[int64]deckexport.Entry{
				1: {Written: "学习", Readings: []string{"xué xí"}, Glosses: []string{"to study"}},
				2: {Written: "水", Readings: []string{"shuǐ"}, Glosses: []string{"water"}},
				3: {Written: "龘", Readings: []string{"dá"}, Glosses: []string{"dragons"}},
			}}, nil
		},
	}
	var buf bytes.Buffer
	if err := deckexport.WriteAPKG(context.Background(), &buf, x, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (e *ankiEnv) upload(t *testing.T, path, token string, fields map[string]string, name string, data []byte) (int, string, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, k := range []string{"workspace", "mapping", "deck"} {
		if v, ok := fields[k]; ok {
			mw.WriteField(k, v)
		}
	}
	fw, _ := mw.CreateFormFile("file", name)
	fw.Write(data)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, e.url+path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var m map[string]any
	json.Unmarshal(raw, &m)
	code, _ := m["error"].(string)
	return resp.StatusCode, code, m
}

func ankiWS(id int64) map[string]string {
	return map[string]string{"workspace": strconv.FormatInt(id, 10)}
}

// sameShape: every object of got has exactly the members of want's object
// at the same place (lists: against want's first item).
func ankiSameShape(t *testing.T, where string, got, want any) {
	t.Helper()
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			t.Errorf("%s: %T, want an object", where, got)
			return
		}
		var gk, wk []string
		for k := range g {
			gk = append(gk, k)
		}
		for k := range w {
			wk = append(wk, k)
		}
		slices.Sort(gk)
		slices.Sort(wk)
		if !slices.Equal(gk, wk) {
			t.Errorf("%s: members %v, want %v", where, gk, wk)
			return
		}
		for k := range w {
			ankiSameShape(t, where+"."+k, g[k], w[k])
		}
	case []any:
		g, ok := got.([]any)
		if !ok {
			t.Errorf("%s: %T, want a list", where, got)
			return
		}
		if len(w) > 0 {
			for i := range g {
				ankiSameShape(t, where+"["+strconv.Itoa(i)+"]", g[i], w[0])
			}
		}
	}
}

func example(t *testing.T, file string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/anki-import/" + file)
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Examples []struct {
			Answer map[string]any `json:"answer"`
		} `json:"examples"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	return fx.Examples[0].Answer
}

func num(m map[string]any, path ...string) int {
	var v any = m
	for _, p := range path {
		v = v.(map[string]any)[p]
	}
	f, _ := v.(float64)
	return int(f)
}

func TestAnkiImportContract(t *testing.T) {
	e := newAnkiEnv(t)
	status, _, preview := e.upload(t, "/api/import/anki/preview", e.alice, ankiWS(e.wsA), "HSK.apkg", e.pkg)
	if status != http.StatusOK {
		t.Fatalf("preview = %d %v", status, preview)
	}
	ankiSameShape(t, "preview", preview, example(t, "preview.json"))
	if num(preview, "counts", "notes") != 3 || num(preview, "counts", "matched") != 2 || num(preview, "counts", "unmatched") != 1 ||
		num(preview, "counts", "reviews") != 2 || preview["format"] != "apkg" {
		t.Fatalf("preview %v", preview)
	}
	if u := preview["unmatched"].([]any); len(u) != 1 || u[0].(map[string]any)["written"] != "龘" {
		t.Fatalf("unmatched %v", u)
	}
	var stored int
	e.db.QueryRow(`SELECT count(*) FROM study_cards`).Scan(&stored)
	if stored != 0 {
		t.Fatal("the preview stored cards")
	}

	status, _, res := e.upload(t, "/api/import/anki", e.alice, ankiWS(e.wsA), "HSK.apkg", e.pkg)
	if status != http.StatusOK {
		t.Fatalf("import = %d %v", status, res)
	}
	ankiSameShape(t, "result", res, example(t, "result.json"))
	if num(res, "cardsCreated") != 3 || num(res, "decksCreated") != 1 || num(res, "reviewsAdded") != 2 || num(res, "unmatched") != 1 {
		t.Fatalf("result %v", res)
	}
	status, _, again := e.upload(t, "/api/import/anki", e.alice, ankiWS(e.wsA), "HSK.apkg", e.pkg)
	if status != http.StatusOK || num(again, "cardsCreated") != 0 || num(again, "cardsAlready") != 3 || num(again, "reviewsAdded") != 0 ||
		num(again, "reviewsKnown") != 2 {
		t.Fatalf("again = %d %v", status, again)
	}

	// The rows sync like the learner's own: a pull after the write's second ships them.
	time.Sleep(1100 * time.Millisecond)
	_, _, pulledRaw := get(t, e.url, "/api/sync/pull?v=2&collections=cards,decks,events", e.alice)
	pulled := string(pulledRaw)
	for _, want := range []string{`"c-vocab-` + strconv.FormatInt(e.xuexi, 10) + `"`, `"c-reverse-` + strconv.FormatInt(e.xuexi, 10) + `"`,
		`"name":"HSK"`, `"device":"anki"`, `"grade":4`} {
		if !strings.Contains(pulled, want) {
			t.Errorf("the pull lacks %s", want)
		}
	}
	// Bob sees none of it, and his own import is his.
	_, _, bobRaw := get(t, e.url, "/api/sync/pull?v=2&collections=cards,decks,events", e.bob)
	if bobPull := string(bobRaw); strings.Contains(bobPull, "c-vocab-") || strings.Contains(bobPull, `"HSK"`) {
		t.Fatal("bob's pull shows alice's import")
	}
	status, _, bres := e.upload(t, "/api/import/anki", e.bob, ankiWS(e.wsB), "HSK.apkg", e.pkg)
	if status != http.StatusOK || num(bres, "cardsCreated") != 3 || num(bres, "reviewsAdded") != 2 {
		t.Fatalf("bob's import = %d %v", status, bres)
	}
}

func TestAnkiImportCSVIntoOneDeckWithAMapping(t *testing.T) {
	e := newAnkiEnv(t)
	fields := ankiWS(e.wsA)
	fields["deck"] = "general"
	fields["mapping"] = `{"csv":{"written":0,"reading":-1}}`
	status, _, p := e.upload(t, "/api/import/anki/preview", e.alice, fields, "words.csv", e.csvFile)
	if status != http.StatusOK || p["format"] != "csv" || num(p, "counts", "matched") != 1 || len(p["decks"].([]any)) != 0 {
		t.Fatalf("preview = %d %v", status, p)
	}
	nt := p["noteTypes"].([]any)[0].(map[string]any)
	if m := nt["mapping"].(map[string]any); m["written"] != 0.0 || m["reading"] != -1.0 {
		t.Fatalf("mapping %v", m)
	}
	status, _, res := e.upload(t, "/api/import/anki", e.alice, fields, "words.csv", e.csvFile)
	if status != http.StatusOK || num(res, "cardsCreated") != 1 || num(res, "decksCreated") != 0 {
		t.Fatalf("import = %d %v", status, res)
	}
	var decks string
	e.db.QueryRow(`SELECT deck_ids FROM study_cards WHERE id = ?`, "c-vocab-"+strconv.FormatInt(e.shui, 10)).Scan(&decks)
	if decks != `["general"]` {
		t.Fatalf("deck ids %s", decks)
	}
}

func TestAnkiImportRefusals(t *testing.T) {
	e := newAnkiEnv(t)
	for _, path := range []string{"/api/import/anki/preview", "/api/import/anki"} {
		if s, _, _ := e.upload(t, path, "", ankiWS(e.wsA), "HSK.apkg", e.pkg); s != http.StatusUnauthorized {
			t.Errorf("%s anonymous = %d", path, s)
		}
		if s, c, _ := e.upload(t, path, e.bob, ankiWS(e.wsA), "HSK.apkg", e.pkg); s != http.StatusNotFound || c != "not_found" {
			t.Errorf("%s into alice's workspace = %d %s", path, s, c)
		}
	}
	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	w, _ := zw.Create("readme.txt")
	w.Write([]byte("no collection"))
	zw.Close()
	png := []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("\x00", 64))
	for name, c := range map[string]struct {
		fields map[string]string
		file   []byte
		status int
		code   string
	}{
		"a zip without a collection": {ankiWS(e.wsA), zipBuf.Bytes(), 422, "anki_import_unreadable"},
		"a picture":                  {ankiWS(e.wsA), png, 415, "anki_import_unsupported"},
		"an empty text":              {ankiWS(e.wsA), []byte("Word,Reading\n"), 422, "anki_import_empty"},
		"no workspace":               {map[string]string{}, e.csvFile, 400, "bad_request"},
		"a broken mapping":           {map[string]string{"workspace": strconv.FormatInt(e.wsA, 10), "mapping": "[1"}, e.csvFile, 400, "bad_request"},
		"an unknown deck":            {map[string]string{"workspace": strconv.FormatInt(e.wsA, 10), "deck": "d-nope"}, e.csvFile, 404, "not_found"},
	} {
		if s, code, _ := e.upload(t, "/api/import/anki/preview", e.alice, c.fields, "f", c.file); s != c.status || code != c.code {
			t.Errorf("%s: %d %s, want %d %s", name, s, code, c.status, c.code)
		}
	}
	// Nothing is left behind in the import's temporary folder.
	entries, _ := os.ReadDir(e.tmpDir(t))
	if len(entries) != 0 {
		t.Errorf("left behind: %v", entries)
	}
}

// tmpDir is the import's temporary folder of the test server.
func (e *ankiEnv) tmpDir(t *testing.T) string { return e.dataDir + "/tmp/anki-import" }
