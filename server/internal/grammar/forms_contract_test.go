package grammar_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"qinqin/internal/grammar"
)

// watchOutFixture is docs/contracts/journal/watch-out.json (#375).
type watchOutFixture struct {
	Limits struct {
		Items        int            `json:"items"`
		MinFormRunes map[string]int `json:"minFormRunes"`
	} `json:"limits"`
	Forms []struct {
		Language string     `json:"language"`
		Title    string     `json:"title"`
		Forms    [][]string `json:"forms"`
	} `json:"forms"`
	Matches []struct {
		Name       string               `json:"name"`
		Language   string               `json:"language"`
		Points     []grammar.PointTitle `json:"points"`
		Quote      string               `json:"quote"`
		Correction string               `json:"correction"`
		Want       []string             `json:"want"`
	} `json:"matches"`
}

func readWatchOut(t *testing.T) watchOutFixture {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "journal", "watch-out.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f watchOutFixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Forms) == 0 || len(f.Matches) == 0 {
		t.Fatal("the fixture has no cases")
	}
	return f
}

func TestWatchOutFormsContract(t *testing.T) {
	f := readWatchOut(t)
	if len(f.Limits.MinFormRunes) == 0 {
		t.Fatal("the fixture names no minFormRunes")
	}
	for language, n := range f.Limits.MinFormRunes {
		if got := grammar.MinFormRunes(language); got != n {
			t.Errorf("MinFormRunes(%s) = %d, the fixture says %d", language, got, n)
		}
	}
	for _, c := range f.Forms {
		got := grammar.Forms(c.Title, c.Language)
		if got == nil {
			got = [][]string{}
		}
		if !reflect.DeepEqual(got, c.Forms) {
			t.Errorf("Forms(%q, %s) = %q, want %q", c.Title, c.Language, got, c.Forms)
		}
	}
}

func TestWatchOutMatchesContract(t *testing.T) {
	for _, c := range readWatchOut(t).Matches {
		got := grammar.NewFormIndex(c.Language, c.Points).Match(c.Quote, c.Correction)
		if got == nil {
			got = []string{}
		}
		if !reflect.DeepEqual(got, c.Want) {
			t.Errorf("%s: Match(%q, %q) = %q, want %q", c.Name, c.Quote, c.Correction, got, c.Want)
		}
	}
}
