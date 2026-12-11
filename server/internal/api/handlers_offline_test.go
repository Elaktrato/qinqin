package api

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/datapkg"
	"qinqin/internal/offlinedict"
)

// offlineWorld is the gate server with the package builder running the offline files too (as serve wires it), a zh
// dictionary installed and built, and a second signed-in user.
type offlineWorld struct {
	pkgWorld
	b       *datapkg.Builder
	other   string // a session of gate-other
	otherID int64
}

func newOfflineWorld(t *testing.T) offlineWorld {
	t.Helper()
	s, h, _, a, sqlDB := newGateServerFresh(t)
	s.limits = newAuthLimits(walkPolicy())
	b := datapkg.NewBuilder(datapkg.Registry{DB: sqlDB, Dir: filepath.Join(s.dataDir, "packages")}, t.Logf)
	b.SetExtra(offlinedict.Store{DB: sqlDB, Dir: filepath.Join(s.dataDir, "offline")})
	runBuilder(t, b)
	s.packages = b
	importJSONDict(t, s, "zh-test", "zh")
	w := offlineWorld{pkgWorld: pkgWorld{s: s, h: h, a: a, reg: b.Registry()}, b: b}
	// The import queued the package and offline builds: the world's own
	// writes start once they settled, as newPkgWorld's do.
	w.wait(t)
	w.tok = newTokenActors(t, sqlDB)
	if err := sqlDB.QueryRow(`SELECT id FROM users WHERE username = 'gate-user'`).Scan(&w.user1); err != nil {
		t.Fatal(err)
	}
	res, err := sqlDB.Exec(`INSERT INTO users (username, hash, admin, updated_at, created_at) VALUES ('gate-other', 'x', 0, 't', 't')`)
	if err != nil {
		t.Fatal(err)
	}
	w.otherID, _ = res.LastInsertId()
	if w.other, err = auth.NewSession(context.Background(), sqlDB, w.otherID, auth.LoginOptions{Level: "full"}); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w offlineWorld) wait(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := w.b.Wait(ctx); err != nil {
		t.Fatal(err)
	}
}

type offlineCatalogue struct {
	InstanceID   string                       `json:"instanceId"`
	Dictionaries []map[string]json.RawMessage `json:"dictionaries"`
	Strokes      []map[string]json.RawMessage `json:"strokes"`
}

func (w offlineWorld) catalogue(t *testing.T, token string) (offlineCatalogue, []byte) {
	t.Helper()
	rec := w.get(t, "/api/offline/dictionaries", token, nil)
	if rec.Code != 200 {
		t.Fatalf("catalogue: %d %s", rec.Code, rec.Body)
	}
	var c offlineCatalogue
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	return c, rec.Body.Bytes()
}

func rowNamed(t *testing.T, c offlineCatalogue, packID string) map[string]json.RawMessage {
	t.Helper()
	for _, d := range c.Dictionaries {
		if string(d["packId"]) == strconv.Quote(packID) {
			return d
		}
	}
	return nil
}

func TestOfflineRoutesNeedAFullSessionAndNoToken(t *testing.T) {
	w := newOfflineWorld(t)
	for _, path := range []string{"/api/offline/dictionaries", "/api/offline/dictionaries/1/1/0", "/api/offline/strokes/zh/1/0",
		"/api/offline/corrections?language=zh"} {
		if rec := w.get(t, path, "", nil); rec.Code != 401 {
			t.Errorf("%s anonymous: %d", path, rec.Code)
		}
		if rec := w.get(t, path, w.tok.patR, nil); rec.Code != 403 || errCode(rec) != "token_not_allowed" {
			t.Errorf("%s with a read token: %d %s", path, rec.Code, errCode(rec))
		}
	}
}

