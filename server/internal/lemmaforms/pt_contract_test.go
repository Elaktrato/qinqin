package lemmaforms_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemmaforms"
)

// ptFixture is docs/contracts/lemma/pt-forms.json (#741).
type ptFixture struct {
	Version  int    `json:"version"`
	Rule     string `json:"rule"`
	Doc      string `json:"_doc"`
	Language string `json:"language"`
	Labels   []struct {
		Tags  []string `json:"tags"`
		Label string   `json:"label"`
	} `json:"labels"`
	Parse []struct {
		Name  string `json:"name"`
		File  string `json:"file"`
		Rows  int    `json:"rows"`
		Error bool   `json:"error"`
	} `json:"parse"`
	Index   string            `json:"index"`
	Lexicon []json.RawMessage `json:"lexicon"`
	Lookups []json.RawMessage `json:"lookups"`
	Others  []struct {
		Q      string             `json:"q"`
		Others []lemmaforms.Other `json:"others"`
	} `json:"others"`
	Budget []json.RawMessage `json:"budget"`
}

func readPtFixture(t *testing.T) ptFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/lemma/pt-forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx ptFixture
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&fx); err != nil {
		t.Fatal(err)
	}
	if fx.Version != 1 || fx.Rule != "lemma/pt-forms" || fx.Language != "pt" {
		t.Fatalf("fixture header = %d %q %q", fx.Version, fx.Rule, fx.Language)
	}
	return fx
}

// The Portuguese grammemes are named as the README says.
func TestContractPortugueseLabels(t *testing.T) {
	for _, c := range readPtFixture(t).Labels {
		if got := lemmaforms.FormLabel(c.Tags); got != c.Label {
			t.Errorf("FormLabel(%v) = %q, want %q", c.Tags, got, c.Label)
		}
	}
}

func TestContractPortugueseParse(t *testing.T) {
	fx := readPtFixture(t)
	cases := fx.Parse
	cases = append(cases, struct {
		Name  string `json:"name"`
		File  string `json:"file"`
		Rows  int    `json:"rows"`
		Error bool   `json:"error"`
	}{Name: "the index", File: fx.Index, Rows: strings.Count(fx.Index, "\n")})
	for _, c := range cases {
		rows := 0
		_, err := lemmaforms.Scan(fx.Language, strings.NewReader(c.File), func(lemmaforms.Row) error { rows++; return nil })
		switch {
		case c.Error && err == nil:
			t.Errorf("%s: Scan accepted the file (%d rows)", c.Name, rows)
		case !c.Error && err != nil:
			t.Errorf("%s: Scan: %v", c.Name, err)
		case !c.Error && rows != c.Rows:
			t.Errorf("%s: %d rows, want %d", c.Name, rows, c.Rows)
		}
	}
}

// Others finds the index's forms that differ from a word only in their
// marks (migration 143's fold), never the word itself; none in a language
// that does not fold diacritics.
func TestContractPortugueseOthers(t *testing.T) {
	fx := readPtFixture(t)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	if _, err := lemmaforms.Import(ctx, sqlDB, writePack(t, "pt-forms", "pt", map[string][]byte{lemmaforms.File: []byte(fx.Index)})); err != nil {
		t.Fatal(err)
	}
	for _, c := range fx.Others {
		got, err := lemmaforms.Others(ctx, sqlDB, "pt", c.Q)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, c.Others) {
			t.Errorf("Others(pt, %q) = %+v, want %+v", c.Q, got, c.Others)
		}
	}
	// Russian rows have no fold: a Russian word asks nothing.
	if _, err := lemmaforms.Import(ctx, sqlDB, writePack(t, "ru-forms", "ru", map[string][]byte{lemmaforms.File: []byte(forms)})); err != nil {
		t.Fatal(err)
	}
	if got, err := lemmaforms.Others(ctx, sqlDB, "ru", "книги"); err != nil || len(got) != 0 {
		t.Errorf("Others(ru) = %v, %v; want none", got, err)
	}
}
