// Package comprehension checks the AI's comprehension questions and verdicts
// (#235, docs/contracts/comprehension/) before a learner sees them: the
// shapes, the lengths, and that every quote is the passage's own words.
// Nothing is stored.
package comprehension

import (
	"strings"
	"unicode/utf8"

	"qinqin/internal/ai"
)

// Kinds of question.
const (
	KindChoice = "choice"
	KindShort  = "short"
)

// Limits of what a question or a verdict may hold.
const (
	MaxQuestionRunes    = 300
	MaxOptionRunes      = 200
	MinOptions          = 2
	MaxOptions          = 5
	MaxExplanationRunes = 400
	MaxQuoteRunes       = 400
	// MinQuestions is how many good questions a reply must have; fewer is a
	// bad reply.
	MinQuestions = 2
)

// Question is one checked question. Correct is the right option's index of
// a choice question (nil for a short one), Answer a short one's model
// answer (the client sends it back for the verdict), Quote the passage's
// words that answer it ("" when the model's quote was not in the passage).
type Question struct {
	Kind        string   `json:"kind"`
	Question    string   `json:"question"`
	Translation string   `json:"translation"`
	Options     []string `json:"options"`
	Correct     *int     `json:"correct"`
	Answer      string   `json:"answer"`
	Quote       string   `json:"quote"`
}

// Verdict is a checked judgement of a short answer.
type Verdict struct {
	Correct     bool   `json:"correct"`
	Explanation string `json:"explanation"`
	Quote       string `json:"quote"`
}

func fits(s string, max int) bool { return s != "" && utf8.RuneCountInString(s) <= max }

// quoteIn is q when the passage holds it (whitespace trimmed), else "".
func quoteIn(text, q string) string {
	q = strings.TrimSpace(q)
	if q == "" || utf8.RuneCountInString(q) > MaxQuoteRunes || !strings.Contains(text, q) {
		return ""
	}
	return q
}

// Clean keeps the well-formed questions, at most ai.MaxComprehensionQuestions:
// a question (and its translation) of at most MaxQuestionRunes; a choice
// question with MinOptions to MaxOptions distinct, non-empty options and a
// right one among them; a short one with a model answer. ok is false when
// fewer than MinQuestions remain.
func Clean(text string, in []ai.ComprehensionQuestion) (out []Question, ok bool) {
	out = []Question{}
	for _, q := range in {
		if len(out) == ai.MaxComprehensionQuestions {
			break
		}
		c := Question{Kind: q.Kind, Question: strings.TrimSpace(q.Question), Translation: strings.TrimSpace(q.Translation),
			Options: []string{}, Quote: quoteIn(text, q.Quote)}
		if !fits(c.Question, MaxQuestionRunes) || utf8.RuneCountInString(c.Translation) > MaxQuestionRunes {
			continue
		}
		switch q.Kind {
		case KindChoice:
			seen := map[string]bool{}
			good := len(q.Options) >= MinOptions && len(q.Options) <= MaxOptions && q.Correct >= 0 && q.Correct < len(q.Options)
			for _, o := range q.Options {
				o = strings.TrimSpace(o)
				good = good && fits(o, MaxOptionRunes) && !seen[o]
				seen[o] = true
				c.Options = append(c.Options, o)
			}
			if !good {
				continue
			}
			right := q.Correct
			c.Correct = &right
		case KindShort:
			c.Answer = strings.TrimSpace(q.Answer)
			if !fits(c.Answer, ai.MaxComprehensionAnswerRunes) {
				continue
			}
		default:
			continue
		}
		out = append(out, c)
	}
	return out, len(out) >= MinQuestions
}

// CleanVerdict checks a verdict: an explanation of at most
// MaxExplanationRunes, and the quote only when it is the passage's.
func CleanVerdict(text string, r ai.JudgeReply) (Verdict, bool) {
	v := Verdict{Correct: r.Correct, Explanation: strings.TrimSpace(r.Explanation), Quote: quoteIn(text, r.Quote)}
	return v, fits(v.Explanation, MaxExplanationRunes)
}
