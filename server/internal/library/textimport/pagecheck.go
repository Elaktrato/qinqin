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
	c := pageCleaner{z: html.NewTokenizer(r), open: map[string][]bool{}}
	c.z.SetMaxBuf(PageMaxToken)
	c.out.WriteString("<!DOCTYPE html>")
	for {
		tt := c.z.Next()
		c.read += len(c.z.Raw())
		if c.tooLarge() {
			return nil, ErrTooLarge
		}
		switch tt {
		case html.ErrorToken:
			if err := c.z.Err(); err != io.EOF {
				if errors.Is(err, html.ErrBufferExceeded) {
					return nil, ErrTooLarge
				}
				return nil, err
			}
			if c.tooLarge() {
				return nil, ErrTooLarge
			}
			return c.out.Bytes(), nil
		case html.TextToken:
			c.text()
		case html.StartTagToken, html.SelfClosingTagToken:
			if err := c.startTag(tt); err != nil {
				return nil, err
			}
		case html.EndTagToken:
			if err := c.endTag(); err != nil {
				return nil, err
			}
		}
	}
}

// pageFrame is an integration point (HTML content) or an svg or math in one (foreign content again), open in a
// skipped svg or math.
type pageFrame struct {
	name string
	html bool
}

// pageCleaner is cleanPage's state while it reads the page's tokens.
type pageCleaner struct {
	z                *html.Tokenizer
	out              bytes.Buffer
	read, tags, kept int
	// open holds, per inline formatting name, whether each one open is
	// hidden; while hidden ones are open their text is left out.
	open       map[string][]bool
	hiddenOpen int
	frames     []pageFrame
	// skip is the element being left out with everything in it, skipDepth
	// how many of its name are open.
	skip      string
	skipDepth int
}

// pageTag is a start tag as read: its name, the attributes kept (written
// out) and what its attributes say.
type pageTag struct {
	name           string
	attrs          string
	hidden         bool
	fontBreakout   bool
	htmlAnnotation bool
}

// tooLarge reports whether the written page grew past twice the page.
func (c *pageCleaner) tooLarge() bool { return c.out.Len() > 2*c.read+4096 }

func (c *pageCleaner) text() {
	if c.skip == "" && c.hiddenOpen == 0 {
		// As in the page (its character references intact); a < is
		// escaped so it cannot join the next tag written.
		c.out.Write(bytes.ReplaceAll(c.z.Raw(), []byte("<"), []byte("&lt;")))
	}
}

// readTag reads the start tag's name and attributes.
func (c *pageCleaner) readTag() (pageTag, error) {
	raw, more := c.z.TagName()
	tag := pageTag{name: string(raw)}
	var attrs strings.Builder
	for n := 0; more; n++ {
		if n == PageMaxAttrs {
			return tag, ErrTooLarge
		}
		var k, v []byte
		k, v, more = c.z.TagAttr()
		if keptAttrs[string(k)] {
			if c.kept++; c.kept > PageMaxElements {
				return tag, ErrTooLarge
			}
			writeAttr(&attrs, string(k), v)
		}
		switch string(k) {
		case "hidden":
			tag.hidden = true
		case "aria-hidden":
			tag.hidden = tag.hidden || string(v) == "true"
		case "role":
			tag.hidden = tag.hidden || droppedRoles[string(v)]
		}
		if tag.name == "annotation-xml" && string(k) == "encoding" {
			enc := strings.ToLower(string(v))
			tag.htmlAnnotation = enc == "text/html" || enc == "application/xhtml+xml"
		}
		if tag.name == "font" && (string(k) == "color" || string(k) == "face" || string(k) == "size") {
			tag.fontBreakout = true
		}
	}
	tag.attrs = attrs.String()
	return tag, nil
}

func (c *pageCleaner) startTag(tt html.TokenType) error {
	if c.tags++; c.tags > PageMaxElements {
		return ErrTooLarge
	}
	tag, err := c.readTag()
	if err != nil {
		return err
	}
	if c.skip == "svg" || c.skip == "math" {
		if c.foreignStart(tt, tag) {
			return nil
		}
	} else if c.skip != "" {
		if tag.name == c.skip && tt == html.StartTagToken {
			c.skipDepth++
		}
		return nil
	}
	c.writeStart(tt, tag)
	return nil
}

