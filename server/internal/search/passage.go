package search

import (
	"strings"
	"unicode"
)

// The limits of docs/contracts/search/passages.json.
const (
	QueryMax        = 100    // code points of a normalised query
	Context         = 30     // code points kept on each side of the first hit
	MaxTerms        = 24     // terms searched after the term rule
	MaxExpanded     = 5      // dictionary entries a query adds
	PageDefault     = 20     // results per page by default
	PageMax         = 50     // results per page at most
	ReaderOffsetMax = 100000 // the reader's largest paragraph and offset in a book link
)

// NormalizeQuery is the query rule: white space trimmed, every inner run of
// it one ASCII space, 1 to QueryMax code points; false when it is not.
func NormalizeQuery(raw string) (string, bool) {
	q := strings.Join(strings.FieldsFunc(raw, unicode.IsSpace), " ")
	n := len([]rune(q))
	return q, n >= 1 && n <= QueryMax
}

// Terms is the term rule: duplicates and empty terms go, a term containing
// another goes, the order of first appearance stays, at most MaxTerms.
func Terms(in []string) []string {
	var uniq []string
	seen := map[string]bool{}
	for _, t := range in {
		if t != "" && !seen[t] {
			seen[t] = true
			uniq = append(uniq, t)
		}
	}
	var out []string
	for _, t := range uniq {
		covered := false
		for _, o := range uniq {
			if o != t && strings.Contains(t, o) {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, t)
		}
	}
	if len(out) > MaxTerms {
		out = out[:MaxTerms]
	}
	return out
}

// Place is where a passage's first match is: its line (a book's paragraph)
// and its code-point range in that line.
type Place struct {
	Line, Start, End int
}

// Passage is what a result shows of a piece.
type Passage struct {
	Snippet    string
	Highlights [][2]int // [start, end) code points of Snippet
	Hits       int      // matches in the title and the body
	Place      *Place   // nil: the match is in the title only
}

// matches are the [start, end) code-point ranges of the terms in text: at
// each position the longest term that occurs there, the scan going on after
// it.
func matches(text []rune, terms [][]rune) [][2]int {
	var out [][2]int
	for i := 0; i < len(text); {
		best := 0
		for _, t := range terms {
			if len(t) > best && hasPrefix(text[i:], t) {
				best = len(t)
			}
		}
		if best == 0 {
			i++
			continue
		}
		out = append(out, [2]int{i, i + best})
		i += best
	}
	return out
}

func hasPrefix(s, p []rune) bool {
	if len(p) == 0 || len(p) > len(s) {
		return false
	}
	for i := range p {
		if s[i] != p[i] {
			return false
		}
	}
	return true
}

// PassageOf is the passage rule of passages.json: the snippet around the
// first match of the body's first line with one (else of the title), the
// matches inside it and the count of all matches; false when no term occurs.
func PassageOf(title, body string, terms []string) (Passage, bool) {
	rs := make([][]rune, 0, len(terms))
	for _, t := range terms {
		if t != "" {
			rs = append(rs, []rune(t))
		}
	}
	titleRunes := []rune(title)
	titleHits := matches(titleRunes, rs)
	hits := len(titleHits)
	var (
		first     []rune
		firstHits [][2]int
		place     *Place
	)
	for i, line := range strings.Split(body, "\n") {
		lr := []rune(line)
		m := matches(lr, rs)
		hits += len(m)
		if first == nil && len(m) > 0 {
			first, firstHits = lr, m
			place = &Place{Line: i, Start: m[0][0], End: m[0][1]}
		}
	}
	if first == nil {
		if len(titleHits) == 0 {
			return Passage{}, false
		}
		first, firstHits = titleRunes, titleHits
	}
	from := max(0, firstHits[0][0]-Context)
	to := min(len(first), firstHits[0][1]+Context)
	var b strings.Builder
	shift := -from
	if from > 0 {
		b.WriteString("…")
		shift++
	}
	b.WriteString(string(first[from:to]))
	if to < len(first) {
		b.WriteString("…")
	}
	highlights := [][2]int{}
	for _, m := range firstHits {
		if m[0] >= from && m[1] <= to {
			highlights = append(highlights, [2]int{m[0] + shift, m[1] + shift})
		}
	}
	return Passage{Snippet: b.String(), Highlights: highlights, Hits: hits, Place: place}, true
}
