package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
	"qinqin/internal/netguard"
)

// importText posts to POST /api/library/import: fields as form values
// and, when content is not nil, the multipart file under filename.
func importText(t *testing.T, tsURL, token string, fields map[string]string, filename string, content []byte) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	if content != nil {
		part, err := mw.CreateFormFile("file", filename)
		if err != nil {
			t.Fatal(err)
		}
		part.Write(content)
	}
	mw.Close()
	req, err := http.NewRequest(http.MethodPost, tsURL+"/api/library/import", &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

type previewBody struct {
	Title            string `json:"title"`
	Language         string `json:"language"`
	DetectedLanguage string `json:"detectedLanguage"`
	Format           string `json:"format"`
	Encoding         string `json:"encoding"`
	Source           string `json:"source"`
	SourceURL        string `json:"sourceUrl"`
	ChapterCount     int    `json:"chapterCount"`
	Characters       int    `json:"characters"`
	Chapters         []struct {
		Title      string `json:"title"`
		Paragraphs int    `json:"paragraphs"`
	} `json:"chapters"`
}

func importErrCode(t *testing.T, resp *http.Response) string {
	t.Helper()
	var e struct {
		Error string `json:"error"`
	}
	b, _ := io.ReadAll(resp.Body)
	json.Unmarshal(b, &e)
	return e.Error
}

func ws(id int64) string { return strconv.FormatInt(id, 10) }

func TestImportTextPasteNeedsASessionAndAWorkspace(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bobby", alice)
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	text := []byte("你好。")
	if r := importText(t, ts.URL, "", map[string]string{"workspace": ws(zh), "kind": "paste"}, "paste.txt", text); r.StatusCode != 401 {
		t.Errorf("no token: %d", r.StatusCode)
	}
	// Bob cannot import into alice's workspace: it is a missing one.
	if r := importText(t, ts.URL, bob, map[string]string{"workspace": ws(zh), "kind": "paste"}, "paste.txt", text); r.StatusCode != 404 || importErrCode(t, r) != "workspace_not_found" {
		t.Errorf("bob into alice's workspace: %d", r.StatusCode)
	}
	if r := importText(t, ts.URL, alice, map[string]string{"kind": "paste"}, "paste.txt", text); r.StatusCode != 400 {
		t.Errorf("no workspace: %d", r.StatusCode)
	}
	if r := importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "zip"}, "paste.txt", text); r.StatusCode != 400 {
		t.Errorf("bad kind: %d", r.StatusCode)
	}
	if r := importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "paste"}, "", nil); r.StatusCode != 400 {
		t.Errorf("no file part: %d", r.StatusCode)
	}
}

func TestImportTextPreviewThenCommit(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bobby", alice)
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	text := []byte("前言\n第一章 出发\n他走了。\n第二章 回来\n这是我们的家。")
	fields := map[string]string{"workspace": ws(zh), "kind": "paste", "preview": "1"}

	r := importText(t, ts.URL, alice, fields, "paste.txt", text)
	if r.StatusCode != 200 {
		t.Fatalf("preview: %d", r.StatusCode)
	}
	var p previewBody
	decodeJSON(t, r, &p)
	if p.Title != "前言" || p.Language != "zh" || p.DetectedLanguage != "zh" || p.Format != "text" || p.Encoding != "UTF-8" ||
		p.Source != "paste" || p.ChapterCount != 3 || len(p.Chapters) != 3 || p.Chapters[1].Title != "第一章 出发" || p.Chapters[1].Paragraphs != 1 || p.Characters != 13 {
		t.Fatalf("preview %+v", p)
	}
	// A preview stores nothing.
	if n := len(listBooks(t, ts.URL, alice, zh)); n != 0 {
		t.Fatalf("books after preview: %d", n)
	}

	delete(fields, "preview")
	fields["title"] = "  我的  文章 "
	r = importText(t, ts.URL, alice, fields, "paste.txt", text)
	if r.StatusCode != 201 {
		t.Fatalf("commit: %d", r.StatusCode)
	}
	var b libBook
	decodeJSON(t, r, &b)
	if b.Title != "我的 文章" || b.Source != "paste" || b.Language != "zh" || b.ChapterCount != 3 || len(b.SourceID) != 64 || b.WorkspaceID != zh {
		t.Fatalf("book %+v", b)
	}
	var ch struct {
		Title      string `json:"title"`
		Paragraphs [][]struct {
			Text string `json:"text"`
		} `json:"paragraphs"`
	}
	decodeJSON(t, doJSON(t, "GET", ts.URL, fmt.Sprintf("/api/library/books/%d/chapters/2", b.ID), alice, nil), &ch)
	if ch.Title != "第二章 回来" || len(ch.Paragraphs) != 1 || ch.Paragraphs[0][0].Text != "这是我们的家。" {
		t.Fatalf("chapter %+v", ch)
	}
	// Bob does not see it; the same text again is a duplicate.
	if r := doJSON(t, "GET", ts.URL, fmt.Sprintf("/api/library/books/%d", b.ID), bob, nil); r.StatusCode != 404 {
		t.Errorf("bob reads alice's import: %d", r.StatusCode)
	}
	if r := importText(t, ts.URL, alice, fields, "paste.txt", text); r.StatusCode != 409 || importErrCode(t, r) != "book_exists" {
		t.Errorf("again: %d", r.StatusCode)
	}
}

