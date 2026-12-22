package feeds

import (
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/library/textimport"
)

// A page announces its feed; a page that goes over the web page caps before it does is not read further.
func TestDiscoverPageCaps(t *testing.T) {
	link := `<link rel="alternate" type="application/rss+xml" href="/feed.xml">`
	if got := Discover([]byte(`<html><head>`+link+`</head><body><p>你好</p></body></html>`), "https://example.com/a"); got != "https://example.com/feed.xml" {
		t.Errorf("an ordinary page: %q", got)
	}
	var many strings.Builder
	for i := range textimport.PageMaxAttrs + 1 {
		many.WriteString(" a" + strconv.Itoa(i))
	}
	attrs := `<html><head><meta` + many.String() + `>` + link + `</head><body></body></html>`
	if got := Discover([]byte(attrs), "https://example.com/a"); got != "" {
		t.Errorf("an element over the attribute cap: %q, want none", got)
	}
	long := `<html><head><meta content="` + strings.Repeat("x", textimport.PageMaxToken) + `">` + link + `</head></html>`
	if got := Discover([]byte(long), "https://example.com/a"); got != "" {
		t.Errorf("a tag over the token cap: %q, want none", got)
	}
}

// A page of more elements than a web page may have before its feed link announces no feed.
func TestDiscoverElementCap(t *testing.T) {
	link := `<link rel="alternate" type="application/rss+xml" href="/feed.xml">`
	page := `<html><body>` + strings.Repeat("<i></i>", textimport.PageMaxElements) + link + `</body></html>`
	if got := Discover([]byte(page), "https://example.com/a"); got != "" {
		t.Errorf("a page over the element cap: %q, want none", got)
	}
}
