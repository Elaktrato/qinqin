package defaults_test

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"qinqin/internal/defaults"
)

const contractDir = "../../../docs/contracts/defaults"

func readContract(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(contractDir + "/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func canonical(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return defaults.Canonical(b)
}

func mustParse(t *testing.T, raw json.RawMessage) defaults.Profile {
	t.Helper()
	p, err := defaults.Parse(raw)
	if err != nil {
		t.Fatalf("parse %s: %v", raw, err)
	}
	return p
}

// TestProfileFixture replays docs/contracts/defaults/profile.json.
func TestProfileFixture(t *testing.T) {
	var f struct {
		Cases []struct {
			Name   string          `json:"name"`
			Raw    json.RawMessage `json:"raw"`
			OK     bool            `json:"ok"`
			Expect json.RawMessage `json:"expect"`
			Error  string          `json:"error"`
		} `json:"cases"`
	}
	readContract(t, "profile.json", &f)
	if len(f.Cases) < 20 {
		t.Fatalf("fixture too small: %d cases", len(f.Cases))
	}
	for _, c := range f.Cases {
		p, err := defaults.Parse(c.Raw)
		if !c.OK {
			var pe *defaults.ProfileError
			if !errors.As(err, &pe) || pe.Code != c.Error {
				t.Errorf("%s: got %v, want error %s", c.Name, err, c.Error)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		if got, want := canonical(t, p), defaults.Canonical(c.Expect); got != want {
			t.Errorf("%s:\n got %s\nwant %s", c.Name, got, want)
		}
	}
}

// TestPrecedenceFixture replays docs/contracts/defaults/precedence.json.
func TestPrecedenceFixture(t *testing.T) {
	var f struct {
		Cases []struct {
			Name     string            `json:"name"`
			Profiles []json.RawMessage `json:"profiles"`
			Expect   json.RawMessage   `json:"expect"`
		} `json:"cases"`
	}
	readContract(t, "precedence.json", &f)
	if len(f.Cases) < 6 {
		t.Fatalf("fixture too small: %d cases", len(f.Cases))
	}
	for _, c := range f.Cases {
		var ps []defaults.Profile
		for _, raw := range c.Profiles {
			ps = append(ps, mustParse(t, raw))
		}
		if got, want := canonical(t, defaults.Merge(ps...)), defaults.Canonical(c.Expect); got != want {
			t.Errorf("%s:\n got %s\nwant %s", c.Name, got, want)
		}
	}
}

// TestApplyFixture replays docs/contracts/defaults/apply.json.
func TestApplyFixture(t *testing.T) {
	var f struct {
		Cases []struct {
			Name    string           `json:"name"`
			Today   string           `json:"today"`
			Fields  []string         `json:"fields"`
			Profile json.RawMessage  `json:"profile"`
			State   defaults.State   `json:"state"`
			Expect  []defaults.Write `json:"expect"`
		} `json:"cases"`
	}
	readContract(t, "apply.json", &f)
	if len(f.Cases) < 8 {
		t.Fatalf("fixture too small: %d cases", len(f.Cases))
	}
	for _, c := range f.Cases {
		got := defaults.Plan(mustParse(t, c.Profile), c.State, c.Fields, c.Today)
		if len(got) != len(c.Expect) {
			t.Errorf("%s: %d writes, want %d: %+v", c.Name, len(got), len(c.Expect), got)
			continue
		}
		for i, w := range got {
			e := c.Expect[i]
			if w.Kind != e.Kind || w.Target != e.Target || w.WorkspaceID != e.WorkspaceID || w.Key != e.Key ||
				w.Language != e.Language || w.Name != e.Name || w.Replace != e.Replace ||
				defaults.Canonical(w.Value) != defaults.Canonical(e.Value) {
				t.Errorf("%s: write %d:\n got %+v %s\nwant %+v %s", c.Name, i, w, w.Value, e, e.Value)
			}
		}
	}
}