func TestImportTextRefusals(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	paste := map[string]string{"workspace": ws(zh), "kind": "paste"}
	file := map[string]string{"workspace": ws(zh), "kind": "file"}
	cases := []struct {
		name     string
		fields   map[string]string
		filename string
		content  []byte
		status   int
		code     string
	}{
		{"Japanese into a Chinese workspace", paste, "p.txt", []byte("私は学生です。"), 422, "language_mismatch"},
		{"no Chinese or Japanese", paste, "p.txt", []byte("Only English."), 422, "import_empty"},
		{"an unknown encoding", file, "a.txt", []byte{0xFF, 0x80, 0xFF, 0x80}, 422, "import_encoding"},
		{"a binary file", file, "a.pdf", []byte("%PDF\x00\x01"), 415, "import_unsupported"},
		{"a broken epub", file, "a.epub", []byte("PK\x03\x04nope"), 422, "epub_unreadable"},
		{"empty subtitles", file, "a.srt", []byte("1\n00:00:01,000 --> 00:00:02,000\n\n"), 422, "import_empty"},
	}
	for _, c := range cases {
		r := importText(t, ts.URL, alice, c.fields, c.filename, c.content)
		if r.StatusCode != c.status || importErrCode(t, r) != c.code {
			t.Errorf("%s: %d", c.name, r.StatusCode)
		}
	}
	// The preview of a Japanese text in a Chinese workspace names both.
	r := importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "paste", "preview": "1"}, "p.txt", []byte("私は学生です。"))
	var p previewBody
	decodeJSON(t, r, &p)
	if r.StatusCode != 200 || p.Language != "ja" || p.DetectedLanguage != "ja" {
		t.Errorf("mismatch preview: %d %+v", r.StatusCode, p)
	}
	if n := len(listBooks(t, ts.URL, alice, zh)); n != 0 {
		t.Errorf("books after refusals: %d", n)
	}
}

func TestImportTextTooLarge(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	big := bytes.Repeat([]byte("字"), (20<<20)/3+1)
	if r := importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "paste"}, "p.txt", big); r.StatusCode != 413 {
		t.Errorf("over 20 MB: %d", r.StatusCode)
	}
}

func TestImportTextFiles(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	srt := []byte("1\n00:00:01,000 --> 00:00:02,000\n你好\n\n2\n00:12:00,000 --> 00:12:02,000\n再见\n")
	r := importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "file"}, "第一集.srt", srt)
	var b libBook
	decodeJSON(t, r, &b)
	if r.StatusCode != 201 || b.Title != "第一集" || b.Source != "subtitles" || b.ChapterCount != 2 {
		t.Fatalf("srt: %d %+v", r.StatusCode, b)
	}
	r = importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "file"}, "tiny.epub", tinyEpub(t, "zh-CN"))
	decodeJSON(t, r, &b)
	if r.StatusCode != 201 || b.Title != "Tiny" || b.Author != "Me" || b.Source != "upload" || b.ChapterCount != 2 {
		t.Fatalf("epub: %d %+v", r.StatusCode, b)
	}
	// The same epub through the old upload route is the same book.
	if r := uploadBook(t, ts.URL, alice, tinyEpub(t, "zh-CN"), "", zh); r.StatusCode != 409 {
		t.Errorf("epub through upload after import: %d", r.StatusCode)
	}
}

