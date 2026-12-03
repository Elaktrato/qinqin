package epub_test

import (
	"bytes"
	"testing"

	"qinqin/internal/library/epub"
)

// FuzzParse: a whole epub (#324). Nothing panics and the output caps hold.
func FuzzParse(f *testing.F) {
	f.Add(simple(f, "<p>你好<ruby>漢<rt>かん</rt></ruby></p>", "<p>第二章</p>"))
	f.Add(simple(f, "<script>alert(1)</script><p>x</p>"))
	f.Add([]byte("PK\x05\x06" + string(make([]byte, 18))))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, chs, err := epub.Parse(bytes.NewReader(data), int64(len(data)))
		if err == nil && len(chs) == 0 {
			t.Fatal("a parsed epub without chapters")
		}
	})
}

// FuzzExtractHTML: one chapter's XHTML reduced to text and ruby.
func FuzzExtractHTML(f *testing.F) {
	f.Add([]byte(xhtml("<p>a<ruby>漢<rt>かん</rt></ruby></p><script>alert(1)</script>")))
	f.Add([]byte("<html><body><p>x<style>p{}</style></p></body></html>"))
	f.Add([]byte("<p><ruby>a<rp>(</rp><rt>b</rt><rp>)</rp></ruby>"))
	f.Fuzz(func(t *testing.T, data []byte) {
		epub.ExtractHTML(data)
	})
}
