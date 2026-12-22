package textimport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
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

func TestCheckPageCaps(t *testing.T) {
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
		{"a large inline script", "<script>" + strings.Repeat("x", 2<<20) + "</script><p>你好</p>", nil},
		{"a text run over the buffer", "<p>" + strings.Repeat("x", PageMaxToken+1) + "</p>", ErrTooLarge},
		{"a tag over the buffer", `<p title="` + strings.Repeat("x", PageMaxToken+1) + `">`, ErrTooLarge},
	}
	for _, c := range cases {
		if err := CheckPage(strings.NewReader(c.page)); !errors.Is(err, c.want) || (c.want == nil && err != nil) {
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

// Inside svg the parser builds a <style>'s content as elements, so the
// check counts them there too.
func TestCheckPageCountsInsideSVGStyle(t *testing.T) {
	page := `<html><body><svg><style>` + strings.Repeat("<g/>", PageMaxElements) + `</style></svg></body></html>`
	if err := CheckPage(strings.NewReader(page)); !errors.Is(err, ErrTooLarge) {
		t.Errorf("elements inside svg style: err = %v, want ErrTooLarge", err)
	}
	var many strings.Builder
	for i := range PageMaxAttrs + 1 {
		many.WriteString(" a" + strconv.Itoa(i))
	}
	attrs := `<html><body><math><title><mi` + many.String() + `/></title></math></body></html>`
	if err := CheckPage(strings.NewReader(attrs)); !errors.Is(err, ErrTooLarge) {
		t.Errorf("attributes inside math title: err = %v, want ErrTooLarge", err)
	}
	// Outside foreign content a style's text stays text.
	css := `<html><head><style>` + strings.Repeat("a<b{}", PageMaxElements) + `</style></head><body><p>x</p></body></html>`
	if err := CheckPage(strings.NewReader(css)); err != nil {
		t.Errorf("a long stylesheet: err = %v", err)
	}
}
