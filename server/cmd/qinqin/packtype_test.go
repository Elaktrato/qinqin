package main

import (
	"testing"

	"qinqin/internal/pack"
)

// Seed imports in the pack-type table's order. (The licence check reads
// every registry of pack.All itself: doctor.FindStaleTerms, #172.)
func TestSeedCoversEveryPackType(t *testing.T) {
	for i, d := range pack.All {
		if importRank(d.Type) != i {
			t.Errorf("%s: import rank %d, want %d", d.Type, importRank(d.Type), i)
		}
	}
}
