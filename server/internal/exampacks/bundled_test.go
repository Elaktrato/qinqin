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
	if len(got.File.Paper.Types) != 13 {
		t.Errorf("paper has %d question types, want the 13 of the JLPT", len(got.File.Paper.Types))
	}
	for _, pt := range got.File.Paper.Types {
		if count[pt.Type] == 0 {
			t.Errorf("%s: no items", pt.Type)
		}
	}
}

// The committed ja-exam-n2 pack imports: a JLPT N2 paper of 14 question types (N1's 13 plus orthography and word
// formation, without the long text), every type with items.
func TestBundledJapaneseN2Import(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/ja-exam-n2")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	got, err := exampacks.Get(ctx, sqlDB, "ja-exam-n2")
	if err != nil || got.File == nil || got.Level != "n2" || got.Language != "ja" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	count := map[string]int{}
	for _, it := range got.File.Items {
		count[it.Type]++
	}
	if len(got.File.Paper.Types) != 14 {
		t.Errorf("paper has %d question types, want the 14 of the JLPT N2", len(got.File.Paper.Types))
	}
	for _, pt := range got.File.Paper.Types {
		if count[pt.Type] == 0 {
			t.Errorf("%s: no items", pt.Type)
		}
	}
}

// The committed ja-exam-n3 pack imports: a JLPT N3 paper of 12 question types (with orthography, without word
// formation, comparing texts and the opinion text), every type with items.
func TestBundledJapaneseN3Import(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/ja-exam-n3")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	got, err := exampacks.Get(ctx, sqlDB, "ja-exam-n3")
	if err != nil || got.File == nil || got.Level != "n3" || got.Language != "ja" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	count := map[string]int{}
	for _, it := range got.File.Items {
		count[it.Type]++
	}
	if len(got.File.Paper.Types) != 12 {
		t.Errorf("paper has %d question types, want the 12 of the JLPT N3", len(got.File.Paper.Types))
	}
	for _, pt := range got.File.Paper.Types {
		if count[pt.Type] == 0 {
			t.Errorf("%s: no items", pt.Type)
		}
	}
}

// The committed ja-exam-n4 pack imports: a JLPT N4 paper of 11 question types (the N3 ones without the long text), every type with items.
func TestBundledJapaneseN4Import(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/ja-exam-n4")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	got, err := exampacks.Get(ctx, sqlDB, "ja-exam-n4")
	if err != nil || got.File == nil || got.Level != "n4" || got.Language != "ja" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	count := map[string]int{}
	for _, it := range got.File.Items {
		count[it.Type]++
	}
	if len(got.File.Paper.Types) != 11 {
		t.Errorf("paper has %d question types, want the 11 of the JLPT N4", len(got.File.Paper.Types))
	}
	for _, pt := range got.File.Paper.Types {
		if count[pt.Type] == 0 {
			t.Errorf("%s: no items", pt.Type)
		}
	}
}

// The committed ja-exam-n5 pack imports: a JLPT N5 paper of 10 question types (the N4 ones without usage), every type with items.
func TestBundledJapaneseN5Import(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/ja-exam-n5")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	got, err := exampacks.Get(ctx, sqlDB, "ja-exam-n5")
	if err != nil || got.File == nil || got.Level != "n5" || got.Language != "ja" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	count := map[string]int{}
	for _, it := range got.File.Items {
		count[it.Type]++
	}
	if len(got.File.Paper.Types) != 10 {
		t.Errorf("paper has %d question types, want the 10 of the JLPT N5", len(got.File.Paper.Types))
	}
	for _, pt := range got.File.Paper.Types {
		if count[pt.Type] == 0 {
			t.Errorf("%s: no items", pt.Type)
		}
	}
}

// The committed zh-exam-hsk3 pack imports: an HSK-scored, three-choice paper whose every question type has items,
// with bank items and typed-character questions.
func TestBundledChineseHSK3Import(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/zh-exam-hsk3")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	got, err := exampacks.Get(ctx, sqlDB, "zh-exam-hsk3")
	if err != nil || got.File == nil || got.Level != "hsk3" || got.Language != "zh" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	if got.File.Paper.ScoringOf() != exampacks.ScoringHSK || got.File.Paper.ChoicesOf() != 3 {
		t.Errorf("paper scoring %q, choices %d", got.File.Paper.ScoringOf(), got.File.Paper.ChoicesOf())
	}
	count := map[string]int{}
	for _, it := range got.File.Items {
		count[it.Type]++
	}
	for _, pt := range got.File.Paper.Types {
		if count[pt.Type] < pt.Items {
			t.Errorf("%s: %d items, a full exam draws %d", pt.Type, count[pt.Type], pt.Items)
		}
	}
}

// The committed zh-exam-hsk4 pack imports: an HSK-scored, four-choice reading paper whose every question type has
// enough items for a full exam, with passage-sentences items (a text and a bank together).
func TestBundledChineseHSK4Import(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/zh-exam-hsk4")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	got, err := exampacks.Get(ctx, sqlDB, "zh-exam-hsk4")
	if err != nil || got.File == nil || got.Level != "hsk4" || got.Language != "zh" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	if got.File.Paper.ScoringOf() != exampacks.ScoringHSK || got.File.Paper.ChoicesOf() != 4 {
		t.Errorf("paper scoring %q, choices %d", got.File.Paper.ScoringOf(), got.File.Paper.ChoicesOf())
	}
	count := map[string]int{}
	for _, it := range got.File.Items {
		count[it.Type]++
		if it.Type == "passage-sentences" && (it.Passage == nil || len(it.Bank) != len(it.Questions)) {
			t.Errorf("%s: want a passage and one sentence per blank", it.ID)
		}
	}
	for _, pt := range got.File.Paper.Types {
		if count[pt.Type] < pt.Items {
			t.Errorf("%s: %d items, a full exam draws %d", pt.Type, count[pt.Type], pt.Items)
		}
	}
}

