package freq_test

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"qinqin/internal/freq"
)

// randomRows draws n rows over a few packs, terms and readings, with
// small ranks so that equal ranks and repeated (pack, term) rows are
// common.
func randomRows(rnd *rand.Rand, n int) []freq.Row {
	rows := make([]freq.Row, n)
	for i := range rows {
		pack := rnd.Int64N(4) + 1
		reading := ""
		if rnd.IntN(2) == 0 {
			reading = fmt.Sprintf("r%d", rnd.IntN(3))
		}
		rows[i] = freq.Row{
			PackID: pack, PackName: fmt.Sprintf("Pack %d", pack),
			Term: fmt.Sprintf("t%d", rnd.IntN(8)), Reading: reading,
			Display: fmt.Sprintf("row %d", i), Rank: rnd.IntN(5) + 1,
		}
	}
	return rows
}

func randomPick(rnd *rand.Rand, prefix string, values, most int) []string {
	out := make([]string, rnd.IntN(most+1))
	for i := range out {
		out[i] = fmt.Sprintf("%s%d", prefix, rnd.IntN(values))
	}
	return out
}

// referenceBestHits is BestHits as first written, one scan of all rows
// per call: the behaviour both BestHits and RowIndex.BestHits keep.
func referenceBestHits(rows []freq.Row, terms, readings []string) []freq.Hit {
	var (
		order []int64
		best  = map[int64]*freq.Row{}
		seen  = map[int64]bool{}
	)
	for i := range rows {
		r := &rows[i]
		if !slices.Contains(terms, r.Term) {
			continue
		}
		if !seen[r.PackID] {
			seen[r.PackID] = true
			order = append(order, r.PackID)
		}
		if len(readings) > 0 && r.Reading != "" && !slices.Contains(readings, r.Reading) {
			continue
		}
		if b := best[r.PackID]; b == nil || r.Rank < b.Rank {
			best[r.PackID] = r
		}
	}
	var out []freq.Hit
	for _, id := range order {
		if b := best[id]; b != nil {
			out = append(out, freq.Hit{PackID: b.PackID, PackName: b.PackName, Rank: b.Rank, Display: b.Display})
		}
	}
	return out
}

// TestRowIndexBestHitsMatchesBestHits: BestHits and matching through a
// RowIndex both give exactly what the reference scan gives — the same
// packs in the same order and, on equal ranks, the same (earlier) row —
// for random rows, term groups with repeated and missing terms, and
// reading filters.
func TestRowIndexBestHitsMatchesBestHits(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		rows := randomRows(rnd, rnd.IntN(40))
		index := freq.IndexRows(rows)
		for range 10 {
			terms := randomPick(rnd, "t", 10, 4)
			readings := randomPick(rnd, "r", 4, 3)
			want := referenceBestHits(rows, terms, readings)
			if got := freq.BestHits(rows, terms, readings); !reflect.DeepEqual(got, want) {
				t.Fatalf("BestHits(%q, %q) over %+v:\ngot  %+v\nwant %+v", terms, readings, rows, got, want)
			}
			if got := index.BestHits(terms, readings); !reflect.DeepEqual(got, want) {
				t.Fatalf("RowIndex.BestHits(%q, %q) over %+v:\ngot  %+v\nwant %+v", terms, readings, rows, got, want)
			}
		}
	}
}

func TestRowIndexBestHitsTies(t *testing.T) {
	rows := []freq.Row{
		{PackID: 2, PackName: "B", Term: "b", Display: "b first", Rank: 5},
		{PackID: 1, PackName: "A", Term: "a", Display: "a first", Rank: 3},
		{PackID: 1, PackName: "A", Term: "b", Display: "b tie", Rank: 3},
		{PackID: 2, PackName: "B", Term: "a", Reading: "x", Display: "other reading", Rank: 1},
		{PackID: 3, PackName: "C", Term: "a", Reading: "x", Display: "only other reading", Rank: 1},
	}
	want := []freq.Hit{
		{PackID: 2, PackName: "B", Rank: 5, Display: "b first"},
		{PackID: 1, PackName: "A", Rank: 3, Display: "a first"},
	}
	terms, readings := []string{"a", "b", "a"}, []string{"y"}
	if got := freq.BestHits(rows, terms, readings); !reflect.DeepEqual(got, want) {
		t.Errorf("BestHits = %+v, want %+v (pack order of first rows, earlier row on a tie, pack C with only another reading left out)", got, want)
	}
	if got := freq.IndexRows(rows).BestHits(terms, readings); !reflect.DeepEqual(got, want) {
		t.Errorf("RowIndex.BestHits = %+v, want %+v (pack order of first rows, earlier row on a tie, pack C with only another reading left out)", got, want)
	}
}

// BenchmarkBestHits matches 500 two-term groups against the rows of all
// of them, the shape of one frequency-ranks batch: Scan is BestHits over
// every row per group, Index goes through a RowIndex.
func BenchmarkBestHits(b *testing.B) {
	var rows []freq.Row
	groups := make([][]string, 500)
	for i := range groups {
		groups[i] = []string{fmt.Sprintf("form%d", i), fmt.Sprintf("kana%d", i)}
	}
	for pack := int64(1); pack <= 2; pack++ {
		for i, g := range groups {
			for _, term := range g {
				rows = append(rows, freq.Row{PackID: pack, PackName: "Pack", Term: term, Reading: "r", Rank: i + 1})
			}
		}
	}
	readings := []string{"r", "s"}
	b.Run("Scan", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for _, g := range groups {
				freq.BestHits(rows, g, readings)
			}
		}
	})
	b.Run("Index", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			index := freq.IndexRows(rows)
			for _, g := range groups {
				index.BestHits(g, readings)
			}
		}
	})
}
