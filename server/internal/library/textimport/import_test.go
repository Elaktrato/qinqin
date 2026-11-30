package textimport

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/text/encoding/japanese"

	"qinqin/internal/library/epub"
)

func titles(r Result) []string {
	var out []string
	for _, c := range r.Chapters {
		out = append(out, c.Title)
	}
	return out
}

func TestImportPaste(t *testing.T) {
	r, err := Importer{}.Import(context.Background(), Input{Kind: KindPaste, Data: []byte("今日は雨です。\n第一章 朝\n起きた。"), WorkspaceLanguage: "ja"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Format != FormatText || r.Source != "paste" || r.Language != "ja" || r.Detected != "ja" || r.Encoding != "UTF-8" ||
		r.Title != "今日は雨です。" || len(r.SourceID) != 64 || strings.Join(titles(r), "|") != "|第一章 朝" {
		t.Fatalf("%+v", r)
	}
}

func TestImportLanguage(t *testing.T) {
	ctx := context.Background()
	// Han only fits a Japanese workspace too.
	r, err := Importer{}.Import(ctx, Input{Kind: KindPaste, Data: []byte("東京大学"), WorkspaceLanguage: "ja"})
	if err != nil || r.Language != "ja" || r.Detected != "" {
		t.Fatalf("han only: %+v %v", r, err)
	}
	// Kana in a Chinese workspace: the book is Japanese (the store refuses it).
	r, err = Importer{}.Import(ctx, Input{Kind: KindPaste, Data: []byte("私は学生です。"), WorkspaceLanguage: "zh"})
	if err != nil || r.Language != "ja" {
		t.Fatalf("kana: %+v %v", r, err)
	}
	if _, err := (Importer{}).Import(ctx, Input{Kind: KindPaste, Data: []byte("Only English here."), WorkspaceLanguage: "zh"}); !errors.Is(err, ErrEmpty) {
		t.Fatalf("latin only: %v", err)
	}
	if _, err := (Importer{}).Import(ctx, Input{Kind: KindPaste, Data: []byte(" \n\n "), WorkspaceLanguage: "zh"}); !errors.Is(err, ErrEmpty) {
		t.Fatalf("blank: %v", err)
	}
}

func TestImportFiles(t *testing.T) {
	ctx := context.Background()
	srt := "1\n00:00:01,000 --> 00:00:02,000\n你好\n"
	cases := []struct {
		name, filename string
		data           []byte
		format         Format
		source, title  string
	}{
		{"srt by extension", "ep01.SRT", []byte(srt), FormatSRT, "subtitles", "ep01"},
		{"srt sniffed", "ep01.dat", []byte(srt), FormatSRT, "subtitles", "ep01"},
		{"vtt sniffed", "x", []byte("WEBVTT\n\n00:01.000 --> 00:02.000\n你好\n"), FormatVTT, "subtitles", "x"},
		{"ass sniffed", "", []byte("[Script Info]\n[Events]\nFormat: Start, Text\nDialogue: 0:00:01.00,你好\n"), FormatASS, "subtitles", "你好"},
		{"text in Shift_JIS", "猫.txt", mustSJIS(t, "吾輩は猫である。名前はまだ無い。"), FormatText, "file", "猫"},
	}
	for _, c := range cases {
		r, err := Importer{}.Import(ctx, Input{Kind: KindFile, Filename: c.filename, Data: c.data, WorkspaceLanguage: "zh"})
		if c.format == FormatText {
			r, err = Importer{}.Import(ctx, Input{Kind: KindFile, Filename: c.filename, Data: c.data, WorkspaceLanguage: "ja"})
		}
		if err != nil || r.Format != c.format || r.Source != c.source || r.Title != c.title {
			t.Errorf("%s: %+v %v", c.name, r, err)
		}
	}
	// A binary file is refused, not read as some encoding.
	if _, err := (Importer{}).Import(ctx, Input{Kind: KindFile, Filename: "a.pdf", Data: []byte("%PDF-1.7\x00\x01\x02"), WorkspaceLanguage: "zh"}); !errors.Is(err, ErrUnsupported) {
		t.Errorf("binary: %v", err)
	}
	if _, err := (Importer{}).Import(ctx, Input{Kind: "folder", WorkspaceLanguage: "zh"}); !errors.Is(err, ErrBadKind) {
		t.Errorf("kind: %v", err)
	}
	if _, err := (Importer{}).Import(ctx, Input{Kind: KindPaste, Data: bytes.Repeat([]byte("a"), MaxBytes+1), WorkspaceLanguage: "zh"}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("too large: %v", err)
	}
}

func mustSJIS(t *testing.T, s string) []byte {
	t.Helper()
	b, err := japanese.ShiftJIS.NewEncoder().Bytes([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// miniEpub builds an epub with one chapter.
func miniEpub(t *testing.T, lang, body string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(content))
	}
	add("mimetype", "application/epub+zip")
	add("META-INF/container.xml", `<?xml version="1.0"?><container><rootfiles><rootfile full-path="OEBPS/p.opf"/></rootfiles></container>`)
	add("OEBPS/p.opf", `<?xml version="1.0"?><package><metadata><title>本の題</title><creator>著者</creator><language>`+lang+`</language></metadata>`+
		`<manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/></spine></package>`)
	add("OEBPS/c1.xhtml", `<html><body><h1>一</h1><p>`+body+`</p><script>alert(1)</script></body></html>`)
	zw.Close()
	return buf.Bytes()
}

func TestImportEpub(t *testing.T) {
	ctx := context.Background()
	r, err := Importer{}.Import(ctx, Input{Kind: KindFile, Filename: "book.epub", Data: miniEpub(t, "ja-JP", "猫がいる。"), WorkspaceLanguage: "ja"})
	if err != nil || r.Format != FormatEpub || r.Source != "upload" || r.Title != "本の題" || r.Author != "著者" || r.Language != "ja" {
		t.Fatalf("%+v %v", r, err)
	}
	if strings.Contains(allText(r.Chapters), "alert") {
		t.Fatal("script text imported")
	}
	// No dc:language: the workspace's; a declared other language stays (the store refuses it).
	r, _ = Importer{}.Import(ctx, Input{Kind: KindFile, Filename: "b.epub", Data: miniEpub(t, "", "猫"), WorkspaceLanguage: "zh"})
	if r.Language != "zh" {
		t.Fatalf("no language: %+v", r)
	}
	r, _ = Importer{}.Import(ctx, Input{Kind: KindFile, Filename: "b.epub", Data: miniEpub(t, "en", "cat"), WorkspaceLanguage: "zh"})
	if r.Language != "en" {
		t.Fatalf("english: %+v", r)
	}
	if _, err := (Importer{}).Import(ctx, Input{Kind: KindFile, Filename: "c.epub", Data: []byte("PK\x03\x04broken"), WorkspaceLanguage: "zh"}); !errors.Is(err, epub.ErrInvalid) {
		t.Fatalf("broken: %v", err)
	}
}

func TestImportURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/article":
			w.Header().Set("Content-Type", "text/html; charset=Shift_JIS")
			w.Write(mustSJIS(t, `<html><head><title>猫の話 | サイト</title></head><body><nav>メニュー</nav><article><h1>猫の話</h1><p>吾輩は猫である。</p></article><footer>著作権</footer></body></html>`))
		case "/plain.txt":
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, "你好。\n这是我们的书。")
		case "/subs.srt":
			w.Header().Set("Content-Type", "application/octet-stream")
			fmt.Fprint(w, "1\n00:00:01,000 --> 00:00:02,000\n你好\n")
		case "/image.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte("\x89PNG"))
		}
	}))
	defer srv.Close()
	im := Importer{Fetcher: &Fetcher{Policy: private}}
	ctx := context.Background()
	r, err := im.Import(ctx, Input{Kind: KindURL, URL: srv.URL + "/article", WorkspaceLanguage: "ja"})
	if err != nil || r.Format != FormatHTML || r.Source != "web" || r.SourceURL != srv.URL+"/article" || r.Title != "猫の話 | サイト" {
		t.Fatalf("article: %+v %v", r, err)
	}
	if got := allText(r.Chapters); got != "吾輩は猫である。\n" || r.Chapters[0].Title != "猫の話" {
		t.Fatalf("article text %q, chapters %+v", got, r.Chapters)
	}
	r, err = im.Import(ctx, Input{Kind: KindURL, URL: srv.URL + "/plain.txt", WorkspaceLanguage: "zh"})
	if err != nil || r.Format != FormatText || r.Detected != "zh" || r.Title != "你好。" {
		t.Fatalf("plain: %+v %v", r, err)
	}
	r, err = im.Import(ctx, Input{Kind: KindURL, URL: srv.URL + "/subs.srt", WorkspaceLanguage: "zh"})
	if err != nil || r.Format != FormatSRT || r.Source != "web" {
		t.Fatalf("srt: %+v %v", r, err)
	}
	if _, err := im.Import(ctx, Input{Kind: KindURL, URL: srv.URL + "/image.png", WorkspaceLanguage: "zh"}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("png: %v", err)
	}
	if _, err := (Importer{}).Import(ctx, Input{Kind: KindURL, URL: srv.URL, WorkspaceLanguage: "zh"}); !errors.Is(err, ErrBlocked) {
		t.Fatalf("no fetcher: %v", err)
	}
}

