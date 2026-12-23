// Package feeds reads RSS and Atom feeds for the reader (docs/contracts/library/feeds.json): a feed is fetched
// through the text import's guarded fetcher when the learner opens it, parsed into its items, and kept a short time
// in memory. Nothing of a feed is stored; an item becomes a library book only when the learner reads it.
package feeds

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"io"
	"mime"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"

	"qinqin/internal/library"
)

// Limits of a parsed feed (feeds.json "limits").
const (
	// MaxItems is how many items of a feed are kept, in feed order.
	MaxItems = 100
	// MaxTitle caps a feed's and an item's title, in code points.
	MaxTitle = 300
	// MaxSummary caps an item's summary, in code points.
	MaxSummary = 200
	// MaxURL caps a link and an item's id, in bytes.
	MaxURL = 2048
	// FullTextMin is how many Han and kana characters an item's own text needs to be read as the article itself
	// instead of fetching the item's page.
	FullTextMin = 400
	// FullTextWordsMin is the same for a language written with words (German, Russian, Portuguese): how many words
	// of letters other than Han and kana an item's own text needs. Only content:encoded or Atom content counts: a
	// description or summary is where a feed puts its teaser (one or two sentences, 20 to 50 words, or a longer cut).
	// A short news item carried whole is about 100.
	FullTextWordsMin = 80
	// maxContent caps an item's own text, in bytes; a longer one is left out (the item's page is read instead).
	maxContent = 2 << 20
)

// ErrNotFeed: the document is neither RSS (0.9x, 1.0, 2.0) nor Atom.
var ErrNotFeed = errors.New("feeds: not an RSS or Atom feed")

// Feed is a parsed feed.
type Feed struct {
	Title   string
	SiteURL string
	Items   []Item
}

// Item is one entry of a feed.
type Item struct {
	// Key names the item and is the book's source id: the hex SHA-256 of the feed's address, a newline and the
	// item's id (its guid or Atom id, else its link, else its title and date).
	Key       string
	Title     string
	Link      string    // an absolute http(s) address, or ""
	Published time.Time // zero when the feed does not say
	Summary   string    // plain text
	Content   string    // the item's own text as HTML ("" when none)
	// Chars counts the Han and kana characters of Content's text.
	Chars int
	// Words counts the words of Content's text written in other letters (Latin, Cyrillic, ...); 0 when the item
	// has no text of its own besides its description or summary.
	Words int
	// Excerpt: Content ends as a cut-off text does (an ellipsis, a "Read more" link).
	Excerpt bool
}

// Full reports whether the item's own text is the article: not an excerpt, and FullTextMin Han and kana or
// FullTextWordsMin words of other letters.
func (it Item) Full() bool {
	return !it.Excerpt && (it.Chars >= FullTextMin || it.Words >= FullTextWordsMin)
}

// The namespaces a feed's fields are read in: RSS 2.0 and 0.91 have none, RSS 1.0 and 0.90 their own; an element of
// another namespace with the same local name (media:title, atom:link, itunes:summary) is not the field.
const (
	nsRSS1    = "http://purl.org/rss/1.0/"
	nsRSS090  = "http://my.netscape.com/rdf/simple/0.9/"
	nsAtom    = "http://www.w3.org/2005/Atom"
	nsContent = "http://purl.org/rss/1.0/modules/content/"
	nsDC      = "http://purl.org/dc/elements/1.1/"
)

var (
	rssSpaces  = []string{"", nsRSS1, nsRSS090}
	atomSpaces = []string{nsAtom, ""}
)

// rawEl is one element as written: its name with its namespace, attributes, direct text and inner markup.
type rawEl struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
	Text    string     `xml:",chardata"`
	Inner   string     `xml:",innerxml"`
}

