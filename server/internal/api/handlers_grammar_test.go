package api_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/grammar"
	"qinqin/internal/pack"
)

// grammarFixture is the shared grammar pack fixture, relative to this
// package's test working directory.
const grammarFixture = "../grammar/testdata/zh-mini"

func TestGrammarRoutes(t *testing.T) {
	ts, sqlDB := newServer(t)
	pk, err := pack.LoadPack(grammarFixture)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grammar.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}

	// Public: no session.
	resp := getEntry(t, ts.URL, "/api/grammar")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/grammar = %d: %s", resp.StatusCode, body)
	}
	var packs []map[string]any
	if err := json.Unmarshal(body, &packs); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	if len(packs) != 1 {
		t.Fatalf("packs = %v", packs)
	}
	for _, k := range []string{"packId", "name", "version", "language", "license", "attribution", "notice", "levels", "lessons"} {
		if _, ok := packs[0][k]; !ok {
			t.Errorf("pack lacks key %q: %v", k, packs[0])
		}
	}
	if lessons, _ := packs[0]["lessons"].([]any); len(lessons) != 3 {
		t.Errorf("lessons = %v, want 3", packs[0]["lessons"])
	}

	// Language filter.
	for lang, want := range map[string]int{"zh": 1, "ja": 0} {
		resp := getEntry(t, ts.URL, "/api/grammar?language="+lang)
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var got []any
		if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &got) != nil || len(got) != want {
			t.Errorf("language=%s: %d %s, want %d packs", lang, resp.StatusCode, body, want)
		}
		if lang == "ja" && string(body) != "[]\n" && string(body) != "[]" {
			t.Errorf("language=ja body = %q, want an empty array", body)
		}
	}

	// One lesson.
	resp = getEntry(t, ts.URL, "/api/grammar/zh-grammar-mini/bu")
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET lesson = %d: %s", resp.StatusCode, body)
	}
	var view struct {
		Pack   map[string]any `json:"pack"`
		Lesson struct {
			ID       string `json:"id"`
			Title    string `json:"title"`
			Examples []struct {
				Focus string `json:"focus"`
			} `json:"examples"`
		} `json:"lesson"`
		Prev string `json:"prev"`
		Next string `json:"next"`
	}
	if err := json.Unmarshal(body, &view); err != nil {
		t.Fatal(err)
	}
	if view.Lesson.ID != "bu" || view.Lesson.Examples[0].Focus != "不" || view.Prev != "shi" || view.Next != "ge" {
		t.Errorf("view = %+v", view)
	}
	if view.Pack["license"] != "CC0-1.0" || view.Pack["packId"] != "zh-grammar-mini" {
		t.Errorf("pack credits = %v", view.Pack)
	}
	if _, has := view.Pack["lessons"]; has {
		t.Errorf("lesson view's pack carries the lesson list: %v", view.Pack)
	}
	// The related lessons of other packs (sameAs) are always an array.
	if !strings.Contains(string(body), `"related":[]`) {
		t.Errorf("lesson view lacks an empty related array: %s", body)
	}

	// Unknown lesson and pack: 404 with the JSON error.
	for _, path := range []string{"/api/grammar/zh-grammar-mini/nope", "/api/grammar/nope/shi"} {
		resp := getEntry(t, ts.URL, path)
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
		var e map[string]string
		if json.Unmarshal(body, &e) != nil || e["error"] != "not_found" {
			t.Errorf("GET %s body = %s, want {\"error\":\"not_found\"}", path, body)
		}
	}
}

