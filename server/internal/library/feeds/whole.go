package feeds

import (
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"qinqin/internal/library/textimport"
)

// Whether an item's own text is the whole article: what is counted, what marks a cut-off text, and the related
// links a feed appends that are no part of the article.

// hanKana reports whether r is Han or kana.
func hanKana(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r)
}

// scriptChars counts Han and kana.
func scriptChars(s string) int {
	n := 0
	for _, r := range s {
		if hanKana(r) {
			n++
		}
	}
	return n
}

// letterWords counts the runs of letters other than Han and kana; a combining mark (a stress mark) stays inside its
// word, and an apostrophe or hyphen between letters joins its two halves into one word.
func letterWords(s string) int {
	n := 0
	in := false
	var prev rune
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) && !hanKana(r):
			if !in && !joins(prev) {
				n++
			}
			in = true
		case in && unicode.Is(unicode.M, r):
		case in && joins(r):
			in = false
		default:
			in = false
			r = 0
		}
		prev = r
	}
	return n
}

// joins reports whether r joins two halves of a word (d'água, Rhein-Main, Kaiser’s).
func joins(r rune) bool { return r == '\'' || r == '’' || r == '-' || r == '‐' }

// readMore are the link texts of a cut-off text, lower case, in the reader's languages and English.
var readMore = []string{
	"read more", "continue reading", "read the full", "keep reading",
	"weiterlesen", "mehr lesen", "zum artikel", "ganzen artikel",
	"читать далее", "читать полностью", "читать дальше",
	"ler mais", "leia mais", "continuar a ler", "continue a ler",
	"阅读全文", "閱讀全文", "查看全文", "全文を読む", "続きを読む", "もっと読む",
}

// excerptTail caps the last sentence of an item's text that is searched for a readMore text, in code points.
const excerptTail = 40

// sentenceEnd reports whether r ends a sentence.
func sentenceEnd(r rune) bool { return strings.ContainsRune(".!?。！？…", r) }

// excerpt reports whether text ends as a cut-off text does: in an ellipsis ("…", "...", "[…]", "(...)"), or in a
// short last sentence (at most excerptTail code points) that holds a readMore text.
func excerpt(text string) bool {
	t := strings.TrimRight(text, " )]»›>→")
	if strings.HasSuffix(t, "…") || strings.HasSuffix(t, "...") {
		return true
	}
	t = strings.TrimRightFunc(t, sentenceEnd)
	last := t
	if i := strings.LastIndexFunc(t, sentenceEnd); i >= 0 {
		_, size := utf8.DecodeRuneInString(t[i:])
		last = t[i+size:]
	}
	if utf8.RuneCountInString(last) > excerptTail {
		return false
	}
	last = strings.ToLower(last)
	for _, m := range readMore {
		if strings.Contains(last, m) {
			return true
		}
	}
	return false
}

// dropRelatedLinks drops the lists of links to other articles a feed puts in an item's HTML (Meduza's «Читайте
// также»): a top-level ul or ol whose every item is one link, when a heading comes just before it (dropped with it)
// or nothing but blank text after it. HTML without such a list comes back as it was.
func dropRelatedLinks(s string) string {
	if !strings.Contains(s, "</a>") || !fragmentCheap(s) {
		return s
	}
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(s), body)
	if err != nil {
		return s
	}
	// prev and next are the nearest non-blank nodes before and after i, or -1 and len(nodes).
	prev := func(i int) int {
		i--
		for i >= 0 && blank(nodes[i]) {
			i--
		}
		return i
	}
	next := func(i int) int {
		i++
		for i < len(nodes) && blank(nodes[i]) {
			i++
		}
		return i
	}
	drop := make([]bool, len(nodes))
	dropped := false
	for i, n := range nodes {
		if !linkList(n) {
			continue
		}
		if p := prev(i); p >= 0 && heading(nodes[p]) {
			drop[i], drop[p], dropped = true, true, true
		} else if next(i) == len(nodes) {
			drop[i], dropped = true, true
		}
	}
	if !dropped {
		return s
	}
	var b strings.Builder
	for i, n := range nodes {
		if drop[i] {
			continue
		}
		if err := html.Render(&b, n); err != nil {
			return s
		}
	}
	return strings.TrimSpace(b.String())
}

