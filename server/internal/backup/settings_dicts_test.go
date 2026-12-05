package backup

import (
	"encoding/json"
	"slices"
	"testing"
)

// The export names every dictionary a workspace's settings refer to in refs/dictionaries.json, so a restore can map
// the person's order, names and lookup switch (#397) like hiddenDictionaries.
func TestSettingsDictionaryIDs(t *testing.T) {
	got := settingsDictionaryIDs(json.RawMessage(`{"hiddenDictionaries":[1,-2],"dictionaryOrder":[3,"4",5],` +
		`"lookupHiddenDictionaries":[6],"dictionaryNames":{"7":"Mine","x":"no","0":"no"},"theme":"x"}`))
	slices.Sort(got)
	if want := []int64{1, 3, 5, 6, 7}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
	if got := settingsDictionaryIDs(json.RawMessage(`{"dictionaryOrder":"3","dictionaryNames":["a"]}`)); len(got) != 0 {
		t.Errorf("malformed keys gave %v", got)
	}
}
