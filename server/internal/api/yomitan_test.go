package api_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/yomitan"
)

// yomitanFixtureDir is the fixture dictionary (CC0, written for the tests).
var yomitanFixtureDir = filepath.Join("..", "yomitan", "testdata", "fixture")

// yomitanZip zips the fixture, with edit applied to a copy of its files
// first (nil: as it is).
func yomitanZip(t *testing.T, edit func(dir string)) []byte {
	t.Helper()
	dir := t.TempDir()
	filepath.WalkDir(yomitanFixtureDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(yomitanFixtureDir, p)
		os.MkdirAll(filepath.Join(dir, filepath.Dir(rel)), 0o755)
		data, _ := os.ReadFile(p)
		return os.WriteFile(filepath.Join(dir, rel), data, 0o644)
	})
	if edit != nil {
		edit(dir)
	}
	return zipDirToBytes(t, dir)
}

// uploadWithLanguage posts the zip with the multipart field language first.
func uploadWithLanguage(t *testing.T, e *packEnv, zipBytes []byte, language string) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.WriteField("language", language)
	part, _ := mw.CreateFormFile("pack", "dict.zip")
	part.Write(zipBytes)
	mw.Close()
	return uploadPack(t, e, e.admin, &buf, mw.FormDataContentType())
}

// installYomitan stages and installs the fixture as a plain Yomitan zip.
func installYomitan(t *testing.T, e *packEnv) stagedBody {
	t.Helper()
	s := stageZip(t, e, yomitanZip(t, nil))
	if code, text := e.install(t, s.Token, s.Manifest.License); code != http.StatusAccepted {
		t.Fatalf("install %d %s", code, text)
	}
	e.waitDone(t, 1)
	return s
}

func TestPlainYomitanZipIsStagedAndInstalled(t *testing.T) {
	e := newPackEnv(t)
	s := installYomitan(t, e)
	m := s.Manifest
	if m.ID != "yomitan-qinqin-fixture-yomitan-dictionary" || m.Format != "yomitan" || m.Language != "ja" ||
		m.License != yomitan.License || m.Type != "dictionary" || !strings.Contains(m.Notice, "https://example.org/qinqin-yomitan-fixture") {
		t.Errorf("manifest %+v", m)
	}
	code, b := e.status(t, s.Token)
	if code != 200 || b.Status != "done" || !strings.Contains(b.Summary, "7 entries, 9 senses, 1 pictures, 2 frequency rows; skipped 1 pitch") {
		t.Errorf("status %d %+v", code, b)
	}
	if _, err := os.Stat(filepath.Join(e.dataDir, "packs", "dictionary", m.ID, m.Version, yomitan.ZipName)); err != nil {
		t.Errorf("the zip is kept with the pack: %v", err)
	}
	resp := doJSON(t, http.MethodGet, e.ts.URL, "/api/dictionaries", "", nil)
	var dicts []struct {
		PackID string `json:"packId"`
		Local  bool   `json:"local"`
		ID     int64  `json:"id"`
	}
	decodeJSON(t, resp, &dicts)
	if len(dicts) != 1 || !dicts[0].Local {
		t.Errorf("dictionaries %+v", dicts)
	}
}

