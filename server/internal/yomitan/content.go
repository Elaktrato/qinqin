package yomitan

import (
	"bytes"
	"encoding/json"
	"math"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Limits of one sanitised gloss (docs/contracts/yomitan/README.md,
// "Structured content").
const (
	MaxDepth      = 24
	MaxNodes      = 4000
	MaxTextBytes  = 64 << 10
	MaxPlainRunes = 500

	minEm    = 0.5
	maxEm    = 40
	maxSpan  = 20
	maxTitle = 200
)

// Node is one node of a rich gloss: a text (Tag "") or an element of the
// whitelist. It encodes as a JSON string or an element object.
type Node struct {
	Text    string
	Tag     string
	Content []Node
	Lang    string
	Title   string
	Style   []string
	ColSpan int
	RowSpan int
	Href    string
	Path    string
	Width   float64
	Height  float64
	Alt     string

	// glossary marks an element of the "glossary" data convention; it is
	// not stored (it only decides the plain text).
	glossary bool
}

type element struct {
	Tag     string   `json:"tag"`
	Content []Node   `json:"content,omitempty"`
	Lang    string   `json:"lang,omitempty"`
	Title   string   `json:"title,omitempty"`
	Style   []string `json:"style,omitempty"`
	ColSpan int      `json:"colSpan,omitempty"`
	RowSpan int      `json:"rowSpan,omitempty"`
	Href    string   `json:"href,omitempty"`
	Path    string   `json:"path,omitempty"`
	Width   float64  `json:"width,omitempty"`
	Height  float64  `json:"height,omitempty"`
	Alt     string   `json:"alt,omitempty"`
}

// MarshalJSON encodes a text as a string and an element as an object.
func (n Node) MarshalJSON() ([]byte, error) {
	if n.Tag == "" {
		return json.Marshal(n.Text)
	}
	return json.Marshal(element{n.Tag, n.Content, n.Lang, n.Title, n.Style, n.ColSpan, n.RowSpan, n.Href, n.Path, n.Width, n.Height, n.Alt})
}

// UnmarshalJSON decodes what MarshalJSON wrote (a stored rich gloss).
func (n *Node) UnmarshalJSON(raw []byte) error {
	if t := bytes.TrimSpace(raw); len(t) > 0 && t[0] == '"' {
		*n = Node{}
		return json.Unmarshal(raw, &n.Text)
	}
	var e element
	if err := json.Unmarshal(raw, &e); err != nil {
		return err
	}
	*n = Node{Tag: e.Tag, Content: e.Content, Lang: e.Lang, Title: e.Title, Style: e.Style, ColSpan: e.ColSpan,
		RowSpan: e.RowSpan, Href: e.Href, Path: e.Path, Width: e.Width, Height: e.Height, Alt: e.Alt}
	return nil
}

// allowed is the tag whitelist.
var allowed = map[string]bool{
	"br": true, "ruby": true, "rt": true, "rp": true, "span": true, "div": true, "ol": true, "ul": true, "li": true,
	"table": true, "thead": true, "tbody": true, "tfoot": true, "tr": true, "td": true, "th": true,
	"details": true, "summary": true, "a": true, "img": true,
}

// blocks are the elements the plain text separates with "; ".
var blocks = map[string]bool{
	"div": true, "li": true, "tr": true, "td": true, "th": true, "ol": true, "ul": true, "table": true,
	"details": true, "summary": true,
}

// dropped are the tags that give nothing, not even their content.
var dropped = map[string]bool{"script": true, "style": true}

var langCode = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$`)

// sanitizer walks one structured-content item within the limits.
type sanitizer struct {
	isImage   func(path string) bool
	nodes     int
	textBytes int
}

// Sanitize turns the structured content raw (a string, a list or an
// element) into a rich gloss: the whitelisted tree, with isImage telling
// which img paths are stored pictures. It never fails: what is not
// content is dropped.
func Sanitize(raw json.RawMessage, isImage func(path string) bool) []Node {
	if isImage == nil {
		isImage = func(string) bool { return false }
	}
	s := &sanitizer{isImage: isImage}
	return s.content(raw, 1)
}

// content sanitises raw at depth (the depth an element found here gets).
// Every step down that decodes a subtree again raises the depth (an
// element, an unknown tag, a list in a list), so at most about 2×MaxDepth
// decodes cover any byte and the walk is linear in the item; what lies
// beyond MaxDepth is decoded once more, by flatText.
func (s *sanitizer) content(raw json.RawMessage, depth int) []Node {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil
	}
	switch raw[0] {
	case '"':
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return nil
		}
		return s.text(text)
	case '[':
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return nil
		}
		var out []Node
		for _, it := range items {
			it = bytes.TrimSpace(it)
			switch {
			case len(it) == 0 || it[0] != '[':
				out = append(out, s.content(it, depth)...)
			case depth >= MaxDepth: // a list in a list counts as a level
				out = append(out, s.text(flatText(it))...)
			default:
				out = append(out, s.content(it, depth+1)...)
			}
		}
		return out
	case '{':
		return s.element(raw, depth)
	}
	return nil // numbers, booleans, null
}

// text is a text node of t, cleaned and within the text budget.
func (s *sanitizer) text(t string) []Node {
	t = cleanText(t)
	if t == "" || s.nodes >= MaxNodes || s.textBytes >= MaxTextBytes {
		return nil
	}
	if room := MaxTextBytes - s.textBytes; len(t) > room {
		t = cutBytes(t, room)
	}
	s.nodes++
	s.textBytes += len(t)
	return []Node{{Text: t}}
}

// cleanText removes control characters but line breaks and tabs, and the
// bidi embedding, override and isolate characters.
func cleanText(t string) string {
	if !utf8.ValidString(t) {
		t = strings.ToValidUTF8(t, "")
	}
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0):
			return -1
		case r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			return -1
		}
		return r
	}, t)
}

// cutBytes cuts t to at most n bytes at a rune boundary.
func cutBytes(t string, n int) string {
	if len(t) <= n {
		return t
	}
	for n > 0 && !utf8.RuneStart(t[n]) {
		n--
	}
	return t[:n]
}

// rawElement is a structured-content element as Yomitan writes it.
type rawElement struct {
	Tag         string          `json:"tag"`
	Content     json.RawMessage `json:"content"`
	Lang        any             `json:"lang"`
	Title       any             `json:"title"`
	Style       json.RawMessage `json:"style"`
	Data        map[string]any  `json:"data"`
	ColSpan     any             `json:"colSpan"`
	RowSpan     any             `json:"rowSpan"`
	Href        any             `json:"href"`
	Path        any             `json:"path"`
	Width       any             `json:"width"`
	Height      any             `json:"height"`
	SizeUnits   any             `json:"sizeUnits"`
	Alt         any             `json:"alt"`
	Description any             `json:"description"`
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func num(v any) (float64, bool) {
	f, ok := v.(float64)
	return f, ok && !math.IsNaN(f) && !math.IsInf(f, 0)
}

func (s *sanitizer) element(raw json.RawMessage, depth int) []Node {
	if depth > MaxDepth {
		// Too deep: the element becomes its text.
		return s.text(flatText(raw))
	}
	var e rawElement
	if json.Unmarshal(raw, &e) != nil {
		return nil
	}
	if dropped[e.Tag] {
		return nil
	}
	if !allowed[e.Tag] {
		return s.content(e.Content, depth+1) // an unknown tag counts as a level
	}
	if e.Tag == "img" {
		return s.image(e)
	}
	if s.nodes >= MaxNodes {
		return nil
	}
	s.nodes++
	n := Node{Tag: e.Tag, glossary: str(e.Data["content"]) == "glossary"}
	if e.Tag != "br" {
		n.Content = s.content(e.Content, depth+1)
		if len(n.Content) == 0 {
			return nil // an element left empty is dropped
		}
	}
	if l := str(e.Lang); langCode.MatchString(l) {
		n.Lang = l
	}
	n.Title = shortText(str(e.Title))
	n.Style = styles(e.Style)
	if e.Tag == "td" || e.Tag == "th" {
		n.ColSpan, n.RowSpan = span(e.ColSpan), span(e.RowSpan)
	}
	if e.Tag == "a" {
		n.Href = link(str(e.Href))
		if n.Href == "" {
			n.Tag = "span"
		}
	}
	return []Node{n}
}

// flatText is the plain text (see plain) of the structured content raw as
// the sanitiser would keep it, read in one decode and one walk: an element
// beyond MaxDepth becomes this text. It stops collecting at MaxTextBytes,
// the most a gloss keeps.
func flatText(raw json.RawMessage) string {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return ""
	}
	var b strings.Builder
	writeFlat(&b, v)
	return plain([]Node{{Text: b.String()}})
}

func writeFlat(b *strings.Builder, v any) {
	if b.Len() >= MaxTextBytes {
		return
	}
	switch v := v.(type) {
	case string:
		b.WriteString(cutBytes(cleanText(v), MaxTextBytes-b.Len()))
	case []any:
		for _, it := range v {
			writeFlat(b, it)
		}
	case map[string]any:
		tag := str(v["tag"])
		switch {
		case dropped[tag], tag == "rt", tag == "rp":
		case !allowed[tag]:
			writeFlat(b, v["content"])
		case tag == "br":
			b.WriteByte(' ')
		case tag == "img":
			alt := shortText(str(v["alt"]))
			if alt == "" {
				alt = shortText(str(v["description"]))
			}
			if alt == "" {
				alt = shortText(str(v["title"]))
			}
			b.WriteString(alt)
		case blocks[tag]:
			b.WriteString(boundary)
			writeFlat(b, v["content"])
			b.WriteString(boundary)
		default:
			writeFlat(b, v["content"])
		}
	}
}

// image keeps an img of a stored picture; any other is its text.
func (s *sanitizer) image(e rawElement) []Node {
	alt := shortText(str(e.Alt))
	if alt == "" {
		alt = shortText(str(e.Description))
	}
	title := shortText(str(e.Title))
	path := str(e.Path)
	if !CleanPath(path) || !s.isImage(path) || s.nodes >= MaxNodes {
		if alt != "" {
			return s.text(alt)
		}
		return s.text(title)
	}
	s.nodes++
	unit := str(e.SizeUnits)
	return []Node{{Tag: "img", Path: path, Width: em(e.Width, unit), Height: em(e.Height, unit), Alt: alt, Title: title}}
}

// em is a size in em: px (the default unit) / 16, clamped to 0.5-40; 0
// for none.
func em(v any, unit string) float64 {
	f, ok := num(v)
	if !ok || f <= 0 {
		return 0
	}
	if unit != "em" {
		f /= 16
	}
	return math.Min(maxEm, math.Max(minEm, f))
}

func span(v any) int {
	f, ok := num(v)
	if !ok || f != math.Trunc(f) || f < 1 || f > maxSpan {
		return 0
	}
	return int(f)
}

func shortText(t string) string {
	t = strings.TrimSpace(cleanText(t))
	if utf8.RuneCountInString(t) > maxTitle {
		t = string([]rune(t)[:maxTitle])
	}
	return t
}

// styles keeps bold, italic, underline and line-through of a style object.
func styles(raw json.RawMessage) []string {
	var st struct {
		FontWeight         any `json:"fontWeight"`
		FontStyle          any `json:"fontStyle"`
		TextDecorationLine any `json:"textDecorationLine"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &st) != nil {
		return nil
	}
	var out []string
	if str(st.FontWeight) == "bold" {
		out = append(out, "bold")
	}
	if str(st.FontStyle) == "italic" {
		out = append(out, "italic")
	}
	var lines []string
	switch v := st.TextDecorationLine.(type) {
	case string:
		lines = []string{v}
	case []any:
		for _, x := range v {
			lines = append(lines, str(x))
		}
	}
	for _, want := range []string{"underline", "line-through"} {
		for _, l := range lines {
			if l == want {
				out = append(out, want)
				break
			}
		}
	}
	return out
}

