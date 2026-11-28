package grammar

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// DiagramPart is one block of a grammar diagram (#276): a piece of the
// example's text and its role in the sentence (docs/contracts/aids/,
// diagrams.json).
type DiagramPart struct {
	Text string `json:"text"`
	Role string `json:"role"`
}

// DiagramRoles is the role set of a diagram block, in the contract's order.
var DiagramRoles = []string{
	"topic", "subject", "predicate", "auxiliary", "object", "complement",
	"adverbial", "modifier", "particle", "connector", "other",
}

const (
	maxDiagramParts = 24
	maxDiagramPart  = 40
)

// skipped reports whether r is left out of a diagram: punctuation and white
// space.
func skipped(r rune) bool { return unicode.IsPunct(r) || unicode.IsSpace(r) }

// diagramCover is text without its punctuation and white space: what the
// parts of a diagram, joined, must equal.
func diagramCover(text string) string {
	return strings.Map(func(r rune) rune {
		if skipped(r) {
			return -1
		}
		return r
	}, text)
}

// validateDiagram checks an example's optional diagram: absent is fine;
// otherwise 1 to maxDiagramParts parts, each a known role and a non-empty
// text of at most maxDiagramPart code points without punctuation or white
// space, which together cover the text exactly, in order.
func validateDiagram(p, text string, parts []DiagramPart) error {
	if parts == nil {
		return nil
	}
	if n := len(parts); n < 1 || n > maxDiagramParts {
		return fmt.Errorf("%s: %d parts, want 1 to %d", p, n, maxDiagramParts)
	}
	var joined strings.Builder
	for i, part := range parts {
		q := fmt.Sprintf("%s[%d]", p, i)
		if !slices.Contains(DiagramRoles, part.Role) {
			return fmt.Errorf("%s.role: %q is not a diagram role", q, part.Role)
		}
		if part.Text == "" || runes(part.Text) > maxDiagramPart || strings.IndexFunc(part.Text, skipped) >= 0 {
			return fmt.Errorf("%s.text: %q must be 1 to %d characters without punctuation or white space", q, part.Text, maxDiagramPart)
		}
		joined.WriteString(part.Text)
	}
	if joined.String() != diagramCover(text) {
		return fmt.Errorf("%s: the parts %q do not cover the text %q", p, joined.String(), diagramCover(text))
	}
	return nil
}