func TestArticleChoosesTheRootAndDropsChrome(t *testing.T) {
	page := `<html><head><meta property="og:title" content="本当の題"><title>t</title><style>p{}</style></head><body>
<header>ヘッダー</header><div role="navigation">案内</div>
<main><p>本文です。</p><p hidden>隠し</p><p aria-hidden="true">隠し二</p><ul><li>一つ目</li><li>二つ目</li></ul>
<blockquote>引用です。</blockquote><!-- comment --><aside>広告</aside><form>入力</form></main></body></html>`
	title, chs, err := article([]byte(page), "text/html")
	if err != nil {
		t.Fatal(err)
	}
	if title != "本当の題" {
		t.Errorf("title %q", title)
	}
	if got := allText(chs); got != "本文です。\n一つ目\n二つ目\n引用です。\n" {
		t.Errorf("text %q", got)
	}
	// The longest article wins over a short one.
	page = `<body><article><p>短い。</p></article><article><p>こちらがずっと長い本文です。</p></article></body>`
	_, chs, _ = article([]byte(page), "text/html; charset=utf-8")
	if got := allText(chs); got != "こちらがずっと長い本文です。\n" {
		t.Errorf("articles: %q", got)
	}
	// A <meta charset> is honoured without a header.
	sjis := mustSJIS(t, `<html><head><meta charset="shift_jis"></head><body><p>猫です。</p></body></html>`)
	_, chs, _ = article(sjis, "text/html")
	if got := allText(chs); got != "猫です。\n" {
		t.Errorf("meta charset: %q", got)
	}
}
