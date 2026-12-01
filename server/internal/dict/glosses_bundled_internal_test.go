package dict

import (
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/pack"
)

// TestBundledOpenJLPTGlossesPack (#373): the committed short meanings load as
// a glosses-json dictionary and pass the importer's checks: one line per
// word of OpenJLPT 0d1d341 (7,811), each with its reading.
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
	if len(lines) != 7811 {
		t.Errorf("%d lines, want 7811", len(lines))
	}
	for _, l := range lines {
		if l.Reading == "" {
			t.Errorf("%s: no reading", l.Word)
		}
	}
	for _, f := range []string{"LICENSE", "ATTRIBUTION.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Error(err)
		}
	}
}
