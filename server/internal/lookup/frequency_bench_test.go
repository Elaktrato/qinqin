package lookup_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// BenchmarkEntryRanks ranks a batch of 500 entries, the size of one
// frequency-ranks request, against two packs that each hold a row for
// every form and kana reading of the batch.
func BenchmarkEntryRanks(b *testing.B) {
	sqlDB := dbtest.Open(b)
	var first, second strings.Builder
	es := make([]lexicon.Entry, 500)
	for i := range es {
		form, kana := fmt.Sprintf("語%03d", i), fmt.Sprintf("ご%03d", i)
		es[i] = lexicon.Entry{
			Language: "ja", Kind: "word", UK: i%3 == 0,
			Forms:    []lexicon.Form{{Text: form}, {Text: form + "々"}},
			Readings: []lexicon.Reading{{Type: "kana", Value: kana, Plain: kana}},
		}
		fmt.Fprintf(&first, "%s,%s,%d\n%s,,%d\n", form, kana, i+1, kana, i+2)
		fmt.Fprintf(&second, "%s,,%d\n%s々,%s,%d\n", form, 1000-i, form, kana, 900-i)
	}
	for _, p := range []struct{ id, body string }{{"first", first.String()}, {"second", second.String()}} {
		id, body := p.id, p.body
		importPack(b, sqlDB, pack.Manifest{
			ID: id, Name: "Pack " + id, Version: "1", Type: "frequency", Language: "ja",
			License: "CC BY-SA 4.0", Attribution: "test", Format: "freq-csv",
		}, "freq.csv", "term,reading,rank\n"+body)
	}
	s := service(sqlDB)
	ctx := context.Background()
	if _, ranks, err := s.EntryRanks(ctx, "ja", es); err != nil || ranks[1] != 2 {
		b.Fatalf("EntryRanks = %v, %v; want rank 2 for the second entry", ranks, err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, _, err := s.EntryRanks(ctx, "ja", es); err != nil {
			b.Fatal(err)
		}
	}
}
