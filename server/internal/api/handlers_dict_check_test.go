package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The dictionary dry run (#366 part 2, Add a dictionary's read-back): the
// personal and group imports' upload read back without installing.

// check posts zipBytes to path as the multipart "pack" with language first
// (omitted when language is "").
func (e *scopeEnv) check(t *testing.T, path, token string, zipBytes []byte, language string) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if language != "" {
		mw.WriteField("language", language)
	}
	part, _ := mw.CreateFormFile("pack", "dict.zip")
	part.Write(zipBytes)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// stored counts what a dry run must never leave: dictionaries rows, senses,
// and anything in the packs folder.
func (e *scopeEnv) stored(t *testing.T) (rows int, files int) {
	t.Helper()
	e.db.QueryRow(`SELECT (SELECT COUNT(*) FROM dictionaries) + (SELECT COUNT(*) FROM senses) + (SELECT COUNT(*) FROM entries)`).Scan(&rows)
	filepath.WalkDir(filepath.Join(e.dataDir, "packs"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files++
		}
		return nil
	})
	return rows, files
}

type dictCheck struct {
	Format       string `json:"format"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Language     string `json:"language"`
	FileLanguage string `json:"fileLanguage"`
	License      string `json:"license"`
	Attribution  string `json:"attribution"`
	Terms        int    `json:"terms"`
	Kanji        int    `json:"kanji"`
	Bytes        int64  `json:"bytes"`
	Fits         bool   `json:"fits"`
}

func TestDictionaryCheckReadsBackAndStoresNothing(t *testing.T) {
	e := newScopeEnv(t)
	rows0, files0 := e.stored(t)
	if code, b := e.check(t, "/api/account/dictionaries/check", "", yomitanZip(t, nil), ""); code != 401 {
		t.Errorf("anonymous check = %d %s", code, b)
	}
	code, b := e.check(t, "/api/account/dictionaries/check", e.ben, yomitanZip(t, nil), "")
	if code != 200 {
		t.Fatalf("check = %d %s", code, b)
	}
	var got dictCheck
	if err := json.Unmarshal([]byte(b), &got); err != nil {
		t.Fatal(err)
	}
	if got.Format != "yomitan" || got.Name != "qinqin fixture Yomitan dictionary" || got.Version == "" ||
		got.Language != "ja" || got.FileLanguage != "ja" || !strings.Contains(got.Attribution, "CC0") || got.License == "" {
		t.Errorf("read-back %+v", got)
	}
	if got.Terms == 0 || got.Kanji == 0 || got.Bytes == 0 || !got.Fits {
		t.Errorf("counts %+v", got)
	}
	// The person's language choice wins over the file's.
	if _, b := e.check(t, "/api/account/dictionaries/check", e.ben, yomitanZip(t, nil), "zh"); !strings.Contains(b, `"language":"zh"`) || !strings.Contains(b, `"fileLanguage":"ja"`) {
		t.Errorf("chosen language %s", b)
	}
	if rows, files := e.stored(t); rows != rows0 || files != files0 {
		t.Errorf("a dry run stored %d rows and %d files (before: %d, %d)", rows, files, rows0, files0)
	}
	// Nothing counted towards the quota.
	if _, b := e.get(t, "/api/account/storage", e.ben); strings.Contains(b, `"id":"dictionaries"`) && !strings.Contains(b, `"bytes":0`) {
		t.Errorf("ben's storage after a dry run %s", b)
	}
}

func TestDictionaryCheckRefusesWhatTheImportRefuses(t *testing.T) {
	e := newScopeEnv(t)
	rows0, _ := e.stored(t)
	// Not a plain Yomitan zip.
	notYomitan := yomitanZip(t, func(dir string) { os.Remove(filepath.Join(dir, "index.json")) })
	if code, b := e.check(t, "/api/account/dictionaries/check", e.ben, notYomitan, ""); code != 400 || !strings.Contains(b, `"pack_invalid"`) {
		t.Errorf("not Yomitan = %d %s", code, b)
	}
	// No language in the file and none chosen.
	noLang := yomitanZip(t, func(dir string) {
		raw, _ := os.ReadFile(filepath.Join(dir, "index.json"))
		os.WriteFile(filepath.Join(dir, "index.json"), bytes.Replace(raw, []byte(`"sourceLanguage": "ja",`), nil, 1), 0o644)
	})
	if code, b := e.check(t, "/api/account/dictionaries/check", e.ben, noLang, ""); code != 422 || !strings.Contains(b, `"pack_language_required"`) {
		t.Errorf("no language = %d %s", code, b)
	}
	// A broken bank is found by the read-back, not first by the install.
	broken := yomitanZip(t, func(dir string) { os.WriteFile(filepath.Join(dir, "term_bank_2.json"), []byte(`[["x"`), 0o644) })
	if code, b := e.check(t, "/api/account/dictionaries/check", e.ben, broken, ""); code != 400 || !strings.Contains(b, `"pack_invalid"`) {
		t.Errorf("broken bank = %d %s", code, b)
	}
	// Over the quota: answered (fits false), not refused, and nothing stored.
	e.want(t, "PUT", "/api/admin/storage/quotas/users/"+itoa(e.catID), e.admin, map[string]any{"limits": map[string]any{"total": 1000}}, 200)
	if code, b := e.check(t, "/api/account/dictionaries/check", e.cat, yomitanZip(t, nil), ""); code != 200 || !strings.Contains(b, `"fits":false`) {
		t.Errorf("over quota = %d %s", code, b)
	}
	// The import's permission (#319): denied, 403 before the body.
	e.want(t, "PUT", "/api/admin/permissions", e.admin, map[string]any{"defaults": map[string]bool{"importDictionaries": false}}, 200)
	if code, b := e.check(t, "/api/account/dictionaries/check", e.ben, yomitanZip(t, nil), ""); code != 403 || !strings.Contains(b, `"permission":"importDictionaries"`) {
		t.Errorf("denied check = %d %s", code, b)
	}
	if rows, _ := e.stored(t); rows != rows0 {
		t.Errorf("refused dry runs stored %d rows (before: %d)", rows, rows0)
	}
}

func TestGroupDictionaryCheckIsForItsGroupAdmins(t *testing.T) {
	e := newScopeEnv(t)
	g := "/api/groups/" + e.group + "/dictionaries/check"
	rows0, _ := e.stored(t)
	if code, _ := e.check(t, g, e.ben, yomitanZip(t, nil), ""); code != 403 {
		t.Errorf("a plain member checks for the group: %d", code)
	}
	if code, _ := e.check(t, g, e.cat, yomitanZip(t, nil), ""); code != 404 {
		t.Errorf("an outsider checks for the group: %d", code)
	}
	if code, b := e.check(t, g, e.ann, yomitanZip(t, nil), ""); code != 200 || !strings.Contains(b, `"format":"yomitan"`) {
		t.Errorf("group admin check = %d %s", code, b)
	}
	if rows, _ := e.stored(t); rows != rows0 {
		t.Errorf("a group dry run stored %d rows (before: %d)", rows, rows0)
	}
}
