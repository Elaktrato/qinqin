package exampacks_test

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/exampacks"
	"qinqin/internal/pack"
)

// A CEFR paper (German practice exams) scores vocabulary, grammar and reading, so it takes a vocab section and
// refuses a writing one.
func TestCEFRPaper(t *testing.T) {
	cefr := strings.Replace(smallExam, `"minutes":110`, `"scoring":"cefr","minutes":110`, 1)
	f, err := exampacks.Parse([]byte(cefr))
	if err != nil {
		t.Fatal(err)
	}
	if f.Paper.ScoringOf() != exampacks.ScoringCEFR {
		t.Errorf("scoring %q, want cefr", f.Paper.ScoringOf())
	}
	writing := strings.Replace(cefr, `{"type":"short-text","items":1,"short":0,"instruction":{"ja":"読んでください。"}}`,
		`{"type":"short-text","items":1,"short":0,"instruction":{"ja":"読んでください。"}},`+
			`{"type":"write-character","items":1,"short":0,"instruction":{"ja":"書いてください。"}}`, 1)
	if _, err := exampacks.Parse([]byte(writing)); err == nil || !strings.Contains(err.Error(), "no writing section") {
		t.Errorf("a cefr paper with writing: %v, want refused for its writing section", err)
	}
	if _, err := exampacks.Parse([]byte(strings.Replace(cefr, `"scoring":"cefr"`, `"scoring":"CEFR"`, 1))); err == nil {
		t.Error("scoring in capitals: accepted")
	}
}

// The committed de-exam-a1 pack imports: a CEFR-scored, three-choice paper of vocabulary, grammar and reading whose
// every question type has enough items for a full exam, notices matched to situations among them.
func TestBundledGermanA1Import(t *testing.T) {
	p, err := pack.LoadPack("../../../plugins/data/de-exam-a1")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := exampacks.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	got, err := exampacks.Get(ctx, sqlDB, "de-exam-a1")
	if err != nil || got.File == nil || got.Level != "a1" || got.Language != "de" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	paper := got.File.Paper
	if paper.ScoringOf() != exampacks.ScoringCEFR || paper.ChoicesOf() != 3 {
		t.Errorf("paper scoring %q, choices %d", paper.ScoringOf(), paper.ChoicesOf())
	}
	count := map[string]int{}
	for _, it := range got.File.Items {
		count[it.Type]++
	}
	inPaper := map[string]bool{}
	for _, pt := range paper.Types {
		inPaper[pt.Type] = true
		if count[pt.Type] < pt.Items {
			t.Errorf("%s: %d items, a full exam draws %d", pt.Type, count[pt.Type], pt.Items)
		}
	}
	if !inPaper["match-texts"] {
		t.Error("the paper has no match-texts part")
	}
}
