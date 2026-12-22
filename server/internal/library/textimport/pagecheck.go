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
func CheckPage(r io.Reader) error {
	z := html.NewTokenizer(r)
	z.SetMaxBuf(PageMaxToken)
	elements := 0
	for {
		switch z.Next() {
		case html.ErrorToken:
			if err := z.Err(); err != io.EOF {
				if errors.Is(err, html.ErrBufferExceeded) {
					return ErrTooLarge
				}
				return err
			}
			return nil
		case html.StartTagToken, html.SelfClosingTagToken:
			if elements++; elements > PageMaxElements {
				return ErrTooLarge
			}
			_, more := z.TagName()
			for n := 0; more; n++ {
				if n == PageMaxAttrs {
					return ErrTooLarge
				}
				_, _, more = z.TagAttr()
			}
		}
	}
}