func TestOfflineCatalogueShapeChunksAndErrors(t *testing.T) {
	w := newOfflineWorld(t)
	var fx struct {
		DictionaryKeys []string `json:"dictionaryKeys"`
		DeviceKeys     []string `json:"deviceKeys"`
		StrokesKeys    []string `json:"strokesKeys"`
		ChunkKeys      []string `json:"chunkKeys"`
	}
	raw, _ := os.ReadFile("../../../docs/contracts/offline/catalogue.json")
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	c, body := w.catalogue(t, w.a.user)
	var top map[string]json.RawMessage
	json.Unmarshal(body, &top)
	if got := sorted(keysOf(top)); !slices.Equal(got, []string{"dictionaries", "format", "instanceId", "strokes"}) {
		t.Errorf("top-level keys %v", got)
	}
	d := rowNamed(t, c, "zh-test")
	if d == nil {
		t.Fatalf("zh-test not listed: %s", body)
	}
	// A ready row built by this server carries its device estimate (deviceKeys).
	if want := sorted(append(slices.Clone(fx.DictionaryKeys), fx.DeviceKeys...)); !slices.Equal(sorted(keysOf(d)), want) {
		t.Errorf("row keys %v, want %v", sorted(keysOf(d)), want)
	}
	var device, download int64
	json.Unmarshal(d["deviceBytes"], &device)
	json.Unmarshal(d["bytes"], &download)
	if device <= download {
		t.Errorf("deviceBytes %d, not more than the %d bytes download", device, download)
	}
	if string(d["state"]) != `"ready"` || string(d["revision"]) != "1" || string(d["scope"]) != `"server"` {
		t.Fatalf("row %s", body)
	}
	var chunks []map[string]json.RawMessage
	json.Unmarshal(d["chunks"], &chunks)
	if len(chunks) != 1 || !slices.Equal(sorted(keysOf(chunks[0])), sorted(fx.ChunkKeys)) {
		t.Fatalf("chunks %s", d["chunks"])
	}
	var id int64
	json.Unmarshal(d["id"], &id)

	// ETag and If-None-Match.
	rec := w.get(t, "/api/offline/dictionaries", w.a.user, nil)
	etag := rec.Header().Get("ETag")
	if etag == "" || rec.Header().Get("Cache-Control") != "private, no-cache" {
		t.Errorf("headers %v", rec.Header())
	}
	if rec := w.get(t, "/api/offline/dictionaries", w.a.user, map[string]string{"If-None-Match": etag}); rec.Code != 304 || rec.Body.Len() != 0 {
		t.Errorf("If-None-Match: %d", rec.Code)
	}

	// The chunk: the gzip bytes as stored, their SHA-256 the catalogue's.
	url := "/api/offline/dictionaries/" + strconv.FormatInt(id, 10) + "/1/0"
	rec = w.get(t, url, w.a.user, nil)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/gzip" || rec.Header().Get("Content-Encoding") != "" ||
		rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("chunk: %d %v", rec.Code, rec.Header())
	}
	sum := sha256.Sum256(rec.Body.Bytes())
	var want string
	json.Unmarshal(chunks[0]["sha256"], &want)
	if hex.EncodeToString(sum[:]) != want || rec.Header().Get("ETag") != `"`+want+`"` {
		t.Errorf("chunk sha256 %x, catalogue %s", sum, want)
	}
	gz, err := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	text, _ := io.ReadAll(gz)
	if !strings.HasPrefix(string(text), `["e",`) || !strings.Contains(string(text), `"hello"`) {
		t.Errorf("chunk text %s", text)
	}

	// Malformed and unknown paths are 404 not_found.
	for _, p := range []string{
		"/api/offline/dictionaries/" + strconv.FormatInt(id, 10) + "/1/1",
		"/api/offline/dictionaries/" + strconv.FormatInt(id, 10) + "/2/0",
		"/api/offline/dictionaries/" + strconv.FormatInt(id, 10) + "/01/0",
		"/api/offline/dictionaries/" + strconv.FormatInt(id, 10) + "/1/00",
		"/api/offline/dictionaries/" + strconv.FormatInt(id, 10) + "/1/-1",
		"/api/offline/dictionaries/0/1/0", "/api/offline/dictionaries/x/1/0", "/api/offline/dictionaries/999/1/0",
		"/api/offline/strokes/zh/1/0", "/api/offline/strokes/ZH/1/0", "/api/offline/strokes/..%2Fx/1/0",
	} {
		if rec := w.get(t, p, w.a.user, nil); rec.Code != 404 || errCode(rec) != "not_found" {
			t.Errorf("%s: %d %s", p, rec.Code, errCode(rec))
		}
	}

	// A replaced revision past its retention is 410.
	if _, err := w.s.db.Exec(`INSERT INTO offline_dictionary_files (subject, dictionary_id, language, revision, format_version, chunks, state, deleted_at)
		VALUES (?, ?, 'zh', 7, 1, '[{"sha256":"x","bytes":1}]', 'ready', '2000-01-01T00:00:00Z')`, "dictionary:"+strconv.FormatInt(id, 10), id); err != nil {
		t.Fatal(err)
	}
	if rec := w.get(t, "/api/offline/dictionaries/"+strconv.FormatInt(id, 10)+"/7/0", w.a.user, nil); rec.Code != 410 || errCode(rec) != "package_revision_gone" {
		t.Errorf("a purged revision: %d %s", rec.Code, errCode(rec))
	}

	// download_busy is shared with the package downloads.
	r1, _ := w.s.dictArea.downloads.acquire(w.user1, maxDownloadsPerUser)
	r2, _ := w.s.dictArea.downloads.acquire(w.user1, maxDownloadsPerUser)
	if rec := w.get(t, url, w.a.user, nil); rec.Code != 429 || errCode(rec) != "download_busy" || rec.Header().Get("Retry-After") != "5" {
		t.Errorf("a third download: %d %s", rec.Code, errCode(rec))
	}
	if rec := w.get(t, url, w.other, nil); rec.Code != 200 {
		t.Errorf("another user: %d", rec.Code)
	}
	r1()
	r2()
	if n := w.s.dictArea.downloads.count(w.user1); n != 0 {
		t.Errorf("%d slots still held", n)
	}
}

