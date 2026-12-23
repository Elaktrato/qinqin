package feeds

import (
	"bytes"
	"mime"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"qinqin/internal/library/textimport"
)

// feedTypes are the link types a page announces its feeds with.
var feedTypes = map[string]bool{
	"application/rss+xml": true, "application/atom+xml": true, "application/rdf+xml": true,
}

// IsHTML reports whether a fetched document is a web page rather than a feed: by its media type, else by its
// first bytes.
func IsHTML(data []byte, ctype string) bool {
	if mt, _, err := mime.ParseMediaType(ctype); err == nil {
		switch mt {
		case "text/html", "application/xhtml+xml":
			return true
		case "application/rss+xml", "application/atom+xml", "application/rdf+xml", "application/xml", "text/xml":
			return false
		}
	}
	head := bytes.ToLower(bytes.TrimSpace(data[:min(len(data), 512)]))
	return bytes.HasPrefix(head, []byte("<!doctype html")) || bytes.HasPrefix(head, []byte("<html"))
}

// Discover returns the first feed a web page announces (<link rel="alternate" type="application/rss+xml" href>),
// made absolute against base, or "" when it announces none. It reads the page as a stream of tokens, keeping none
// of them, and stops at a tag or text run over textimport.PageMaxToken, an element of more than
// textimport.PageMaxAttrs attributes or more than textimport.PageMaxElements elements before the link (that page
// announces no feed).
func Discover(data []byte, base string) string {
	z := html.NewTokenizer(bytes.NewReader(data))
	z.SetMaxBuf(textimport.PageMaxToken)
	baseURL, _ := url.Parse(base)
	elements := 0
	for {
		switch z.Next() {
		case html.ErrorToken:
			return ""
		case html.StartTagToken, html.SelfClosingTagToken:
			if elements++; elements > textimport.PageMaxElements {
				return ""
			}
			name, more := z.TagName()
			isLink := atom.Lookup(name) == atom.Link
			var rel, typ, href string
			for n := 0; more; n++ {
				if n == textimport.PageMaxAttrs {
					return ""
				}
				var k, v []byte
				k, v, more = z.TagAttr()
				if !isLink {
					continue
				}
				switch string(k) {
				case "rel":
					rel = strings.ToLower(string(v))
				case "type":
					typ = strings.ToLower(strings.TrimSpace(string(v)))
				case "href":
					href = string(v)
				}
			}
			if isLink && feedTypes[typ] && hasWord(rel, "alternate") {
				if found := resolve(baseURL, href); found != "" {
					return found
				}
			}
		}
	}
}

func hasWord(list, word string) bool {
	for _, w := range strings.Fields(list) {
		if w == word {
			return true
		}
	}
	return false
}
