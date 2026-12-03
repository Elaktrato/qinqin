package libraryshare_test

import (
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/library"
	"qinqin/internal/libraryshare"
)

// TestLimitsMatchTheContract: docs/contracts/library-sharing/api.json's
// limits and linked source are the store's.
func TestLimitsMatchTheContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/library-sharing/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		LinkedSource string `json:"linkedSource"`
		Limits       struct {
			MaxGroups     int `json:"maxGroups"`
			MaxHighlights int `json:"maxHighlights"`
		} `json:"limits"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if f.Limits.MaxGroups != libraryshare.MaxGroups || f.Limits.MaxHighlights != libraryshare.MaxHighlights {
		t.Errorf("limits %+v differ from the store's", f.Limits)
	}
	if f.LinkedSource != library.SourceShared {
		t.Errorf("linkedSource %q, store %q", f.LinkedSource, library.SourceShared)
	}
}
