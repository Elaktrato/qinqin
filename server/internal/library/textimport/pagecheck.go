package textimport

import (
	"errors"
	"io"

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

// CheckPage reads an HTML page as a stream of tokens, keeping none of them,
// and answers ErrTooLarge when a tag or text run is over PageMaxToken, an
// element has more than PageMaxAttrs attributes or the page has more than
// PageMaxElements elements. Run it before html.Parse.
//
// Inside svg and math the parser reads <style>, <title> and the like as
// elements, not as raw text, so there the check does too (NextIsNotRawText);
// it may count more than the parser builds, never less.
func CheckPage(r io.Reader) error {
	z := html.NewTokenizer(r)
	z.SetMaxBuf(PageMaxToken)
	elements, foreign := 0, 0
	for {
		switch tt := z.Next(); tt {
		case html.ErrorToken:
			if err := z.Err(); err != io.EOF {
				if errors.Is(err, html.ErrBufferExceeded) {
					return ErrTooLarge
				}
				return err
			}
			return nil
		case html.EndTagToken:
			if name, _ := z.TagName(); foreign > 0 && isForeignRoot(name) {
				foreign--
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			if elements++; elements > PageMaxElements {
				return ErrTooLarge
			}
			name, more := z.TagName()
			if tt == html.StartTagToken && isForeignRoot(name) {
				foreign++
			}
			for n := 0; more; n++ {
				if n == PageMaxAttrs {
					return ErrTooLarge
				}
				_, _, more = z.TagAttr()
			}
			if foreign > 0 {
				z.NextIsNotRawText()
			}
		}
	}
}

// isForeignRoot: svg and math open foreign content.
func isForeignRoot(name []byte) bool {
	return string(name) == "svg" || string(name) == "math"
}
