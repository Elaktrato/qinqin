package journal

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

// docs/contracts/journal/followups.json: the limits, what an ask accepts,
// the stored answer, the marks, and the document as the server answers it.
func TestFollowupsContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/journal/followups.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Limits   map[string]int  `json:"limits"`
		Document json.RawMessage `json:"document"`
		Ask      []struct {
			Why               string   `json:"why"`
			Source            string   `json:"source"`
			AnnotationID      string   `json:"annotationId"`
			Text              fxString `json:"text"`
			ThreadQuestions   int      `json:"threadQuestions"`
			DocumentQuestions int      `json:"documentQuestions"`
			Code              string   `json:"code"`
		} `json:"ask"`
		Answers []struct {
			Why    string   `json:"why"`
			Raw    fxString `json:"raw"`
			Stored fxString `json:"stored"`
			Code   string   `json:"code"`
		} `json:"answers"`
		Marks []struct {
			Why        string `json:"why"`
			Kind       string `json:"kind"`
			NotMistake bool   `json:"notMistake"`
			Code       string `json:"code"`
		} `json:"marks"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"questionRunes": MaxQuestionRunes, "answerRunes": MaxAnswerRunes,
		"questionsPerThread": MaxThreadQuestions, "questionsPerDocument": MaxDocumentQuestions}
	if !reflect.DeepEqual(fx.Limits, want) {
		t.Errorf("limits = %v, server %v", fx.Limits, want)
	}
	if len(fx.Ask) < 8 || len(fx.Answers) < 4 || len(fx.Marks) < 4 {
		t.Fatalf("too few cases: %d ask, %d answers, %d marks", len(fx.Ask), len(fx.Answers), len(fx.Marks))
	}
	for _, c := range fx.Ask {
		doc := askFixtureDoc(c.Source, c.AnnotationID, c.ThreadQuestions, c.DocumentQuestions)
		if got := FollowupCode(CheckAsk(doc, c.AnnotationID, string(c.Text))); got != c.Code {
			t.Errorf("ask (%s) = %q, want %q", c.Why, got, c.Code)
		}
	}
	for _, c := range fx.Answers {
		got, err := TutorAnswer(string(c.Raw))
		code := ""
		if err != nil {
			code = "bad_reply"
		}
		if code != c.Code || got != string(c.Stored) {
			t.Errorf("answer (%s) = %q, %q; want %q, %q", c.Why, cut(got), code, cut(string(c.Stored)), c.Code)
		}
	}
	for _, c := range fx.Marks {
		if got := FollowupCode(CheckMark(c.Kind, c.NotMistake)); got != c.Code {
			t.Errorf("mark (%s) = %q, want %q", c.Why, got, c.Code)
		}
	}
	// The server answers the document exactly as the fixture writes it.
	var doc Followups
	if err := json.Unmarshal(fx.Document, &doc); err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(doc)
	var a, b any
	_ = json.Unmarshal(got, &a)
	_ = json.Unmarshal(fx.Document, &b)
	if a == nil || !reflect.DeepEqual(a, b) {
		t.Errorf("marshalled document\n%s\ndiffers from the fixture\n%s", got, fx.Document)
	}
}

// askFixtureDoc is a document whose thread about annotationID holds
// threadQuestions questions and whose other threads hold the rest of
// documentQuestions.
func askFixtureDoc(source, annotationID string, threadQuestions, documentQuestions int) Followups {
	doc := Followups{Source: source, SourceID: "x", Threads: []Thread{}, NotMistakes: []string{}}
	add := func(id string, n int) {
		th := Thread{AnnotationID: id}
		for i := 0; i < n; i++ {
			th.Messages = append(th.Messages,
				FollowupMessage{Seq: 2*i + 1, Role: "learner", Text: "q", TurnID: fmt.Sprintf("t%d", i)},
				FollowupMessage{Seq: 2*i + 2, Role: "tutor", Text: "a", TurnID: fmt.Sprintf("t%d", i)})
		}
		doc.Threads = append(doc.Threads, th)
	}
	if threadQuestions > 0 {
		add(annotationID, threadQuestions)
	}
	if rest := documentQuestions - threadQuestions; rest > 0 {
		add("other", rest)
	}
	return doc
}
