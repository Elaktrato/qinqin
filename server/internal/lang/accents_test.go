package lang_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	. "qinqin/internal/lang"
)

// docs/contracts/languages/accents.json (#206): the Lithuanian accent marks.
// The web port (apps/web/src/lib/languages/accents.ts) reads the same cases.
func TestAccentsFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "languages", "accents.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Strip []struct {
			In  string `json:"in"`
			Out string `json:"out"`
		} `json:"strip"`
		Fold []struct {
			Lang string `json:"lang"`
			In   string `json:"in"`
			Out  string `json:"out"`
		} `json:"fold"`
		Apply []struct {
			Text     string  `json:"text"`
			Accented string  `json:"accented"`
			Out      *string `json:"out"`
			Marks    []int   `json:"marks"`
		} `json:"apply"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Strip) == 0 || len(fx.Fold) == 0 || len(fx.Apply) == 0 {
		t.Fatal("empty fixture")
	}
	for _, c := range fx.Strip {
		if got := StripAccents(c.In); got != c.Out {
			t.Errorf("StripAccents(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
	for _, c := range fx.Fold {
		if got := FoldPlain(c.Lang, c.In); got != c.Out {
			t.Errorf("FoldPlain(%s, %q) = %q, want %q", c.Lang, c.In, got, c.Out)
		}
	}
	for _, c := range fx.Apply {
		got, ok := ApplyStress(c.Text, c.Accented)
		marks, okMarks := StressedVowels(c.Text, c.Accented)
		if c.Out == nil {
			if ok || okMarks {
				t.Errorf("ApplyStress(%q, %q) = %q, want no match", c.Text, c.Accented, got)
			}
			continue
		}
		if !ok || got != *c.Out {
			t.Errorf("ApplyStress(%q, %q) = %q, %v, want %q", c.Text, c.Accented, got, ok, *c.Out)
		}
		if !okMarks || !slices.Equal(marks, c.Marks) {
			t.Errorf("StressedVowels(%q, %q) = %v, want %v", c.Text, c.Accented, marks, c.Marks)
		}
	}
}

// FuzzAccents: stripping is idempotent, and applying a spelling's own marks
// to its stripped form gives back a text that strips to that form.
func FuzzAccents(f *testing.F) {
	for _, s := range []string{"vaĩkas", "kiauši̇̀nis", "į̇̃", "vil̃kas", "молоко́", "", "\u0303", "i\u0307", "\xffã"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		st := StripAccents(s)
		if StripAccents(st) != st {
			t.Errorf("StripAccents is not idempotent on %q: %q", s, st)
		}
		plain := StripInWord(s)
		if out, ok := ApplyStress(plain, s); ok && StripInWord(out) != plain {
			t.Errorf("ApplyStress(%q, %q) = %q, which strips to %q", plain, s, out, StripInWord(out))
		}
	})
}
