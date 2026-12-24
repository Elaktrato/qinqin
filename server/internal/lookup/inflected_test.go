package lookup_test

import (
	"testing"

	"qinqin/internal/lookup"
)

// Search counts a match as an inflected form only when a reason names an
// inflection: another spelling, other accents, a clitic's pronoun or a
// contraction's part alone do not.
func TestInflected(t *testing.T) {
	for _, c := range []struct {
		reasons []string
		want    bool
	}{
		{[]string{"preterite 1st person singular"}, true},
		{[]string{"older spelling", "plural"}, true},
		{[]string{"pronoun lo"}, true},
		{nil, false},
		{[]string{"older spelling"}, false},
		{[]string{"other accents"}, false},
		{[]string{"attached pronoun"}, false},
		{[]string{"part of a contraction"}, false},
		{[]string{"part of a contraction feminine plural"}, false},
		{[]string{"part of a contraction / part of a contraction plural"}, false},
		{[]string{"past participle / part of a contraction"}, true},
	} {
		if got := lookup.Inflected(c.reasons); got != c.want {
			t.Errorf("Inflected(%q) = %v, want %v", c.reasons, got, c.want)
		}
	}
}
