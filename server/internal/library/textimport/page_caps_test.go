package textimport

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
)

// peakHeap runs f and answers the most heap in use above the start while
// it ran, sampled every millisecond.
func peakHeap(f func()) uint64 {
	runtime.GC()
	var start runtime.MemStats
	runtime.ReadMemStats(&start)
	var peak uint64
	done, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		var m runtime.MemStats
		for {
			runtime.ReadMemStats(&m)
			peak = max(peak, m.HeapInuse)
			select {
			case <-done:
				return
			case <-time.After(time.Millisecond):
			}
		}
	}()
	f()
	close(done)
	<-stopped
	return peak - min(peak, start.HeapInuse)
}

func TestCleanPageCaps(t *testing.T) {
	attrs := func(n int) string {
		var b strings.Builder
		b.WriteString("<p")
		for i := range n {
			b.WriteString(" a" + strconv.Itoa(i) + `="x"`)
		}
		return b.String() + ">你好</p>"
	}
	cases := []struct {
		name string
		page string
		want error
	}{
		{"an ordinary page", `<html><head><title>t</title></head><body><article><p class="a" id="b">你好</p></article></body></html>`, nil},
		{"attributes at the cap", attrs(PageMaxAttrs), nil},
		{"attributes over the cap", attrs(PageMaxAttrs + 1), ErrTooLarge},
		{"elements at the cap", strings.Repeat("<i>", PageMaxElements), nil},
		{"elements over the cap", strings.Repeat("<br/>", PageMaxElements+1), ErrTooLarge},
		{"kept attributes over the cap", strings.Repeat(`<p id=a class=b role=c lang=d>`, PageMaxElements/4+1), ErrTooLarge},
		{"a large inline script", "<script>" + strings.Repeat("x", 2<<20) + "</script><p>你好</p>", nil},
		{"a text run over the buffer", "<p>" + strings.Repeat("x", PageMaxToken+1) + "</p>", ErrTooLarge},
		{"a tag over the buffer", `<p title="` + strings.Repeat("x", PageMaxToken+1) + `">`, ErrTooLarge},
	}
	for _, c := range cases {
		if _, err := cleanPage(strings.NewReader(c.page)); !errors.Is(err, c.want) || (c.want == nil && err != nil) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
}

// A web page with one element of millions of short attributes is refused
// before it is built into a tree.
func TestURLImportManyAttributesMemoryIsBounded(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body><article><p>你好你好你好你好你好你好你好你好你好你好</p><b`)
	for i := 0; b.Len() < MaxBytes-64; i++ {
		b.WriteString(" " + strconv.FormatInt(int64(i), 36))
	}
	b.WriteString(`>x</b></article></body></html>`)
	page := b.String()
	b.Reset()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page))
	}))
	defer srv.Close()
	im := Importer{Fetcher: &Fetcher{Policy: private, Timeout: 2 * time.Minute}}
	var err error
	peak := peakHeap(func() {
		_, err = im.Import(context.Background(), Input{Kind: KindURL, URL: srv.URL + "/a", WorkspaceLanguage: "zh"})
	})
	t.Logf("a %d KiB page: err=%v, peak heap %d MiB", len(page)>>10, err, peak>>20)
	if !errors.Is(err, ErrTooLarge) {
		t.Errorf("err = %v, want ErrTooLarge", err)
	}
	if budget := uint64(16 * len(page)); peak > budget {
		t.Errorf("a %d KiB page needed %d MiB of heap, more than %d MiB (16x)", len(page)>>10, peak>>20, budget>>20)
	}
}

// A page of many empty elements is refused before it is built into a tree.
func TestURLImportManyElementsIsRefused(t *testing.T) {
	page := `<html><body><article><p>你好</p>` + strings.Repeat("<i></i>", PageMaxElements) + `</article></body></html>`
	if _, _, err := article([]byte(page), "text/html; charset=utf-8"); !errors.Is(err, ErrTooLarge) {
		t.Errorf("err = %v, want ErrTooLarge", err)
	}
}

// A web page whose article holds a picture as a data address of a few MiB
// still imports.
func TestArticleWithInlinePictureImports(t *testing.T) {
	img := `<img src="data:image/png;base64,` + strings.Repeat("A", 3<<20) + `"/>`
	page := `<html><body><article><p>你好你好你好你好你好</p>` + img + `<p>再见再见再见再见再见</p></article></body></html>`
	_, chs, err := article([]byte(page), "text/html; charset=utf-8")
	if err != nil || len(chs) == 0 {
		t.Fatalf("a page with an inline picture: %d chapters, err %v", len(chs), err)
	}
}

// parsedCost builds clean with html.Parse and answers its elements and the
// most attributes one of them has.
func parsedCost(t *testing.T, clean []byte) (elements, attrs int) {
	t.Helper()
	doc, err := html.Parse(bytes.NewReader(clean))
	if err != nil {
		return -1, -1 // the parser stopped (its own limits): nothing more is built
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			elements++
			attrs = max(attrs, len(n.Attr))
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return elements, attrs
}

// checkCleanBounds: whatever cleanPage lets through, the parser builds at
// most a few elements per tag it wrote, each with at most the kept
// attributes.
func checkCleanBounds(t *testing.T, page string) {
	t.Helper()
	clean, err := cleanPage(strings.NewReader(page))
	if err != nil {
		return
	}
	written := bytes.Count(clean, []byte("<"))
	elements, attrs := parsedCost(t, clean)
	if elements > 3*written+8 {
		t.Errorf("%d elements written, %d built", written, elements)
	}
	if attrs > len(keptAttrs) {
		t.Errorf("an element with %d attributes", attrs)
	}
}

// Pages the tokenizer and the parser read differently (foreign content,
// stray end tags, formatting elements the parser copies) cost no more than
// what cleanPage wrote.
func TestCleanPageBoundsTheParser(t *testing.T) {
	var attrs strings.Builder
	for i := range PageMaxAttrs {
		attrs.WriteString(" a" + strconv.Itoa(i) + "=1")
	}
	for name, page := range map[string]string{
		"stray end tags":    strings.Repeat("</p>", 100_000) + strings.Repeat("</br>", 1000),
		"svg style":         `<svg><style>` + strings.Repeat("<g/>", 100_000) + `</style></svg>`,
		"wrong closing tag": `<svg></math><style>` + strings.Repeat("<g/>", 100_000),
		"other way":         `<math></svg><style>` + strings.Repeat("<g/>", 100_000),
		"cdata":             `<svg><![CDATA[></svg>]]><style>` + strings.Repeat("<g/>", 100_000),
		"breakout":          `<svg><p><style><!--</style>` + strings.Repeat("<br>", 100_000) + `-->`,
		"textarea breakout": `<svg><p><textarea><!--</textarea>` + strings.Repeat("<br>", 100_000) + `-->`,
		"formatting clones": strings.Repeat("<b"+attrs.String()+">", 500) + "</p>" + strings.Repeat("<p>x</p>", 20_000),
		"links kept open":   strings.Repeat(`<a href="x">`, 500) + strings.Repeat("<div>x</div>", 20_000),
		"self-closing divs": strings.Repeat("<div/>", 100_000),
		"attributes in svg": `<svg><style><g` + attrs.String() + `/></style></svg>`,
		"tables":            `<table>` + strings.Repeat("<td>x", 50_000) + `</table>`,
	} {
		t.Run(name, func(t *testing.T) { checkCleanBounds(t, page) })
	}
}

// FuzzCleanPage: cleanPage's bound holds for any page.
func FuzzCleanPage(f *testing.F) {
	for _, seed := range []string{
		`<svg></math><style><g/><g/></style>`, `<svg><![CDATA[></svg>]]><style><g/>`, `</p></p></br>`,
		`<b a=1><i b=2></p><p>x</p><p>y</p>`, `<math><mi><style><b/></style></mi></math>`, `<table><td><td><tr>`,
		`<title><b>x</b></title><p a b c>y`, `<plaintext><p>`, `<template><p>x</template><p>y`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, page string) { checkCleanBounds(t, page) })
}

// The cleaned page keeps a page's paragraphs and breaks as the parser
// reads them: unclosed paragraphs and list items, </br> and a stray </p>.
func TestCleanPageKeepsParagraphs(t *testing.T) {
	count := func(page string) int {
		t.Helper()
		_, chs, err := article([]byte(page), "text/html; charset=utf-8")
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, c := range chs {
			n += len(c.Paragraphs)
		}
		return n
	}
	if n := count(`<article>` + strings.Repeat("<p>你好", 1000) + `</article>`); n != 1000 {
		t.Errorf("1000 unclosed paragraphs: %d", n)
	}
	if n := count(`<ul>` + strings.Repeat("<li>你好", 700) + `</ul>`); n != 700 {
		t.Errorf("700 unclosed list items: %d", n)
	}
	if n := count(`<article>` + strings.Repeat("<p><div>你好</div>", 600) + `</article>`); n != 600 {
		t.Errorf("600 paragraphs before blocks: %d", n)
	}
	if n := count(`<div>第一行</br>第二行</br>第三行</div>`); n != 3 {
		t.Errorf("lines broken by </br>: %d", n)
	}
	if n := count(`<div>第一段</p>第二段</p>第三段</div>`); n != 3 {
		t.Errorf("paragraphs ended by a stray </p>: %d", n)
	}
}

// Quotes and character references in a page are written as they were.
func TestCleanPageStaysAboutItsSize(t *testing.T) {
	page := strings.Repeat(`"'&"'&<br>`, 10_000)
	clean, err := cleanPage(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	if len(clean) > 3*len(page)/2 {
		t.Errorf("a %d-byte page cleaned to %d bytes", len(page), len(clean))
	}
}

// The cleaned page keeps what the article reader reads on pages whose
// structure the parser fixes up: buttons and navigation inside paragraphs
// and list items, rows without end tags, self-closing scripts, an unclosed
// svg.
func TestCleanPageKeepsTheText(t *testing.T) {
	text := func(page string) string {
		t.Helper()
		_, chs, err := article([]byte(page), "text/html; charset=utf-8")
		if err != nil {
			t.Fatalf("%q: %v", page, err)
		}
		var b strings.Builder
		for _, c := range chs {
			for _, p := range c.Paragraphs {
				for _, run := range p {
					b.WriteString(run.Text)
				}
				b.WriteString("|")
			}
		}
		return b.String()
	}
	for page, want := range map[string][]string{
		`<p>開始<button><div>甲</div></button>続き</p><p>本文です。</p>`:                                                                                               {"本文です。"},
		`<ul><li><nav>目次<li>乙</li></nav><article>記事の本文</article>`:                                                                                            {"記事の本文"},
		`<p>前<script src=x /><p>中</p><script>1</script><p>後</p>`:                                                                                             {"前", "後"},
		`<article><p>前文<svg><path d="x"><p>後文</p></article>`:                                                                                                 {"前文", "後文"},
		`<table>` + strings.Repeat("<tr><td>行<td>文", 450) + `</table><p>終わり</p>`:                                                                             {"終わり"},
		`<article><p>導入。</p><embed src="x.swf"><p>第二段落です。</p></article>`:                                                                                     {"導入。", "第二段落です。"},
		`<p>前置き</p><svg><title/><path/></svg><p>図の後の本文。</p>`:                                                                                                 {"前置き", "図の後の本文。"},
		`<p>前置き</p><svg><style><path/></svg><p>様式の後の本文。</p>`:                                                                                                 {"前置き", "様式の後の本文。"},
		`<p>前置き</p><svg><font color=red>赤い本文。</font></svg>`:                                                                                                  {"前置き", "赤い本文。"},
		`<h2>見出し<a aria-hidden="true">¶</a></h2><p>本文です<i class="icon" aria-hidden="true">chevron_right</i>続き<b hidden>隠し</b><a role=navigation>次へ</a>。</p>`: {"本文です続き。"},
		`<article><p>本文第一段。</p><p>图标<a class="anchor" aria-hidden="true" href="#x">¶</p><p>第二段文字。<a href="/y">链接</a></p><p>第三段文字。</p></article>`:             {"本文第一段。", "链接", "第三段文字。"},
		`<article><table><tr><td><a hidden href="#">图</td><td>表格里的正文内容。</td></tr></table><p>表格后的正文。</p></article>`:                                           {"表格里的正文内容。", "表格后的正文。"},
	} {
		got := text(page)
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%.60q: %q lacks %q", page, got, w)
			}
		}
		if strings.Contains(got, "script") || strings.Contains(got, "<") || strings.ContainsAny(got, "¶隠") {
			t.Errorf("%.60q: markup in the text: %q", page, got)
		}
	}
	for page, want := range map[string]string{
		`<p>開始<b aria-hidden="true">秘密<b>太字</b>まだ秘密</b>終わり。</p>`:                                           "開始終わり。|",
		`<p>開始<a hidden>飛ばす<a href="/x">リンク</a>見える言葉。</p>`:                                                 "開始リンク見える言葉。|",
		`<p>前</p><object data="x.swf" /><p>中身</p></object><p>後</p>`:                                        "前|後|",
		`<p>前</p><template id=t /><p>中身</p></template><p>後</p>`:                                            "前|後|",
		`<div><a aria-hidden="true"><p>图标</a>正文一</p><p>正文二</p></div><p>之后</p>`:                             "正文一|正文二|之后|",
		`<b hidden><div>x</b>余下</div><p>之后</p>`:                                                            "余下|之后|",
		`<p><a hidden>跳过</p><div><b hidden>菜单 <a href=x>首页</a> 东西</b> 可见</div>`:                            "可见|",
		`<p>文</p><svg><foreignObject><div><svg><title/><path/></svg></div></foreignObject></svg><p>更多</p>`: "文|更多|",
		`<p>始め。</p><svg><title>図標</svg><p>本文一。</p>`:                                                        "始め。|本文一。|",
		`<p>始め。</p><math><mi>x<mo>+</mo></math><p>本文一。</p>`:                                                "始め。|本文一。|",
		`<p>始め。</p><svg><foreignObject><div>x</div></svg><p>本文一。</p>`:                                      "始め。|本文一。|",
		`<p>始め。</p><svg><foreignObject><svg><path></svg></svg><p>本文一。</p>`:                                 "始め。|本文一。|",
		`<table><tr><td><i class="icon" aria-hidden="true"/>名前<td>二番目<tr><td>三番目</table><p>本文</p>`:         "二番目|三番目|本文|",
		`<p>文</p><frameset><p>更多</p>`:                                                                      "文|更多|",
		`<p>前</p><math><annotation-xml><p>本文の続き。</p>`:                                                      "前|本文の続き。|",
	} {
		if got := text(page); got != want {
			t.Errorf("%.60q: %q, want %q", page, got, want)
		}
	}
	for _, page := range []string{
		`<p>本文。</p><svg><foreignObject><div>图里的标签</div></foreignObject><text>坐标轴</text></svg><p>结尾。</p>`,
		`<p>本文。</p><math><mi><b>x</b></mi><mtext>数学注释</mtext></math><p>结尾。</p>`,
	} {
		if got := text(page); strings.ContainsAny(got, "图坐数x") || !strings.Contains(got, "结尾。") {
			t.Errorf("%.60q: %q", page, got)
		}
	}
	if n := strings.Count(text(`<table>`+strings.Repeat("<tr><td>行<td>文", 450)+`</table>`), "|"); n < 450 {
		t.Errorf("450 rows without end tags: %d paragraphs", n)
	}
}