func (e rawEl) attr(name string) string {
	for _, a := range e.Attrs {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// rawNode is an item or entry: its child elements in order.
type rawNode struct {
	Children []rawEl `xml:",any"`
}

// first is the first child named local in one of spaces.
func (n rawNode) first(local string, spaces []string) rawEl {
	for _, c := range n.Children {
		if c.XMLName.Local == local && slices.Contains(spaces, c.XMLName.Space) {
			return c
		}
	}
	return rawEl{}
}

// atomHTML returns an Atom text construct as HTML: escaped HTML is unescaped by the decoder already, XHTML is its
// markup, plain text is escaped with its lines as paragraphs.
func atomHTML(e rawEl) string {
	switch strings.ToLower(strings.TrimSpace(e.attr("type"))) {
	case "html", "text/html":
		return e.Text
	case "xhtml", "application/xhtml+xml":
		return e.Inner
	}
	var b strings.Builder
	for _, line := range strings.Split(e.Text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			b.WriteString("<p>" + html.EscapeString(line) + "</p>")
		}
	}
	return b.String()
}

var voidElements = []string{"br", "hr", "img", "wbr", "source", "input", "col", "area", "embed", "track"}

var prologEncoding = regexp.MustCompile(`^\s*<\?xml[^>]*\bencoding\s*=`)

// markup is an RSS element's HTML: its text (escaped or CDATA HTML, decoded), or its inner markup when the feed
// wrote the HTML unescaped (<p>, <br>), which a lenient decoder reads as child elements.
func markup(e rawEl) string {
	inner := strings.TrimSpace(e.Inner)
	if strings.Contains(inner, "<") && !strings.HasPrefix(inner, "<![CDATA[") {
		return inner
	}
	return e.Text
}

// Parse reads an RSS or Atom document fetched from base (the address after redirects; relative links resolve
// against it) with the media type ctype. The XML declaration's encoding wins; without one, the charset of ctype is
// used (a GBK or Shift_JIS feed that says so only in its header), else UTF-8. Items are decoded one at a time, those
// past MaxItems are skipped unread and an item whose key came before is dropped. ErrNotFeed: no RSS or Atom root,
// a document that does not decode, or one over the shape caps (checkShape).
func Parse(data []byte, base, ctype string) (Feed, error) {
	baseURL, _ := url.Parse(base)
	if err := checkShape(data, ctype); err != nil {
		return Feed{}, err
	}
	d, err := newDecoder(data, ctype)
	if err != nil {
		return Feed{}, ErrNotFeed
	}
	var (
		f      Feed
		format string
		stack  []string
	)
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Feed{}, ErrNotFeed
		}
		switch t := tok.(type) {
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			continue
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			if len(stack) == 0 {
				switch local {
				case "rss", "rdf":
					format = "rss"
				case "feed":
					if !slices.Contains(atomSpaces, t.Name.Space) {
						return Feed{}, ErrNotFeed
					}
					format = "atom"
				default:
					return Feed{}, ErrNotFeed
				}
				stack = append(stack, local)
				continue
			}
			parent := stack[len(stack)-1]
			handled, err := f.element(d, &t, format, parent, base, baseURL)
			if err != nil {
				return Feed{}, ErrNotFeed
			}
			if !handled {
				stack = append(stack, local)
			}
		}
	}
	if format == "" {
		return Feed{}, ErrNotFeed
	}
	return f, nil
}

// newDecoder is the lenient decoder a feed is read with. The XML declaration's encoding wins; without one, the charset
// of ctype is used, else UTF-8.
func newDecoder(data []byte, ctype string) (*xml.Decoder, error) {
	var src io.Reader = bytes.NewReader(data)
	if _, params, err := mime.ParseMediaType(ctype); err == nil && params["charset"] != "" &&
		!prologEncoding.Match(data[:min(len(data), 256)]) {
		r, err := asciiCharsetReader(params["charset"], src)
		if err != nil {
			return nil, err
		}
		src = r
	}
	d := xml.NewDecoder(src)
	d.Strict = false
	// HTML written unescaped in a description: its void elements close themselves (not link, a feed field).
	d.AutoClose = voidElements
	d.Entity = xml.HTMLEntity
	d.CharsetReader = asciiCharsetReader
	return d, nil
}

// errMarkupEncoding refuses an encoding that does not write markup as ASCII bytes.
var errMarkupEncoding = errors.New("feeds: the feed's encoding is not read")

