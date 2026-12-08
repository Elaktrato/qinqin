package pitch_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"qinqin/internal/pitch"
)

func load(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/pitch/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatal(err)
	}
}

func TestMoraeFollowTheContract(t *testing.T) {
	var f struct {
		Cases []struct {
			Reading string   `json:"reading"`
			Morae   []string `json:"morae"`
			Key     string   `json:"key"`
		} `json:"cases"`
		Invalid []string `json:"invalid"`
	}
	load(t, "morae.json", &f)
	if len(f.Cases) == 0 || len(f.Invalid) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Cases {
		got, ok := pitch.Morae(c.Reading)
		if !ok || !reflect.DeepEqual(got, c.Morae) {
			t.Errorf("Morae(%q) = %q, %v; want %q", c.Reading, got, ok, c.Morae)
		}
		if k := pitch.Key(c.Reading); k != c.Key {
			t.Errorf("Key(%q) = %q, want %q", c.Reading, k, c.Key)
		}
	}
	for _, r := range f.Invalid {
		if got, ok := pitch.Morae(r); ok {
			t.Errorf("Morae(%q) = %q, want invalid", r, got)
		}
	}
}

func TestPatternsFollowTheContract(t *testing.T) {
	var f struct {
		Cases []struct {
			Morae, Downstep int
			Kind, Pattern   string
		} `json:"cases"`
		Invalid []struct{ Morae, Downstep int } `json:"invalid"`
	}
	load(t, "patterns.json", &f)
	if len(f.Cases) == 0 || len(f.Invalid) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Cases {
		p, k, ok := pitch.Pattern(c.Morae, c.Downstep)
		if !ok || p != c.Pattern || k != c.Kind {
			t.Errorf("Pattern(%d, %d) = %q %q %v; want %q %q", c.Morae, c.Downstep, p, k, ok, c.Pattern, c.Kind)
		}
	}
	for _, c := range f.Invalid {
		if p, k, ok := pitch.Pattern(c.Morae, c.Downstep); ok {
			t.Errorf("Pattern(%d, %d) = %q %q, want invalid", c.Morae, c.Downstep, p, k)
		}
	}
}

func TestAccentsFollowTheContract(t *testing.T) {
	var f struct {
		Cases []struct {
			Text      string         `json:"text"`
			Accents   []pitch.Accent `json:"accents"`
			Canonical string         `json:"canonical"`
		} `json:"cases"`
		Invalid []string `json:"invalid"`
	}
	load(t, "accents.json", &f)
	if len(f.Cases) == 0 || len(f.Invalid) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Cases {
		got, err := pitch.ParseAccents(c.Text)
		if err != nil || !reflect.DeepEqual(got, c.Accents) {
			t.Errorf("ParseAccents(%q) = %+v, %v; want %+v", c.Text, got, err, c.Accents)
			continue
		}
		if s := pitch.FormatAccents(got); s != c.Canonical {
			t.Errorf("FormatAccents(%q) = %q, want %q", c.Text, s, c.Canonical)
		}
	}
	for _, s := range f.Invalid {
		if got, err := pitch.ParseAccents(s); err == nil {
			t.Errorf("ParseAccents(%q) = %+v, want an error", s, got)
		}
	}
}
