package story

import (
	"strings"
	"testing"

	"qinqin/internal/ai"
)

func TestParagraphsCleansAndCaps(t *testing.T) {
	got := Paragraphs([]string{"  我今天\n去学校。 ", "", "\t", "完\u0000了。"})
	if len(got) != 2 || got[0] != "我今天 去学校。" || got[1] != "完 了。" {
		t.Fatalf("paragraphs = %q", got)
	}
	many := make([]string, MaxParagraphs+3)
	for i := range many {
		many[i] = "好。"
	}
	if n := len(Paragraphs(many)); n != MaxParagraphs {
		t.Errorf("%d paragraphs kept, want %d", n, MaxParagraphs)
	}
	long := strings.Repeat("长", MaxTextRunes-10)
	got = Paragraphs([]string{long, strings.Repeat("多", 20), "短"})
	if len(got) != 1 || got[0] != long {
		t.Errorf("the paragraph past the cap was kept: %d", len(got))
	}
	got = Paragraphs([]string{strings.Repeat("长", MaxTextRunes+50)})
	if len(got) != 1 || len([]rune(got[0])) != MaxTextRunes {
		t.Errorf("a single long paragraph was not cut")
	}
}

func TestUsesReadsTheTextAndCheckedForms(t *testing.T) {
	words := []string{"食べる", "学校", "Casa", "犬", "猫"}
	text := "学校で食べた。casa grande。猫"
	used := []ai.StoryUse{
		{Word: "食べる", Form: "食べた"},
		{Word: "犬", Form: "猫"},        // a form that does not start as the word: ignored
		{Word: "鳥", Form: "学校"},       // a word not asked for: ignored
		{Word: "猫", Form: "not here"}, // in the text anyway
	}
	in, out := Uses("", words, text, used)
	if strings.Join(in, ",") != "食べる,学校,Casa,猫" || strings.Join(out, ",") != "犬" {
		t.Fatalf("in %q, out %q", in, out)
	}
}

func TestCleanNeedsParagraphsAndHalfTheWords(t *testing.T) {
	words := []string{"学校", "认识", "朋友", "老师"}
	rep := ai.StoryReply{Title: " 学校\n的一天 ", TitleTranslation: "A day", Paragraphs: []string{"今天我去学校。", "我认识了朋友。"}}
	s, ok := Clean("", words, rep)
	if !ok || s.Title != "学校 的一天" || len(s.Used) != 3 || strings.Join(s.Missed, ",") != "老师" {
		t.Fatalf("story = %+v, %v", s, ok)
	}
	rep.Paragraphs = []string{"今天我去学校。"}
	if _, ok := Clean("", words, rep); ok {
		t.Error("a story with one word of four passed")
	}
	rep.Paragraphs = []string{" ", ""}
	if _, ok := Clean("", words, rep); ok {
		t.Error("a story without paragraphs passed")
	}
	rep = ai.StoryReply{Paragraphs: []string{strings.Repeat("学校认识", 10)}}
	s, ok = Clean("", words[:2], rep)
	if !ok || s.Title != strings.Repeat("学校认识", 5) {
		t.Errorf("fallback title = %q, %v", s.Title, ok)
	}
}

// A Russian story loses the model's stress marks in its paragraphs and title (#728): the Reader draws stress from
// the dictionaries. The words still count.
func TestCleanDropsTheModelsStressMarksInRussian(t *testing.T) {
	words := []string{"книга", "ещё"}
	rep := ai.StoryReply{Title: "Кни́га", Paragraphs: []string{"Я ещё чита́ю кни́гу."}, Used: []ai.StoryUse{{Word: "книга", Form: "кни́гу"}}}
	s, ok := Clean("ru", words, rep)
	if !ok || s.Title != "Книга" || len(s.Paragraphs) != 1 || s.Paragraphs[0] != "Я ещё читаю книгу." || len(s.Used) != 2 {
		t.Fatalf("story = %+v, %v", s, ok)
	}
	if s, _ := Clean("es", []string{"café", "más"}, ai.StoryReply{Title: "Café", Paragraphs: []string{"Un café más."}}); s.Title != "Café" || s.Paragraphs[0] != "Un café más." {
		t.Errorf("Spanish accents changed: %+v", s)
	}
}