// asciiCharsetReader is charset.NewReaderLabel for the encodings asciiMarkup accepts. The decoder calls it for an
// XML declaration wherever it stands (after a comment or a byte order mark too), so the shape check, which reads the
// markup as bytes, holds for what the decoder reads.
func asciiCharsetReader(label string, input io.Reader) (io.Reader, error) {
	if _, name := charset.Lookup(label); !asciiEncoding(name) {
		return nil, errMarkupEncoding
	}
	return charset.NewReaderLabel(label, input)
}

// element reads the start element t if it is part of the feed (an item, an entry, the feed's title or link) and
// reports whether it consumed it.
func (f *Feed) element(d *xml.Decoder, t *xml.StartElement, format, parent, feedURL string, base *url.URL) (bool, error) {
	local := t.Name.Local
	switch {
	case format == "rss" && local == "item" && (parent == "channel" || parent == "rdf"),
		format == "atom" && local == "entry" && parent == "feed" && slices.Contains(atomSpaces, t.Name.Space):
		if len(f.Items) >= MaxItems {
			return true, d.Skip()
		}
		var n rawNode
		if err := d.DecodeElement(&n, t); err != nil {
			return true, err
		}
		it := atomEntry
		if format == "rss" {
			it = rssItem
		}
		next := it(n, base)
		next.Key = itemKey(feedURL, next.Key)
		if !slices.ContainsFunc(f.Items, func(x Item) bool { return x.Key == next.Key }) {
			f.Items = append(f.Items, next)
		}
		return true, nil
	case format == "rss" && parent == "channel" && (local == "title" || local == "link") && slices.Contains(rssSpaces, t.Name.Space),
		format == "atom" && parent == "feed" && (local == "title" || local == "link") && slices.Contains(atomSpaces, t.Name.Space):
		var e rawEl
		if err := d.DecodeElement(&e, t); err != nil {
			return true, err
		}
		switch {
		case local == "title" && f.Title == "" && format == "rss":
			f.Title = clip(plain(e.Text), MaxTitle)
		case local == "title" && f.Title == "":
			f.Title = clip(plain(atomHTML(e)), MaxTitle)
		case local == "link" && f.SiteURL == "" && format == "rss":
			f.SiteURL = resolve(base, e.Text)
		case local == "link" && f.SiteURL == "":
			f.SiteURL = alternate([]rawEl{e}, base)
		}
		return true, nil
	}
	return false, nil
}

func rssItem(n rawNode, base *url.URL) Item {
	description := markup(n.first("description", rssSpaces))
	content := markup(n.first("encoded", []string{nsContent}))
	own := strings.TrimSpace(content) != ""
	if !own {
		content = description
	}
	date := n.first("pubDate", rssSpaces).Text
	if strings.TrimSpace(date) == "" {
		date = n.first("date", []string{nsDC}).Text
	}
	return item(n.first("guid", rssSpaces).Text, n.first("title", rssSpaces).Text,
		resolve(base, n.first("link", rssSpaces).Text), date, description, content, own)
}

func atomEntry(n rawNode, base *url.URL) Item {
	var links []rawEl
	for _, c := range n.Children {
		if c.XMLName.Local == "link" && slices.Contains(atomSpaces, c.XMLName.Space) {
			links = append(links, c)
		}
	}
	content := atomHTML(n.first("content", atomSpaces))
	summary := atomHTML(n.first("summary", atomSpaces))
	own := strings.TrimSpace(content) != ""
	if !own {
		content = summary
	}
	if strings.TrimSpace(summary) == "" {
		summary = content
	}
	date := n.first("published", atomSpaces).Text
	if strings.TrimSpace(date) == "" {
		date = n.first("updated", atomSpaces).Text
	}
	return item(n.first("id", atomSpaces).Text, atomHTML(n.first("title", atomSpaces)), alternate(links, base), date, summary, content, own)
}

// alternate is the first rel="alternate" (or rel-less) link of Atom link elements.
func alternate(links []rawEl, base *url.URL) string {
	for _, l := range links {
		if rel := strings.ToLower(strings.TrimSpace(l.attr("rel"))); rel == "" || rel == "alternate" {
			if u := resolve(base, l.attr("href")); u != "" {
				return u
			}
		}
	}
	return ""
}

