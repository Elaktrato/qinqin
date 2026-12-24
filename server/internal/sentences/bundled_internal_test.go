package sentences

import (
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/pack"
)

// TestBundledTatoebaPacksParse: once server/tools/tatoeba has generated the
// bundled example sentence packs into plugins/data, they load as sentence
// packs, carry a valid notice and pass the importer's checks of
// sentences.json. Until then there is nothing to check.
func TestBundledTatoebaPacksParse(t *testing.T) {
	for _, id := range []string{"zh-sentences-tatoeba", "zh-sentences-tatoeba-chars", "ja-sentences-tatoeba"} {
		dir := filepath.Join("..", "..", "..", "plugins", "data", id)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			t.Logf("%s not generated yet (go run ./tools/tatoeba build)", id)
			continue
		}
		p, err := pack.LoadPack(dir)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if p.ID != id || p.Type != pack.TypeSentences || p.Format != pack.FormatJSON || p.Notice == "" {
			t.Errorf("%s: manifest %+v", id, p.Manifest)
		}
		if err := pack.ValidateNotice(p.Notice); err != nil {
			t.Errorf("%s: %v", id, err)
		}
		groups, err := readPack(dir)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		for _, f := range []string{"LICENSE", "ATTRIBUTION.md", "credits.tsv"} {
			if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
				t.Errorf("%s: %v", id, err)
			}
		}
		t.Logf("%s: %d word groups", id, len(groups))
	}
}

// TestBundledOpenJLPTSentencesPack (#373): the committed OpenJLPT word
// sentences load as a sentences pack and pass the importer's checks; every
// group names its reading, every sentence its Tatoeba id (its credit), and
// the counts are those OpenJLPT 0d1d341 gives (7,245 words with examples,
// 13,718 sentences, 10,517 with furigana) less the 4 sentences
// scripts/openjlpt-words/skip.tsv leaves out (one word's only one).
func TestBundledOpenJLPTSentencesPack(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "plugins", "data", "ja-sentences-openjlpt")
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Type != pack.TypeSentences || p.Language != "ja" || pack.ValidateNotice(p.Notice) != nil || p.Notice == "" {
		t.Errorf("manifest %+v", p.Manifest)
	}
	groups, err := readPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	var sentences, withReading int
	for _, g := range groups {
		if g.Reading == "" {
			t.Errorf("%s: no reading", g.Word)
		}
		for _, s := range g.Sentences {
			sentences++
			if s.ID == 0 || s.By != "" || s.TID != 0 {
				t.Errorf("%s: sentence %+v: want its Tatoeba id alone", g.Word, s)
			}
			if s.Pinyin != "" {
				withReading++
			}
		}
	}
	if len(groups) != 7244 || sentences != 13714 || withReading != 10514 {
		t.Errorf("%d groups, %d sentences, %d with a reading; want 7244, 13714, 10514", len(groups), sentences, withReading)
	}
	for _, f := range []string{"LICENSE", "LICENSE-TATOEBA", "ATTRIBUTION.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Error(err)
		}
	}
}
