package feeds

import (
	"bytes"
	"encoding/xml"
	"io"
	"mime"
	"regexp"
	"strings"

	"golang.org/x/net/html/charset"
)

// The shape a feed may have. Decoding keeps an attribute (twice) for every attribute of an element, an element with
// its inner markup for every child of an item and the decoder's state for every open element, so a feed of a few MiB
// of tiny attributes, children or open tags would cost far more memory than its size. Real feeds stay far below.
const (
	// maxAttrs caps the attributes of one element.
	maxAttrs = 64
	// maxItemChildren caps the child elements of one item or entry.
	maxItemChildren = 256
	// maxDepth caps how deep elements nest (HTML written unescaped in an item counts).
	maxDepth = 128
)

// checkShape refuses (ErrNotFeed) a document over the shape caps, before anything of it is kept: first a scan of the
// markup counts each tag's attributes without decoding them, then a decoder with Parse's settings reads the tokens
// and counts depth and children, stopping at the first one over its cap. data is the feed in UTF-8 (toUTF8) and enc
// the encoding it was read in.
func checkShape(data []byte, enc string) error {
	if !attrsWithin(data, maxAttrs) {
		return ErrNotFeed
	}
	d := newDecoder(data, enc)
	// children[i] counts the child elements of the open element at depth i when it is an item or entry, else -1.
	var children []int
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return ErrNotFeed
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if len(t.Attr) > maxAttrs {
				return ErrNotFeed
			}
			if n := len(children); n > 0 && children[n-1] >= 0 {
				if children[n-1]++; children[n-1] > maxItemChildren {
					return ErrNotFeed
				}
			}
			if len(children) >= maxDepth {
				return ErrNotFeed
			}
			count := -1
			if local := strings.ToLower(t.Name.Local); local == "item" || local == "entry" {
				count = 0
			}
			children = append(children, count)
		case xml.EndElement:
			if len(children) > 0 {
				children = children[:len(children)-1]
			}
		}
	}
}

// declaredEncoding matches the encoding an XML declaration names.
var declaredEncoding = regexp.MustCompile(`^\s*<\?xml[^>]*\bencoding\s*=\s*["']([^"']*)["']`)

// toUTF8 returns data in UTF-8 and the WHATWG name of the encoding it was written in: UTF-8 after a UTF-8 byte order
// mark, else the one its XML declaration names, else the charset of ctype, else UTF-8. The shape scan and the decoder
// then read the same characters (in Shift_JIS or Big5 a second byte can be a ] or another byte of markup, which a scan of the raw bytes would misread).
// ErrNotFeed: an unknown encoding, or one that does not write markup as ASCII (UTF-16, ISO-2022-JP).
func toUTF8(data []byte, ctype string) ([]byte, string, error) {
	if rest, ok := bytes.CutPrefix(data, []byte("\xef\xbb\xbf")); ok {
		return rest, "utf-8", nil // a UTF-8 byte order mark wins over the header
	}
	head := data[:min(len(data), 256)]
	label := ""
	if m := declaredEncoding.FindSubmatch(head); m != nil {
		label = string(m[1])
	} else if _, params, err := mime.ParseMediaType(ctype); err == nil && !prologEncoding.Match(head) {
		label = params["charset"]
	}
	if label == "" {
		return data, "utf-8", nil
	}
	e, name := charset.Lookup(label)
	if e == nil || !asciiEncoding(name) {
		return nil, "", ErrNotFeed
	}
	if name == "utf-8" {
		return data, name, nil
	}
	// A byte becomes at most three in UTF-8.
	out, err := io.ReadAll(io.LimitReader(e.NewDecoder().Reader(bytes.NewReader(data)), 3*int64(len(data))+4))
	if err != nil {
		return nil, "", ErrNotFeed
	}
	return out, name, nil
}

// asciiEncoding reports whether the WHATWG encoding name writes <, >, quotes and spaces as their ASCII bytes.
func asciiEncoding(name string) bool {
	switch name {
	case "utf-16be", "utf-16le", "iso-2022-jp", "replacement":
		return false
	}
	return true
}

