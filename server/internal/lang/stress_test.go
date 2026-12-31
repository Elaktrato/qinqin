package lang_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	. "qinqin/internal/lang"
)

// docs/contracts/languages/stress.json (#709): the Russian stress marks. The
// web port (apps/web/src/lib/languages/stress.ts) reads the same cases.
func TestStressFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "languages", "stress.json"))
	if err != nil {
		t.Fatal(err)
	}
	type pair struct {
		In  string `json:"in"`
		Out string `json:"out"`
	}
	var fx struct {
		Mark  []pair `json:"mark"`
		Strip []pair `json:"strip"`
		Fold  []pair `json:"fold"`
		Apply []struct {
			Text     string  `json:"text"`
			Stressed string  `json:"stressed"`
			Out      *string `json:"out"`
			Vowels   []int   `json:"vowels"`
		} `json:"apply"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Mark) == 0 || len(fx.Strip) == 0 || len(fx.Fold) == 0 || len(fx.Apply) == 0 {
		t.Fatal("empty fixture")
	}
	for _, c := range fx.Mark {
		if got := MarkStress(c.In); got != c.Out {
			t.Errorf("MarkStress(%q) = %q, want %q", c.In, got, c.Out)
		}
		// Marking is idempotent: a marked word stays as it is.
		if got := MarkStress(c.Out); got != c.Out {
			t.Errorf("MarkStress(%q) = %q, want it unchanged", c.Out, got)
		}
	}
	for _, c := range fx.Strip {
		if got := StripStress(c.In); got != c.Out {
			t.Errorf("StripStress(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
	for _, c := range fx.Fold {
		if got := FoldStressYo(c.In); got != c.Out {
			t.Errorf("FoldStressYo(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
	for _, c := range fx.Apply {
		got, ok := ApplyStress(c.Text, c.Stressed)
		if c.Out == nil {
			if ok {
				t.Errorf("ApplyStress(%q, %q) = %q, want no match", c.Text, c.Stressed, got)
			}
			continue
		}
		if !ok || got != *c.Out {
			t.Errorf("ApplyStress(%q, %q) = %q, %v, want %q", c.Text, c.Stressed, got, ok, *c.Out)
		}
	}
}

// FoldPlain folds by the language's profile: Russian stress and ё; German
// and every other language unchanged (#709).
func TestFoldPlain(t *testing.T) {
	for _, c := range []struct{ lang, in, want string }{
		{"ru", "ещё́", "еще"},
		{"ru-RU", "моло́ко", "молоко"},
		{"de", "straße", "straße"},
		{"de", "über", "über"},
		{"es", "café", "café"},
		{"zh", "nǚ", "nǚ"},
	} {
		if got := FoldPlain(c.lang, c.in); got != c.want {
			t.Errorf("FoldPlain(%s, %q) = %q, want %q", c.lang, c.in, got, c.want)
		}
	}
}

func FuzzStress(f *testing.F) {
	for _, s := range []string{"молоко'", "тво'ро'г", "д'Артаньян", "е\u0308ж", "пя̀тидесятиле́тний", "", "'", "''а", "\xff'", "\xf7\u0300", "е'\u03080"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		m := MarkStress(s)
		if MarkStress(m) != m {
			t.Errorf("MarkStress is not idempotent on %q: %q", s, m)
		}
		st := StripStress(s)
		if StripStress(st) != st {
			t.Errorf("StripStress is not idempotent on %q: %q", s, st)
		}
		_ = FoldStressYo(s)
		// Applying a text's own marks to its plain spelling gives back a text that strips to that spelling.
		if out, ok := ApplyStress(st, s); ok && StripStress(out) != st {
			t.Errorf("ApplyStress(%q, %q) = %q, which strips to %q", st, s, out, StripStress(out))
		}
	})
}
