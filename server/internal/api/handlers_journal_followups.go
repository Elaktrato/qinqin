package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"qinqin/internal/ai"
	"qinqin/internal/journal"
)

// Follow-up questions about corrections (#298,
// docs/contracts/journal/README.md#follow-up-questions): the same three routes
// for an entry's review and for a conversation.

const (
	maxFollowupAskBody  = 8 << 10 // a question of at most journal.MaxQuestionRunes code points, escaped
	maxFollowupMarkBody = 1 << 10 // an annotation id and a flag
)

// followupSource maps the route's source to the store's.
func followupSource(r *http.Request) string {
	if strings.HasPrefix(r.URL.Path, "/api/journal/conversations/") {
		return journal.SourceConversation
	}
	if strings.HasPrefix(r.URL.Path, "/api/translation/exercises/") {
		return journal.SourceExercise
	}
	return journal.SourceEntry
}

// answerFollowupError maps a follow-up rule or store error to its answer.
func answerFollowupError(w http.ResponseWriter, r *http.Request, err error) {
	var inv *journal.InvalidError
	switch journal.FollowupCode(err) {
	case "not_found":
		writeError(w, http.StatusNotFound, "not_found", "Entry, conversation or exercise not found.")
	case "annotation_not_found":
		writeError(w, http.StatusNotFound, "annotation_not_found", "That correction is not in the review.")
	case "no_review":
		writeError(w, http.StatusConflict, "no_review", "The entry has no review yet.")
	case "review_changed":
		writeError(w, http.StatusConflict, "review_changed", "The entry was reviewed again meanwhile; ask about the new review.")
	case "thread_full":
		writeError(w, http.StatusConflict, "thread_full", fmt.Sprintf("You have asked %d questions about this correction.", journal.MaxThreadQuestions))
	case "followups_full":
		writeError(w, http.StatusConflict, "followups_full", fmt.Sprintf("You have asked %d questions about this review.", journal.MaxDocumentQuestions))
	case "empty":
		writeError(w, http.StatusUnprocessableEntity, "empty", "Write a question first.")
	case "too_long":
		writeError(w, http.StatusRequestEntityTooLarge, "too_long", fmt.Sprintf("The question is longer than %d characters.", journal.MaxQuestionRunes))
	case "bad_request":
		errors.As(err, &inv)
		msg := "Malformed request."
		if inv != nil {
			msg = inv.Msg
		}
		writeError(w, http.StatusBadRequest, "bad_request", msg)
	default:
		writeInternal(w, r, err)
	}
}

