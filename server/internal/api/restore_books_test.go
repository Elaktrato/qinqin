package api_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

// rewriteArchiveBooks replaces every library/books/*.json member of a
// personal export with content and fixes the manifest's bytes and sha256,
// as anyone holding their own export can (the checksum has no key).
func rewriteArchiveBooks(t *testing.T, archive, content []byte) []byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	members := map[string][]byte{}
	var order []string
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		if strings.HasPrefix(f.Name, "library/books/") && strings.HasSuffix(f.Name, ".json") {
			b = content
		}
		members[f.Name] = b
		order = append(order, f.Name)
	}
	var m map[string]any
	if err := json.Unmarshal(members["manifest.json"], &m); err != nil {
		t.Fatal(err)
	}
	for _, fe := range m["files"].([]any) {
		e := fe.(map[string]any)
		b := members[e["name"].(string)]
		sum := sha256.Sum256(b)
		e["bytes"] = len(b)
		e["sha256"] = hex.EncodeToString(sum[:])
	}
	members["manifest.json"], _ = json.Marshal(m)
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, name := range order {
		w, _ := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		w.Write(members[name])
	}
	zw.Close()
	return out.Bytes()
}

func exportWithABook(t *testing.T, e *backupEnv) (string, int64, []byte) {
	t.Helper()
	alice := registerUser(t, e.ts.URL, "alice", "")
	aliceID := userID(t, e.db, "alice")
	ws := createWorkspace(t, e.ts.URL, alice, "zh", "")
	if code, body := postFile(t, e.ts.URL, alice, "/api/library/import", "a.txt", []byte("你好。我是学生。"),
		map[string]string{"workspace": itoa(ws), "kind": "file", "title": "t"}); code != 201 {
		t.Fatalf("import = %d %v", code, body)
	}
	return alice, aliceID, e.export(t, alice)
}

// #330 review uploads-2: a restore checks the books quota (the restored
// books replace the current ones): a user whose books quota is 64 KB
// restores an edited export with a 6 MiB book; the restore fails with
// quota_exceeded, nothing changes and nothing is stored.
func TestRestoreKeepsTheBooksQuota(t *testing.T) {
	e := newBackupEnv(t)
	alice, aliceID, archive := exportWithABook(t, e)
	before := dirBytes(t, filepath.Join(e.data, "books", itoa(aliceID)))
	if _, err := e.db.Exec(`INSERT INTO user_storage_quotas (user_id, books_bytes, updated_at) VALUES (?, 65536, 't')`, aliceID); err != nil {
		t.Fatal(err)
	}
	big := []byte(`[{"title":"x","paragraphs":[[{"text":"` + strings.Repeat("好", 2<<20) + `"}]]}]`)
	code, rt, eb := e.upload(t, alice, rewriteArchiveBooks(t, archive, big))
	if code != 202 {
		t.Fatalf("upload = %d %+v", code, eb)
	}
	e.wait(t)
	if st, view := e.status(t, alice, rt); st != 200 || view.Status != "ready" {
		t.Fatalf("stage = %d %+v %+v", st, view, view.Error)
	}
	if c, eb := e.apply(t, alice, rt, map[string]any{"confirm": "alice", "password": "Secret-pass-1-alice"}); c != 202 {
		t.Fatalf("apply = %d %+v", c, eb)
	}
	e.wait(t)
	_, view := e.status(t, alice, rt)
	if view.Status != "failed" || view.Error == nil || view.Error.Code != "quota_exceeded" {
		t.Errorf("restore over the books quota = %s %+v, want failed quota_exceeded", view.Status, view.Error)
	}
	if after := dirBytes(t, filepath.Join(e.data, "books", itoa(aliceID))); after != before {
		t.Errorf("books folder %d bytes after the refused restore, %d before", after, before)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM library_books WHERE user_id = ?`, aliceID); n != 1 {
		t.Errorf("%d books after the refused restore, want the current 1", n)
	}
}

// #330 review uploads-2: a book file must be a chapter list (the reader's
// format) within the epub limits; any other JSON array makes the archive
// invalid before anything changes.
func TestRestoreRefusesABookThatIsNotAChapterList(t *testing.T) {
	e := newBackupEnv(t)
	alice, _, archive := exportWithABook(t, e)
	for _, bad := range []string{`[1,2,3]`, `[{"title":"x","paragraphs":[{"text":"not a paragraph"}]}]`, `[{"title":5}]`} {
		code, rt, eb := e.upload(t, alice, rewriteArchiveBooks(t, archive, []byte(bad)))
		if code != 202 {
			t.Fatalf("upload = %d %+v", code, eb)
		}
		e.wait(t)
		if _, view := e.status(t, alice, rt); view.Status != "invalid" {
			t.Errorf("book %s: stage %s %+v, want invalid", bad, view.Status, view.Error)
		}
		doJSON(t, "DELETE", e.ts.URL, "/api/account/restore/"+rt, alice, nil)
	}
}
