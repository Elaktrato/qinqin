package api

import (
	"strings"
	"testing"

	"qinqin/internal/lexicon"
)

// entryGlosses (#305, POST /api/entries/bases "with": ["glosses"]): the
// glosses of the senses in order, blanks and repeats dropped, at most 8.
func TestEntryGlossesCapAndOrder(t *testing.T) {
	senses := []lexicon.Sense{
		{Glosses: []string{"a", "b", "a"}},
		{Glosses: []string{"c", " ", "d", "e"}},
		{Glosses: []string{"f", "g", "h", "i", "j"}},
	}
	got := entryGlosses(senses)
	want := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("entryGlosses = %v, want %v", got, want)
	}
	if g := entryGlosses(nil); g == nil || len(g) != 0 {
		t.Errorf("no senses = %#v, want an empty list", g)
	}
}
