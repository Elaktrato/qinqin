package textimport

import (
	"bytes"
	"errors"
	"mime"
	"net/url"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/net/html/charset"
	"golang.org/x/text/encoding/htmlindex"

	"qinqin/internal/library"
	"qinqin/internal/library/epub"
)

// dropped are elements whose content is never part of an article.
var dropped = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Template: true, atom.Svg: true, atom.Math: true,
	atom.Iframe: true, atom.Object: true, atom.Embed: true, atom.Form: true, atom.Nav: true, atom.Header: true,
	atom.Footer: true, atom.Aside: true, atom.Figure: true, atom.Button: true, atom.Select: true,
	atom.Textarea: true, atom.Dialog: true, atom.Head: true,
}

var droppedRoles = map[string]bool{"navigation": true, "banner": true, "contentinfo": true, "complementary": true}

func attr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

// article reads a web page into its title and its article's chapters:
// the page is decoded by its declared or sniffed charset, checked
// against the page caps (CheckPage, ErrTooLarge), chrome and
// hidden elements are removed, the article root is chosen and its text
// read by the epub extractor.
func article(data []byte, ctype string) (string, []library.Chapter, error) {
	r, err := charset.NewReader(bytes.NewReader(data), ctype)
	if err != nil {
		return "", nil, ErrEncoding
	}
	if err := CheckPage(r); err != nil {
		if errors.Is(err, ErrTooLarge) {
			return "", nil, ErrTooLarge
		}
		return "", nil, ErrUnsupported
	}
	// The same decoding again (the charset is chosen from the same bytes).
	r, err = charset.NewReader(bytes.NewReader(data), ctype)
	if err != nil {
		return "", nil, ErrEncoding
	}
	doc, err := html.Parse(r)
	if err != nil {
		return "", nil, ErrUnsupported
	}
	title := pageTitle(doc)
	prune(doc)
	root := chooseRoot(doc)
	if root == nil {
		return "", nil, ErrEmpty
	}
	var buf bytes.Buffer
	if err := html.Render(&buf, root); err != nil {
		return "", nil, ErrUnsupported
	}
	heading, paras, err := epub.ExtractHTML(buf.Bytes())
	if err != nil {
		if errors.Is(err, epub.ErrInvalid) {
			return "", nil, ErrTooLarge
		}
		return "", nil, err
	}
	if title == "" {
		title = heading
	}
	chs, err := finish([]library.Chapter{{Title: heading, Paragraphs: paras}})
	if err != nil {
		return "", nil, err
	}
	return title, chs, nil
}

// pageTitle: og:title, else <title>.
func pageTitle(doc *html.Node) string {
	var og, plain string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.Meta:
				if p, _ := attr(n, "property"); p == "og:title" && og == "" {
					og, _ = attr(n, "content")
				}
			case atom.Title:
				if plain == "" {
					plain = textOf(n)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if t := strings.TrimSpace(og); t != "" {
		return t
	}
	return strings.TrimSpace(plain)
}

func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}

// prune removes chrome and hidden elements.
func prune(n *html.Node) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if c.Type == html.CommentNode || (c.Type == html.ElementNode && unwanted(c)) {
			n.RemoveChild(c)
		} else {
			prune(c)
		}
		c = next
	}
}

func unwanted(n *html.Node) bool {
	if dropped[n.DataAtom] {
		return true
	}
	if _, ok := attr(n, "hidden"); ok {
		return true
	}
	if v, _ := attr(n, "aria-hidden"); v == "true" {
		return true
	}
	role, _ := attr(n, "role")
	return droppedRoles[role]
}

// chooseRoot: the <article> with the most text, else <main> or
// role="main", else <body>.
func chooseRoot(doc *html.Node) *html.Node {
	var best, main, body *html.Node
	bestLen := 0
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch {
			case n.DataAtom == atom.Article:
				if l := utf8.RuneCountInString(textOf(n)); l > bestLen {
					best, bestLen = n, l
				}
			case n.DataAtom == atom.Main && main == nil:
				main = n
			case n.DataAtom == atom.Body && body == nil:
				body = n
			}
			if role, _ := attr(n, "role"); role == "main" && main == nil {
				main = n
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	switch {
	case best != nil:
		return best
	case main != nil:
		return main
	}
	return body
}

// decodeDeclared decodes a text by its declared charset (a fetched
// page's Content-Type) or, without one, by detection.
func decodeDeclared(data []byte, ctype, lang string) (string, string, error) {
	if _, params, err := mime.ParseMediaType(ctype); err == nil && params["charset"] != "" {
		if enc, err := htmlindex.Get(params["charset"]); err == nil {
			out, err := enc.NewDecoder().Bytes(data)
			if err == nil && !bytes.ContainsRune(out, utf8.RuneError) {
				name, _ := htmlindex.Name(enc)
				return noNUL(string(out), canonicalName(name))
			}
		}
	}
	return decode(data, lang)
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func pathOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Path
}

// canonicalName spells a WHATWG encoding name as the detector does.
func canonicalName(name string) string {
	switch name {
	case "utf-8":
		return "UTF-8"
	case "shift_jis":
		return "Shift_JIS"
	case "euc-jp":
		return "EUC-JP"
	case "gbk", "gb18030":
		return "GB18030"
	case "big5":
		return "Big5"
	case "utf-16le":
		return "UTF-16LE"
	case "utf-16be":
		return "UTF-16BE"
	}
	return strings.ToUpper(name)
}
