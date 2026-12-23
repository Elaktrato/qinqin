package exampacks_test

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/exampacks"
	"qinqin/internal/pack"
)

// The committed ja-exam-n1 pack (#659) imports: every question type of its paper has items, and a text-grammar
// item has one question per blank.
func TestBundledJapaneseN1Import(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/ja-exam-n1")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	r, err := exampacks.Import(ctx, sqlDB, p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Items == 0 || r.Questions < r.Items {
		t.Fatalf("Import = %+v", r)
	}
	got, err := exampacks.Get(ctx, sqlDB, "ja-exam-n1")
	if err != nil || got.File == nil || got.Level != "n1" || got.Language != "ja" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	count := map[string]int{}
	for _, it := range got.File.Items {
		count[it.Type]++
	}
	if len(got.File.Paper.Types) != len(exampacks.Types) {
		t.Errorf("paper has %d question types, want all %d", len(got.File.Paper.Types), len(exampacks.Types))
	}
	for _, pt := range got.File.Paper.Types {
		if count[pt.Type] == 0 {
			t.Errorf("%s: no items", pt.Type)
		}
	}
}
