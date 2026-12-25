package explain

import (
	"strings"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/grammar"
)

func TestChosenPacksPrefersTheExplanationLanguage(t *testing.T) {
	packs := []grammar.PackInfo{
		{PackID: "de-grammar", GlossLanguage: "en"},
		{PackID: "de-grammar-hr", GlossLanguage: "hr", TranslationOf: "de-grammar"},
		{PackID: "de-extra", GlossLanguage: "en"},
	}
	ids := func(ps []grammar.PackInfo) string {
		var out []string
		for _, p := range ps {
			out = append(out, p.PackID)
		}
		return strings.Join(out, ",")
	}
	for lang, want := range map[string]string{"hr": "de-grammar-hr,de-extra", "en": "de-grammar,de-extra", "ja": "de-grammar,de-extra"} {
		if got := ids(chosenPacks(packs, lang)); got != want {
			t.Errorf("%s: %s, want %s", lang, got, want)
		}
	}
}

func TestCleanChecksWordsAndLinks(t *testing.T) {
	lessons := Lessons{titles: map[string]string{"zh-g:ba": "把"}}
	reply := ai.ExplainReply{
		Translation: " I put\nthe book\x00 down. ",
		Words: []ai.ExplainWord{
			{Text: "我", Reading: "wǒ", Meaning: "I", Role: "subject"},
			{Text: "猫", Meaning: "cat (not in the sentence)"},
			{Text: " ", Meaning: "blank"},
			{Text: "把", Reading: "bǎ", Meaning: "(object marker)", Role: strings.Repeat("r", MaxWordFieldRunes+9)},
		},
		Grammar: []ai.ExplainPoint{
			{Point: "把 sentence", Note: "Moves the object before the verb.", Lesson: " zh-g:ba "},
			{Point: "Invented", Note: "n", Lesson: "zh-g:none"},
			{Point: "  ", Note: "no name"},
		},
	}
	a, ok := Clean("我把书放下了。", reply, lessons)
	if !ok || a.Translation != "I put the book down." || len(a.Words) != 2 || a.Words[1].Text != "把" ||
		len([]rune(a.Words[1].Role)) != MaxWordFieldRunes {
		t.Fatalf("clean = %+v, %v", a, ok)
	}
	if len(a.Grammar) != 2 || a.Grammar[0].Pack != "zh-g" || a.Grammar[0].Lesson != "ba" || a.Grammar[0].Title != "把" ||
		a.Grammar[1].Pack != "" || a.Grammar[1].Title != "" {
		t.Fatalf("grammar = %+v", a.Grammar)
	}
	if _, ok := Clean("我", ai.ExplainReply{Translation: "I"}, lessons); ok {
		t.Error("an answer without words passed")
	}
	if _, ok := Clean("我", ai.ExplainReply{Words: []ai.ExplainWord{{Text: "我"}}}, lessons); ok {
		t.Error("an answer without a translation passed")
	}
}

func TestFormIndexWithinPutsUsedLessonsFirst(t *testing.T) {
	ix := grammar.NewFormIndex("zh", []grammar.PointTitle{{Point: "p:yinwei", Title: "因为……所以……"}, {Point: "p:le", Title: "了"}})
	if got := ix.Within("因为下雨所以我没去。"); len(got) != 1 || got[0] != "p:yinwei" {
		t.Errorf("within = %v", got)
	}
}