// attrsWithin scans raw XML markup and reports whether no tag has more than max attributes. It skips comments,
// CDATA sections, processing instructions, declarations and end tags, and counts a tag's attributes as the lenient
// decoder reads them: a name, optionally = and a quoted or bare value. It allocates nothing.
func attrsWithin(data []byte, max int) bool {
	skipPast := func(i int, end string) int {
		j := bytes.Index(data[i:], []byte(end))
		if j < 0 {
			return len(data)
		}
		return i + j + len(end)
	}
	isSpace := func(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }
	for i := 0; i < len(data); {
		lt := bytes.IndexByte(data[i:], '<')
		if lt < 0 {
			return true
		}
		i += lt
		rest := data[i:]
		switch {
		case bytes.HasPrefix(rest, []byte("<!--")):
			i = skipPast(i+4, "-->")
			continue
		case bytes.HasPrefix(rest, []byte("<![CDATA[")):
			i = skipPast(i+9, "]]>")
			continue
		case bytes.HasPrefix(rest, []byte("<?")):
			i = skipPast(i+2, "?>")
			continue
		case bytes.HasPrefix(rest, []byte("<!")):
			i = skipDirective(data, i+3)
			continue
		case bytes.HasPrefix(rest, []byte("</")):
			i = skipPast(i+2, ">")
			continue
		}
		// A start tag: its name, then its attributes up to > or />.
		i++
		for i < len(data) && !isSpace(data[i]) && data[i] != '>' && data[i] != '/' {
			i++
		}
		attrs := 0
		for i < len(data) {
			for i < len(data) && isSpace(data[i]) {
				i++
			}
			if i >= len(data) || data[i] == '>' {
				i++
				break
			}
			if data[i] == '/' {
				i++
				continue
			}
			start := i
			for i < len(data) && !isSpace(data[i]) && data[i] != '=' && data[i] != '>' && data[i] != '/' {
				i++
			}
			if i == start {
				i++ // a stray = or quote
				continue
			}
			if attrs++; attrs > max {
				return false
			}
			for i < len(data) && isSpace(data[i]) {
				i++
			}
			if i >= len(data) || data[i] != '=' {
				continue
			}
			i++
			for i < len(data) && isSpace(data[i]) {
				i++
			}
			if i < len(data) && (data[i] == '"' || data[i] == '\'') {
				q := data[i]
				j := bytes.IndexByte(data[i+1:], q)
				if j < 0 {
					return true
				}
				i += j + 2
				continue
			}
			// A bare value ends where encoding/xml's lenient reader ends it: at the first byte that is not a
			// letter, digit, _, : or -; what follows starts the next attribute.
			for i < len(data) && isBareValueByte(data[i]) {
				i++
			}
		}
	}
	return true
}

// isBareValueByte: the bytes encoding/xml reads into an unquoted attribute value.
func isBareValueByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_' || c == ':' || c == '-'
}

// skipDirective returns the index after the directive (<!DOCTYPE ...>) whose body continues at data[i], ended as
// encoding/xml ends one: at a > outside quotes that closes every < opened in it, a <!-- --> inside it skipped whole.
// i is past "<!" and the byte after it, which the decoder takes without looking at it.
func skipDirective(data []byte, i int) int {
	inquote, depth := byte(0), 0
	for ; i < len(data); i++ {
		b := data[i]
		switch {
		case inquote == 0 && b == '>' && depth == 0:
			return i + 1
		case b == inquote:
			inquote = 0
		case inquote != 0:
		case b == '\'' || b == '"':
			inquote = b
		case b == '>':
			depth--
		case b == '<':
			if bytes.HasPrefix(data[i+1:], []byte("!--")) {
				j := bytes.Index(data[i+4:], []byte("-->"))
				if j < 0 {
					return len(data)
				}
				i += 4 + j + 2
				continue
			}
			// The decoder reads as far as "!--" matches, then takes the byte that does not as the next one.
			k := 0
			for k < 2 && i+1+k < len(data) && data[i+1+k] == "!--"[k] {
				k++
			}
			depth++
			i += k
		}
	}
	return len(data)
}
