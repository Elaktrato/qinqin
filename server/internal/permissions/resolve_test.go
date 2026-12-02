package permissions_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/permissions"
)

const contractDir = "../../../docs/contracts/group-permissions"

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

// TestResolveFixture replays docs/contracts/group-permissions/resolve.json.
func TestResolveFixture(t *testing.T) {
	var f struct {
		Cases []struct {
			Name        string                   `json:"name"`
			ServerAdmin bool                     `json:"serverAdmin"`
			Default     bool                     `json:"default"`
			Groups      []permissions.GroupValue `json:"groups"`
			Expect      permissions.Decision     `json:"expect"`
		} `json:"cases"`
		GroupValue struct {
			Cases []struct {
				Value     string `json:"value"`
				Default   bool   `json:"default"`
				Narrowed  bool   `json:"narrowed"`
				Given     bool   `json:"given"`
				Effective bool   `json:"effective"`
			} `json:"cases"`
		} `json:"groupValue"`
	}
	readContract(t, "resolve.json", &f)
	if len(f.Cases) < 10 || len(f.GroupValue.Cases) < 4 {
		t.Fatalf("fixture too small: %d cases, %d group values", len(f.Cases), len(f.GroupValue.Cases))
	}
	for _, c := range f.Cases {
		if got := permissions.Resolve(c.ServerAdmin, c.Default, c.Groups); got != c.Expect {
			t.Errorf("%s: got %+v, want %+v", c.Name, got, c.Expect)
		}
	}
	for _, c := range f.GroupValue.Cases {
		gv := permissions.GroupValue{Value: c.Value, Narrowed: c.Narrowed}
		if got := permissions.Given(c.Value, c.Default); got != c.Given {
			t.Errorf("given %+v default %v: %v, want %v", gv, c.Default, got, c.Given)
		}
		if got := gv.Grants(c.Default); got != c.Effective {
			t.Errorf("effective %+v default %v: %v, want %v", gv, c.Default, got, c.Effective)
		}
	}
}

// TestKeysMatchTheContract: the shipped keys, their order and built-in
// defaults are keys.json's; reserved names are known as reserved, never as
// keys.
func TestKeysMatchTheContract(t *testing.T) {
	var f struct {
		Keys []struct {
			Key     string `json:"key"`
			Default bool   `json:"default"`
		} `json:"keys"`
		Reserved []struct {
			Key string `json:"key"`
		} `json:"reserved"`
	}
	readContract(t, "keys.json", &f)
	var want []permissions.Key
	for _, k := range f.Keys {
		want = append(want, permissions.Key(k.Key))
		if permissions.BuiltinDefault(permissions.Key(k.Key)) != k.Default {
			t.Errorf("%s: built-in default differs from keys.json", k.Key)
		}
	}
	if got := permissions.Keys(); !slices.Equal(got, want) {
		t.Errorf("keys %v, want %v", got, want)
	}
	for _, r := range f.Reserved {
		if permissions.Known(r.Key) {
			t.Errorf("reserved %s is accepted as a key", r.Key)
		}
		if !permissions.Reserved(r.Key) {
			t.Errorf("reserved %s is not reserved", r.Key)
		}
	}
	if permissions.Known("nonsense") || permissions.Known("") {
		t.Error("unknown names are accepted")
	}
}