func newImportServer(t *testing.T, policy netguard.GuardPolicy) *httptest.Server {
	t.Helper()
	sqlDB := dbtest.Open(t)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil, api.WithImportPolicy(policy)))
	t.Cleanup(ts.Close)
	return ts
}

func TestImportTextURL(t *testing.T) {
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/news":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, `<html><head><title>新闻</title></head><body><nav>首页</nav><article><h1>今天</h1><p>这是我们的新闻。</p></article></body></html>`)
		case "/gone":
			http.NotFound(w, r)
		case "/to-metadata":
			http.Redirect(w, r, "http://169.254.169.254/latest", http.StatusFound)
		}
	}))
	defer page.Close()

	// Private targets refused by default: the test page is on 127.0.0.1.
	ts := newImportServer(t, netguard.GuardPolicy{})
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	if r := importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "url", "url": page.URL + "/news"}, "", nil); r.StatusCode != 422 || importErrCode(t, r) != "url_blocked" {
		t.Fatalf("private by default: %d", r.StatusCode)
	}

	ts = newImportServer(t, netguard.GuardPolicy{AllowPrivate: true})
	alice = registerUser(t, ts.URL, "alice", "")
	zh = newWorkspace(t, ts.URL, alice, "zh", "")
	url := func(path string) map[string]string {
		return map[string]string{"workspace": ws(zh), "kind": "url", "url": page.URL + path}
	}
	r := importText(t, ts.URL, alice, url("/news"), "", nil)
	var b struct {
		libBook
		SourceURL string `json:"sourceUrl"`
	}
	decodeJSON(t, r, &b)
	if r.StatusCode != 201 || b.Title != "新闻" || b.Source != "web" || b.SourceURL != page.URL+"/news" || b.ChapterCount != 1 {
		t.Fatalf("news: %d %+v", r.StatusCode, b)
	}
	for path, want := range map[string]string{"/gone": "fetch_failed", "/to-metadata": "url_blocked"} {
		if r := importText(t, ts.URL, alice, url(path), "", nil); importErrCode(t, r) != want {
			t.Errorf("%s: %d", path, r.StatusCode)
		}
	}
	for _, bad := range []string{"file:///etc/passwd", "http://169.254.169.254/", "ftp://example.com/x"} {
		f := map[string]string{"workspace": ws(zh), "kind": "url", "url": bad}
		if r := importText(t, ts.URL, alice, f, "", nil); r.StatusCode != 422 || importErrCode(t, r) != "url_blocked" {
			t.Errorf("%s: %d", bad, r.StatusCode)
		}
	}
	if r := importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "url"}, "", nil); r.StatusCode != 400 {
		t.Errorf("no url: %d", r.StatusCode)
	}
}

