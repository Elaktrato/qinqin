package textimport

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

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
	// PageMaxElements caps the tags of a page (start and end tags: the
	// parser makes an element of a stray </p> or </br>), and also the
	// attributes kept in all of them. It bounds the parse of the cleaned
	// page at about 100 MiB however small the page is (a tag can imply up
	// to three elements, as <td> does in a bare <table>).
	PageMaxElements = 200_000
)

// skipped are the elements whose whole content an article never reads
// (scripts, styles, embedded documents and foreign content). cleanPage
// leaves them out with everything inside.
var skipped = map[string]bool{
	"script": true, "style": true, "noscript": true, "template": true, "svg": true, "math": true,
	"iframe": true, "object": true, "embed": true, "textarea": true, "select": true, "noembed": true,
	"noframes": true, "xmp": true, "plaintext": true,
}

// breakout are the start tags that end foreign content (svg, math) in the
// parser while it is open: cleanPage stops skipping there too (and at a
// font with a color, face or size).
var breakout = map[string]bool{
	"b": true, "big": true, "blockquote": true, "body": true, "br": true, "center": true, "code": true,
	"dd": true, "div": true, "dl": true, "dt": true, "em": true, "embed": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "head": true, "hr": true, "i": true, "img": true,
	"li": true, "listing": true, "menu": true, "meta": true, "nobr": true, "ol": true, "p": true, "pre": true,
	"ruby": true, "s": true, "small": true, "span": true, "strong": true, "strike": true, "sub": true,
	"sup": true, "table": true, "tt": true, "u": true, "ul": true, "var": true,
}

// integrationPoints are the svg and math elements whose content the parser
// reads as HTML: no tag in them leaves the foreign content.
var integrationPoints = map[string]map[string]bool{
	"svg":  {"foreignobject": true, "desc": true, "title": true},
	"math": {"mi": true, "mo": true, "mn": true, "ms": true, "mtext": true, "annotation-xml": true},
}

// scopeMarkers are the elements whose end tag makes the parser forget the
// inline formatting elements opened inside them.
var scopeMarkers = map[string]bool{
	"td": true, "th": true, "caption": true, "table": true, "template": true, "object": true,
	"applet": true, "marquee": true,
}

// cellStarts are the start tags that may close an open table cell.
var cellStarts = map[string]bool{
	"td": true, "th": true, "tr": true, "tbody": true, "thead": true, "tfoot": true,
}

// unwrapped are the inline formatting elements: cleanPage keeps their text
// but not the tags, which the parser would otherwise copy into every
// following block while they stay open.
var unwrapped = map[string]bool{
	"a": true, "b": true, "big": true, "code": true, "em": true, "font": true, "i": true, "nobr": true,
	"s": true, "small": true, "strike": true, "strong": true, "tt": true, "u": true,
}

// keptAttrs are the attributes the article reader looks at (prune,
// chooseRoot, pageTitle); every other one is left out.
var keptAttrs = map[string]bool{
	"id": true, "class": true, "role": true, "hidden": true, "aria-hidden": true, "lang": true,
	"property": true, "name": true, "content": true,
}

// maxAttrValue cuts a kept attribute's value: the reader compares classes,
// roles and short titles only.
const maxAttrValue = 2048