// foreignStart follows a start tag inside a skipped svg or math, and
// reports whether it stays left out (false: the parser leaves foreign
// content at it, so it is read as HTML).
func (c *pageCleaner) foreignStart(tt html.TokenType, tag pageTag) bool {
	// In foreign content the parser reads no raw text (a <style> or <title>
	// there holds tags) and leaves at a breakout tag; in an integration
	// point it reads HTML.
	name := tag.name
	top, ns := len(c.frames)-1, c.skip
	foreign := top < 0 || !c.frames[top].html
	if top >= 0 && foreign {
		ns = c.frames[top].name
	}
	if foreign {
		c.z.NextIsNotRawText()
	}
	start := tt == html.StartTagToken
	switch {
	case foreign && (breakout[name] || tag.fontBreakout):
		for len(c.frames) > 0 && !c.frames[len(c.frames)-1].html {
			c.frames = c.frames[:len(c.frames)-1]
		}
		if len(c.frames) > 0 {
			return true
		}
		c.skip, c.skipDepth = "", 0 // the parser leaves foreign content here
		return false
	case start && foreign && integrationPoints[ns][name] && (name != "annotation-xml" || tag.htmlAnnotation):
		c.frames = append(c.frames, pageFrame{name, true})
	case start && !foreign && (name == "svg" || name == "math"):
		c.frames = append(c.frames, pageFrame{name, false})
	case start && name == c.skip && top < 0:
		c.skipDepth++
	}
	return true
}

// writeStart writes a start tag read outside any skipped element, or
// starts skipping or tracks it.
func (c *pageCleaner) writeStart(tt html.TokenType, tag pageTag) {
	name := tag.name
	switch {
	case skipped[name]:
		// embed is void: its end tag never comes. The parser opens
		// every other one also when written self-closing, but svg and
		// math (foreign elements, which may close themselves).
		if name != "embed" && (tt == html.StartTagToken || (name != "svg" && name != "math")) {
			c.skip, c.skipDepth = name, 1
		}
	case name == "frameset" || name == "frame":
		// Left out: a frameset the parser met in the cleaned page but
		// not in the page (whose dropped text came first) would
		// replace its body.
	case unwrapped[name]:
		if name == "a" || name == "nobr" {
			// The parser closes an open one here.
			for _, h := range c.open[name] {
				if h {
					c.hiddenOpen--
				}
			}
			c.open[name] = c.open[name][:0]
		}
		// prune drops a hidden one with its text, also where the
		// parser copies it into the following blocks: its text is left
		// out up to its end tag. The slash of a self-closing one is
		// ignored.
		c.open[name] = append(c.open[name], tag.hidden)
		if tag.hidden {
			c.hiddenOpen++
		}
	default:
		if cellStarts[name] {
			// A new cell or row closes an open cell, and the parser
			// forgets the formatting elements opened in it.
			c.forgetFormatting()
		}
		// The parser ignores the slash of a self-closing tag that is
		// not void, so every tag is written as a start tag.
		c.out.WriteString("<" + name + tag.attrs + ">")
	}
}

// forgetFormatting closes every open formatting element, as the parser
// does at a cell or a scope marker.
func (c *pageCleaner) forgetFormatting() {
	clear(c.open)
	c.hiddenOpen = 0
}

func (c *pageCleaner) endTag() error {
	raw, _ := c.z.TagName()
	name := string(raw)
	if c.skip == "svg" || c.skip == "math" {
		c.foreignEnd(name)
		return nil
	}
	if c.skip != "" {
		if name == c.skip {
			if c.skipDepth--; c.skipDepth == 0 {
				c.skip = ""
			}
		}
		return nil
	}
	if unwrapped[name] {
		if st := c.open[name]; len(st) > 0 {
			if st[len(st)-1] {
				c.hiddenOpen--
			}
			c.open[name] = st[:len(st)-1]
		}
		return nil
	}
	if scopeMarkers[name] {
		// The parser forgets the formatting elements opened inside.
		c.forgetFormatting()
	}
	if c.tags++; c.tags > PageMaxElements {
		return ErrTooLarge
	}
	c.out.WriteString("</" + name + ">")
	return nil
}

// foreignEnd follows an end tag inside a skipped svg or math: as the
// parser does, it closes the nearest open frame of its name with all above
// it; the svg or math skipped ends at its own.
func (c *pageCleaner) foreignEnd(name string) {
	i := len(c.frames) - 1
	for i >= 0 && c.frames[i].name != name {
		i--
	}
	switch {
	case i >= 0:
		c.frames = c.frames[:i]
	case name == c.skip:
		c.frames = nil
		if c.skipDepth--; c.skipDepth == 0 {
			c.skip = ""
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
