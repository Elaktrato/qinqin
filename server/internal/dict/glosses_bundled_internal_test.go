package dict

import (
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/pack"
)

// TestBundledOpenJLPTGlossesPack (#373): the committed short meanings load as
// a glosses-json dictionary and pass the importer's checks: one line per
// word and reading of OpenJLPT 0d1d341 (7,697 of its 7,811 words, #383),
// each with its reading, never two lines for one word and reading.
func TestBundledOpenJLPTGlossesPack(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "plugins", "data", "ja-glosses-openjlpt")
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Type != pack.TypeDictionary || p.Format != pack.FormatGlossesJSON || p.Language != "ja" || p.Notice == "" || pack.ValidateNotice(p.Notice) != nil {
		t.Errorf("manifest %+v", p.Manifest)
	}
	lines, err := readGlossesPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 7697 {
		t.Errorf("%d lines, want 7697", len(lines))
	}
	seen := map[[2]string]bool{}
	for _, l := range lines {
		if l.Reading == "" {
			t.Errorf("%s: no reading", l.Word)
		}
		if k := [2]string{l.Word, l.Reading}; seen[k] {
			t.Errorf("%s %s: two lines", l.Word, l.Reading)
		} else {
			seen[k] = true
		}
	}
	for _, f := range []string{"LICENSE", "ATTRIBUTION.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Error(err)
		}
	}
}
