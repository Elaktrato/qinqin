package dict

import (
	"path/filepath"
	"strings"
	"testing"
)

// cedict-first.tsv reads, and a malformed line, an upper-case pinyin or a word listed twice is refused.
func TestCedictFirstList(t *testing.T) {
	if len(cedictFirst) < 50 || cedictFirst["告诉"] != "gao4 su5" {
		t.Fatalf("cedict-first.tsv: %d words, 告诉 %q", len(cedictFirst), cedictFirst["告诉"])
	}
	for _, bad := range []string{"看\n", "看\tKan4\n", "看\tkan4\n看\tkan1\n"} {
		if _, err := readCedictFirst([]byte(bad)); err == nil {
			t.Errorf("%q reads", bad)
		}
	}
}

// Every reading cedict-first.tsv lists is a line of its word in the bundled CC-CEDICT, so a new CC-CEDICT that drops
// or respells one shows what to review again.
func TestCedictFirstReadingsAreInCedict(t *testing.T) {
	p, err := readCedictLines(filepath.Join("..", "..", "..", "plugins", "data", "cedict"))
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, r := range p.entries {
		have[r.Written+"\t"+strings.ToLower(r.Pinyin)] = true
	}
	for written, pinyin := range cedictFirst {
		if !have[written+"\t"+pinyin] {
			t.Errorf("cedict-first.tsv: CC-CEDICT has no line %s [%s]", written, pinyin)
		}
	}
}
