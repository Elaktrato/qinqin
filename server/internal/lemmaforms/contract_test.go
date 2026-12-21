package lemmaforms_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"qinqin/internal/lemmaforms"
)

// formsFixture is docs/contracts/lemma/forms.json.
type formsFixture struct {
	Version  int            `json:"version"`
	Rule     string         `json:"rule"`
	Doc      string         `json:"_doc"`
	Language string         `json:"language"`
	Limits   map[string]int `json:"limits"`
	Keys     []struct {
		Language, Text, Key string
	} `json:"keys"`
	Labels []struct {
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
}

func readFixture(t *testing.T) formsFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/lemma/forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx formsFixture
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&fx); err != nil {
		t.Fatal(err)
	}
	if fx.Version != 1 || fx.Rule != "lemma/forms" || fx.Language != "ru" {
		t.Fatalf("fixture header = %d %q %q", fx.Version, fx.Rule, fx.Language)
	}
	return fx
}

func TestContractFormsLimits(t *testing.T) {
	fx := readFixture(t)
	want := map[string]int{
		"maxFileBytes": lemmaforms.MaxFileBytes, "maxLineBytes": lemmaforms.MaxLineBytes, "maxRows": lemmaforms.MaxRows,
		"maxLemmas": lemmaforms.MaxLemmas, "maxTagSets": lemmaforms.MaxTagSets, "maxFormRunes": lemmaforms.MaxFormRunes,
		"maxStressedRunes": lemmaforms.MaxStressedRunes, "maxPosRunes": lemmaforms.MaxPOSRunes, "maxTags": lemmaforms.MaxTags,
		"maxTagRunes": lemmaforms.MaxTagRunes, "maxLemmasPerKey": lemmaforms.MaxLemmasPerKey,
		"maxReasonLabels": lemmaforms.MaxReasonLabels,
	}
	if len(fx.Limits) != len(want) {
		t.Errorf("limits = %v, want the keys of %v", fx.Limits, want)
	}
	for k, v := range want {
		if fx.Limits[k] != v {
			t.Errorf("limit %s = %d, the engine has %d", k, fx.Limits[k], v)
		}
	}
}

func TestContractFormsKeysAndLabels(t *testing.T) {
	fx := readFixture(t)
	for _, c := range fx.Keys {
		if got := lemmaforms.Key(c.Language, c.Text); got != c.Key {
			t.Errorf("Key(%s, %q) = %q, want %q", c.Language, c.Text, got, c.Key)
		}
	}
	for _, c := range fx.Labels {
		if got := lemmaforms.FormLabel(c.Tags); got != c.Label {
			t.Errorf("FormLabel(%v) = %q, want %q", c.Tags, got, c.Label)
		}
	}
}

func TestContractFormsParse(t *testing.T) {
	fx := readFixture(t)
	for _, c := range append(fx.Parse, struct {
		Name  string `json:"name"`
		File  string `json:"file"`
		Rows  int    `json:"rows"`
		Error bool   `json:"error"`
	}{Name: "the index", File: fx.Index, Rows: strings.Count(fx.Index, "\n")}) {
		rows := 0
		st, err := lemmaforms.Scan(fx.Language, strings.NewReader(c.File), func(lemmaforms.Row) error { rows++; return nil })
		switch {
		case c.Error && err == nil:
			t.Errorf("%s: Scan accepted the file (%d rows)", c.Name, rows)
		case !c.Error && err != nil:
			t.Errorf("%s: Scan: %v", c.Name, err)
		case !c.Error && (rows != c.Rows || st.Rows != c.Rows):
			t.Errorf("%s: %d rows (Stats %d), want %d", c.Name, rows, st.Rows, c.Rows)
		}
	}
}
