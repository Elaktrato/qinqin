package lang_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "qinqin/internal/lang"
)

// docs/contracts/languages/diacritics.json (#735): the Portuguese folding.
// The web port (apps/web/src/lib/languages/diacritics.ts) reads the same
// cases.
func TestDiacriticsFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "languages", "diacritics.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Strip []struct {
			In  string `json:"in"`
			Out string `json:"out"`
		} `json:"strip"`
		FormFold []struct {
			Lang string `json:"lang"`
			Text string `json:"text"`
			Fold string `json:"fold"`
		} `json:"formFold"`
		CurrentSpellings []struct {
			Lang      string   `json:"lang"`
			Query     string   `json:"query"`
			Spellings []string `json:"spellings"`
		} `json:"currentSpellings"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Strip) == 0 || len(fx.FormFold) == 0 || len(fx.CurrentSpellings) == 0 {
		t.Fatal("empty fixture")
	}
	for _, c := range fx.Strip {
		if got := StripDiacritics(c.In); got != c.Out {
			t.Errorf("StripDiacritics(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
	for _, c := range fx.FormFold {
		if got := FormFold(c.Lang, c.Text); got != c.Fold {
			t.Errorf("FormFold(%s, %q) = %q, want %q", c.Lang, c.Text, got, c.Fold)
		}
	}
	for _, c := range fx.CurrentSpellings {
		got := CurrentSpellings(c.Lang, c.Query)
		if got == nil {
			got = []string{}
		}
		if !slices.Equal(got, c.Spellings) {
			t.Errorf("CurrentSpellings(%s, %q) = %q, want %q", c.Lang, c.Query, got, c.Spellings)
		}
	}
}

// FuzzDiacritics: the folding never panics, stripping is idempotent, a
// form's key has no mark left to strip, and the current spellings are
// capped and never the query itself.
func FuzzDiacritics(f *testing.F) {
	for _, s := range []string{"acção", "café", "cafe\u0301", "óptimo", "ÇÃO", "pacto", "ct", "ещё", "\xff", "\xf7ó", "\xf2Ç", "acção directa exacta"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		once := StripDiacritics(s)
		if twice := StripDiacritics(once); twice != once {
			t.Errorf("StripDiacritics(%q) not idempotent: %q then %q", s, once, twice)
		}
		if k := FormFold("pt", s); StripDiacritics(k) != k {
			t.Errorf("FormFold(pt, %q) = %q still has marks", s, k)
		}
		sp := CurrentSpellings("pt", s)
		if len(sp) > 8 || slices.Contains(sp, s) {
			t.Errorf("CurrentSpellings(pt, %q) = %q", s, sp)
		}
	})
}

// docs/contracts/cards/typed-answers.json (#735): the Portuguese cases rest
// on the folding the server searches with. A slip of marks folds to the
// answer's key; an older spelling has a current spelling with the answer's
// key; a wrong answer that folds like the answer is wrong because another
// word of the dictionary (others) is the typed form or shares the key.
func TestTypedAnswersPortugueseFolding(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "cards", "typed-answers.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Cases []struct {
			Lang   string   `json:"lang"`
			Typed  string   `json:"typed"`
			Answer string   `json:"answer"`
			Others []string `json:"others"`
			Right  bool     `json:"right"`
			Slip   string   `json:"slip"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, c := range fx.Cases {
		if ProfileOf(c.Lang).Code != "pt" {
			continue
		}
		seen++
		key := func(s string) string { return FormFold(c.Lang, s) }
		typed, answer := strings.ToLower(c.Typed), strings.ToLower(c.Answer)
		older := false
		for _, s := range CurrentSpellings(c.Lang, typed) {
			// An answer key has no spaces (web normalizeAnswer): fim de semana is fimdesemana.
			older = older || strings.ReplaceAll(key(s), " ", "") == strings.ReplaceAll(key(answer), " ", "")
		}
		hit, partner := false, false
		for _, o := range c.Others {
			hit = hit || o == typed
			partner = partner || key(o) == key(answer)
		}
		bare := StripDiacritics(typed) == typed
		blocked := hit || (bare && partner)
		// The accents AO1990 leaves optional (-ámos, also -ámo- before a pronoun; fôrma, dêmos: web
		// minimalPairs.ts optionalAccent).
		amos := strings.HasSuffix(answer, "ámos") && typed == strings.TrimSuffix(answer, "ámos")+"amos" ||
			strings.Contains(answer, "ámo-") && typed == strings.Replace(answer, "ámo-", "amo-", 1) ||
			optionalAccents[answer] == typed
		reverse := strings.HasSuffix(answer, "amos") && typed == strings.TrimSuffix(answer, "amos")+"ámos" ||
			strings.Contains(answer, "amo-") && typed == strings.Replace(answer, "amo-", "ámo-", 1) ||
			optionalAccents[typed] == answer
		// The hyphens and spaces ignored (slip hyphen).
		joined := func(s string) string { return strings.NewReplacer("-", "", " ", "").Replace(s) }
		hyphen := joined(typed) == joined(answer)
		switch {
		case c.Slip == "marks" && !amos && (key(typed) != key(answer) || blocked):
			t.Errorf("%q for %q: a slip of marks needs the same key and must not hit another word", c.Typed, c.Answer)
		case c.Slip == "older" && (!older || blocked):
			t.Errorf("%q for %q: an older spelling needs a current spelling with the answer's key", c.Typed, c.Answer)
		case c.Slip == "hyphen" && (!hyphen || hit):
			t.Errorf("%q for %q: a hyphen slip is the answer with hyphens and spaces ignored, and no other word", c.Typed, c.Answer)
		case !c.Right && (key(typed) == key(answer) || older || hyphen) && !blocked && !hit && !reverse:
			t.Errorf("%q for %q is wrong though it folds to the answer: others must name the word it hits", c.Typed, c.Answer)
		}
	}
	if seen == 0 {
		t.Fatal("no Portuguese cases")
	}
}

// optionalAccents are the accents the 1990 agreement leaves optional where they tell two words apart, by the form
// with the accent (web: apps/web/src/lib/languages/minimalPairs.ts, OPTIONAL_PT).
var optionalAccents = map[string]string{"fôrma": "forma", "fôrmas": "formas", "dêmos": "demos"}