// itemKey is an item's key: the hex SHA-256 of the address its feed was read from, a newline and its id, so the
// same guid in two feeds names two items.
func itemKey(feedURL, id string) string {
	sum := sha256.Sum256([]byte(feedURL + "\n" + id))
	return hex.EncodeToString(sum[:])
}

// item builds an Item; own reports whether content is the item's own text (content:encoded, Atom content) rather
// than its description or summary standing in for it.
func item(id, title, link, date, summary, content string, own bool) Item {
	it := Item{
		Title:     clip(plain(title), MaxTitle),
		Link:      link,
		Published: parseDate(date),
		Summary:   clip(plain(summary), MaxSummary),
	}
	if len(content) <= maxContent {
		it.Content = dropRelatedLinks(strings.TrimSpace(content))
		text := plain(it.Content)
		it.Chars = scriptChars(text)
		if own {
			it.Words = letterWords(text)
		}
		it.Excerpt = excerpt(text)
	}
	id = strings.TrimSpace(id)
	if id == "" || len(id) > MaxURL {
		id = link
	}
	if id == "" {
		id = it.Title + "\n" + strings.TrimSpace(date)
	}
	// The id as written; element makes the key of it with the feed's address.
	it.Key = id
	return it
}

// resolve makes raw absolute against base; anything but an http(s) address without credentials is "".
func resolve(base *url.URL, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > MaxURL {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return ""
	}
	if s := u.String(); len(s) <= MaxURL {
		return s
	}
	return ""
}

var dateLayouts = []string{
	time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339, time.RFC3339Nano,
	"Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "2 Jan 2006 15:04:05 -0700",
	"Mon, 2 Jan 2006 15:04 -0700", "2006-01-02T15:04:05", "2006-01-02T15:04-07:00", "2006-01-02",
}

// zoneOffsets are the zone abbreviations feeds write, as offsets; CST is China's (the feeds this reader reads).
var zoneOffsets = map[string]string{
	"JST": "+0900", "KST": "+0900", "CST": "+0800", "HKT": "+0800", "SGT": "+0800", "PHT": "+0800",
	"EST": "-0500", "EDT": "-0400", "CDT": "-0500", "MST": "-0700", "MDT": "-0600", "PST": "-0800", "PDT": "-0700",
	"BST": "+0100", "CET": "+0100", "CEST": "+0200", "MSK": "+0300", "IST": "+0530",
}

var trailingZone = regexp.MustCompile(`\s([A-Z]{2,5})$`)

// parseDate reads a feed's date. A known zone abbreviation becomes its offset; a date in another abbreviation is
// unknown (Go would read it as UTC, or as the server's own zone), and so is one that fits no layout.
func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	if m := trailingZone.FindStringSubmatch(s); m != nil {
		if off, ok := zoneOffsets[m[1]]; ok {
			s = s[:len(s)-len(m[1])] + off
		}
	}
	for _, layout := range dateLayouts {
		t, err := time.Parse(layout, s)
		if err != nil {
			continue
		}
		if name, offset := t.Zone(); offset == 0 && name != "" && name != "UTC" && name != "GMT" && name != "UT" && name != "Z" {
			return time.Time{}
		}
		return t.UTC()
	}
	return time.Time{}
}

// plain is the text of an HTML fragment (tags dropped, entities decoded, white space collapsed); text that is no
// HTML comes back with its white space collapsed.
func plain(s string) string {
	if !strings.ContainsAny(s, "<&") {
		return strings.Join(strings.Fields(library.StripBidi(s)), " ")
	}
	z := html.NewTokenizer(strings.NewReader(s))
	var b strings.Builder
	skip := 0
	for {
		switch z.Next() {
		case html.ErrorToken:
			// The end of the input, or markup the tokenizer gives up on: what was read so far.
			return strings.Join(strings.Fields(library.StripBidi(b.String())), " ")
		case html.TextToken:
			if skip == 0 {
				b.Write(z.Text())
			}
		case html.StartTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "script", "style":
				skip++
			case "p", "br", "div", "li":
				b.WriteByte(' ')
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			if n := string(name); (n == "script" || n == "style") && skip > 0 {
				skip--
			}
		}
	}
}

func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n-1])) + "…"
}
