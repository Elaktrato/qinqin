package socialmilestones_test

import (
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/socialmilestones"
)

// docs/contracts/milestones/community.json: its families and caps are the package's.
func TestContractFamiliesAndCaps(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/milestones/community.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Families []struct {
			Family string `json:"family"`
			Cap    int    `json:"cap"`
		} `json:"families"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Families) != len(socialmilestones.Families) {
		t.Fatalf("families %v, package %v", f.Families, socialmilestones.Families)
	}
	for i, fam := range f.Families {
		if fam.Family != socialmilestones.Families[i] || fam.Cap != socialmilestones.Caps[fam.Family] {
			t.Errorf("family %d: contract %v, package %s cap %d", i, fam, socialmilestones.Families[i], socialmilestones.Caps[socialmilestones.Families[i]])
		}
	}
}
