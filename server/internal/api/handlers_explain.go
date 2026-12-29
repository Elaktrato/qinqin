package api

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/explain"
)

// Explain this sentence (docs/contracts/explain/README.md): the learner's own
// AI provider and key (or the server's, #342) explain how one sentence of the
// Reader is built, word by word, with its grammar points linked to the
// installed lessons that teach them. The answer is saved per user, language,
// explanation language and sentence, so asking again costs nothing.

// maxExplainBody bounds a body: a sentence of at most
// ai.MaxExplainSentenceRunes (4 bytes a rune, escaped) and short fields.
const maxExplainBody = 16 << 10

var (
	errSentenceEmpty   = &apiError{"empty", "Send the sentence to explain."}
	errSentenceTooLong = &apiError{"too_long", "The sentence is too long."}
)

// explainAnswer is POST /api/reader/explain's answer: the saved explanation
// and whether it was saved before this request (no provider call).
type explainAnswer struct {
	Translation string                 `json:"translation"`
	Words       []explain.Word         `json:"words"`
	Grammar     []explain.GrammarPoint `json:"grammar"`
	Provider    string                 `json:"provider"`
	Model       string                 `json:"model"`
	CreatedAt   string                 `json:"createdAt"`
	Saved       bool                   `json:"saved"`
}

func answerOf(s explain.Saved, saved bool) explainAnswer {
	return explainAnswer{Translation: s.Translation, Words: s.Words, Grammar: s.Grammar, Provider: s.Provider,
		Model: s.Model, CreatedAt: s.CreatedAt, Saved: saved}
}

// handleExplainSentence serves POST /api/reader/explain {language, sentence,
// explanationLanguage?, again?}: how the sentence is built, word by word,
// with its translation and grammar points (each linked to the installed
// lesson that teaches it, when one does), in the explanation language
// (English without one). An answer saved for the same sentence is sent
// without a provider call (saved: true) unless again is true, which asks
// the provider anew and replaces it. 422 empty and 413 too_long for the
// sentence; an answer without a translation or words is bad_reply.
func (s *studyAPI) handleExplainSentence(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Language            string `json:"language"`
		Sentence            string `json:"sentence"`
		ExplanationLanguage string `json:"explanationLanguage,omitempty"`
		Again               bool   `json:"again,omitempty"`
	}
	if !decodeBody(w, r, &in, maxExplainBody, true) || !explanationLanguageOK(w, in.ExplanationLanguage) {
		return
	}
	if in.Language == "" || !validLanguageParam(in.Language) {
		writeError(w, http.StatusBadRequest, "bad_request", "language must be a language code.")
		return
	}
	sentence := strings.Join(strings.Fields(in.Sentence), " ")
	switch {
	case sentence == "":
		writeAIError(w, r, errSentenceEmpty)
		return
	case utf8.RuneCountInString(sentence) > ai.MaxExplainSentenceRunes:
		writeAIError(w, r, errSentenceTooLong)
		return
	}
	key := explain.Key{UserID: u.ID, Language: in.Language, ExplanationLanguage: firstNonEmpty(in.ExplanationLanguage, "en"), Sentence: sentence}
	if !in.Again {
		saved, ok, err := explain.Get(r.Context(), s.db, key)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if ok {
			writeJSON(w, http.StatusOK, answerOf(saved, true))
			return
		}
	}
	var answer explain.Answer
	var modelID string
	var lessonsErr error
	run, err := s.runAI(r, u.ID, "explain", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		// The lessons are read only once a call may run (key, budget and slot checked): a caller who cannot ask the
		// provider costs no grammar-index work.
		lessons, err := explain.LessonsFor(ctx, s.db, in.Language, key.ExplanationLanguage, sentence)
		if err != nil {
			lessonsErr = err
			return ai.CallResult{}, errNoProviderCall
		}
		reply, err := p.Explain(ctx, cr, ai.ExplainRequest{Language: in.Language, ExplanationLanguage: in.ExplanationLanguage,
			Sentence: sentence, Lessons: lessons.List})
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		a, ok := explain.Clean(sentence, reply, lessons)
		if !ok {
			return call, ai.ErrBadReply
		}
		answer, modelID = a, firstNonEmpty(reply.Model, cr.Model)
		return call, nil
	})
	if lessonsErr != nil {
		writeInternal(w, r, lessonsErr)
		return
	}
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	// The provider was paid: a client gone meanwhile must not lose the answer (runAI's call is detached too).
	saved, err := explain.Save(context.WithoutCancel(r.Context()), s.db, key, answer, run.Spec.ID, modelID, time.Now())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, answerOf(saved, false))
}
