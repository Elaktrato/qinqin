package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/comprehension"
	"qinqin/internal/journal"
)

// Comprehension questions for a chapter or text (#235,
// docs/contracts/comprehension/): the learner's own AI provider and key
// write questions about the passage the client sends, and judge a short
// answer. Only the passage is sent, with the learner's level and explanation
// language; nothing is
// stored but the AI call's usage row.

// maxComprehensionBody bounds a body: a passage of at most
// ai.MaxComprehensionTextRunes (4 bytes a rune, escaped) and the short
// fields of a verdict.
const maxComprehensionBody = 64 << 10

var (
	errPassageEmpty   = &apiError{"empty", "Send the passage to ask about."}
	errPassageTooLong = &apiError{"too_long", "The passage is too long."}
)

// comprehensionAnswer is POST /api/reader/comprehension's answer.
type comprehensionAnswer struct {
	Provider  string                   `json:"provider"`
	Model     string                   `json:"model"`
	Questions []comprehension.Question `json:"questions"`
}

// explanationLanguageOK checks a request's optional explanationLanguage (the
// journal's explanation language, so the translations and the verdict read in
// the language the learner chose there; "" is English): 400 for one that is
// not listed.
func explanationLanguageOK(w http.ResponseWriter, lang string) bool {
	if lang == "" || slices.Contains(journal.ExplanationLanguages, lang) {
		return true
	}
	writeError(w, http.StatusBadRequest, "bad_request", "explanationLanguage must be one of "+strings.Join(journal.ExplanationLanguages, ", ")+".")
	return false
}

// passageOf checks a request's language and passage (trimmed): 400 for a
// bad language, 422 empty or too_long for the passage.
func passageOf(w http.ResponseWriter, r *http.Request, language, text string) (string, bool) {
	if language == "" || !validLanguageParam(language) {
		writeError(w, http.StatusBadRequest, "bad_request", "language must be a language code.")
		return "", false
	}
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		writeAIError(w, r, errPassageEmpty)
		return "", false
	case utf8.RuneCountInString(text) > ai.MaxComprehensionTextRunes:
		writeAIError(w, r, errPassageTooLong)
		return "", false
	}
	return text, true
}

// handleComprehension serves POST /api/reader/comprehension {language,
// level, text}: two to five checked questions about the passage, with the
// provider and model that wrote them.
func (s *studyAPI) handleComprehension(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Language            string `json:"language"`
		Level               string `json:"level"`
		Text                string `json:"text"`
		ExplanationLanguage string `json:"explanationLanguage,omitempty"`
	}
	if !decodeBody(w, r, &in, maxComprehensionBody, true) || !explanationLanguageOK(w, in.ExplanationLanguage) {
		return
	}
	if !ai.ValidLevel(in.Level) {
		writeError(w, http.StatusBadRequest, "bad_request", "level must be one of "+strings.Join(ai.Levels, ", ")+".")
		return
	}
	text, ok := passageOf(w, r, in.Language, in.Text)
	if !ok {
		return
	}
	var out comprehensionAnswer
	var bad error
	run, err := s.runAI(r, u.ID, "comprehension", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		reply, err := p.Comprehension(ctx, cr, ai.ComprehensionRequest{Language: in.Language, Level: in.Level, Text: text,
			ExplanationLanguage: in.ExplanationLanguage})
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		qs, ok := comprehension.Clean(text, reply.Questions)
		if !ok {
			bad = ai.ErrBadReply
		}
		out = comprehensionAnswer{Model: firstNonEmpty(reply.Model, cr.Model), Questions: qs}
		return call, nil
	})
	switch {
	case err != nil:
		writeAIError(w, r, err)
	case bad != nil:
		writeAIError(w, r, bad)
	default:
		out.Provider = run.Spec.ID
		writeJSON(w, http.StatusOK, out)
	}
}

// handleComprehensionJudge serves POST /api/reader/comprehension/judge
// {language, text, question, expected, quote, answer}: whether the short
// answer answers the question, with a short, kind explanation and the
// passage's words.
func (s *studyAPI) handleComprehensionJudge(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Language string `json:"language"`
		Text     string `json:"text"`
		Question string `json:"question"`
		Expected string `json:"expected"`
		Quote    string `json:"quote"`
		Answer   string `json:"answer"`

		ExplanationLanguage string `json:"explanationLanguage,omitempty"`
	}
	if !decodeBody(w, r, &in, maxComprehensionBody, true) || !explanationLanguageOK(w, in.ExplanationLanguage) {
		return
	}
	text, ok := passageOf(w, r, in.Language, in.Text)
	if !ok {
		return
	}
	in.Answer = strings.TrimSpace(in.Answer)
	switch {
	case strings.TrimSpace(in.Question) == "" || strings.TrimSpace(in.Expected) == "":
		writeError(w, http.StatusBadRequest, "bad_request", "question and expected are required.")
		return
	case utf8.RuneCountInString(in.Question) > comprehension.MaxQuestionRunes ||
		utf8.RuneCountInString(in.Expected) > ai.MaxComprehensionAnswerRunes || utf8.RuneCountInString(in.Quote) > comprehension.MaxQuoteRunes:
		writeError(w, http.StatusBadRequest, "bad_request", "question, expected or quote is too long.")
		return
	case in.Answer == "":
		writeAIError(w, r, &apiError{"empty", "Write your answer first."})
		return
	case utf8.RuneCountInString(in.Answer) > ai.MaxComprehensionAnswerRunes:
		writeAIError(w, r, &apiError{"too_long", "The answer is too long."})
		return
	}
	var out comprehension.Verdict
	var bad error
	_, err := s.runAI(r, u.ID, "comprehension-judge", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		reply, err := p.JudgeAnswer(ctx, cr, ai.JudgeRequest{Language: in.Language, Text: text, Question: in.Question, Expected: in.Expected,
			Quote: in.Quote, Answer: in.Answer, ExplanationLanguage: in.ExplanationLanguage})
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		var ok bool
		if out, ok = comprehension.CleanVerdict(text, reply); !ok {
			bad = ai.ErrBadReply
		}
		return call, nil
	})
	switch {
	case err != nil:
		writeAIError(w, r, err)
	case bad != nil:
		writeAIError(w, r, bad)
	default:
		writeJSON(w, http.StatusOK, out)
	}
}
