package comprehension

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/ai"
)

const passage = "他昨天去了北京。他很高兴。"

func TestCleanKeepsWellFormedQuestions(t *testing.T) {
	in := []ai.ComprehensionQuestion{
		{Kind: "choice", Question: " 他去哪儿了？ ", Translation: "Where did he go?", Options: []string{"北京", "上海", "广州"}, Correct: 0, Quote: "他昨天去了北京。"},
		{Kind: "short", Question: "他高兴吗？", Answer: "很高兴", Quote: "not in the passage"},
		{Kind: "choice", Question: "out of range", Options: []string{"a", "b"}, Correct: 2},
		{Kind: "choice", Question: "one option", Options: []string{"a"}, Correct: 0},
		{Kind: "choice", Question: "repeated", Options: []string{"a", "a", "b"}, Correct: 0},
		{Kind: "short", Question: "no answer", Answer: " "},
		{Kind: "essay", Question: "unknown kind", Answer: "x"},
		{Kind: "short", Question: strings.Repeat("长", MaxQuestionRunes+1), Answer: "x"},
	}
	out, ok := Clean(passage, in)
	if !ok || len(out) != 2 {
		t.Fatalf("clean = %+v, %v", out, ok)
	}
	if out[0].Question != "他去哪儿了？" || out[0].Correct == nil || *out[0].Correct != 0 || out[0].Quote != "他昨天去了北京。" {
		t.Errorf("choice = %+v", out[0])
	}
	if out[1].Correct != nil || out[1].Answer != "很高兴" || out[1].Quote != "" || len(out[1].Options) != 0 {
		t.Errorf("short = %+v", out[1])
	}
	if _, ok := Clean(passage, in[:1]); ok {
		t.Error("one question is enough")
	}
	many := []ai.ComprehensionQuestion{}
	for range 8 {
		many = append(many, ai.ComprehensionQuestion{Kind: "short", Question: "q", Answer: "a"})
	}
	if out, _ := Clean(passage, many); len(out) != ai.MaxComprehensionQuestions {
		t.Errorf("kept %d", len(out))
	}
}

func TestCleanVerdict(t *testing.T) {
	v, ok := CleanVerdict(passage, ai.JudgeReply{Correct: true, Explanation: " Right. ", Quote: "他很高兴。"})
	if !ok || !v.Correct || v.Explanation != "Right." || v.Quote != "他很高兴。" {
		t.Errorf("verdict = %+v, %v", v, ok)
	}
	if v, _ := CleanVerdict(passage, ai.JudgeReply{Explanation: "x", Quote: "made up"}); v.Quote != "" {
		t.Error("a quote not in the passage is kept")
	}
	if _, ok := CleanVerdict(passage, ai.JudgeReply{Explanation: ""}); ok {
		t.Error("an empty explanation is fine")
	}
}

// The fixture's limits are the server's (docs/contracts/comprehension/comprehension.json).
func TestLimitsMatchTheContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/comprehension/comprehension.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Kinds  []string       `json:"kinds"`
		Levels []string       `json:"levels"`
		Limits map[string]int `json:"limits"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"passageRunes": ai.MaxComprehensionTextRunes, "answerRunes": ai.MaxComprehensionAnswerRunes, "questionRunes": MaxQuestionRunes,
		"optionRunes": MaxOptionRunes, "minOptions": MinOptions, "maxOptions": MaxOptions, "maxQuestions": ai.MaxComprehensionQuestions,
		"minQuestions": MinQuestions, "explanationRunes": MaxExplanationRunes, "quoteRunes": MaxQuoteRunes}
	if !maps.Equal(c.Limits, want) {
		t.Errorf("limits %v, server %v", c.Limits, want)
	}
	if !slices.Equal(c.Kinds, []string{KindChoice, KindShort}) || !slices.Equal(c.Levels, ai.Levels) {
		t.Errorf("kinds %v, levels %v", c.Kinds, c.Levels)
	}
}

// The fixture's sample answers have the Go answers' shape: every key known,
// none missing (encoding them again gives the same JSON).
func TestSampleAnswersMatchTheContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/comprehension/comprehension.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Questions json.RawMessage `json:"questions"`
		Verdict   json.RawMessage `json:"verdict"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	same := func(name string, raw json.RawMessage, into any) {
		t.Helper()
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(into); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		again, _ := json.Marshal(into)
		var a, b any
		json.Unmarshal(raw, &a)
		json.Unmarshal(again, &b)
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s: fixture %s, Go %s", name, raw, again)
		}
	}
	// The route's answer (internal/api comprehensionAnswer): provider, model, questions.
	var answer struct {
		Provider  string     `json:"provider"`
		Model     string     `json:"model"`
		Questions []Question `json:"questions"`
	}
	same("questions", c.Questions, &answer)
	same("verdict", c.Verdict, &Verdict{})
}
