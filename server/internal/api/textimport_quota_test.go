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

// bigEpub is a small, well compressed epub whose chapters expand to about
// 900 KB (under intake.RatioFloor, so no ratio rule applies).
func bigEpub(t *testing.T) []byte {
	t.Helper()
	para := "<p>" + strings.Repeat("你好世界我是学生。", 100) + "</p>"
	body := "<html><body>" + strings.Repeat(para, 330) + "</body></html>"
	files := []struct{ name, body string }{
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`},
		{"content.opf", `<package xmlns="http://www.idpf.org/2007/opf"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Big</dc:title><dc:language>zh</dc:language></metadata><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`},
		{"a.xhtml", body},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(f.body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// The epub upload route re-checks the books quota with what is stored (#330
// review uploads-3); the text import route reads the same epub (kind file)
// but checks only the upload's compressed size.
func TestTextImportCountsStoredChaptersAgainstTheQuota(t *testing.T) {
	e := newStorageEnv(t)
	newWorkspace(t, e.ts.URL, e.owner, "zh", "")
	ws := newWorkspace(t, e.ts.URL, e.alice, "zh", "")
	data := bigEpub(t)
	const limit = 64 << 10
	if len(data) >= limit {
		t.Fatalf("epub is %d bytes, want under the %d byte quota", len(data), limit)
	}
	if _, err := e.db.Exec(`INSERT INTO user_storage_quotas (user_id, books_bytes, updated_at) VALUES (?, ?, 't')`, e.aliceID, limit); err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{"workspace": strconv.FormatInt(ws, 10)}
	// Control: the epub upload route refuses it.
	if code, body := postFile(t, e.ts.URL, e.alice, "/api/library/upload", "big.epub", data, fields); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("control: /api/library/upload = %d %v, want 413", code, body)
	}
	fields["kind"] = "file"
	fields["title"] = "Big"
	code, body := postFile(t, e.ts.URL, e.alice, "/api/library/import", "big.epub", data, fields)
	used := dirBytes(t, filepath.Join(e.dir, "books", itoa(e.aliceID)))
	t.Logf("upload %d bytes, quota %d bytes, import answered %d, books dir now %d bytes", len(data), limit, code, used)
	if code != http.StatusRequestEntityTooLarge || used > limit {
		t.Errorf("/api/library/import stored a book of %d bytes past a %d byte books quota (status %d %v)", used, limit, code, body)
	}
}