// A lesson's key words link both ways: the lesson answers the entries of its
// words, and the entry answer lists the lesson.
func TestGrammarKeyWordLinks(t *testing.T) {
	ts, sqlDB := newServer(t)
	ctx := context.Background()
	dp, err := pack.LoadPack(dbtest.DictPack(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(ctx, sqlDB, &dp); err != nil {
		t.Fatal(err)
	}
	gp, err := pack.LoadPack(dbtest.WritePack(t, map[string]string{
		"id": "g", "name": "g", "version": "1", "type": "grammar", "language": "zh", "license": "CC0-1.0",
		"attribution": "qinqin tests", "format": "json",
	}, map[string]string{"lessons.json": `{"levels": [{"id": "l1", "name": "L1", "schemeLevels": []}],
		"lessons": [{"id": "xuexi", "level": "l1", "title": "学习", "summary": "s", "pattern": [], "body": ["b"],
		"examples": [{"id": "x1", "text": "我学习。", "reading": "", "translation": "I study.", "focus": "学习", "distractors": []}],
		"words": ["没有这个词", "学习"]}]}`}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grammar.Import(ctx, sqlDB, gp); err != nil {
		t.Fatal(err)
	}
	resp := getEntry(t, ts.URL, "/api/grammar/g/xuexi")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var view struct {
		Lesson struct {
			Words []string `json:"words"`
		} `json:"lesson"`
		WordEntries []struct {
			Word    string `json:"word"`
			EntryID int64  `json:"entryId"`
		} `json:"wordEntries"`
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &view) != nil {
		t.Fatalf("GET lesson = %d %s", resp.StatusCode, body)
	}
	if len(view.Lesson.Words) != 2 || len(view.WordEntries) != 1 || view.WordEntries[0].Word != "学习" || view.WordEntries[0].EntryID == 0 {
		t.Fatalf("lesson words = %v, entries %+v; want 学习 linked, the unknown word left out", view.Lesson.Words, view.WordEntries)
	}
	resp = getEntry(t, ts.URL, "/api/entries/"+strconv.FormatInt(view.WordEntries[0].EntryID, 10))
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	var entry struct {
		Grammar []grammar.WordLesson `json:"grammar"`
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &entry) != nil {
		t.Fatalf("GET entry = %d %s", resp.StatusCode, body)
	}
	if len(entry.Grammar) != 1 || entry.Grammar[0] != (grammar.WordLesson{Point: "g:xuexi", Pack: "g", Lesson: "xuexi", Title: "学习", Level: "l1", GlossLanguage: "en"}) {
		t.Errorf("entry grammar = %+v", entry.Grammar)
	}
}

// getGrammarList requests GET /api/grammar with query and headers, without
// the transport's own decompression.
func getGrammarList(t *testing.T, tsURL, query string, header map[string]string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, tsURL+"/api/grammar"+query, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET /api/grammar%s: %v", query, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, body
}

// TestGrammarListCachedAndCompact: lessons=0 leaves the summaries out, the
// list is revalidated with its ETag (304 while the packs are unchanged),
// gzip-compressed on request, and a re-import that changes a lesson gives a
// new ETag and the new title (#1050).
func TestGrammarListCachedAndCompact(t *testing.T) {
	ts, sqlDB := newServer(t)
	pk, err := pack.LoadPack(grammarFixture)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grammar.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}

	resp, body := getGrammarList(t, ts.URL, "?lessons=0", nil)
	var credits []map[string]any
	if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &credits) != nil || len(credits) != 1 {
		t.Fatalf("lessons=0: %d %s", resp.StatusCode, body)
	}
	if _, ok := credits[0]["lessons"]; ok {
		t.Errorf("lessons=0 still lists lessons: %v", credits[0])
	}
	for _, k := range []string{"packId", "name", "license", "attribution", "levels", "glossLanguage"} {
		if _, ok := credits[0][k]; !ok {
			t.Errorf("lessons=0 pack lacks %q: %v", k, credits[0])
		}
	}

	resp, body = getGrammarList(t, ts.URL, "?language=zh", nil)
	etag := resp.Header.Get("ETag")
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(etag, `W/"grammar`) {
		t.Fatalf("language=zh: %d etag %q", resp.StatusCode, etag)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "private, max-age=0, must-revalidate" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if !strings.Contains(string(body), `"lessons"`) {
		t.Errorf("language=zh has no lessons: %s", body)
	}
	_, credBody := getGrammarList(t, ts.URL, "?language=zh&lessons=0", nil)
	if credResp, _ := getGrammarList(t, ts.URL, "?language=zh&lessons=0", nil); credResp.Header.Get("ETag") == etag {
		t.Errorf("the two forms share the ETag %q", etag)
	}
	if strings.Contains(string(credBody), `"lessons"`) {
		t.Errorf("language=zh&lessons=0 lists lessons: %s", credBody)
	}

	resp, b := getGrammarList(t, ts.URL, "?language=zh", map[string]string{"If-None-Match": etag})
	if resp.StatusCode != http.StatusNotModified || len(b) != 0 {
		t.Errorf("If-None-Match: %d %q, want a bodyless 304", resp.StatusCode, b)
	}
	resp, b = getGrammarList(t, ts.URL, "?language=zh", map[string]string{"Accept-Encoding": "gzip"})
	if resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("Accept-Encoding gzip: encoding %q", resp.Header.Get("Content-Encoding"))
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	unzipped, _ := io.ReadAll(zr)
	if !bytes.Equal(unzipped, body) {
		t.Errorf("gzip body differs from the plain one")
	}

	// A changed lesson: a copy of the fixture with another title.
	dir := t.TempDir()
	for _, name := range []string{"manifest.json", "lessons.json"} {
		data, err := os.ReadFile(filepath.Join(grammarFixture, name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "lessons.json" {
			data = bytes.Replace(data, []byte(`"是: A is B"`), []byte(`"是: A is B (new)"`), 1)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	changed, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grammar.Import(context.Background(), sqlDB, changed); err != nil {
		t.Fatal(err)
	}
	resp, b = getGrammarList(t, ts.URL, "?language=zh", map[string]string{"If-None-Match": etag})
	if resp.StatusCode != http.StatusOK || resp.Header.Get("ETag") == etag || !strings.Contains(string(b), "(new)") {
		t.Errorf("after the re-import: %d etag %q (was %q), body %s", resp.StatusCode, resp.Header.Get("ETag"), etag, b)
	}

	// Uninstalling empties the list at once.
	if err := grammar.Uninstall(context.Background(), sqlDB, pk.Manifest.ID); err != nil {
		t.Fatal(err)
	}
	if _, b := getGrammarList(t, ts.URL, "?language=zh", nil); string(b) != "[]" {
		t.Errorf("after the uninstall: %s, want []", b)
	}
}
