package textimport

import (
	"bytes"
	"errors"
	"io"
	"strings"

	"golang.org/x/net/html"
)

// The shape a web page may have before it is parsed into a tree: the tree
// keeps a node per element and an attribute (with its strings) per
// attribute, so a page of a few MiB of tiny elements or attributes would
// cost far more memory than its size.
const (
	// PageMaxToken caps one tag or text run in bytes. It leaves room for
	// the large inline scripts (JSON data) of real pages.
	PageMaxToken = 4 << 20
	// PageMaxAttrs caps the attributes of one element.
	PageMaxAttrs = 64
	// PageMaxElements caps the elements of a page.
	PageMaxElements = 200_000
)

// skipped are the elements whose whole content an article never reads
// (scripts, styles, embedded documents and foreign content). cleanPage
// leaves them out with everything inside.
var skipped = map[string]bool{
	"script": true, "style": true, "noscript": true, "template": true, "svg": true, "math": true,
	"iframe": true, "object": true, "embed": true, "textarea": true, "select": true, "noembed": true,
	"noframes": true, "xmp": true, "plaintext": true, "frameset": true,
}

// unwrapped are the inline formatting elements: cleanPage keeps their text
// but not the tags, which the parser would otherwise copy into every
// following block while they stay open.
var unwrapped = map[string]bool{
	"a": true, "b": true, "big": true, "code": true, "em": true, "font": true, "i": true, "nobr": true,
	"s": true, "small": true, "strike": true, "strong": true, "tt": true, "u": true,
}

// void elements have no content and no end tag.
var void = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true,
	"input": true, "link": true, "meta": true, "param": true, "source": true, "track": true, "wbr": true,
}

// keptAttrs are the attributes the article reader looks at (prune,
// chooseRoot, pageTitle); every other one is left out.
var keptAttrs = map[string]bool{
	"id": true, "class": true, "role": true, "hidden": true, "aria-hidden": true, "lang": true,
	"property": true, "name": true, "content": true,
}

// maxOpen bounds the elements cleanPage keeps open; the parser's own
// stack stops at 512 too.
const maxOpen = 512

// cleanPage reads an HTML page as a stream of tokens and writes a page the
// parser can build at about the cost of its size: only the elements an
// article can hold, with only the attributes the reader looks at, inline
// formatting tags unwrapped, an end tag only for an element it opened,
// comments and the skipped elements' content left out. It answers
// ErrTooLarge when a tag or text run is over PageMaxToken, an element has
// more than PageMaxAttrs attributes or the page more than PageMaxElements
// elements. html.Parse reads only what it writes, so no difference between
// the tokenizer and the parser can bring back what it left out.
func cleanPage(r io.Reader) ([]byte, error) {
	z := html.NewTokenizer(r)
	z.SetMaxBuf(PageMaxToken)
	var out bytes.Buffer
	var open []string
	elements := 0
	skip, skipDepth := "", 0
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			if err := z.Err(); err != io.EOF {
				if errors.Is(err, html.ErrBufferExceeded) {
					return nil, ErrTooLarge
				}
				return nil, err
			}
			return out.Bytes(), nil
		}
		switch tt {
		case html.TextToken:
			if skip == "" {
				out.WriteString(html.EscapeString(string(z.Text())))
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			if elements++; elements > PageMaxElements {
				return nil, ErrTooLarge
			}
			raw, more := z.TagName()
			name := string(raw)
			var attrs strings.Builder
			for n := 0; more; n++ {
				if n == PageMaxAttrs {
					return nil, ErrTooLarge
				}
				var k, v []byte
				k, v, more = z.TagAttr()
				if skip == "" && keptAttrs[string(k)] {
					attrs.WriteString(" " + string(k) + `="` + html.EscapeString(string(v)) + `"`)
				}
			}
			switch {
			case skip != "":
				if name == skip && tt == html.StartTagToken {
					skipDepth++
				}
			case skipped[name]:
				if tt == html.StartTagToken && !void[name] {
					skip, skipDepth = name, 1
				}
			case unwrapped[name]:
			case void[name]:
				out.WriteString("<" + name + attrs.String() + ">")
			case tt == html.SelfClosingTagToken:
				// The parser would open it: it is written closed.
				out.WriteString("<" + name + attrs.String() + "></" + name + ">")
			case len(open) < maxOpen:
				out.WriteString("<" + name + attrs.String() + ">")
				open = append(open, name)
			}
		case html.EndTagToken:
			raw, _ := z.TagName()
			name := string(raw)
			if skip != "" {
				if name == skip {
					if skipDepth--; skipDepth == 0 {
						skip = ""
					}
				}
				continue
			}
			for i := len(open) - 1; i >= 0; i-- {
				if open[i] == name {
					out.WriteString("</" + name + ">")
					open = open[:i]
					break
				}
			}
		}
	}
}