func blank(n *html.Node) bool {
	return n.Type == html.CommentNode || n.Type == html.TextNode && strings.TrimSpace(n.Data) == ""
}

func heading(n *html.Node) bool {
	switch n.DataAtom {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		return true
	}
	return false
}

// linkList: a ul or ol with at least one li, each holding one link and nothing else but blank text.
func linkList(n *html.Node) bool {
	if n.Type != html.ElementNode || n.DataAtom != atom.Ul && n.DataAtom != atom.Ol {
		return false
	}
	items := 0
	for li := n.FirstChild; li != nil; li = li.NextSibling {
		if blank(li) {
			continue
		}
		if li.DataAtom != atom.Li {
			return false
		}
		links := 0
		for c := li.FirstChild; c != nil; c = c.NextSibling {
			switch {
			case blank(c):
			case c.DataAtom == atom.A:
				links++
			default:
				return false
			}
		}
		if links != 1 {
			return false
		}
		items++
	}
	return items > 0
}

// Caps of an item's HTML that dropRelatedLinks parses into nodes: the parser copies the inline formatting elements
// still open (with their attributes) into every block that follows, so many of them over many blocks would cost far
// more than the text. An item over them is kept as it came.
const (
	// fragmentMaxTags caps the tags, counted as the item's "<" bytes: that count does not depend on how a tokenizer
	// reads raw text or foreign content.
	fragmentMaxTags = 2000
	// fragmentMaxCopies caps the formatting elements and their attributes times the tags: a bound on the nodes and
	// attributes the parser can copy, whatever closes them.
	fragmentMaxCopies = 400_000
)

// fragmentFormatting are the elements the parser copies (its active formatting elements).
var fragmentFormatting = map[string]bool{
	"a": true, "b": true, "big": true, "code": true, "em": true, "font": true, "i": true, "nobr": true,
	"s": true, "small": true, "strike": true, "strong": true, "tt": true, "u": true,
}

// fragmentRawText are the elements whose content the tokenizer reads as text up to their end tag. The parser reads
// some of them otherwise (as tags in svg or math), so in an item that names one a tokenizer cannot see every tag the
// parser will build.
var fragmentRawText = map[string]bool{
	"iframe": true, "noembed": true, "noframes": true, "noscript": true, "plaintext": true, "script": true,
	"style": true, "textarea": true, "title": true, "xmp": true,
}

// fragmentCheap reports whether s has at most fragmentMaxTags tags, formatting elements (each start or self-closing
// tag with its attributes, never lowered by an end tag) whose weight times the tags stays within fragmentMaxCopies, no
// element of more than textimport.PageMaxAttrs attributes and no token over textimport.PageMaxToken. In an item that
// names a raw-text element, every formatting tag name in it weighs as if it had textimport.PageMaxAttrs attributes.
func fragmentCheap(s string) bool {
	tags := strings.Count(s, "<")
	if tags > fragmentMaxTags {
		return false
	}
	formatting, rawText := 0, false
	for rest := s; ; {
		i := strings.IndexByte(rest, '<')
		if i < 0 {
			break
		}
		rest = rest[i+1:]
		n := 0
		for n < len(rest) && isNameByte(rest[n]) {
			n++
		}
		name := strings.ToLower(rest[:n])
		formatting += b2i(fragmentFormatting[name])
		rawText = rawText || fragmentRawText[name]
	}
	if rawText {
		return formatting*(1+textimport.PageMaxAttrs)*tags <= fragmentMaxCopies
	}
	z := html.NewTokenizer(strings.NewReader(s))
	z.SetMaxBuf(textimport.PageMaxToken)
	weight := 0
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			return z.Err() == io.EOF
		case html.StartTagToken, html.SelfClosingTagToken:
			name, more := z.TagName()
			n := 0
			for ; more; n++ {
				if n == textimport.PageMaxAttrs {
					return false
				}
				_, _, more = z.TagAttr()
			}
			if fragmentFormatting[string(name)] {
				if weight += 1 + n; weight*tags > fragmentMaxCopies {
					return false
				}
			}
		}
	}
}

// isNameByte reports whether c continues a tag name as fragmentCheap reads one.
func isNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
