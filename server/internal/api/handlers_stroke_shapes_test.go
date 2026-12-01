package api_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/pack"
	"qinqin/internal/strokes"
)

// importStrokePack installs a strokes pack whose chars map a character to its medians (outlines made up).
func importStrokePack(t *testing.T, sqlDB *sql.DB, id string, languages []string, chars map[string][][][]float64) {
	t.Helper()
	dir := t.TempDir()
	m, _ := json.Marshal(map[string]any{
		"id": id, "name": "Stroke data " + id, "version": "1", "type": "strokes", "languages": languages,
		"license": "CC BY-SA 3.0", "attribution": "Test fixture", "format": "hanzi-writer-jsonl-gz",
	})
	var lines bytes.Buffer
	for ch, medians := range chars {
		outlines := make([]string, len(medians))
		for i := range outlines {
			outlines[i] = "M 0 0"
		}
		l, _ := json.Marshal(map[string]any{"char": ch, "data": map[string]any{"strokes": outlines, "medians": medians}})
		lines.Write(append(l, '\n'))
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write(lines.Bytes())
	zw.Close()
	for name, body := range map[string][]byte{"manifest.json": m, strokes.DataFile: gz.Bytes()} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := strokes.Import(context.Background(), sqlDB, p); err != nil {
		t.Fatal(err)
	}
}

// TestStrokeShapesRouteFixture: docs/contracts/handwriting/route.json (contract 69) — the packs installed in order,
// every language's body as the fixture says.
func TestStrokeShapesRouteFixture(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/handwriting/route.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Packs []struct {
			ID        string                   `json:"id"`
			Languages []string                 `json:"languages"`
			Chars     map[string][][][]float64 `json:"chars"`
		} `json:"packs"`
		Cases []struct {
			Language string          `json:"language"`
			Body     json.RawMessage `json:"body"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	ts, sqlDB := newServer(t)
	for _, p := range fx.Packs {
		importStrokePack(t, sqlDB, p.ID, p.Languages, p.Chars)
	}
	if len(fx.Cases) != 3 {
		t.Fatalf("%d cases", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		resp, body := getPlain(t, ts.URL, "/api/stroke-shapes?language="+c.Language, nil)
		if resp.StatusCode != http.StatusOK || !jsonEqual(t, body, c.Body) {
			t.Errorf("%s: status %d body\n%s\nwant\n%s", c.Language, resp.StatusCode, body, c.Body)
		}
		if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("%s: Content-Type = %q", c.Language, ct)
		}
	}
}

func TestStrokeShapesRejectsBadLanguage(t *testing.T) {
	ts, _ := newServer(t)
	for _, q := range []string{"", "?language=", "?language=JA", "?language=x!", "?language=" + strings.Repeat("a", 17)} {
		if resp, _ := getPlain(t, ts.URL, "/api/stroke-shapes"+q, nil); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("query %q: status %d, want 400", q, resp.StatusCode)
		}
	}
}

// A regional code asks for its primary language.
func TestStrokeShapesRegionalCode(t *testing.T) {
	ts, sqlDB := newServer(t)
	importStrokePack(t, sqlDB, "p", []string{"zh"}, map[string][][][]float64{"一": {{{0, 400}, {1024, 400}}}})
	_, zh := getPlain(t, ts.URL, "/api/stroke-shapes?language=zh", nil)
	_, tw := getPlain(t, ts.URL, "/api/stroke-shapes?language=zh-tw", nil)
	if !bytes.Equal(zh, tw) || !strings.Contains(string(zh), `"count":1`) {
		t.Errorf("zh %s\nzh-tw %s", zh, tw)
	}
}

func TestStrokeShapesCachingAndGzip(t *testing.T) {
	ts, sqlDB := newServer(t)
	importStrokePack(t, sqlDB, "p", []string{"zh"}, map[string][][][]float64{"一": {{{0, 400}, {1024, 400}}}})

	resp, body := getPlain(t, ts.URL, "/api/stroke-shapes?language=zh", nil)
	etag := resp.Header.Get("ETag")
	if !strings.HasPrefix(etag, `W/"shapes1-zh-1-`) {
		t.Fatalf("ETag = %q", etag)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "private, max-age=0, must-revalidate" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if r, b := getPlain(t, ts.URL, "/api/stroke-shapes?language=zh", map[string]string{"If-None-Match": etag}); r.StatusCode != http.StatusNotModified || len(b) != 0 {
		t.Errorf("If-None-Match: status %d, body %q", r.StatusCode, b)
	}
	r, gz := getPlain(t, ts.URL, "/api/stroke-shapes?language=zh", map[string]string{"Accept-Encoding": "gzip"})
	if r.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("Content-Encoding = %q", r.Header.Get("Content-Encoding"))
	}
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := io.ReadAll(zr)
	if !bytes.Equal(plain, body) {
		t.Errorf("gzip body differs: %s vs %s", plain, body)
	}

	// A re-import with other medians moves the ETag and the body (in the same second).
	importStrokePack(t, sqlDB, "p", []string{"zh"}, map[string][][][]float64{"一": {{{0, 400}, {1024, 300}}}, "二": {{{0, 600}, {1024, 600}}, {{0, 200}, {1024, 200}}}})
	r, b := getPlain(t, ts.URL, "/api/stroke-shapes?language=zh", map[string]string{"If-None-Match": etag})
	if r.StatusCode != http.StatusOK || r.Header.Get("ETag") == etag || !strings.Contains(string(b), "二") {
		t.Errorf("after a re-import: status %d, ETag %q (was %q), body %s", r.StatusCode, r.Header.Get("ETag"), etag, b)
	}
}

// Public shared data: an anonymous caller and two different users get byte-identical bodies, no method but GET is
// served.
func TestStrokeShapesSameForEveryCaller(t *testing.T) {
	ts, sqlDB := newServer(t)
	importStrokePack(t, sqlDB, "p", []string{"ja"}, map[string][][][]float64{"あ": {{{300, 700}, {700, 700}}}})
	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bob", alice)
	const path = "/api/stroke-shapes?language=ja"
	_, anon := getPlain(t, ts.URL, path, nil)
	_, a := getPlain(t, ts.URL, path, map[string]string{"Authorization": "Bearer " + alice})
	_, b := getPlain(t, ts.URL, path, map[string]string{"Authorization": "Bearer " + bob})
	if !bytes.Equal(anon, a) || !bytes.Equal(a, b) || !strings.Contains(string(anon), "あ") {
		t.Errorf("bodies differ:\nanon %s\nalice %s\nbob %s", anon, a, b)
	}
	if resp := doJSON(t, http.MethodPost, ts.URL, "/api/stroke-shapes", alice, nil); resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST: status %d, want 405", resp.StatusCode)
	}
}
