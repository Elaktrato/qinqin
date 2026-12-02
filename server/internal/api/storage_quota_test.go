package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// postFile posts one multipart file field with form fields to path.
func postFile(t *testing.T, url, token, path, name string, data []byte, fields map[string]string) (int, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("file", name)
	fw.Write(data)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, url+path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

// quotaFiles counts the regular files under the data directory's rel.
func quotaFiles(t *testing.T, dir, rel string) int {
	t.Helper()
	n := 0
	filepath.WalkDir(filepath.Join(dir, rel), func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			n++
		}
		return nil
	})
	return n
}

// Every upload kind a quota counts (#317) is refused over the quota with
// 413 quota_exceeded, before anything is stored; another user without the
// quota uploads the same; quotas are off by default.
func TestUploadsOverQuotaAreRefusedPerKind(t *testing.T) {
	e := newStorageEnv(t)
	newWorkspace(t, e.ts.URL, e.owner, "zh", "") // an administrator sets the language up
	wsA := newWorkspace(t, e.ts.URL, e.alice, "zh", "")
	wsB := newWorkspace(t, e.ts.URL, e.bob, "zh", "")
	a, b := itoa(e.aliceID), itoa(e.bobID)
	kinds := []struct {
		name, path, file, category, dir string
		data                            []byte
		fields                          func(ws int64) map[string]string
	}{
		{"epub", "/api/library/upload", "book.epub", "books", "books", tinyEpub(t, "zh"),
			func(ws int64) map[string]string { return map[string]string{"workspace": strconv.FormatInt(ws, 10)} }},
		{"text", "/api/library/import", "text.txt", "books", "books", []byte("你好。我是学生。"),
			func(ws int64) map[string]string {
				return map[string]string{"workspace": strconv.FormatInt(ws, 10), "kind": "file", "title": "t"}
			}},
		{"photo", "/api/journal/photos", "page.jpg", "journalPhotos", "journal", testJPEG(t, 40, 30),
			func(ws int64) map[string]string { return map[string]string{"workspace": strconv.FormatInt(ws, 10)} }},
		{"avatar", "/api/account/avatar", "me.jpg", "avatars", "avatars", testJPEG(t, 120, 120),
			func(int64) map[string]string { return nil }},
	}
	// Off by default: alice uploads one of each.
	for _, k := range kinds {
		if code, body := postFile(t, e.ts.URL, e.alice, k.path, k.file, k.data, k.fields(wsA)); code >= 300 {
			t.Fatalf("%s with no quota: %d %v", k.name, code, body)
		}
	}
	// Alice's quota is what she has now, per category: one more byte does not fit.
	for _, k := range kinds {
		used := dirBytes(t, filepath.Join(e.dir, k.dir, a))
		if _, err := e.db.Exec(`INSERT INTO user_storage_quotas (user_id, updated_at) VALUES (?, 't') ON CONFLICT DO NOTHING`, e.aliceID); err != nil {
			t.Fatal(err)
		}
		col := map[string]string{"books": "books_bytes", "journalPhotos": "journal_photos_bytes", "avatars": "avatars_bytes"}[k.category]
		if k.category == "avatars" {
			used = 1 // a picture replaces the current one: only a limit below the new one refuses it
		}
		if _, err := e.db.Exec(`UPDATE user_storage_quotas SET `+col+` = ? WHERE user_id = ?`, used, e.aliceID); err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range kinds {
		before := quotaFiles(t, e.dir, k.dir+"/"+a)
		code, body := postFile(t, e.ts.URL, e.alice, k.path, k.file, k.data, k.fields(wsA))
		if code != http.StatusRequestEntityTooLarge || body["error"] != "quota_exceeded" || body["category"] != k.category ||
			body["usedBytes"] == nil || body["limitBytes"] == nil {
			t.Errorf("%s over the quota: %d %v", k.name, code, body)
		}
		if after := quotaFiles(t, e.dir, k.dir+"/"+a); after != before {
			t.Errorf("%s over the quota stored files: %d -> %d", k.name, before, after)
		}
		// Bob has no quota: the same upload goes through.
		if code, body := postFile(t, e.ts.URL, e.bob, k.path, k.file, k.data, k.fields(wsB)); code >= 300 {
			t.Errorf("%s by bob refused by alice's quota: %d %v", k.name, code, body)
		}
	}
	if quotaFiles(t, e.dir, "books/"+b) == 0 {
		t.Error("bob's books were not stored")
	}
	// A quota never deletes: alice's files are all still there.
	for _, k := range kinds {
		if quotaFiles(t, e.dir, k.dir+"/"+a) == 0 {
			t.Errorf("alice's %s are gone", k.dir)
		}
	}
}

func dirBytes(t *testing.T, dir string) int64 {
	t.Helper()
	var n int64
	filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}
