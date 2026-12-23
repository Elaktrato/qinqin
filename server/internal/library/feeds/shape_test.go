package feeds

import (
	"bytes"
	"errors"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// peakHeap runs f and answers the most heap in use above the start while it ran, sampled every millisecond.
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

func TestAttrsWithin(t *testing.T) {
	attrs := func(n int, form string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(" " + strings.ReplaceAll(form, "N", strconv.Itoa(i)))
		}
		return b.String()
	}
	cases := []struct {
		name, doc string
		want      bool
	}{
		{"an ordinary feed", `<?xml version="1.0"?><rss version="2.0"><channel><item><link href="x"/></item></channel></rss>`, true},
		{"at the cap, quoted", `<a` + attrs(maxAttrs, `aN="1 2 > 3"`) + `>`, true},
		{"over the cap, quoted", `<a` + attrs(maxAttrs+1, `aN='x'`) + `/>`, false},
		{"over the cap, bare names", `<a` + attrs(maxAttrs+1, `a`) + `>`, false},
		{"over the cap, bare values", `<a` + attrs(maxAttrs+1, `aN = v/N`) + `>`, false},
		{"tags inside CDATA", `<a><![CDATA[<b` + attrs(maxAttrs+1, `a`) + `>]]></a>`, true},
		{"tags inside a comment", `<a><!--<b` + attrs(maxAttrs+1, `a`) + `>--></a>`, true},
		{"many attributes over many tags", strings.Repeat(`<a`+attrs(maxAttrs, `aN="1"`)+`/>`, 10), true},
		{"an unterminated tag", `<a b="`, true},
		{"bare values running into names", `<title x=1` + strings.Repeat("é=1", maxAttrs+1) + `>`, false},
		{"a quoted > in a DOCTYPE", `<rss><!DOCTYPE x "a> <!-- "><channel` + attrs(maxAttrs+1, `a`) + `> --></rss>`, false},
		{"a nested < in a DOCTYPE", `<!DOCTYPE x [<!ENTITY e "v">]><rss><channel` + attrs(maxAttrs+1, `a`) + `></rss>`, false},
		{"a comment in a DOCTYPE", `<!DOCTYPE x <!-- > --> ><rss><channel` + attrs(maxAttrs+1, `a`) + `></rss>`, false},
		{"an RSS 0.91 DOCTYPE", `<!DOCTYPE rss PUBLIC "-//Netscape Communications//DTD RSS 0.91//EN" "http://my.netscape.com/publish/formats/rss-0.91.dtd"><rss><channel><title>x</title></channel></rss>`, true},
		{"bare values running into dots", `<title x=1` + strings.Repeat(".=1", maxAttrs+1) + `>`, false},
	}
	for _, c := range cases {
		if got := attrsWithin([]byte(c.doc), maxAttrs); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestParseShapeCaps(t *testing.T) {
	item := func(inner string) string {
		return `<rss><channel><title>T</title><item><title>一</title><guid>1</guid>` + inner + `</item></channel></rss>`
	}
	ok := []struct{ name, doc string }{
		{"children at the cap", item(strings.Repeat(`<category>c</category>`, maxItemChildren-2))},
		{"depth at the cap", item(`<description>` + strings.Repeat(`<p>`, maxDepth-4) + `x</description>`)},
		{"many children of a description", item(`<description>` + strings.Repeat(`<br/>`, 10*maxItemChildren) + `</description>`)},
	}
	for _, c := range ok {
		if f, err := Parse([]byte(c.doc), "https://example.com/feed", "application/rss+xml"); err != nil || len(f.Items) != 1 {
			t.Errorf("%s: %d items, err %v", c.name, len(f.Items), err)
		}
	}
	refused := []struct{ name, doc string }{
		{"children over the cap", item(strings.Repeat(`<category>c</category>`, maxItemChildren-1))},
		{"entry children over the cap", `<feed xmlns="http://www.w3.org/2005/Atom"><entry>` + strings.Repeat(`<a/>`, maxItemChildren+1) + `</entry></feed>`},
		{"depth over the cap", item(`<description>` + strings.Repeat(`<p>`, maxDepth-3) + `x</description>`)},
		{"attributes over the cap", item(`<title` + strings.Repeat(` a`, maxAttrs+1) + `>x</title>`)},
	}
	for _, c := range refused {
		if _, err := Parse([]byte(c.doc), "https://example.com/feed", "application/rss+xml"); !errors.Is(err, ErrNotFeed) {
			t.Errorf("%s: err = %v, want ErrNotFeed", c.name, err)
		}
	}
}

// A feed of MaxBytes is refused, before it is decoded into items, when it is one element with millions of attributes,
// one item with millions of children or millions of open tags.
func TestParseFeedShapesMemoryIsBounded(t *testing.T) {
	attrs := func() []byte {
		var b bytes.Buffer
		b.WriteString(`<rss><channel><item><title`)
		for b.Len() < MaxBytes-64 {
			b.WriteString(" a")
		}
		b.WriteString(`>x</title></item></channel></rss>`)
		return b.Bytes()
	}
	children := func() []byte {
		var b bytes.Buffer
		b.WriteString(`<rss><channel><item>`)
		for b.Len() < MaxBytes-64 {
			b.WriteString(`<a/>`)
		}
		b.WriteString(`</item></channel></rss>`)
		return b.Bytes()
	}
	nested := func() []byte {
		var b bytes.Buffer
		b.WriteString(`<rss><channel>`)
		for b.Len() < MaxBytes-64 {
			b.WriteString(`<a>`)
		}
		return b.Bytes()
	}
	for name, doc := range map[string][]byte{"attributes": attrs(), "children": children(), "nested": nested()} {
		var err error
		peak := peakHeap(func() { _, err = Parse(doc, "https://example.com/feed", "application/rss+xml") })
		t.Logf("%s: a %d KiB feed: err=%v, peak heap %d MiB", name, len(doc)>>10, err, peak>>20)
		if !errors.Is(err, ErrNotFeed) {
			t.Errorf("%s: err = %v, want ErrNotFeed", name, err)
		}
		if budget := uint64(32 * len(doc)); peak > budget {
			t.Errorf("%s: a %d KiB feed needed %d MiB of heap, more than %d MiB (32x)", name, len(doc)>>10, peak>>20, budget>>20)
		}
	}
}

// A feed is read in UTF-8 after the encoding its declaration (else its header) names. One that does not write its
// markup in ASCII is not read; every other one is.
func TestFeedEncodings(t *testing.T) {
	feed := `<rss><channel><item><title>x</title></item></channel></rss>`
	for _, c := range []struct {
		name, prolog, ctype string
		want                bool
	}{
		{"UTF-8", `<?xml version="1.0" encoding="UTF-8"?>`, "application/rss+xml", true},
		{"Shift_JIS declared", `<?xml version="1.0" encoding="Shift_JIS"?>`, "application/rss+xml", true},
		{"GB18030 in the header", ``, "application/rss+xml; charset=gb18030", true},
		{"ISO-2022-JP declared", `<?xml version="1.0" encoding="ISO-2022-JP"?>`, "application/rss+xml", false},
		{"UTF-16 in the header", ``, "application/rss+xml; charset=utf-16le", false},
		{"an unknown encoding", `<?xml version="1.0" encoding="x-none"?>`, "application/rss+xml", false},
		{"the declaration wins over the header", `<?xml version="1.0" encoding="UTF-8"?>`, "text/xml; charset=utf-16le", true},
		{"the header's encoding declared again", ``, "text/xml; charset=big5", true},
		{"a byte order mark over the header", "\uFEFF" + `<?xml version="1.0" encoding="UTF-8"?>`, "text/xml; charset=utf-16le", true},
	} {
		doc := c.prolog + feed
		if c.name == "the header's encoding declared again" {
			doc = `<!-- x --><?xml version="1.0" encoding="Big5"?>` + feed
		}
		if _, err := Parse([]byte(doc), "https://x.example/", c.ctype); (err == nil) != c.want {
			t.Errorf("%s: %v, want read %v", c.name, err, c.want)
		}
	}
}

// The decoder honours an XML declaration wherever it stands, after a comment or a byte order mark too: one that
// names another encoding than the feed is read in is refused there.
func TestParseRefusesALateEncodingSwitch(t *testing.T) {
	feed := `<rss><channel><item><title>x</title></item></channel></rss>`
	for _, enc := range []string{"utf-16le", "iso-2022-jp", "Shift_JIS"} {
		for _, prefix := range []string{`<!-- x -->`, "\uFEFF"} {
			data := []byte(prefix + `<?xml version="1.0" encoding="` + enc + `"?>` + feed)
			if _, err := Parse(data, "https://x.example/", "application/rss+xml"); !errors.Is(err, ErrNotFeed) {
				t.Errorf("%s after %q: %v, want ErrNotFeed", enc, prefix, err)
			}
		}
	}
}

// In Shift_JIS, GBK or Big5 a character's second byte can be a ]: the shape scan reads the feed in UTF-8, as the
// decoder does, so such a byte cannot end a CDATA section for the scan and hide a tag from it.
func TestShapeScanReadsTheDecodedFeed(t *testing.T) {
	var attrs strings.Builder
	for i := range maxAttrs + 1 {
		attrs.WriteString(" a" + strconv.Itoa(i))
	}
	for _, enc := range []string{"Shift_JIS", "GBK", "Big5"} {
		doc := `<?xml version="1.0" encoding="` + enc + `"?><rss><channel><item><description><![CDATA[x` + "\x81]]><!--]]><title" +
			attrs.String() + `>x</title> --></description></item></channel></rss>`
		if _, err := Parse([]byte(doc), "https://x.example/", "application/rss+xml"); !errors.Is(err, ErrNotFeed) {
			t.Errorf("%s: %v, want ErrNotFeed", enc, err)
		}
	}
}
