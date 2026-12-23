package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"qinqin/internal/ai"
	"qinqin/internal/model"
	"qinqin/internal/sentences"
)

// The translation of an own sentence (#184, Read the sentence,
// docs/contracts/cards/read-sentence.json): typed by the learner, or written
// by AI with their own key and marked as such.

// maxTranslationBody caps PUT …/translation: one translation of at most 400
// code points (4 bytes each), JSON-escaped.
const maxTranslationBody = 16 << 10

// ownSentenceScope is the signed-in caller, the entry and the sentence id of
// the path: 401 before 404; a malformed sentence id is 404.
func (s *server) ownSentenceScope(w http.ResponseWriter, r *http.Request) (*model.User, int64, int64, bool) {
	u, e, ok := s.examplesScope(w, r)
	if !ok {
		return nil, 0, 0, false
	}
	sentenceID, ok := pathID(r, "sentenceId")
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Sentence not found.")
		return nil, 0, 0, false
	}
	return u, e.ID, sentenceID, true
}

// handlePutSentenceTranslation serves PUT
// /api/entries/{id}/sentences/{sentenceId}/translation {translation}: the
// caller's own sentence takes the cleaned translation (an empty one clears
// it) and loses an AI mark. 200 with the sentence; 404 for a pack sentence,
// another user's or a deleted one; 422 for one over 400 code points.
func (s *dictAPI) handlePutSentenceTranslation(w http.ResponseWriter, r *http.Request) {
	u, entryID, sentenceID, ok := s.ownSentenceScope(w, r)
	if !ok {
		return
	}
	var in struct {
		Translation *string `json:"translation"`
	}
	if !decodeBody(w, r, &in, maxTranslationBody, true) {
		return
	}
	if in.Translation == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "The body must be {translation} with a string.")
		return
	}
	text, err := sentences.CleanTranslation(*in.Translation)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", fmt.Sprintf("A translation is limited to %d characters.", sentences.MaxTranslationRunes))
		return
	}
	out, err := sentences.SetTranslation(r.Context(), s.db, u.ID, entryID, sentenceID, text, nil)
	if err != nil {
		answerExamplesError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// handleAITranslateSentence serves POST
// /api/entries/{id}/sentences/{sentenceId}/translation/ai: one provider call
// with the caller's own key (the journal's limiter: the hourly limit and one
// call in flight) translates their own sentence; the cleaned answer is
// stored marked with the provider and model and the sentence answered (200).
// An empty or over-long answer is the provider error bad_reply and stores
// nothing. The key is decrypted for the call only; it is never logged.
func (s *dictAPI) handleAITranslateSentence(w http.ResponseWriter, r *http.Request) {
	u, entryID, sentenceID, ok := s.ownSentenceScope(w, r)
	if !ok {
		return
	}
	if _, err := sentences.OwnOnEntry(r.Context(), s.db, u.ID, entryID, sentenceID); err != nil {
		answerExamplesError(w, r, err)
		return
	}
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	// The word's glosses the request is given: English first, as the prompt
	// asks for an English translation (docs/contracts/senses, "Server lists").
	const gloss = "en"
	var stored model.Sentence
	var storeErr error
	_, err := s.runAI(r, u.ID, "translate", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		// Under the slot: the sentence as stored now (a delete in between is 404).
		own, err := sentences.OwnOnEntry(ctx, s.db, u.ID, entryID, sentenceID)
		if err != nil {
			return ai.CallResult{}, fmt.Errorf("%w: %w", errNoProviderCall, err)
		}
		reply, err := p.Translate(ctx, cr, sentences.TranslateRequestFor(*e, own.Hanzi, gloss))
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		text, err := sentences.CleanTranslation(reply.Translation)
		if err != nil || text == "" {
			return call, ai.ErrBadReply
		}
		modelID := reply.Model
		if modelID == "" {
			modelID = cr.Model
		}
		stored, storeErr = sentences.SetTranslation(ctx, s.db, u.ID, entryID, sentenceID, text, &model.SentenceAI{Provider: spec.ID, Model: modelID})
		return call, nil
	})
	switch {
	case errors.Is(err, errNoProviderCall):
		answerExamplesError(w, r, err)
	case err != nil:
		writeAIError(w, r, err)
	case errors.Is(storeErr, sentences.ErrSentenceNotFound):
		// Deleted while the call ran: the translation has nowhere to go.
		answerExamplesError(w, r, storeErr)
	case storeErr != nil:
		writeInternal(w, r, storeErr)
	default:
		writeJSON(w, http.StatusOK, stored)
	}
}
