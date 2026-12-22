package lemmaforms

import (
	"bufio"
	_ "embed"
	"fmt"
	"io"
	"strings"

	"qinqin/internal/lang"
)

// reviewedPT is the teachers' verdict on the Portuguese blocking pairs ranked 2,000 to 8,000 (#812).
//
//go:embed reviewed-pt.tsv
var reviewedPT string

// reviewedHeader is the first line of a reviewed list that is not a comment.
const reviewedHeader = "answer\ttyped\tlemma\tverdict\tnote"

// ReviewedPair is a blocking pair of a typed answer (#812): a card's answer (by Key), a form of the form index written
// like it but for its marks (as the index writes it), and the lemma of that form.
type ReviewedPair struct{ Answer, Form, Lemma string }

// Reviewed is the teachers' verdict on the blocking pairs of each language with a list, by primary subtag: true when
// the form marks the answer wrong as another word (block), false when it is a slip of the answer's marks (slip).
// GET /api/lemma-forms/others takes a verdict over the frequency rank (api.OthersReviewed).
func Reviewed() (map[string]map[ReviewedPair]bool, error) {
	pt, err := ParseReviewed("pt", strings.NewReader(reviewedPT))
	if err != nil {
		return nil, fmt.Errorf("reviewed-pt.tsv: %w", err)
	}
	return map[string]map[ReviewedPair]bool{"pt": pt}, nil
}

// ParseReviewed reads a reviewed list of language: comment lines (#) and blank lines, the header reviewedHeader, then
// one pair a line, five tab-separated columns none empty: the answer, the typed form (the answer written with other
// marks, as FormFold says), its lemma, block or slip, and the teachers' note. A pair twice is an error.
func ParseReviewed(language string, r io.Reader) (map[ReviewedPair]bool, error) {
	out := map[ReviewedPair]bool{}
	sc := bufio.NewScanner(r)
	header := false
	for n := 1; sc.Scan(); n++ {
		l := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if !header {
			if l != reviewedHeader {
				return nil, fmt.Errorf("line %d: want the header %q", n, reviewedHeader)
			}
			header = true
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 5 {
			return nil, fmt.Errorf("line %d: want 5 tab-separated columns", n)
		}
		for _, c := range f {
			if strings.TrimSpace(c) == "" {
				return nil, fmt.Errorf("line %d: an empty column", n)
			}
		}
		p := ReviewedPair{Answer: Key(language, f[0]), Form: f[1], Lemma: f[2]}
		if p.Answer == Key(language, p.Form) || lang.FormFold(language, p.Answer) != lang.FormFold(language, p.Form) {
			return nil, fmt.Errorf("line %d: %s is not %s written with other marks", n, p.Form, f[0])
		}
		var block bool
		switch f[3] {
		case "block":
			block = true
		case "slip":
		default:
			return nil, fmt.Errorf("line %d: verdict %q, want block or slip", n, f[3])
		}
		if _, dup := out[p]; dup {
			return nil, fmt.Errorf("line %d: %s, %s, %s twice", n, f[0], p.Form, p.Lemma)
		}
		out[p] = block
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if !header {
		return nil, fmt.Errorf("no header %q", reviewedHeader)
	}
	return out, nil
}
