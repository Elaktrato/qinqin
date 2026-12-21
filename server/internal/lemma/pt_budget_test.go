package lemma_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/lemma"
)

// TestContractPortugueseBudget: the clitic rule table of the pt-lemma pack
// (#741) parses, stays within the limits, and spends on each surface of
// pt-forms.json "budget" exactly the work units the README's counting gives,
// with those candidates; no surface comes near MaxWork or MaxCandidates.
func TestContractPortugueseBudget(t *testing.T) {
	raw, err := os.ReadFile("../../../plugins/data/pt-lemma/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	tb, err := lemma.Parse(raw)
	if err != nil {
		t.Fatalf("pt-lemma: %v", err)
	}
	if tb.Language != "pt" || len(tb.Rules) > lemma.MaxRules {
		t.Fatalf("pt-lemma: language %q, %d rules", tb.Language, len(tb.Rules))
	}
	fx, err := os.ReadFile("../../../docs/contracts/lemma/pt-forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Budget []struct {
			Surface string   `json:"surface"`
			Work    int      `json:"work"`
			Forms   []string `json:"forms"`
		} `json:"budget"`
	}
	if err := json.Unmarshal(fx, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Budget) == 0 {
		t.Fatal("no budget cases")
	}
	for _, c := range f.Budget {
		cs, work := tb.DeinflectBudget(c.Surface, lemma.MaxWork)
		forms := []string{}
		for _, d := range cs {
			forms = append(forms, d.Form)
		}
		if work != c.Work || !slices.Equal(forms, c.Forms) {
			t.Errorf("Deinflect(%q) = %v in %d units, want %v in %d", c.Surface, forms, work, c.Forms, c.Work)
		}
		if work > lemma.MaxWork/2 || len(cs) > lemma.MaxCandidates/4 {
			t.Errorf("Deinflect(%q) spends %d units for %d candidates: near the bounds", c.Surface, work, len(cs))
		}
	}
}