// cleanPage reads an HTML page as a stream of tokens and writes it again
// for the parser without what makes a parse cost far more than the page:
// the attributes the article reader does not look at, the inline
// formatting tags (their text stays), comments, and the skipped elements
// with their content. Every other start and end tag is written as it came,
// so the parser builds the same structure from it. It answers ErrTooLarge
// when a tag or text run is over PageMaxToken, an element has more than
// PageMaxAttrs attributes, the page has more than PageMaxElements tags,
// or the written page would grow past twice the page.
func cleanPage(r io.Reader) ([]byte, error) {
	z := html.NewTokenizer(r)
	z.SetMaxBuf(PageMaxToken)
	var out bytes.Buffer
	out.WriteString("<!DOCTYPE html>")
	read, tags, kept := 0, 0, 0
	// open holds, per inline formatting name, whether each one open is
	// hidden; while hidden ones are open their text is left out.
	open, hiddenOpen := map[string][]bool{}, 0
	// frames are the integration points (HTML content) and the svg or math
	// in them (foreign content again) open in a skipped svg or math.
	type frame struct {
		name string
		html bool
	}
	var frames []frame
	skip, skipDepth := "", 0
	for {
		tt := z.Next()
		read += len(z.Raw())
		if out.Len() > 2*read+4096 {
			return nil, ErrTooLarge
		}
		switch tt {
		case html.ErrorToken:
			if err := z.Err(); err != io.EOF {
				if errors.Is(err, html.ErrBufferExceeded) {
					return nil, ErrTooLarge
				}
				return nil, err
			}
			if out.Len() > 2*read+4096 {
				return nil, ErrTooLarge
			}
			return out.Bytes(), nil
		case html.TextToken:
			if skip == "" && hiddenOpen == 0 {
				// As in the page (its character references intact); a < is
				// escaped so it cannot join the next tag written.
				out.Write(bytes.ReplaceAll(z.Raw(), []byte("<"), []byte("&lt;")))
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			if tags++; tags > PageMaxElements {
				return nil, ErrTooLarge
			}
			raw, more := z.TagName()
			name := string(raw)
			fontBreakout, hidden, htmlAnnotation := false, false, false
			var attrs strings.Builder
			for n := 0; more; n++ {
				if n == PageMaxAttrs {
					return nil, ErrTooLarge
				}
				var k, v []byte
				k, v, more = z.TagAttr()
				if keptAttrs[string(k)] {
					if kept++; kept > PageMaxElements {
						return nil, ErrTooLarge
					}
					writeAttr(&attrs, string(k), v)
				}
				switch string(k) {
				case "hidden":
					hidden = true
				case "aria-hidden":
					hidden = hidden || string(v) == "true"
				case "role":
					hidden = hidden || droppedRoles[string(v)]
				}
				if name == "annotation-xml" && string(k) == "encoding" {
					enc := strings.ToLower(string(v))
					htmlAnnotation = enc == "text/html" || enc == "application/xhtml+xml"
				}
				if name == "font" && (string(k) == "color" || string(k) == "face" || string(k) == "size") {
					fontBreakout = true
				}
			}
			if skip == "svg" || skip == "math" {
				// In foreign content the parser reads no raw text (a <style>
				// or <title> there holds tags) and leaves at a breakout tag;
				// in an integration point it reads HTML.
				top, ns := len(frames)-1, skip
				foreign := top < 0 || !frames[top].html
				if top >= 0 && foreign {
					ns = frames[top].name
				}
				if foreign {
					z.NextIsNotRawText()
				}
				start := tt == html.StartTagToken
				switch {
				case foreign && (breakout[name] || fontBreakout):
					for len(frames) > 0 && !frames[len(frames)-1].html {
						frames = frames[:len(frames)-1]
					}
					if len(frames) > 0 {
						continue
					}
					skip, skipDepth = "", 0 // the parser leaves foreign content here
				case start && foreign && integrationPoints[ns][name] && (name != "annotation-xml" || htmlAnnotation):
					frames = append(frames, frame{name, true})
					continue
				case start && !foreign && (name == "svg" || name == "math"):
					frames = append(frames, frame{name, false})
					continue
				case start && name == skip && top < 0:
					skipDepth++
					continue
				default:
					continue
				}
			} else if skip != "" {
				if name == skip && tt == html.StartTagToken {
					skipDepth++
				}
				continue
			}
			switch {
			case skipped[name]:
				// embed is void: its end tag never comes. The parser opens
				// every other one also when written self-closing, but svg and
				// math (foreign elements, which may close themselves).
				if name != "embed" && (tt == html.StartTagToken || (name != "svg" && name != "math")) {
					skip, skipDepth = name, 1
				}
			case name == "frameset" || name == "frame":
				// Left out: a frameset the parser met in the cleaned page but
				// not in the page (whose dropped text came first) would
				// replace its body.
			case unwrapped[name]:
				if name == "a" || name == "nobr" {
					// The parser closes an open one here.
					for _, h := range open[name] {
						if h {
							hiddenOpen--
						}
					}
					open[name] = open[name][:0]
				}
				// prune drops a hidden one with its text, also where the
				// parser copies it into the following blocks: its text is left
				// out up to its end tag. The slash of a self-closing one is
				// ignored.
				open[name] = append(open[name], hidden)
				if hidden {
					hiddenOpen++
				}
			default:
				if cellStarts[name] {
					// A new cell or row closes an open cell, and the parser
					// forgets the formatting elements opened in it.
					clear(open)
					hiddenOpen = 0
				}
				// The parser ignores the slash of a self-closing tag that is
				// not void, so every tag is written as a start tag.
				out.WriteString("<" + name + attrs.String() + ">")
			}
		case html.EndTagToken:
			raw, _ := z.TagName()
			name := string(raw)
			if skip == "svg" || skip == "math" {
				// As the parser does, an end tag closes the nearest open frame
				// of its name with all above it; the svg or math skipped ends
				// at its own.
				i := len(frames) - 1
				for i >= 0 && frames[i].name != name {
					i--
				}
				switch {
				case i >= 0:
					frames = frames[:i]
				case name == skip:
					frames = nil
					if skipDepth--; skipDepth == 0 {
						skip = ""
					}
				}
				continue
			}
			if skip != "" {
				if name == skip {
					if skipDepth--; skipDepth == 0 {
						skip = ""
					}
				}
				continue
			}
			if unwrapped[name] {
				if st := open[name]; len(st) > 0 {
					if st[len(st)-1] {
						hiddenOpen--
					}
					open[name] = st[:len(st)-1]
				}
				continue
			}
			if scopeMarkers[name] {
				// The parser forgets the formatting elements opened inside.
				clear(open)
				hiddenOpen = 0
			}
			if tags++; tags > PageMaxElements {
				return nil, ErrTooLarge
			}
			out.WriteString("</" + name + ">")
		}
	}
}

// writeAttr writes ` key="value"` (in single quotes when the value holds
// a double one and no single one), the value cut to maxAttrValue on a
// character boundary.
func writeAttr(b *strings.Builder, key string, v []byte) {
	if len(v) > maxAttrValue {
		i := maxAttrValue
		for i > 0 && !utf8.RuneStart(v[i]) {
			i--
		}
		v = v[:i]
	}
	s := strings.ReplaceAll(string(v), "&", "&amp;")
	switch {
	case !strings.Contains(s, `"`):
		b.WriteString(" " + key + `="` + s + `"`)
	case !strings.Contains(s, "'"):
		b.WriteString(" " + key + `='` + s + `'`)
	default:
		b.WriteString(" " + key + `="` + strings.ReplaceAll(s, `"`, "&#34;") + `"`)
	}
}