func TestYomitanSensesAndPicturesAreForSignedInUsers(t *testing.T) {
	e := newPackEnv(t)
	installYomitan(t, e)
	var entryID, dictID int64
	if err := e.db.QueryRow(`SELECT e.id, s.dictionary_id FROM entries e JOIN senses s ON s.entry_id = e.id WHERE e.ext_key LIKE 'y:%猫又%'`).Scan(&entryID, &dictID); err != nil {
		t.Fatal(err)
	}
	path := "/api/entries/" + itoa(entryID)
	// A headword the local dictionary made is part of it (Ruling 19): a
	// signed-out caller walking the ids is turned away (the entry route
	// needs a session), never shown its forms and readings.
	resp := doJSON(t, http.MethodGet, e.ts.URL, path, "", nil)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || strings.Contains(string(body), "猫又") {
		t.Errorf("an anonymous caller gets the local headword: %d %s", resp.StatusCode, body)
	}
	var signed struct {
		SenseGroups []struct {
			Glosses []string        `json:"glosses"`
			Rich    json.RawMessage `json:"rich"`
		} `json:"senseGroups"`
	}
	resp = doJSON(t, http.MethodGet, e.ts.URL, path, e.admin, nil)
	decodeJSON(t, resp, &signed)
	if len(signed.SenseGroups) != 1 || !strings.Contains(string(signed.SenseGroups[0].Rich), `"tag":"img","path":"img/nekomata.png"`) {
		t.Errorf("signed in: %+v", signed.SenseGroups)
	}

	lookup := "/api/lookup?lang=ja&offset=0&text=" + "%E7%8C%AB%E5%8F%88" // 猫又
	resp = doJSON(t, http.MethodGet, e.ts.URL, lookup, "", nil)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.Contains(string(body), "yōkai") {
		t.Errorf("an anonymous lookup shows the local dictionary: %s", body)
	}
	resp = doJSON(t, http.MethodGet, e.ts.URL, lookup, e.admin, nil)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "yōkai") || !strings.Contains(string(body), `"rich"`) {
		t.Errorf("a signed-in lookup shows it with its rich gloss: %s", body)
	}

	media := "/api/dictionaries/" + itoa(dictID) + "/media?path=img%2Fnekomata.png"
	resp = doJSON(t, http.MethodGet, e.ts.URL, media, "", nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("anonymous picture: %d", resp.StatusCode)
	}
	resp = doJSON(t, http.MethodGet, e.ts.URL, media, e.admin, nil)
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/png" || resp.Header.Get("X-Content-Type-Options") != "nosniff" || yomitan.ImageType(data) != "image/png" {
		t.Errorf("picture: %d %v", resp.StatusCode, resp.Header)
	}
	for _, bad := range []string{"img%2Ffake.png", "..%2Findex.json", "index.json", ""} {
		resp = doJSON(t, http.MethodGet, e.ts.URL, "/api/dictionaries/"+itoa(dictID)+"/media?path="+bad, e.admin, nil)
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%q: %d, want 404", bad, resp.StatusCode)
		}
	}
}

func TestYomitanZipWithoutALanguageNeedsOne(t *testing.T) {
	e := newPackEnv(t)
	noLang := yomitanZip(t, func(dir string) {
		raw, _ := os.ReadFile(filepath.Join(dir, "index.json"))
		var ix map[string]any
		json.Unmarshal(raw, &ix)
		delete(ix, "sourceLanguage")
		raw, _ = json.Marshal(ix)
		os.WriteFile(filepath.Join(dir, "index.json"), raw, 0o644)
	})
	resp := uploadZip(t, e, e.admin, noLang)
	if text := bodyText(resp); resp.StatusCode != http.StatusUnprocessableEntity || !strings.HasPrefix(text, "pack_language_required:") {
		t.Errorf("%d %s", resp.StatusCode, text)
	}
	if d := stageDirs(t, e.dataDir); len(d) != 0 {
		t.Errorf("stage dirs left: %v", d)
	}
	resp = uploadWithLanguage(t, e, noLang, "zh")
	var s stagedBody
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("with a language: %d %s", resp.StatusCode, bodyText(resp))
	}
	decodeJSON(t, resp, &s)
	if s.Manifest.Language != "zh" {
		t.Errorf("language %q", s.Manifest.Language)
	}
}

func TestYomitanFrequencyOnlyZipIsRefused(t *testing.T) {
	e := newPackEnv(t)
	freqOnly := yomitanZip(t, func(dir string) {
		for _, n := range []string{"term_bank_1.json", "term_bank_2.json", "kanji_bank_1.json"} {
			os.Remove(filepath.Join(dir, n))
		}
	})
	resp := uploadZip(t, e, e.admin, freqOnly)
	if text := bodyText(resp); resp.StatusCode != http.StatusBadRequest || !strings.Contains(text, "frequency pack") {
		t.Errorf("%d %s", resp.StatusCode, text)
	}
}

func TestYomitanZipWithAnEscapingMemberIsRefused(t *testing.T) {
	e := newPackEnv(t)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range map[string]string{"index.json": `{"title":"x","format":3,"sourceLanguage":"ja"}`, "../term_bank_1.json": `[]`} {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	resp := uploadZip(t, e, e.admin, buf.Bytes())
	if text := bodyText(resp); resp.StatusCode != http.StatusBadRequest || !strings.Contains(text, "clean relative path") {
		t.Errorf("%d %s", resp.StatusCode, text)
	}
}