func TestOfflinePersonalDictionaryOnlyForItsOwner(t *testing.T) {
	w := newOfflineWorld(t)
	// gate-other's personal dictionary with one headword of its own.
	if _, err := w.s.db.Exec(`INSERT INTO dictionaries (id, pack_id, name, version, license, attribution, notice, language, updated_at, scope, owner_user_id, local)
		VALUES (50, ?, 'Mine', '1', '', '', '', 'zh', 't', 'personal', ?, 1)`, "~u"+strconv.FormatInt(w.otherID, 10)+".mine", w.otherID); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO entries (id, language, kind, ext_key, updated_at) VALUES (900, 'zh', 'word', 'y:~u` + strconv.FormatInt(w.otherID, 10) + `.mine:secret', 't')`,
		`INSERT INTO forms (entry_id, text, ord, updated_at) VALUES (900, '秘密', 0, 't')`,
		`INSERT INTO senses (entry_id, dictionary_id, ord, glosses, updated_at) VALUES (900, 50, 0, '["a secret"]', 't')`,
	} {
		if _, err := w.s.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	c, body := w.catalogue(t, w.a.user)
	if rowNamed(t, c, "~u"+strconv.FormatInt(w.otherID, 10)+".mine") != nil || strings.Contains(string(body), "Mine") {
		t.Errorf("another user's personal dictionary in the catalogue: %s", body)
	}
	// Its owner's first request builds it.
	c, _ = w.catalogue(t, w.other)
	d := rowNamed(t, c, "~u"+strconv.FormatInt(w.otherID, 10)+".mine")
	if d == nil || string(d["state"]) != `"building"` || string(d["scope"]) != `"personal"` {
		t.Fatalf("the owner's first request: %v", d)
	}
	w.wait(t)
	c, _ = w.catalogue(t, w.other)
	if d := rowNamed(t, c, "~u"+strconv.FormatInt(w.otherID, 10)+".mine"); string(d["state"]) != `"ready"` {
		t.Fatalf("after the build: %v", d)
	}
	if rec := w.get(t, "/api/offline/dictionaries/50/1/0", w.other, nil); rec.Code != 200 {
		t.Errorf("the owner's chunk: %d", rec.Code)
	}
	if rec := w.get(t, "/api/offline/dictionaries/50/1/0", w.a.user, nil); rec.Code != 404 || errCode(rec) != "not_found" {
		t.Errorf("another user's chunk: %d %s", rec.Code, errCode(rec))
	}
	// The server dictionary's file never holds the personal headword.
	srv := rowNamed(t, c, "zh-test")
	var id int64
	json.Unmarshal(srv["id"], &id)
	rec := w.get(t, "/api/offline/dictionaries/"+strconv.FormatInt(id, 10)+"/1/0", w.a.user, nil)
	gz, _ := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
	text, _ := io.ReadAll(gz)
	if strings.Contains(string(text), "秘密") || strings.Contains(string(text), "secret") {
		t.Errorf("the server file holds a personal headword: %s", text)
	}
}

func TestOfflineCorrectionsOverlay(t *testing.T) {
	w := newOfflineWorld(t)
	var fx struct {
		ItemKeys []string `json:"itemKeys"`
	}
	raw, _ := os.ReadFile("../../../docs/contracts/offline/corrections.json")
	json.Unmarshal(raw, &fx)
	var dictID, entryID int64
	w.s.db.QueryRow(`SELECT id FROM dictionaries WHERE pack_id = 'zh-test'`).Scan(&dictID)
	w.s.db.QueryRow(`SELECT entry_id FROM senses WHERE dictionary_id = ?`, dictID).Scan(&entryID)
	if _, err := w.s.db.Exec(`INSERT INTO dictionary_corrections (entry_id, kind, dictionary_id, patch, base, reason, license, status, created_at, decided_at)
		VALUES (?, 'meaning', ?, ?, '{"sense":{"pos":[],"glosses":["hello"]}}', 'r', 'CC0-1.0', 'approved', 't', '2026-12-01T00:00:00Z')`,
		entryID, dictID, `{"sense":{"dictionaryId":`+strconv.FormatInt(dictID, 10)+`,"ord":0,"pos":[],"glosses":["hi"]}}`); err != nil {
		t.Fatal(err)
	}
	rec := w.get(t, "/api/offline/corrections?language=zh", w.a.user, nil)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var o struct {
		Format      int                          `json:"format"`
		Language    string                       `json:"language"`
		Corrections []map[string]json.RawMessage `json:"corrections"`
	}
	json.Unmarshal(rec.Body.Bytes(), &o)
	if o.Format != 1 || o.Language != "zh" || len(o.Corrections) != 1 || !slices.Equal(sorted(keysOf(o.Corrections[0])), sorted(fx.ItemKeys)) {
		t.Errorf("overlay %s", rec.Body)
	}
	etag := rec.Header().Get("ETag")
	if rec := w.get(t, "/api/offline/corrections?language=zh", w.a.user, map[string]string{"If-None-Match": etag}); rec.Code != 304 {
		t.Errorf("If-None-Match: %d", rec.Code)
	}
	for _, q := range []string{"", "?language=", "?language=ZH", "?language=../x"} {
		if rec := w.get(t, "/api/offline/corrections"+q, w.a.user, nil); rec.Code != 400 || errCode(rec) != "bad_request" {
			t.Errorf("%q: %d %s", q, rec.Code, errCode(rec))
		}
	}
}
