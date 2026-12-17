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
	"net/url"
	"strings"
	"time"
	"unicode"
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
	// Key names the item in its feed and is the book's source id: the hex SHA-256 of the item's id (its guid or
	// Atom id, else its link, else its title and date).
	Key       string
	Title     string
	Link      string    // an absolute http(s) address, or ""
	Published time.Time // zero when the feed does not say
	Summary   string    // plain text
	Content   string    // the item's own text as HTML ("" when none)
	// Chars counts the Han and kana characters of Content's text.
	Chars int
}

// Full reports whether the item's own text is long enough to be read as the article.
func (it Item) Full() bool { return it.Chars >= FullTextMin }

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Date        string `xml:"http://purl.org/dc/elements/1.1/ date"`
	Description string `xml:"description"`
	Encoded     string `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
}

type rssChannel struct {
	Title string    `xml:"title"`
	Link  []string  `xml:"link"`
	Items []rssItem `xml:"item"`
}

type rssDoc struct {
	Channel rssChannel `xml:"channel"`
	// RSS 0.90 and 1.0 (RDF) keep the items beside the channel.
	Items []rssItem `xml:"item"`
}

type atomLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr"`
}

type atomText struct {
	Type  string `xml:"type,attr"`
	Text  string `xml:",chardata"`
	Inner string `xml:",innerxml"`
}

// html returns the text as HTML: escaped HTML is unescaped by the decoder already, XHTML is its markup, plain text
// is escaped with its lines as paragraphs.
func (t atomText) html() string {
	switch strings.ToLower(strings.TrimSpace(t.Type)) {
	case "html", "text/html":
		return t.Text
	case "xhtml", "application/xhtml+xml":
		return t.Inner
	}
	var b strings.Builder
	for _, line := range strings.Split(t.Text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			b.WriteString("<p>" + html.EscapeString(line) + "</p>")
		}
	}
	return b.String()
}

type atomEntry struct {
	Title     atomText   `xml:"title"`
	ID        string     `xml:"id"`
	Links     []atomLink `xml:"link"`
	Published string     `xml:"published"`
	Updated   string     `xml:"updated"`
	Summary   atomText   `xml:"summary"`
	Content   atomText   `xml:"content"`
}

type atomDoc struct {
	Title   atomText    `xml:"title"`
	Links   []atomLink  `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

// Parse reads an RSS or Atom document fetched from base (the address after redirects; relative links resolve
// against it). ErrNotFeed: no feed root, or a document that does not decode.
func Parse(data []byte, base string) (Feed, error) {
	baseURL, _ := url.Parse(base)
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	d.CharsetReader = charset.NewReaderLabel
	for {
		tok, err := d.Token()
		if err != nil {
			return Feed{}, ErrNotFeed
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch strings.ToLower(start.Name.Local) {
		case "rss", "rdf":
			var doc rssDoc
			if err := d.DecodeElement(&doc, &start); err != nil {
				return Feed{}, ErrNotFeed
			}
			return fromRSS(doc, baseURL), nil
		case "feed":
			var doc atomDoc
			if err := d.DecodeElement(&doc, &start); err != nil {
				return Feed{}, ErrNotFeed
			}
			return fromAtom(doc, baseURL), nil
		}
		return Feed{}, ErrNotFeed
	}
}

func fromRSS(doc rssDoc, base *url.URL) Feed {
	f := Feed{Title: clip(plain(doc.Channel.Title), MaxTitle)}
	for _, l := range doc.Channel.Link {
		if f.SiteURL = resolve(base, l); f.SiteURL != "" {
			break
		}
	}
	items := doc.Channel.Items
	if len(items) == 0 {
		items = doc.Items
	}
	for _, it := range items {
		if len(f.Items) == MaxItems {
			break
		}
		content := it.Encoded
		if strings.TrimSpace(content) == "" {
			content = it.Description
		}
		date := it.PubDate
		if date == "" {
			date = it.Date
		}
		f.Items = append(f.Items, item(it.GUID, it.Title, resolve(base, it.Link), date, it.Description, content))
	}
	return f
}

func fromAtom(doc atomDoc, base *url.URL) Feed {
	f := Feed{Title: clip(plain(doc.Title.html()), MaxTitle), SiteURL: alternate(doc.Links, base)}
	for _, e := range doc.Entries {
		if len(f.Items) == MaxItems {
			break
		}
		content := e.Content.html()
		summary := e.Summary.html()
		if strings.TrimSpace(content) == "" {
			content = summary
		}
		if strings.TrimSpace(summary) == "" {
			summary = content
		}
		date := e.Published
		if date == "" {
			date = e.Updated
		}
		f.Items = append(f.Items, item(e.ID, e.Title.html(), alternate(e.Links, base), date, summary, content))
	}
	return f
}

// alternate is an Atom element's rel="alternate" (or rel-less) link.
func alternate(links []atomLink, base *url.URL) string {
	for _, l := range links {
		if rel := strings.ToLower(strings.TrimSpace(l.Rel)); rel == "" || rel == "alternate" {
			if u := resolve(base, l.Href); u != "" {
				return u
			}
		}
	}
	return ""
}

func item(id, title, link, date, summary, content string) Item {
	it := Item{
		Title:     clip(plain(title), MaxTitle),
		Link:      link,
		Published: parseDate(date),
		Summary:   clip(plain(summary), MaxSummary),
	}
	if len(content) <= maxContent {
		it.Content = strings.TrimSpace(content)
		it.Chars = scriptChars(plain(it.Content))
	}
	id = strings.TrimSpace(id)
	if id == "" || len(id) > MaxURL {
		id = link
	}
	if id == "" {
		id = it.Title + "\n" + strings.TrimSpace(date)
	}
	sum := sha256.Sum256([]byte(id))
	it.Key = hex.EncodeToString(sum[:])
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

func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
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

// scriptChars counts Han and kana.
func scriptChars(s string) int {
	n := 0
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) {
			n++
		}
	}
	return n
}
