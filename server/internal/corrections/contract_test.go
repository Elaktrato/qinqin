package corrections_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"qinqin/internal/corrections"
	"qinqin/internal/lexicon"
)

func readContract(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/corrections/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

// TestLimitsAndKindsMatchTheContract: api.json's kinds, limits and patch
// examples are the package's.
func TestLimitsAndKindsMatchTheContract(t *testing.T) {
	var api struct {
		Kinds  []string `json:"kinds"`
		Limits struct {
			MaxReason, MaxSource, MaxNote, MaxReadings, MaxReadingText, MaxGlosses, MaxGloss, MaxPos, MaxPosText, MaxExample, MaxWaiting, MaxList int
		} `json:"limits"`
		Patches map[string]corrections.Patch `json:"patches"`
	}
	readContract(t, "api.json", &api)
	if !slices.Equal(api.Kinds, corrections.Kinds) {
		t.Errorf("kinds %v, package %v", api.Kinds, corrections.Kinds)
	}
	l := api.Limits
	want := []int{corrections.MaxReason, corrections.MaxSource, corrections.MaxNote, corrections.MaxReadings, corrections.MaxReadingText,
		corrections.MaxGlosses, corrections.MaxGloss, corrections.MaxPOS, corrections.MaxPOSText, corrections.MaxExample, corrections.MaxWaiting, corrections.MaxList}
	got := []int{l.MaxReason, l.MaxSource, l.MaxNote, l.MaxReadings, l.MaxReadingText, l.MaxGlosses, l.MaxGloss, l.MaxPos, l.MaxPosText, l.MaxExample, l.MaxWaiting, l.MaxList}
	if !slices.Equal(got, want) {
		t.Errorf("limits %v, package %v", got, want)
	}
	for _, k := range corrections.Kinds {
		if _, err := corrections.ValidPatch(k, api.Patches[k]); err != nil {
			t.Errorf("the contract's %s patch: %v", k, err)
		}
	}
}

// TestLayerMatchesTheContract replays rules.json's layer and licence cases.
func TestLayerMatchesTheContract(t *testing.T) {
	var rules struct {
		Pack struct {
			Readings []corrections.ReadingValue `json:"readings"`
			Senses   []struct {
				DictionaryID int64    `json:"dictionaryId"`
				POS          []string `json:"pos"`
				Glosses      []string `json:"glosses"`
			} `json:"senses"`
		} `json:"pack"`
		Layer []struct {
			Name        string `json:"name"`
			Corrections []struct {
				ID      int64             `json:"id"`
				GroupID *int64            `json:"groupId"`
				Kind    string            `json:"kind"`
				Patch   corrections.Patch `json:"patch"`
				Base    corrections.Base  `json:"base"`
			} `json:"corrections"`
			Want struct {
				Reading   string   `json:"reading"`
				Glosses   []string `json:"glosses"`
				Applied   []int64  `json:"applied"`
				Conflicts []int64  `json:"conflicts"`
			} `json:"want"`
		} `json:"layer"`
		License []struct {
			Dictionary string `json:"dictionary"`
			Want       string `json:"want"`
		} `json:"license"`
	}
	readContract(t, "rules.json", &rules)
	e := lexicon.Entry{ID: 1}
	for _, r := range rules.Pack.Readings {
		e.Readings = append(e.Readings, lexicon.Reading{Type: r.Type, Value: r.Value})
	}
	ord := map[int64]int{}
	for _, s := range rules.Pack.Senses {
		e.Senses = append(e.Senses, lexicon.Sense{DictionaryID: s.DictionaryID, Ord: ord[s.DictionaryID], POS: s.POS, Glosses: s.Glosses})
		ord[s.DictionaryID]++
	}
	for _, c := range rules.Layer {
		var list []corrections.Correction
		for _, x := range c.Corrections {
			list = append(list, corrections.Correction{ID: x.ID, GroupID: x.GroupID, Kind: x.Kind, Patch: x.Patch, Base: x.Base})
		}
		out, applied, conflicts := corrections.Apply(e, list)
		var glosses []string
		for _, s := range out.Senses {
			glosses = append(glosses, s.Glosses[0])
		}
		ids := []int64{}
		for _, a := range applied {
			ids = append(ids, a.ID)
		}
		if conflicts == nil {
			conflicts = []int64{}
		}
		if out.Readings[0].Value != c.Want.Reading || !reflect.DeepEqual(glosses, c.Want.Glosses) || !slices.Equal(ids, c.Want.Applied) || !slices.Equal(conflicts, c.Want.Conflicts) {
			t.Errorf("%s: reading %q glosses %v applied %v conflicts %v, want %+v", c.Name, out.Readings[0].Value, glosses, ids, conflicts, c.Want)
		}
	}
	for _, c := range rules.License {
		if got := corrections.LicenseFor(c.Dictionary); got != c.Want {
			t.Errorf("LicenseFor(%q) = %q, want %q", c.Dictionary, got, c.Want)
		}
	}
}
