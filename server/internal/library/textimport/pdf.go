package textimport

import (
	"bytes"
	"encoding/json"
	"strconv"
	"unicode/utf8"

	"qinqin/internal/library"
)

// A PDF in the Reader (#469, docs/contracts/library/pdf.json): the device
// reads the PDF with pdf.js in a worker and sends the text of its pages as
// JSON (kind pdf); the PDF itself never reaches the server. This reads that
// JSON, which is as untrusted as any upload: one chapter per page with
// text, titled by the page's label, carrying the page's number.

const (
	// pdfMaxPages is the most pages a PDF may have (an epub's chapter cap).
	pdfMaxPages = maxChapters
	// pdfLabelMaxChars is the longest page label kept.
	pdfLabelMaxChars = 20
	// pdfTitlePrefix starts a page's chapter title: "p. 12".
	pdfTitlePrefix = "p. "
)

// pdfPayload is what the device sends for a PDF.
type pdfPayload struct {
	Title    string    `json:"title"`
	Author   string    `json:"author"`
	Vertical bool      `json:"vertical"`
	Pages    []pdfPage `json:"pages"`
}

// pdfPage is one page: its number (from 1), its label ("iv", "12") and its
// text, one paragraph per line.
type pdfPage struct {
	Page  int    `json:"page"`
	Label string `json:"label"`
	Text  string `json:"text"`
}

// pdfMeta is what a PDF payload says beside its chapters.
type pdfMeta struct {
	title, author string
	vertical      bool
}

// pdfChapters reads a payload into chapters. ErrUnsupported: not a payload
// (not JSON, pages out of order or numbered below 1); ErrTooLarge: more
// pages than pdfMaxPages, or a page numbered over it; ErrEmpty: no page
// with text.
func pdfChapters(data []byte) ([]library.Chapter, pdfMeta, error) {
	var p pdfPayload
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&p); err != nil || dec.More() {
		return nil, pdfMeta{}, ErrUnsupported
	}
	if len(p.Pages) > pdfMaxPages {
		return nil, pdfMeta{}, ErrTooLarge
	}
	var (
		chapters []library.Chapter
		count    tally
	)
	last := 0
	for _, pg := range p.Pages {
		switch {
		case pg.Page <= last:
			return nil, pdfMeta{}, ErrUnsupported
		case pg.Page > pdfMaxPages:
			return nil, pdfMeta{}, ErrTooLarge
		}
		last = pg.Page
		c := library.Chapter{Title: pdfTitlePrefix + pdfLabel(pg.Label, pg.Page), Page: pg.Page}
		for l := range lines(pg.Text) {
			if err := count.para(); err != nil {
				return nil, pdfMeta{}, err
			}
			c.Paragraphs = append(c.Paragraphs, library.Paragraph{{Text: l}})
		}
		if len(c.Paragraphs) > 0 {
			chapters = append(chapters, c)
		}
	}
	if len(chapters) == 0 {
		return nil, pdfMeta{}, ErrEmpty
	}
	out, err := finish(chapters)
	if err != nil {
		return nil, pdfMeta{}, err
	}
	return out, pdfMeta{title: p.Title, author: cleanTitle(p.Author), vertical: p.Vertical}, nil
}

// pdfLabel is a page's label, cleaned and cut; the page's number when it
// has none.
func pdfLabel(label string, page int) string {
	l := cleanTitle(label)
	if utf8.RuneCountInString(l) > pdfLabelMaxChars {
		l = string([]rune(l)[:pdfLabelMaxChars])
	}
	if l == "" {
		return strconv.Itoa(page)
	}
	return l
}
