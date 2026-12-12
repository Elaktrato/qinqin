package yomitan

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// nested wraps inner in depth levels of open/close.
func nested(depth int, open, inner, close string) json.RawMessage {
	return json.RawMessage(strings.Repeat(open, depth) + inner + strings.Repeat(close, depth))
}

// A glossary item nested thousands of levels deep around a large text is
// sanitised in linear time (it runs inside the import's write transaction):
// whitelisted tags, unknown tags and lists in lists alike. What lies beyond
// the depth limit becomes its text, within the text budget.
func TestSanitizeDeepNestingIsLinear(t *testing.T) {
	big := `"` + strings.Repeat("a", 1<<20) + `"`
	// Linear work takes well under a second here. The race detector slows every memory access several times over, so
	// its bound is ten times the plain one.
	limit := 2 * time.Second
	if raceEnabled {
		limit = 20 * time.Second
	}
	for name, raw := range map[string]json.RawMessage{
		"span":    nested(4000, `{"tag":"span","content":`, big, `}`),
		"unknown": nested(4000, `{"tag":"x","content":`, big, `}`),
		"lists":   nested(4000, `[`, big, `]`),
	} {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			nodes := Sanitize(raw, nil)
			if took := time.Since(start); took > limit {
				t.Fatalf("Sanitize took %v", took)
			}
			text := plain(nodes)
			if len(text) == 0 || len(text) > MaxTextBytes || strings.Trim(text, "a") != "" {
				t.Fatalf("text of %d bytes, want the item's text within %d bytes", len(text), MaxTextBytes)
			}
			if d := depthOf(nodes); d > MaxDepth {
				t.Fatalf("rich gloss %d levels deep, want at most %d", d, MaxDepth)
			}
		})
	}
}

func depthOf(nodes []Node) int {
	d := 0
	for _, n := range nodes {
		if n.Tag != "" {
			d = max(d, 1+depthOf(n.Content))
		}
	}
	return d
}
