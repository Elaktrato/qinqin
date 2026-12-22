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
// made absolute against base, or "" when it announces none or is over the page caps (textimport.CheckPage).
func Discover(data []byte, base string) string {
	// A page over the caps of a web page import is not read (it announces no feed).
	if textimport.CheckPage(bytes.NewReader(data)) != nil {
		return ""
	}
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	baseURL, _ := url.Parse(base)
	var found string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if found != "" {
			return
		}
		if n.Type == html.ElementNode && n.DataAtom == atom.Link {
			var rel, typ, href string
			for _, a := range n.Attr {
				switch a.Key {
				case "rel":
					rel = strings.ToLower(a.Val)
				case "type":
					typ = strings.ToLower(strings.TrimSpace(a.Val))
				case "href":
					href = a.Val
				}
			}
			if feedTypes[typ] && hasWord(rel, "alternate") {
				found = resolve(baseURL, href)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return found
}

func hasWord(list, word string) bool {
	for _, w := range strings.Fields(list) {
		if w == word {
			return true
		}
	}
	return false
}