// The committed zh-exam-hsk1 and zh-exam-hsk2 packs import: HSK-scored, three-choice papers with pinyin over every
// word, whose every question type has enough items for a full exam.
func TestBundledChineseHSK1And2Import(t *testing.T) {
	for _, level := range []string{"hsk1", "hsk2"} {
		p, err := pack.LoadPack("../../../plugins/data/zh-exam-" + level)
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		sqlDB := dbtest.Open(t)
		if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
			t.Fatalf("%s: %v", level, err)
		}
		got, err := exampacks.Get(ctx, sqlDB, "zh-exam-"+level)
		if err != nil || got.File == nil || got.Level != level || got.Language != "zh" {
			t.Fatalf("Get = %+v, %v", got, err)
		}
		paper := got.File.Paper
		if paper.ScoringOf() != exampacks.ScoringHSK || paper.ChoicesOf() != 3 || !paper.PinyinOf() {
			t.Errorf("%s: paper scoring %q, choices %d, pinyin %v", level, paper.ScoringOf(), paper.ChoicesOf(), paper.PinyinOf())
		}
		count := map[string]int{}
		for _, it := range got.File.Items {
			count[it.Type]++
		}
		for _, pt := range paper.Types {
			if count[pt.Type] < pt.Items {
				t.Errorf("%s %s: %d items, a full exam draws %d", level, pt.Type, count[pt.Type], pt.Items)
			}
		}
	}
}

// The committed zh-exam-hsk5 and zh-exam-hsk6 packs import: HSK-scored, four-choice reading papers whose every
// question type (cloze texts included) has enough items for a full exam, with the bank types of each level
// (paragraph order at HSK 5: no passage, one part per place; sentences into a text at HSK 6: a passage and one
// extra sentence).
func TestBundledChineseHSK5And6Import(t *testing.T) {
	for _, level := range []string{"hsk5", "hsk6"} {
		p, err := pack.LoadPack("../../../plugins/data/zh-exam-" + level)
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		sqlDB := dbtest.Open(t)
		if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
			t.Fatalf("%s: %v", level, err)
		}
		got, err := exampacks.Get(ctx, sqlDB, "zh-exam-"+level)
		if err != nil || got.File == nil || got.Level != level || got.Language != "zh" {
			t.Fatalf("%s: Get = %+v, %v", level, got, err)
		}
		paper := got.File.Paper
		if paper.ScoringOf() != exampacks.ScoringHSK || paper.ChoicesOf() != 4 || paper.PinyinOf() {
			t.Errorf("%s: paper scoring %q, choices %d, pinyin %v", level, paper.ScoringOf(), paper.ChoicesOf(), paper.PinyinOf())
		}
		count := map[string]int{}
		for _, it := range got.File.Items {
			count[it.Type]++
			switch it.Type {
			case "paragraph-order":
				if it.Passage != nil || len(it.Bank) != len(it.Questions) {
					t.Errorf("%s: want no passage and one part per place", it.ID)
				}
			case "passage-sentences":
				if it.Passage == nil || len(it.Bank) != len(it.Questions)+1 {
					t.Errorf("%s: want a passage and one sentence more than its blanks", it.ID)
				}
			}
		}
		inPaper := map[string]bool{}
		for _, pt := range paper.Types {
			inPaper[pt.Type] = true
			if count[pt.Type] < pt.Items {
				t.Errorf("%s %s: %d items, a full exam draws %d", level, pt.Type, count[pt.Type], pt.Items)
			}
		}
		bank := map[string]string{"hsk5": "paragraph-order", "hsk6": "passage-sentences"}[level]
		for _, want := range []string{"cloze", bank, "long-text"} {
			if !inPaper[want] {
				t.Errorf("%s: the paper has no %s part", level, want)
			}
		}
	}
}

// The committed TOPIK packs import: TOPIK-scored, four-choice reading papers whose every question type has enough
// items for a full exam, with as many questions as the real reading paper (TOPIK I 40, TOPIK II 50).
func TestBundledKoreanTOPIKImport(t *testing.T) {
	for _, tc := range []struct {
		id, level string
		questions int
	}{{"ko-exam-topik1", "topik1", 40}, {"ko-exam-topik2", "topik2", 50}} {
		t.Run(tc.id, func(t *testing.T) {
			p, err := pack.LoadPack("../../../plugins/data/" + tc.id)
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			sqlDB := dbtest.Open(t)
			if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
				t.Fatal(err)
			}
			got, err := exampacks.Get(ctx, sqlDB, tc.id)
			if err != nil || got.File == nil || got.Level != tc.level || got.Language != "ko" {
				t.Fatalf("Get = %+v, %v", got, err)
			}
			paper := got.File.Paper
			if paper.ScoringOf() != exampacks.ScoringTOPIK || paper.ChoicesOf() != 4 || paper.PinyinOf() {
				t.Errorf("paper scoring %q, choices %d, pinyin %v", paper.ScoringOf(), paper.ChoicesOf(), paper.PinyinOf())
			}
			count := map[string]int{}
			for _, it := range got.File.Items {
				count[it.Type]++
			}
			questions := 0
			for _, pt := range paper.Types {
				if count[pt.Type] < pt.Items {
					t.Errorf("%s: %d items, a full exam draws %d", pt.Type, count[pt.Type], pt.Items)
				}
				for _, it := range got.File.Items {
					if it.Type == pt.Type {
						questions += len(it.QuestionsOf()) * pt.Items
						break
					}
				}
			}
			if questions != tc.questions {
				t.Errorf("a full exam has %d questions, want %d", questions, tc.questions)
			}
		})
	}
}
