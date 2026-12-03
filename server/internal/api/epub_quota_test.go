package api_test

import (
	"archive/zip"
	"bytes"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// #330 review uploads-3 (the epub item): an epub counts the chapters it
// stores, not only its compressed size. A 300 KB chapter compresses to a
// few kilobytes; a books quota of 64 KB refuses it and stores nothing.
func TestEpubCountsTheChaptersItStores(t *testing.T) {
	e := newStorageEnv(t)
	newWorkspace(t, e.ts.URL, e.owner, "zh", "")
	ws := newWorkspace(t, e.ts.URL, e.alice, "zh", "")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range []struct{ name, body string }{
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`},
		{"content.opf", `<package xmlns="http://www.idpf.org/2007/opf"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Big</dc:title><dc:language>zh</dc:language></metadata><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`},
		{"a.xhtml", `<html><body><p>` + strings.Repeat("你好世界。", 20000) + `</p></body></html>`},
	} {
		w, err := zw.Create(f.name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(f.body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if buf.Len() > 16<<10 {
		t.Fatalf("the test epub is %d bytes; it should compress well under the quota", buf.Len())
	}
	if _, err := e.db.Exec(`INSERT INTO user_storage_quotas (user_id, books_bytes, updated_at) VALUES (?, 65536, 't')`, e.aliceID); err != nil {
		t.Fatal(err)
	}
	code, body := postFile(t, e.ts.URL, e.alice, "/api/library/upload", "big.epub", buf.Bytes(), map[string]string{"workspace": strconv.FormatInt(ws, 10)})
	if code != http.StatusRequestEntityTooLarge {
		t.Errorf("a %d-byte epub storing about 300 KB under a 64 KB quota = %d %v, want 413", buf.Len(), code, body)
	}
	if n := quotaFiles(t, e.dir, filepath.Join("books", itoa(e.aliceID))); n != 0 {
		t.Errorf("%d book files stored", n)
	}
}
