package lemma_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"qinqin/internal/lemma"
)

// koFixture is docs/contracts/lemma/ko.json: the jamo step and the Korean table (plugins/data/ko-lemma/rules.json).
type koFixture struct {
	Version   int    `json:"version"`
	Rule      string `json:"rule"`
	Doc       string `json:"_doc"`
	Table     string `json:"table"`
	Decompose []struct {
		Text, Jamo string
	} `json:"decompose"`
	Compose []struct {
		Jamo, Text string
	} `json:"compose"`
	Deinflect []struct {
		Surface string `json:"surface"`
		Expect  []struct {
			Form    string   `json:"form"`
			Class   string   `json:"class"`
			Reasons []string `json:"reasons"`
		} `json:"expect"`
		Reject []string `json:"reject"`
	} `json:"deinflect"`
	Budget []struct {
		Surface string   `json:"surface"`
		Work    int      `json:"work"`
		Forms   []string `json:"forms"`
	} `json:"budget"`
}

func readKoFixture(t *testing.T) (koFixture, *lemma.Table) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(contractDir, "ko.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx koFixture
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&fx); err != nil {
		t.Fatal(err)
	}
	if fx.Version != 1 || fx.Rule != "lemma/ko" || len(fx.Deinflect) == 0 {
		t.Fatalf("header %d %q, %d cases", fx.Version, fx.Rule, len(fx.Deinflect))
	}
	tableRaw, err := os.ReadFile(filepath.Join(contractDir, fx.Table))
	if err != nil {
		t.Fatal(err)
	}
	tb, err := lemma.Parse(tableRaw)
	if err != nil {
		t.Fatal(err)
	}
	return fx, tb
}

func TestContractKorean(t *testing.T) {
	fx, tb := readKoFixture(t)
	if !tb.Jamo || tb.Language != "ko" {
		t.Fatalf("table %s jamo=%v", tb.Language, tb.Jamo)
	}
	for _, c := range fx.Decompose {
		if got := lemma.Decompose(c.Text); got != c.Jamo {
			t.Errorf("Decompose(%q) = %q, want %q", c.Text, got, c.Jamo)
		}
	}
	for _, c := range fx.Compose {
		if got := lemma.Compose(c.Jamo); got != c.Text {
			t.Errorf("Compose(%q) = %q, want %q", c.Jamo, got, c.Text)
		}
	}
	for _, c := range fx.Deinflect {
		got := tb.Deinflect(c.Surface)
		for _, e := range c.Expect {
			if !slices.ContainsFunc(got, func(g lemma.Candidate) bool {
				return g.Form == e.Form && g.Class == e.Class && slices.Equal(g.Reasons, e.Reasons)
			}) {
				t.Errorf("Deinflect(%q) = %+v, want %s/%s %v", c.Surface, got, e.Form, e.Class, e.Reasons)
			}
		}
		for _, f := range c.Reject {
			if slices.ContainsFunc(got, func(g lemma.Candidate) bool { return g.Form == f }) {
				t.Errorf("Deinflect(%q) = %+v, want no %s", c.Surface, got, f)
			}
		}
	}
	for _, c := range fx.Budget {
		cs, work := tb.DeinflectBudget(c.Surface, lemma.MaxWork)
		forms := make([]string, len(cs))
		for i, x := range cs {
			forms[i] = x.Form
		}
		if work != c.Work || !slices.Equal(forms, c.Forms) {
			t.Errorf("budget %s: %d units %v, want %d %v", c.Surface, work, forms, c.Work, c.Forms)
		}
	}
}
