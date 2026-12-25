package phrasebooks_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/phrasebooks"
)

const contracts = "../../../docs/contracts/phrasebooks/"

// pack.json: the phrasebook files the format accepts and refuses.
func TestPackContract(t *testing.T) {
	b, err := os.ReadFile(contracts + "pack.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []struct {
			Name    string
			Valid   bool
			Phrases int
			File    json.RawMessage
		}
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Cases {
		got, err := phrasebooks.Parse(c.File)
		if c.Valid {
			if err != nil {
				t.Errorf("%s: refused: %v", c.Name, err)
			} else if got.Count() != c.Phrases {
				t.Errorf("%s: %d phrases, want %d", c.Name, got.Count(), c.Phrases)
			}
		}
		if !c.Valid && err == nil {
			t.Errorf("%s: accepted", c.Name)
		}
	}
}

// situations.json lists the situations Parse accepts, in the same order.
func TestSituationsContract(t *testing.T) {
	b, err := os.ReadFile(contracts + "situations.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct{ Situations []string }
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.Situations, phrasebooks.Situations) {
		t.Errorf("situations.json = %v, Situations = %v", f.Situations, phrasebooks.Situations)
	}
}
