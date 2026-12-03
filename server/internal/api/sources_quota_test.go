package api_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// #330 review uploads-1: a book imported from a public-domain source lands
// in books/<user>/, the category the books quota counts; the import is
// refused with 413 quota_exceeded like a text import, and nothing is
// stored.
func TestSourceImportKeepsTheBooksQuota(t *testing.T) {
	fake := &fakeSource{id: "fake"}
	ts, sqlDB, dataDir := newSourcesServer(t, fake)
	alice := registerUser(t, ts.URL, "alice", "")
	ja := newWorkspace(t, ts.URL, alice, "ja", "")
	var aliceID int64
	if err := sqlDB.QueryRow(`SELECT id FROM users WHERE username = 'alice'`).Scan(&aliceID); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO user_storage_quotas (user_id, books_bytes, updated_at) VALUES (?, 1, 't')`, aliceID); err != nil {
		t.Fatal(err)
	}
	if code, body := postFile(t, ts.URL, alice, "/api/library/import", "a.txt", []byte("こんにちは。私は学生です。"),
		map[string]string{"workspace": strconv.FormatInt(ja, 10), "kind": "file", "title": "t"}); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("control: a text import over the quota = %d %v, want 413", code, body)
	}
	for i := 0; i < 3; i++ {
		resp := doJSON(t, http.MethodPost, ts.URL, "/api/library/sources/fake/import", alice, importBody(strconv.Itoa(100+i), ja))
		body := readBody(t, resp.Body)
		if resp.StatusCode != http.StatusRequestEntityTooLarge {
			t.Errorf("source import %d over the books quota: %d %s, want 413 quota_exceeded", i, resp.StatusCode, body)
		}
	}
	if n := quotaFiles(t, dataDir, filepath.Join("books", strconv.FormatInt(aliceID, 10))); n != 0 {
		t.Errorf("%d book files stored for a user whose books quota is 1 byte", n)
	}
	// A user already at the limit is refused before the download.
	dir := filepath.Join(dataDir, "books", strconv.FormatInt(aliceID, 10))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "stray.json"), []byte("[1,2,3]"), 0o644); err != nil {
		t.Fatal(err)
	}
	fetched := fake.fetchCount()
	resp := doJSON(t, http.MethodPost, ts.URL, "/api/library/sources/fake/import", alice, importBody("150", ja))
	if body := readBody(t, resp.Body); resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("source import at the quota = %d %s, want 413", resp.StatusCode, body)
	}
	if n := fake.fetchCount() - fetched; n != 0 {
		t.Errorf("%d fetches for a user already at the quota, want none", n)
	}
	os.Remove(filepath.Join(dir, "stray.json"))
	// Under a quota that fits, the import goes through.
	if _, err := sqlDB.Exec(`UPDATE user_storage_quotas SET books_bytes = 1 << 30 WHERE user_id = ?`, aliceID); err != nil {
		t.Fatal(err)
	}
	resp = doJSON(t, http.MethodPost, ts.URL, "/api/library/sources/fake/import", alice, importBody("200", ja))
	if body := readBody(t, resp.Body); resp.StatusCode != http.StatusCreated {
		t.Errorf("source import within the quota = %d %s", resp.StatusCode, body)
	}
}
