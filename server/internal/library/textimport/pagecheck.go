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
	"noframes": true, "xmp": true, "plaintext": true, "frameset": true,
}

// rawText are the skipped elements the tokenizer reads as one run of text
// up to their end tag, also when the start tag is written self-closing.
var rawText = map[string]bool{
	"script": true, "style": true, "noscript": true, "iframe": true, "textarea": true, "noembed": true,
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
	integration := 0 // integration points open in a skipped svg or math
	hiddenOpen := map[string]int{}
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
			if skip == "" {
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
			fontBreakout, hidden := false, false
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
				if name == "font" && (string(k) == "color" || string(k) == "face" || string(k) == "size") {
					fontBreakout = true
				}
			}
			// In foreign content outside an integration point the parser
			// reads no raw text (a <style> or <title> there holds tags) and
			// leaves at a breakout tag; inside one it reads HTML.
			foreign := (skip == "svg" || skip == "math") && integration == 0
			if foreign {
				z.NextIsNotRawText()
			}
			if skip == "svg" || skip == "math" {
				if integrationPoints[skip][name] && tt == html.StartTagToken {
					integration++
				}
			}
			if skip != "" {
				switch {
				case foreign && (breakout[name] || fontBreakout):
					skip, skipDepth, integration = "", 0, 0 // the parser leaves foreign content here
				case name == skip && tt == html.StartTagToken:
					skipDepth++
					continue
				default:
					continue
				}
			}
			switch {
			case skipped[name]:
				// embed is void: its end tag never comes.
				if (tt == html.StartTagToken && name != "embed") || rawText[name] {
					skip, skipDepth = name, 1
				}
			case unwrapped[name]:
				if name == "a" || name == "nobr" {
					hiddenOpen[name] = 0 // the parser closes an open one here
				}
				// prune drops a hidden one with its text: it is written as a
				// hidden span, which the parser ends with its block.
				if hidden && tt == html.StartTagToken {
					hiddenOpen[name]++
					out.WriteString(`<span hidden>`)
				}
			default:
				// The parser ignores the slash of a self-closing tag that is
				// not void, so every tag is written as a start tag.
				out.WriteString("<" + name + attrs.String() + ">")
			}
		case html.EndTagToken:
			raw, _ := z.TagName()
			name := string(raw)
			if skip != "" {
				if (skip == "svg" || skip == "math") && integrationPoints[skip][name] && integration > 0 {
					integration--
				}
				if name == skip {
					if skipDepth--; skipDepth == 0 {
						skip, integration = "", 0
					}
				}
				continue
			}
			if unwrapped[name] {
				if hiddenOpen[name] == 0 {
					continue
				}
				hiddenOpen[name]--
				name = "span"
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
