package journal

import (
	"encoding/json"
	"os"
	"testing"
)

// docs/contracts/journal/watch-out.json (#375): which annotations of an
// entry's current review take part in the watch-out line.
func TestWatchOutCorrectionsContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/journal/watch-out.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Limits struct {
			Items int `json:"items"`
		} `json:"limits"`
		Corrections []struct {
			Name        string     `json:"name"`
			Annotation  Annotation `json:"annotation"`
			NotMistakes []string   `json:"notMistakes"`
			Counts      bool       `json:"counts"`
		} `json:"corrections"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Limits.Items != WatchOutItems {
		t.Errorf("WatchOutItems = %d, the fixture says %d", WatchOutItems, fx.Limits.Items)
	}
	if len(fx.Corrections) < 6 {
		t.Fatalf("corrections = %d", len(fx.Corrections))
	}
	for _, c := range fx.Corrections {
		if got := CountsForWatchOut(c.Annotation, c.NotMistakes); got != c.Counts {
			t.Errorf("%s: counts = %v, want %v", c.Name, got, c.Counts)
		}
	}
}