// handleGetFollowups serves GET /api/journal/entries/{id}/followups, GET
// /api/journal/conversations/{id}/followups and GET /api/translation/exercises/{id}/followups (each
// ?workspace=): the follow-up questions the caller asked about the corrections of a journal entry,
// a conversation or a translation exercise, with the corrections they marked as not mistakes.
func (s *studyAPI) handleGetFollowups(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	doc, err := journal.GetFollowups(r.Context(), s.db, userID, ws, followupSource(r), r.PathValue("id"))
	if err != nil {
		answerFollowupError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

// handleMarkFollowup serves PUT /api/journal/entries/{id}/followups/marks, PUT
// /api/journal/conversations/{id}/followups/marks and PUT
// /api/translation/exercises/{id}/followups/marks (each ?workspace=) {annotationId, notMistake}:
// the caller marks one correction as not a mistake, or takes the mark back; answers the follow-ups.
func (s *studyAPI) handleMarkFollowup(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	var in struct {
		AnnotationID string `json:"annotationId"`
		NotMistake   *bool  `json:"notMistake"`
	}
	if !decodeBody(w, r, &in, maxFollowupMarkBody, true) {
		return
	}
	if in.NotMistake == nil || in.AnnotationID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "The body must be {annotationId, notMistake}.")
		return
	}
	doc, err := journal.SetNotMistake(r.Context(), s.db, userID, ws, followupSource(r), r.PathValue("id"), in.AnnotationID, *in.NotMistake)
	if err != nil {
		answerFollowupError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

// errFollowupStored: the turn id is stored already (a retry); answer it.
var errFollowupStored = errors.New("api: the follow-up is stored")

func followupAnnotation(a journal.Annotation) ai.FollowUpAnnotation {
	return ai.FollowUpAnnotation{Quote: a.Quote, Correction: a.Correction, Explanation: a.Explanation, Category: a.Category, Kind: a.Kind}
}

// handleAskFollowup serves POST /api/journal/{entries|conversations}/{id}/followups/ask?workspace=
// {annotationId, text, turnId, hideRomanisation?}: one provider call with
// the learner's own key; the question and the answer are stored together
// once the call succeeded, a failed call stores nothing. A retry with a
// stored turnId answers the stored document without a call. What the call
// sends is read again while the question holds the user's one AI slot.
func (s *studyAPI) handleAskFollowup(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	var in struct {
		AnnotationID     string `json:"annotationId"`
		Text             string `json:"text"`
		TurnID           string `json:"turnId"`
		HideRomanisation bool   `json:"hideRomanisation"`
	}
	if !decodeBody(w, r, &in, maxFollowupAskBody, true) {
		return
	}
	if !journal.ValidEntryID(in.TurnID) || len(in.AnnotationID) > 64 {
		writeError(w, http.StatusBadRequest, "bad_request", "The body must be {annotationId, text, turnId} with turnId of 1 to 64 letters, digits, '-' or '_'.")
		return
	}
	source, id := followupSource(r), r.PathValue("id")
	target, err := journal.LoadAskTarget(r.Context(), s.db, userID, ws, source, id, in.AnnotationID)
	if err != nil {
		answerFollowupError(w, r, err)
		return
	}
	if journal.HasFollowupTurn(target.Doc, in.TurnID) {
		writeJSON(w, http.StatusOK, target.Doc)
		return
	}
	if err := journal.CheckAsk(target.Doc, in.AnnotationID, in.Text); err != nil {
		answerFollowupError(w, r, err)
		return
	}
	question := strings.TrimSpace(in.Text)
	t, ok := s.journalTarget(w, r, userID, ws)
	if !ok {
		return
	}
	var out journal.Followups
	var answerErr, storeErr error
	_, err = s.runAI(r, userID, "followup", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		// Under the slot: the review, the annotation and the thread as stored now.
		now, err := journal.LoadAskTarget(ctx, s.db, userID, ws, source, id, in.AnnotationID)
		switch {
		case err != nil:
			return ai.CallResult{}, fmt.Errorf("%w: %w", errNoProviderCall, err)
		case journal.HasFollowupTurn(now.Doc, in.TurnID):
			return ai.CallResult{}, fmt.Errorf("%w: %w", errNoProviderCall, errFollowupStored)
		}
		if err := journal.CheckAsk(now.Doc, in.AnnotationID, question); err != nil {
			return ai.CallResult{}, fmt.Errorf("%w: %w", errNoProviderCall, err)
		}
		req := ai.FollowUpRequest{
			Language: t.language, ExplanationLanguage: t.settings.ExplanationLanguage, Guidance: t.settings.Guidance,
			Text: now.Text, Prompt: now.Prompt, Summary: now.Overall.Summary, Question: question, HideRomanisation: in.HideRomanisation,
		}
		if now.Annotation != nil {
			a := followupAnnotation(*now.Annotation)
			req.Annotation = &a
		} else {
			for _, a := range now.Annotations {
				req.Annotations = append(req.Annotations, followupAnnotation(a))
			}
		}
		for _, th := range now.Doc.Threads {
			if th.AnnotationID == in.AnnotationID {
				for _, m := range th.Messages {
					req.Thread = append(req.Thread, ai.Turn{Role: m.Role, Text: m.Text})
				}
			}
		}
		reply, err := p.FollowUp(ctx, cr, req)
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		answer, aerr := journal.TutorAnswer(reply.Answer)
		if aerr != nil {
			answerErr = aerr
			return call, nil
		}
		model := reply.Model
		if model == "" {
			model = cr.Model
		}
		originalOK := reply.OriginalOK && now.Annotation != nil && now.Annotation.Kind == "mistake"
		// Stored before the slot is released, so a retry with the same turn id
		// finds it. ctx is detached from the client.
		out, storeErr = journal.AppendFollowup(ctx, s.db, userID, ws, source, id, now.ReviewAt, in.AnnotationID, in.TurnID,
			journal.FollowupMessage{Text: question},
			journal.FollowupMessage{Text: answer, OriginalOK: &originalOK, Model: model, Provider: spec.ID})
		return call, nil
	})
	switch {
	case errors.Is(err, errFollowupStored):
		stored, gerr := journal.GetFollowups(r.Context(), s.db, userID, ws, source, id)
		if gerr != nil {
			answerFollowupError(w, r, gerr)
			return
		}
		writeJSON(w, http.StatusOK, stored)
	case errors.Is(err, errNoProviderCall):
		answerFollowupError(w, r, err)
	case err != nil:
		writeAIError(w, r, err)
	case answerErr != nil:
		writeAIError(w, r, ai.ErrBadReply)
	case storeErr != nil:
		answerFollowupError(w, r, storeErr)
	default:
		writeJSON(w, http.StatusOK, out)
	}
}
