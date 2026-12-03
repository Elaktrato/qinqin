package api_test

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func postScopedDictionary(t *testing.T, url, token string, zipBytes []byte) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.WriteField("language", "ja")
	part, _ := mw.CreateFormFile("pack", "dict.zip")
	part.Write(zipBytes)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, url+"/api/account/dictionaries", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// #330 review uploads-3: a personal dictionary counts what it unpacks to,
// not the zip's size. A 2 MiB total quota refuses a small zip whose term
// banks unpack to far more, and the shared database does not grow by it;
// a dictionary that fits is counted by its unpacked size.
func TestPersonalDictionaryCountsWhatItUnpacksTo(t *testing.T) {
	e := newScopeEnv(t)
	e.want(t, "PUT", "/api/admin/storage/quotas/users/"+itoa(e.catID), e.admin, map[string]any{"limits": map[string]any{"total": 2 << 20}}, 200)
	dbBytes := func() int64 {
		var pages, size int64
		e.db.QueryRow(`PRAGMA page_count`).Scan(&pages)
		e.db.QueryRow(`PRAGMA page_size`).Scan(&size)
		return pages * size
	}
	big := yomitanZip(t, func(dir string) {
		var b strings.Builder
		b.WriteString("[")
		for i := 0; i < 20000; i++ {
			if i > 0 {
				b.WriteString(",")
			}
			fmt.Fprintf(&b, `["学校","がっこう","n","",1,["gloss %d %s"],%d,""]`, i*7919%100003, strings.Repeat("school building ", 60), 5000+i)
		}
		b.WriteString("]")
		os.WriteFile(filepath.Join(dir, "term_bank_3.json"), []byte(b.String()), 0o644)
	})
	before := dbBytes()
	code, body := postScopedDictionary(t, e.ts.URL, e.cat, big)
	if code != http.StatusRequestEntityTooLarge || !strings.Contains(body, "quota_exceeded") {
		t.Errorf("a %d-byte zip unpacking past a 2 MiB quota = %d %s, want 413 quota_exceeded", len(big), code, body)
	}
	if grown := dbBytes() - before; grown > 2<<20 {
		t.Errorf("a user with a 2 MiB quota grew the shared database by %d bytes", grown)
	}

	small := yomitanZip(t, nil)
	code, body = postScopedDictionary(t, e.ts.URL, e.cat, small)
	if code != http.StatusCreated {
		t.Fatalf("a small dictionary = %d %s", code, body)
	}
	var counted int64
	e.db.QueryRow(`SELECT bytes FROM dictionaries WHERE owner_user_id = ?`, e.catID).Scan(&counted)
	if counted <= int64(len(small)) {
		t.Errorf("counted %d bytes for a %d-byte zip, want its unpacked size", counted, len(small))
	}
}
