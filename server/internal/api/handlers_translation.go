package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/journal"
)

// Translation exercises (#307, docs/contracts/translation/): prompts from the
// Tatoeba packs, the courses and the AI; the AI review of a translation with
// the learner's own key; the exercises and their follow-up questions (the
// journal's, source "exercise"). Every route takes ?workspace= of the caller.

const (
	maxExerciseBody   = 8 << 10 // an id, a prompt key and an answer of at most 500 code points, escaped
	maxPromptsAIBody  = 1 << 10 // a level
	exerciseNotFound  = "Exercise not found."
	promptUnavailable = "That prompt is not available."
)

var (
	errEmptyAnswer    = &apiError{"empty", "Write your translation first."}
	errAnswerTooLong  = &apiError{"too_long", fmt.Sprintf("The translation is longer than %d characters.", journal.MaxExerciseAnswerRunes)}
	errExerciseStored = errors.New("api: the exercise is stored")
)

// handleTranslationPrompts serves GET /api/translation/prompts?workspace=&source=tatoeba|course:
// candidate sentences to translate in the workspace's language, from the installed Tatoeba
// sentences or the course ({prompts}).
func (s *studyAPI) handleTranslationPrompts(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	source := r.URL.Query().Get("source")
	if source != journal.FromTatoeba && source != journal.FromCourse {
		writeError(w, http.StatusBadRequest, "bad_request", "source must be tatoeba or course.")
		return
	}
	t, ok := s.journalTarget(w, r, userID, ws)
	if !ok {
		return
	}
	list, err := journal.CandidatePrompts(r.Context(), s.db, userID, ws, t.language, source)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"prompts": list})
}

// handleTranslationDrafts serves GET /api/translation/prompts/ai?workspace=: the AI-written
// translation prompts waiting in the workspace (the drafts handleTranslationDraftsAI made).
func (s *studyAPI) handleTranslationDrafts(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	list, err := journal.ListDrafts(r.Context(), s.db, userID, ws)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"drafts": list})
}

// handleTranslationDraftsAI serves POST /api/translation/prompts/ai?workspace= {level}: one
// provider call writes prompts in the journal's explanation language at the
// level, with some of the workspace's recently studied words; they replace
// the workspace's drafts.
func (s *studyAPI) handleTranslationDraftsAI(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	var in struct {
		Level string `json:"level"`
	}
	if !decodeBody(w, r, &in, maxPromptsAIBody, true) {
		return
	}
	if !ai.ValidLevel(in.Level) {
		writeError(w, http.StatusBadRequest, "bad_request", "The body must be {level} with a level of "+strings.Join(ai.Levels, ", ")+".")
		return
	}
	t, ok := s.journalTarget(w, r, userID, ws)
	if !ok {
		return
	}
	words, err := journal.StudiedWords(r.Context(), s.db, userID, ws, time.Now())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	promptLang := t.settings.ExplanationLanguage
	var drafts []journal.Draft
	var empty, storeErr error
	_, err = s.runAI(r, userID, "translation-prompts", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		reply, err := p.TranslationPrompts(ctx, cr, ai.TranslationPromptsRequest{Language: t.language, PromptLanguage: promptLang, Level: in.Level, Words: words})
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		texts := journal.CleanDrafts(reply.Sentences)
		if len(texts) == 0 {
			empty = ai.ErrBadReply
			return call, nil
		}
		model := reply.Model
		if model == "" {
			model = cr.Model
		}
		drafts, storeErr = journal.ReplaceDrafts(ctx, s.db, userID, ws, texts, promptLang, in.Level, spec.ID, model)
		return call, nil
	})
	switch {
	case err != nil:
		writeAIError(w, r, err)
	case empty != nil:
		writeAIError(w, r, empty)
	case storeErr != nil:
		writeInternal(w, r, storeErr)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"drafts": drafts})
	}
}

