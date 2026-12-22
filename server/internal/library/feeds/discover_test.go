package feeds

import (
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/library/textimport"
)

// A page announces its feed; a page over the web page caps is not read.
func TestDiscoverPageCaps(t *testing.T) {
	link := `<link rel="alternate" type="application/rss+xml" href="/feed.xml">`
	if got := Discover([]byte(`<html><head>`+link+`</head><body><p>你好</p></body></html>`), "https://example.com/a"); got != "https://example.com/feed.xml" {
		t.Errorf("an ordinary page: %q", got)
	}
	var many strings.Builder
	for i := range textimport.PageMaxAttrs + 1 {
		many.WriteString(" a" + strconv.Itoa(i))
	}
	attrs := `<html><head>` + link + `</head><body><b` + many.String() + `></b></body></html>`
	if got := Discover([]byte(attrs), "https://example.com/a"); got != "" {
		t.Errorf("an element over the attribute cap: %q, want none", got)
	}
	elements := `<html><head>` + link + `</head><body>` + strings.Repeat("<i></i>", textimport.PageMaxElements) + `</body></html>`
	if got := Discover([]byte(elements), "https://example.com/a"); got != "" {
		t.Errorf("a page over the element cap: %q, want none", got)
	}
}