// An imported text is a library book: a backup carries it (source,
// address, chapters) and a restore brings it back.
func TestImportedTextsRoundTripThroughABackup(t *testing.T) {
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, "网上的文章。")
	}))
	defer page.Close()
	e := newBackupEnv(t, api.WithImportPolicy(netguard.GuardPolicy{AllowPrivate: true}))
	alice := registerUser(t, e.ts.URL, "alice", "")
	zh := newWorkspace(t, e.ts.URL, alice, "zh", "")
	if r := importText(t, e.ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "paste"}, "p.txt", []byte("第一章\n贴上的文字。")); r.StatusCode != 201 {
		t.Fatalf("paste: %d", r.StatusCode)
	}
	if r := importText(t, e.ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "url", "url": page.URL + "/a.txt"}, "", nil); r.StatusCode != 201 {
		t.Fatalf("url: %d", r.StatusCode)
	}
	snapshot := func() string {
		var out []string
		for _, x := range getJSON(t, e.ts.URL, "/api/library/books", alice).([]any) {
			m := x.(map[string]any)
			ch := getJSON(t, e.ts.URL, fmt.Sprintf("/api/library/books/%d/chapters/0", int64(m["id"].(float64))), alice)
			out = append(out, fmt.Sprintln(m["title"], m["source"], m["sourceUrl"], m["sourceId"], m["chapterCount"], ch))
		}
		sort.Strings(out)
		return strings.Join(out, "\n")
	}
	before := snapshot()
	if !strings.Contains(before, "web "+page.URL+"/a.txt") || !strings.Contains(before, "贴上的文字。") {
		t.Fatalf("snapshot %s", before)
	}
	archive := e.export(t, alice)
	for _, x := range getJSON(t, e.ts.URL, "/api/library/books", alice).([]any) {
		doJSON(t, "DELETE", e.ts.URL, fmt.Sprintf("/api/library/books/%d", int64(x.(map[string]any)["id"].(float64))), alice, nil)
	}
	code, rt, _ := e.upload(t, alice, archive)
	if code != 202 {
		t.Fatalf("upload %d", code)
	}
	e.wait(t)
	if c, eb := e.apply(t, alice, rt, map[string]any{"confirm": "alice", "password": "Secret-pass-1-alice"}); c != 202 {
		t.Fatalf("apply %d %+v", c, eb)
	}
	e.wait(t)
	if after := snapshot(); after != before {
		t.Errorf("after the restore:\n%s\nbefore:\n%s", after, before)
	}
	uid := userID(t, e.db, "alice")
	if ents, _ := os.ReadDir(filepath.Join(e.data, "books", fmt.Sprint(uid))); len(ents) != 2 {
		t.Errorf("book files %d", len(ents))
	}
}

// A PDF read on the device (#469, docs/contracts/library/pdf.json): its pages' text as JSON, previewed and stored as
// one chapter per page; each chapter carries its page; a binary file sent as kind pdf is refused.
func TestImportTextPDFPages(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	ja := newWorkspace(t, ts.URL, alice, "ja", "")
	payload := []byte(`{"title":"日本語の本","author":"","vertical":true,"pages":[` +
		`{"page":1,"label":"1","text":"私は学校に行きます。\n水を飲みます。"},{"page":3,"label":"3","text":"学生は本を読みます。"}]}`)
	fields := map[string]string{"workspace": ws(ja), "kind": "pdf", "preview": "1"}
	r := importText(t, ts.URL, alice, fields, "本.pdf", payload)
	var p previewBody
	decodeJSON(t, r, &p)
	if r.StatusCode != 200 || p.Title != "日本語の本" || p.Format != "pdf" || p.Source != "pdf" || p.Language != "ja" ||
		p.ChapterCount != 2 || p.Chapters[1].Title != "p. 3" {
		t.Fatalf("preview: %d %+v", r.StatusCode, p)
	}
	delete(fields, "preview")
	r = importText(t, ts.URL, alice, fields, "本.pdf", payload)
	var b libBook
	decodeJSON(t, r, &b)
	if r.StatusCode != 201 || b.Source != "pdf" || b.ChapterCount != 2 {
		t.Fatalf("commit: %d %+v", r.StatusCode, b)
	}
	var ch struct {
		Title    string `json:"title"`
		Page     int    `json:"page"`
		Vertical bool   `json:"vertical"`
	}
	decodeJSON(t, doJSON(t, "GET", ts.URL, fmt.Sprintf("/api/library/books/%d/chapters/1", b.ID), alice, nil), &ch)
	if ch.Title != "p. 3" || ch.Page != 3 || !ch.Vertical {
		t.Fatalf("chapter %+v", ch)
	}
	// The PDF file itself is never what kind pdf takes.
	if r := importText(t, ts.URL, alice, fields, "a.pdf", []byte("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n1 0 obj\n")); r.StatusCode != 415 || importErrCode(t, r) != "import_unsupported" {
		t.Errorf("a PDF file as kind pdf: %d", r.StatusCode)
	}
}