// handleListExercises serves GET /api/translation/exercises?workspace=: the caller's translation
// exercises in the workspace, newest first.
func (s *studyAPI) handleListExercises(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	list, err := journal.ListExercises(r.Context(), s.db, userID, ws)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleGetExercise serves GET /api/translation/exercises/{id}?workspace=: one of the caller's
// translation exercises in the workspace: the prompt, their answer, the AI's annotations, summary
// and model translations; 404 for an unknown one.
func (s *studyAPI) handleGetExercise(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	e, err := journal.GetExercise(r.Context(), s.db, userID, ws, r.PathValue("id"))
	if errors.Is(err, journal.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", exerciseNotFound)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// handleDeleteExercise serves DELETE /api/translation/exercises/{id}?workspace=: deletes one of the
// caller's translation exercises in the workspace; 204, 404 for an unknown one.
func (s *studyAPI) handleDeleteExercise(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	err := journal.DeleteExercise(r.Context(), s.db, userID, ws, r.PathValue("id"))
	if errors.Is(err, journal.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", exerciseNotFound)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleCreateExercise serves POST /api/translation/exercises?workspace=
// {id, promptKey, answer, hideRomanisation?}: one provider call reviews the
// answer; the exercise is stored while the call holds the user's AI slot and
// answered. An id already stored (a retry after a lost answer) is answered
// without a call; a failed call stores nothing. Only the prompt, its
// original and the answer are sent, with the journal's explanation language
// and guidance.
func (s *studyAPI) handleCreateExercise(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	var in struct {
		ID               string `json:"id"`
		PromptKey        string `json:"promptKey"`
		Answer           string `json:"answer"`
		HideRomanisation bool   `json:"hideRomanisation"`
	}
	if !decodeBody(w, r, &in, maxExerciseBody, true) {
		return
	}
	if !journal.ValidExerciseID(in.ID) || journal.PromptSource(in.PromptKey) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "The body must be {id, promptKey, answer} with a ULID id and a prompt key.")
		return
	}
	if stored, err := journal.GetExercise(r.Context(), s.db, userID, ws, in.ID); err == nil {
		writeJSON(w, http.StatusOK, stored)
		return
	} else if !errors.Is(err, journal.ErrNotFound) {
		writeInternal(w, r, err)
		return
	}
	var inv *journal.InvalidError
	switch err := journal.CheckAnswer(in.Answer); {
	case errors.Is(err, journal.ErrEmptyAnswer):
		writeAIError(w, r, errEmptyAnswer)
		return
	case errors.Is(err, journal.ErrAnswerTooLong):
		writeAIError(w, r, errAnswerTooLong)
		return
	case errors.As(err, &inv):
		writeError(w, http.StatusBadRequest, "bad_request", inv.Msg)
		return
	}
	answer := strings.TrimSpace(in.Answer)
	t, ok := s.journalTarget(w, r, userID, ws)
	if !ok {
		return
	}
	prompt, err := journal.ResolvePrompt(r.Context(), s.db, userID, ws, t.language, in.PromptKey)
	if errors.Is(err, journal.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", promptUnavailable)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	var out journal.Exercise
	var replyErr, storeErr error
	_, err = s.runAI(r, userID, "translation-review", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		// Under the slot: a retry that finished meanwhile is answered as stored.
		if _, err := journal.GetExercise(ctx, s.db, userID, ws, in.ID); err == nil {
			return ai.CallResult{}, fmt.Errorf("%w: %w", errNoProviderCall, errExerciseStored)
		}
		reply, err := p.ReviewTranslation(ctx, cr, ai.TranslationReviewRequest{
			Language: t.language, ExplanationLanguage: t.settings.ExplanationLanguage, Guidance: t.settings.Guidance,
			Prompt: prompt.Text, PromptLanguage: prompt.Language, Original: prompt.Original, Answer: answer, HideRomanisation: in.HideRomanisation,
		})
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		translations := journal.CleanTranslations(t.language, reply.Translations)
		if len(translations) == 0 {
			replyErr = ai.ErrBadReply
			return call, nil
		}
		anns, drop := journal.ResolveAnnotations(answer, t.language, reply.Annotations)
		if drop.Total() > 0 {
			log.Printf("translation review dropped: %+v", drop)
		}
		model := reply.Model
		if model == "" {
			model = cr.Model
		}
		out, _, storeErr = journal.PutExercise(ctx, s.db, userID, ws, journal.Exercise{
			ID: in.ID, PromptKey: in.PromptKey, Prompt: prompt, Answer: answer, Annotations: anns,
			Summary: journal.ExerciseSummary(reply.Summary), Translations: translations, Model: model, Provider: spec.ID,
		})
		return call, nil
	})
	switch {
	case errors.Is(err, errExerciseStored):
		stored, gerr := journal.GetExercise(r.Context(), s.db, userID, ws, in.ID)
		if gerr != nil {
			writeInternal(w, r, gerr)
			return
		}
		writeJSON(w, http.StatusOK, stored)
	case err != nil:
		writeAIError(w, r, err)
	case replyErr != nil:
		writeAIError(w, r, replyErr)
	case storeErr != nil:
		writeInternal(w, r, storeErr)
	default:
		writeJSON(w, http.StatusOK, out)
	}
}
