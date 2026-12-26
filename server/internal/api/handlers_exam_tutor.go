package api

import (
	"context"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/ai"
)

// The practice exam's tutor note (#659, docs/contracts/exam-packs/README.md, "The tutor's note"): the client sends
// the facts of a handed-in exam (scores and missed questions); the learner's own provider and key (or the server's,
// #342) write a short note on what to work on next. Nothing is stored but the AI call's usage row: the client keeps
// the note as an `exam.note` event.

// maxExamTutorBody bounds a body: ai.MaxExamTutorFacts lines of ai.MaxExamTutorFactRunes (4 bytes a rune, escaped)
// and three short fields.
const maxExamTutorBody = 128 << 10

var (
	errExamTutorEmpty   = &apiError{"empty", "Send the exam's facts."}
	errExamTutorTooLong = &apiError{"too_long", "A fact is too long."}
	errExamTutorTooMany = &apiError{"too_long", "The exam has too many facts."}
)

// examTutorAnswer is POST /api/exams/tutor's answer.
type examTutorAnswer struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Text     string `json:"text"`
}

// cleanExamTutorText is the note as answered: control characters become spaces except paragraph breaks (kept as one
// blank line), runs of spaces one, trimmed and cut to ai.MaxExamTutorTextRunes; "" when nothing is left.
func cleanExamTutorText(text string) string {
	var paras []string
	for _, p := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
		p = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || r == utf8.RuneError {
				return ' '
			}
			return r
		}, p)
		if p = strings.Join(strings.Fields(p), " "); p != "" {
			paras = append(paras, p)
		}
	}
	text = strings.Join(paras, "\n\n")
	if r := []rune(text); len(r) > ai.MaxExamTutorTextRunes {
		text = strings.TrimSpace(string(r[:ai.MaxExamTutorTextRunes]))
	}
	return text
}

// handleExamTutor serves POST /api/exams/tutor {language, level, facts, explanationLanguage?}: a practice exam's
// facts (its scores, then each missed question) written up by the AI as a short note on what to work on next, in the
// explanation language (English without one), with the provider and model that wrote it. 422 empty without facts;
// 413 too_long past ai.MaxExamTutorFacts facts or one over ai.MaxExamTutorFactRunes.
func (s *studyAPI) handleExamTutor(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Language            string   `json:"language"`
		Level               string   `json:"level"`
		Facts               []string `json:"facts"`
		ExplanationLanguage string   `json:"explanationLanguage,omitempty"`
	}
	if !decodeBody(w, r, &in, maxExamTutorBody, true) || !explanationLanguageOK(w, in.ExplanationLanguage) {
		return
	}
	if in.Language == "" || !validLanguageParam(in.Language) {
		writeError(w, http.StatusBadRequest, "bad_request", "language must be a language code.")
		return
	}
	if utf8.RuneCountInString(in.Level) > 20 {
		writeError(w, http.StatusBadRequest, "bad_request", "level is too long.")
		return
	}
	var facts []string
	for _, f := range in.Facts {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		if utf8.RuneCountInString(f) > ai.MaxExamTutorFactRunes {
			writeAIError(w, r, errExamTutorTooLong)
			return
		}
		facts = append(facts, f)
	}
	switch {
	case len(facts) == 0:
		writeAIError(w, r, errExamTutorEmpty)
		return
	case len(facts) > ai.MaxExamTutorFacts:
		writeAIError(w, r, errExamTutorTooMany)
		return
	}
	var out examTutorAnswer
	run, err := s.runAI(r, u.ID, "exam-tutor", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		reply, err := p.ExamTutor(ctx, cr, ai.ExamTutorRequest{Language: in.Language, Level: in.Level,
			ExplanationLanguage: in.ExplanationLanguage, Facts: facts})
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		text := cleanExamTutorText(reply.Text)
		if text == "" {
			return call, ai.ErrBadReply
		}
		out = examTutorAnswer{Model: firstNonEmpty(reply.Model, cr.Model), Text: text}
		return call, nil
	})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	out.Provider = run.Spec.ID
	writeJSON(w, http.StatusOK, out)
}
