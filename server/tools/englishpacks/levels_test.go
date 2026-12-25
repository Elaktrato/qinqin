package main

import (
	"encoding/json"
	"os"
	"testing"

	"qinqin/tools/internal/packkit"
)

// TestCommittedLevelsPlacements: the committed placements file reads cleanly, and the bundled en-levels holds exactly
// its words at its levels.
func TestCommittedLevelsPlacements(t *testing.T) {
	f, err := os.Open("levels-placements.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ps, err := packkit.ReadPlacements(f, "levels-placements.tsv")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, p := range ps {
		want[p.Word] = packkit.LevelDeckNames[p.Level]
	}
	b, err := os.ReadFile("../../../plugins/data/en-levels/levels.json")
	if err != nil {
		t.Fatal(err)
	}
	var lf struct {
		Levels []struct {
			Name    string
			Entries []packkit.LevelsEntry
		}
	}
	if err := json.Unmarshal(b, &lf); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, lv := range lf.Levels {
		for _, e := range lv.Entries {
			if prev, ok := got[e.Form]; ok {
				t.Errorf("%s is in en-levels twice (%s and %s)", e.Form, prev, lv.Name)
			}
			got[e.Form] = lv.Name
		}
	}
	if len(got) != len(want) {
		t.Errorf("en-levels holds %d words, levels-placements.tsv %d: rebuild the pack (go run ./tools/englishpacks levels)", len(got), len(want))
	}
	for w, lv := range want {
		if got[w] != lv {
			t.Errorf("%s: en-levels has %q, levels-placements.tsv %q: rebuild the pack", w, got[w], lv)
		}
	}
}
