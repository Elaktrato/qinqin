package graded

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// Question is a multiple-choice question about a short text or a story chapter (#1008 stories read aloud): asked in
// the text's language at the text's level after the learner has read or heard the part, with a short English meaning
// of the question and of each option shown on tap; answer is the index of the right option. The device grades it.
type Question struct {
	Question string   `json:"question"`
	Meaning  string   `json:"meaning"`
	Options  []Option `json:"options"`
	Answer   int      `json:"answer"`
}

// errNoAnswer refuses a question whose answer key is missing (it would decode as 0, the first option).
var errNoAnswer = errors.New("a question needs its answer")

// UnmarshalJSON decodes a question as the file format has it: every key known, answer present.
func (q *Question) UnmarshalJSON(raw []byte) error {
	var in struct {
		Question string   `json:"question"`
		Meaning  string   `json:"meaning"`
		Options  []Option `json:"options"`
		Answer   *int     `json:"answer"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return err
	}
	if in.Answer == nil {
		return errNoAnswer
	}
	*q = Question{Question: in.Question, Meaning: in.Meaning, Options: in.Options, Answer: *in.Answer}
	return nil
}

// Option is one choice of a question: the text in the text's language and its short English meaning.
type Option struct {
	Text    string `json:"text"`
	Meaning string `json:"meaning"`
}

// Limits of the questions of a part.
const (
	minQuestions        = 2
	maxQuestions        = 5
	minOptions          = 3
	maxOptions          = 4
	maxQuestionRunes    = 150
	maxOptionRunes      = 80
	maxQuestionMeanings = 200
	maxOptionMeanings   = 100
)

// checkQuestions checks the questions of a short text or of one chapter: none, or 2–5, each with a question and 3–4
// distinct options in the language's script, an English meaning for each, and the index of the right option.
func (f *File) checkQuestions(qs []Question) error {
	if len(qs) == 0 {
		return nil
	}
	if len(qs) < minQuestions || len(qs) > maxQuestions {
		return fmt.Errorf("questions: %d, want none or %d to %d", len(qs), minQuestions, maxQuestions)
	}
	for i, q := range qs {
		n := i + 1
		if !plain(q.Question, maxQuestionRunes) || !plain(q.Meaning, maxQuestionMeanings) {
			return fmt.Errorf("question %d needs a question and a meaning (at most %d and %d characters)", n, maxQuestionRunes, maxQuestionMeanings)
		}
		if problem := f.scriptProblem(q.Question); problem != "" {
			return fmt.Errorf("question %d has %s", n, problem)
		}
		if len(q.Options) < minOptions || len(q.Options) > maxOptions {
			return fmt.Errorf("question %d: %d options, want %d to %d", n, len(q.Options), minOptions, maxOptions)
		}
		for j, o := range q.Options {
			if !plain(o.Text, maxOptionRunes) || !plain(o.Meaning, maxOptionMeanings) {
				return fmt.Errorf("question %d, option %d needs a text and a meaning (at most %d and %d characters)", n, j+1, maxOptionRunes, maxOptionMeanings)
			}
			if problem := f.scriptProblem(o.Text); problem != "" {
				return fmt.Errorf("question %d, option %d has %s", n, j+1, problem)
			}
			if slices.ContainsFunc(q.Options[:j], func(p Option) bool { return p.Text == o.Text }) {
				return fmt.Errorf("question %d, option %d repeated", n, j+1)
			}
		}
		if q.Answer < 0 || q.Answer >= len(q.Options) {
			return fmt.Errorf("question %d: answer %d is not one of its %d options", n, q.Answer, len(q.Options))
		}
	}
	return nil
}

// AllQuestions are the questions of every part, a list per part (empty where a part has none): the catalogue's
// questions, chapter by chapter.
func (t Text) AllQuestions() [][]Question {
	parts := t.Parts()
	out := make([][]Question, len(parts))
	for i, c := range parts {
		out[i] = c.Questions
		if out[i] == nil {
			out[i] = []Question{}
		}
	}
	return out
}
