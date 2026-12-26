package lookup

import (
	"testing"

	"qinqin/internal/lemmaforms"
)

// Each form index probe costs ProbeCost of the request budget and counts
// against MaxProbes; once either is spent the rest are dropped, and the
// window's spellings of the word itself add nothing.
func TestFormProbesBounds(t *testing.T) {
	lemmas := []lemmaforms.Lemma{
		{Lemma: "стали", POS: "other", Forms: []lemmaforms.Form{{Form: "стали"}}}, // the word itself
		{Lemma: "сталь", POS: "noun", Forms: []lemmaforms.Form{{Form: "стали", Tags: []string{"gent", "sing"}}}},
		{Lemma: "стать", POS: "verb", Forms: []lemmaforms.Form{{Form: "стали", Tags: []string{"past", "plur"}}}},
	}
	window := []rune("стали")
	got := formProbes("ru", nil, window, lemmas, nil)
	if len(got) != 2 || got[0].term != "сталь" || got[1].term != "стать" || got[0].pos != "noun" || got[0].folded ||
		len(got[0].reasons) != 1 || got[0].reasons[0] != "genitive singular" {
		t.Fatalf("formProbes = %+v, want сталь and стать", got)
	}

	b := NewBudget(ProbeCost + ProbeCost - 1)
	if got := formProbes("ru", nil, window, lemmas, b); len(got) != 1 || got[0].term != "сталь" || b.Left() != ProbeCost-1 {
		t.Errorf("with a budget for one probe: %+v, left %d", got, b.Left())
	}
	if got := formProbes("ru", nil, window, lemmas, NewBudget(0)); len(got) != 0 {
		t.Errorf("with a spent budget: %+v, want no probe", got)
	}
	full := make([]probe, MaxProbes-1)
	if got := formProbes("ru", full, window, lemmas, nil); len(got) != MaxProbes {
		t.Errorf("at MaxProbes - 1: %d probes, want %d", len(got), MaxProbes)
	}
}