// link keeps an https link and turns a Yomitan query link into a search;
// "" for anything else.
func link(href string) string {
	href = strings.TrimSpace(href)
	if strings.HasPrefix(href, "https://") {
		if u, err := url.Parse(href); err == nil && u.Hostname() != "" && u.User == nil {
			return href
		}
		return ""
	}
	if strings.HasPrefix(href, "?") {
		q, err := url.ParseQuery(href[1:])
		if term := strings.TrimSpace(cleanText(q.Get("query"))); err == nil && term != "" {
			return "search:" + term
		}
	}
	return ""
}

// CleanPath reports whether p is a clean relative member path: no "..",
// no leading "/", no backslash, no NUL, no empty part.
func CleanPath(p string) bool {
	if p == "" || strings.ContainsAny(p, "\\\x00") || strings.HasPrefix(p, "/") {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// PlainText is the stored plain gloss of a rich gloss
// (docs/contracts/yomitan/README.md): the glossary elements' items when
// the content marks any, else the whole text; at most MaxPlainRunes.
func PlainText(nodes []Node) string {
	var marked []Node
	collectGlossary(nodes, &marked)
	var text string
	if len(marked) > 0 {
		var parts []string
		for _, m := range marked {
			items := listItems(m)
			if len(items) == 0 {
				items = []Node{m}
			}
			for _, it := range items {
				if t := plain([]Node{it}); t != "" {
					parts = append(parts, t)
				}
			}
		}
		text = strings.Join(parts, "; ")
	} else {
		text = plain(nodes)
	}
	if utf8.RuneCountInString(text) > MaxPlainRunes {
		text = string([]rune(text)[:MaxPlainRunes]) + "…"
	}
	return text
}

func collectGlossary(nodes []Node, out *[]Node) {
	for _, n := range nodes {
		if n.glossary {
			*out = append(*out, n)
			continue
		}
		collectGlossary(n.Content, out)
	}
}

// listItems are the li elements of n, through any wrappers but other lists.
func listItems(n Node) []Node {
	var out []Node
	for _, c := range n.Content {
		switch c.Tag {
		case "li":
			out = append(out, c)
		case "ol", "ul":
		default:
			out = append(out, listItems(c)...)
		}
	}
	return out
}

// boundary separates blocks while the text is built.
const boundary = "\x00"

// plain is the text of nodes without the length cap.
func plain(nodes []Node) string {
	var b strings.Builder
	writePlain(&b, nodes)
	var parts []string
	for _, p := range strings.Split(b.String(), boundary) {
		if p = strings.Join(strings.Fields(p), " "); p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, "; ")
}

func writePlain(b *strings.Builder, nodes []Node) {
	for _, n := range nodes {
		switch {
		case n.Tag == "":
			b.WriteString(n.Text)
		case n.Tag == "br":
			b.WriteByte(' ')
		case n.Tag == "rt" || n.Tag == "rp":
		case n.Tag == "img":
			if n.Alt != "" {
				b.WriteString(n.Alt)
			} else {
				b.WriteString(n.Title)
			}
		case blocks[n.Tag]:
			b.WriteString(boundary)
			writePlain(b, n.Content)
			b.WriteString(boundary)
		default:
			writePlain(b, n.Content)
		}
	}
}
