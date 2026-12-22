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

// maxOpen bounds the elements cleanPage keeps open, below the parser's
// own limit of 512 (which also holds html, body and a table's implied
// rows).
const maxOpen = 400

// closedBy are the elements a start tag of the same kind ends (an
// unclosed <p>, <li>, table cell or ruby text, as the parser ends them),
// searched down to the first scope element.
var closedBy = map[string][]string{
	"p": {"p"}, "li": {"li"}, "dt": {"dt", "dd"}, "dd": {"dt", "dd"}, "tr": {"tr", "td", "th"},
	"td": {"td", "th"}, "th": {"td", "th"}, "rb": {"rb", "rt", "rp", "rtc"}, "rt": {"rt", "rp"},
	"rp": {"rt", "rp"}, "rtc": {"rb", "rt", "rp", "rtc"}, "option": {"option"}, "tbody": {"tbody", "thead", "tr", "td", "th"},
	"thead": {"tbody", "thead", "tr", "td", "th"}, "tfoot": {"tbody", "thead", "tr", "td", "th"},
}

// scopes are the elements an implied end stops at.
var scopes = map[string]bool{
	"html": true, "body": true, "table": true, "ul": true, "ol": true, "dl": true, "ruby": true, "select": true,
	"td": true, "th": true, "div": true, "article": true, "main": true, "section": true, "blockquote": true,
	"li": true, "dd": true,
}

// pEnders are the start tags that end an open <p>, as in the parser.
var pEnders = map[string]bool{
	"address": true, "article": true, "aside": true, "blockquote": true, "details": true, "dialog": true,
	"div": true, "dl": true, "fieldset": true, "figcaption": true, "figure": true, "footer": true, "form": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true, "header": true, "hgroup": true,
	"hr": true, "main": true, "menu": true, "nav": true, "ol": true, "p": true, "pre": true, "section": true,
	"table": true, "ul": true,
}

// textEscaper and attrEscaper escape only what the parser would read as
// markup, so the cleaned page stays about the size of the original: text is
// written as it was in the page (its character references intact) with
// only < escaped, which could otherwise join the next tag written.
var (
	textEscaper = strings.NewReplacer("<", "&lt;")
	attrEscaper = strings.NewReplacer("&", "&amp;", `"`, "&#34;")
)

// maxAttrValue cuts a kept attribute's value: the reader compares classes,
// roles and short titles only.
const maxAttrValue = 2048

// endImplied drops from open what a start tag of name ends without an end
// tag: the same kind of element below the nearest scope, and an open p
// before a block. The parser ends them itself, so nothing is written.
func endImplied(open []string, name string) []string {
	ends := closedBy[name]
	if pEnders[name] {
		ends = append(ends[:len(ends):len(ends)], "p")
	}
	for i := len(open) - 1; i >= 0 && len(ends) > 0; i-- {
		for _, e := range ends {
			if open[i] == e {
				return open[:i]
			}
		}
		if scopes[open[i]] {
			break
		}
	}
	return open
}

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
	out.WriteString("<!DOCTYPE html>")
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
				_, _ = textEscaper.WriteString(&out, string(z.Raw()))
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
					v = v[:min(len(v), maxAttrValue)]
					attrs.WriteString(" " + string(k) + `="` + attrEscaper.Replace(string(v)) + `"`)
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
			default:
				open = endImplied(open, name)
				if len(open) < maxOpen {
					out.WriteString("<" + name + attrs.String() + ">")
					open = append(open, name)
				}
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
			closed := false
			for i := len(open) - 1; i >= 0; i-- {
				if open[i] == name {
					out.WriteString("</" + name + ">")
					open, closed = open[:i], true
					break
				}
			}
			// The parser reads </br> as <br> and a </p> with no p open as an empty p: pages use them as
			// line and paragraph breaks.
			if !closed && (name == "br" || name == "p") {
				if elements++; elements > PageMaxElements {
					return nil, ErrTooLarge
				}
				if name == "br" {
					out.WriteString("<br>")
				} else {
					out.WriteString("<p></p>")
				}
			}
		}
	}
}
