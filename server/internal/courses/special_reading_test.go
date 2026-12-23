package courses

import (
	"testing"

	"qinqin/internal/lexicon"
)

// A listed word's named reading must be one the entry has, as written or in its plain form; any other is refused.
func TestHasReading(t *testing.T) {
	e := lexicon.Entry{Readings: []lexicon.Reading{
		{Type: "kana", Value: "あした", Plain: "あした"},
		{Type: "kana", Value: "あす", Plain: "あす"},
	}}
	for _, c := range []struct {
		reading string
		want    bool
	}{{"あす", true}, {"あした", true}, {"かだ", false}} {
		if got := hasReading(e, "ja", c.reading); got != c.want {
			t.Errorf("hasReading(%q) = %v, want %v", c.reading, got, c.want)
		}
	}
}
