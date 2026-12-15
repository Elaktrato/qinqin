package lookup_test

import (
	"context"
	"reflect"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// lookupEach looks up every position of text in order, the way
// segmentation does: one request budget of budget units (< 0: none), one
// cache, Prefetch first when prefetch.
func lookupEach(t *testing.T, s lookup.Service, language, text string, budget int, prefetch bool) [][]lookup.Result {
	t.Helper()
	ctx := context.Background()
	l := lookup.LangOf(language)
	if budget >= 0 {
		l.Budget = lookup.NewBudget(budget)
	}
	l.Cache = lookup.NewCache()
	if prefetch {
		if err := s.Prefetch(ctx, l, text); err != nil {
			t.Fatal(err)
		}
	}
	runes := []rune(text)
	out := make([][]lookup.Result, len(runes))
	for i := range runes {
		rs, err := s.LookupIn(ctx, l, string(runes[i:min(i+lookup.MaxWindowRunes, len(runes))]), 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = rs
	}
	return out
}

// Prefetch changes no lookup, whatever is left of the request budget: it
// builds the probes on a copy of the budget, drawn in text order, so a
// budget spent midway still leaves the rest of the text matched exactly.
func TestPrefetchKeepsEveryLookup(t *testing.T) {
	s := jaService(t, true)
	text := "宿題をしている。勉強した事がある。話したり、いる、スる。下にある琴を話しました"
	// The whole text takes about 30,000 units: the budgets run out at the
	// start, a third of the way, two thirds of the way, near the end, never.
	for _, budget := range []int{-1, 0, 1, 40, 1000, 10_000, 20_000, 29_000, lookup.MaxRequestWork} {
		want := lookupEach(t, s, "ja", text, budget, false)
		got := lookupEach(t, s, "ja", text, budget, true)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("budget %d: the prefetched lookups differ", budget)
		}
	}
}

// Retired entries (an uninstalled dictionary's words) stay out after a
// prefetch as without it; a never-sensed character stays in.
func TestPrefetchKeepsRetiredEntriesOut(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importCedict(t, sqlDB)
	importPack(t, sqlDB, pack.Manifest{
		ID: "zh-extra", Name: "zh extra", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", `{"entries": [{"written": "学习", "kind": "word", "readings": [{"type": "pinyin", "value": "xué xí"}], "glosses": ["to study (extra)"]}]}`)
	importPack(t, sqlDB, pack.Manifest{
		ID: "unihan", Name: "Unihan", Version: "1", Type: "dictionary", Language: "zh",
		License: "Unicode License v3", Attribution: "Unicode", Format: "unihan",
	}, "dictionary.txt", "U+5B57\tkRSUnicode\t39.3\n")
	var cedictID int64
	if err := sqlDB.QueryRow(`SELECT id FROM dictionaries WHERE pack_id = 'cedict-test'`).Scan(&cedictID); err != nil {
		t.Fatal(err)
	}
	if err := dict.Uninstall(context.Background(), sqlDB, cedictID); err != nil {
		t.Fatal(err)
	}
	s := service(sqlDB)
	text := "你好，我学习汉字。學習"
	want := lookupEach(t, s, "zh", text, lookup.MaxRequestWork, false)
	got := lookupEach(t, s, "zh", text, lookup.MaxRequestWork, true)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the prefetched lookups differ:\n got %v\nwant %v", got, want)
	}
	if n := len(want[7]); n == 0 {
		t.Errorf("字 has no result, want the Unihan character")
	}
}
