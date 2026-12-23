package segment_test

import (
	"context"
	"os"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemma"
	"qinqin/internal/pack"
)

// TestSegmentKorean (#209, Korean plan K18): with the bundled ko-lemma rules a Korean sentence is read word by word,
// the particles and endings taken off (학교에서는 → 학교, 먹었어요 → 먹다), and a compound the dictionary lacks
// (한국어사전) is read as its longest parts. These are the examples the Reader page and the release notes promise.
func TestSegmentKorean(t *testing.T) {
	raw, err := os.ReadFile("../../../plugins/data/ko-lemma/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	table, err := lemma.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	lemma.SetInstalled(map[string]*lemma.Table{"ko": table})
	t.Cleanup(func() { lemma.SetInstalled(nil) })
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{ID: "xk-words", Name: "words", Version: "1", Type: "dictionary", Language: "ko",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", `{"entries": [
	 {"written": "저", "kind": "word", "pos": ["pronoun"], "glosses": ["I"]},
	 {"written": "학교", "kind": "word", "pos": ["noun"], "glosses": ["school"]},
	 {"written": "밥", "kind": "word", "pos": ["noun"], "glosses": ["rice"]},
	 {"written": "먹다", "kind": "word", "pos": ["verb"], "glosses": ["to eat"]},
	 {"written": "한국어", "kind": "word", "pos": ["noun"], "glosses": ["Korean"]},
	 {"written": "사전", "kind": "word", "pos": ["noun"], "glosses": ["dictionary"]}]}`)
	svc := service(sqlDB)
	text := "저는 학교에서는 밥을 먹었어요. 한국어사전"
	got, err := svc.Segment(context.Background(), "ko", text)
	if err != nil {
		t.Fatal(err)
	}
	type tok struct{ surface, lemma string }
	var toks []tok
	for _, m := range got {
		toks = append(toks, tok{m.Surface, m.Lemma})
	}
	want := []tok{{"저는", "저"}, {"학교에서는", "학교"}, {"밥을", "밥"}, {"먹었어요", "먹다"}, {"한국어", "한국어"}, {"사전", "사전"}}
	if !slices.Equal(toks, want) {
		t.Fatalf("Segment =\n%v\nwant\n%v", toks, want)
	}
}
