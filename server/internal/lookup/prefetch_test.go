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
// cache, Prefetch first when prefetch. left is what is left of the budget
// at the end (-1: none). Every probe Prefetch remembered is taken out of
// the cache by the lookup that uses it.
func lookupEach(t *testing.T, s lookup.Service, language, text string, budget int, prefetch bool) (out [][]lookup.Result, left int) {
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
	out = make([][]lookup.Result, len(runes))
	for i := range runes {
		// The window is cut out of the text: whether it starts a sentence is the text's.
		at := l
		at.StartKnown, at.SentenceStart = true, lookup.AtSentenceStart(runes, i)
		rs, err := s.LookupIn(ctx, at, string(runes[i:min(i+lookup.MaxWindowRunes, len(runes))]), 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = rs
	}
	if n := lookup.RememberedProbes(l.Cache); n != 0 {
		t.Errorf("%d windows' probes still remembered after every position was looked up, want 0", n)
	}
	left = -1
	if l.Budget != nil {
		left = l.Budget.Left()
	}
	return out, left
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
		want, wantLeft := lookupEach(t, s, "ja", text, budget, false)
		got, gotLeft := lookupEach(t, s, "ja", text, budget, true)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("budget %d: the prefetched lookups differ", budget)
		}
		if gotLeft != wantLeft {
			t.Errorf("budget %d: %d units left after the prefetched lookups, want %d", budget, gotLeft, wantLeft)
		}
		// The budgets in between really run out midway; the whole request
		// budget does not.
		if budget == 10_000 && wantLeft != 0 {
			t.Errorf("budget 10,000: %d units left, want it spent midway", wantLeft)
		}
		if budget == lookup.MaxRequestWork && wantLeft <= 0 {
			t.Errorf("request budget: %d units left, want some", wantLeft)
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
	// The fixture has a retired entry the text meets: 你好, now without
	// an active sense.
	hits, err := s.Lexicon.ByForm(context.Background(), "zh", []string{"你好"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits["你好"]) == 0 || len(hits["你好"][0].Senses) != 0 {
		t.Fatalf("你好 = %+v, want an entry without an active sense", hits["你好"])
	}
	text := "你好，我学习汉字。學習"
	want, _ := lookupEach(t, s, "zh", text, lookup.MaxRequestWork, false)
	got, _ := lookupEach(t, s, "zh", text, lookup.MaxRequestWork, true)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the prefetched lookups differ:\n got %v\nwant %v", got, want)
	}
	if n := len(want[7]); n == 0 {
		t.Errorf("字 has no result, want the Unihan character")
	}
	for _, r := range want[0] {
		if r.Term == "你好" || r.Term == "你" {
			t.Errorf("你好 results include the retired %s", r.Term)
		}
	}

	// Past a statement's 500 keys: the retired entries and the dictionary
	// names placed after unknown ids are still found.
	ctx := context.Background()
	var ids []int64
	for i := range 1200 {
		ids = append(ids, -int64(i)-1)
	}
	ids = append(ids, hits["你好"][0].ID)
	retired, err := lookup.RetiredAmong(ctx, s, ids)
	if err != nil {
		t.Fatal(err)
	}
	if len(retired) != 1 || !retired[hits["你好"][0].ID] {
		t.Errorf("retired = %v, want only 你好 (%d)", retired, hits["你好"][0].ID)
	}
	names, err := lookup.LoadNames(ctx, s, append(ids[:1200:1200], cedictID))
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[cedictID] != "CC-CEDICT test" {
		t.Errorf("names = %v, want only CC-CEDICT test (%d)", names, cedictID)
	}
}
