package glyphforms_test

import (
	"testing"

	"qinqin/internal/glyphforms"
)

// Packs built before the builder skipped Commons' "see the File history" placeholder carry it as the author; the
// server shows the project in its place for a public-domain or CC0 drawing and leaves every other credit alone.
func TestCleanAuthor(t *testing.T) {
	placeholder := "Digital file creation, see the contributor names shown in the “ User ” column of the “ File history ” section below."
	for _, c := range []struct{ credit, licence, want string }{
		{placeholder, "Public domain", glyphforms.Anonymous},
		{placeholder, "CC0 1.0", glyphforms.Anonymous},
		{placeholder, "CC BY-SA 4.0", placeholder},
		{"Benlisquare", "Public domain", "Benlisquare"},
		{"Digital file creation by Benlisquare", "Public domain", "Digital file creation by Benlisquare"},
	} {
		if got := glyphforms.CleanAuthor(c.credit, c.licence); got != c.want {
			t.Errorf("CleanAuthor(%q, %q) = %q, want %q", c.credit, c.licence, got, c.want)
		}
	}
}
