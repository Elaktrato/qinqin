package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/journal"
	"qinqin/internal/mail"
	"qinqin/internal/workspaces"
)

const (
	maxJournalBody    = 4 << 10 // POST /api/journal/review and /suggestions: two ids
	maxReviewRunes    = 5000
	aiProviderTimeout = 170 * time.Second
)

var errEmptyEntry = &apiError{"empty", "Write something first."}

// aiTarget is what an AI route needs after the common checks.
type aiTarget struct {
	userID   int64
	ws       int64
	language string
	settings journal.Settings
}

// journalTarget resolves the owned workspace, its language and the journal
// settings. A foreign or unknown workspace is a 404.
func (s *server) journalTarget(w http.ResponseWriter, r *http.Request, userID, workspaceID int64) (aiTarget, bool) {
	lang, err := workspaces.Language(r.Context(), s.db, userID, workspaceID)
	if errors.Is(err, workspaces.ErrNotFound) {
		writeError(w, http.StatusNotFound, "workspace_not_found", "No such workspace.")
		return aiTarget{}, false
	}
	if err != nil {
		writeInternal(w, r, err)
		return aiTarget{}, false
	}
	settings, err := journal.GetSettingsFor(r.Context(), s.db, userID, workspaceID, r.Header.Get("Accept-Language"), mail.Languages())
	if err != nil {
		writeInternal(w, r, err)
		return aiTarget{}, false
	}
	return aiTarget{userID: userID, ws: workspaceID, language: lang, settings: settings}, true
}

// aiRun is what a finished provider call used.
type aiRun struct {
	Creds ai.Credentials
	Spec  ai.ProviderSpec
}

// runAI performs one provider call for the user with the key aiSource
// chose: their own (a user can only ever reach their own selection and
// their own keys) or the server's (#342, after the budget check). The
// hourly limit and the one-in-flight lock are taken, and the call runs
// detached from the client (a proxy cutting the request must not lose a
// paid answer) with a 170 s timeout. Every provider call the action made is
// recorded, repairs included.
func (s *server) runAI(r *http.Request, userID int64, kind string, call func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, c ai.Credentials) (ai.CallResult, error)) (aiRun, error) {
	// #319 and #342: aiOwnKey for the person's own key, aiServerKey for the
	// server's, whichever route asks.
	source, err := s.aiSource(r.Context(), userID)
	if err != nil {
		return aiRun{}, err
	}
	if err := s.aiUsable(); err != nil {
		return aiRun{}, err
	}
	release, err := s.ai.Limiter.Acquire(r.Context(), userID)
	if err != nil {
		return aiRun{}, err
	}
	defer release()
	if s.test.aiSlotHook != nil {
		s.test.aiSlotHook(kind, "acquired")
		defer s.test.aiSlotHook(kind, "releasing")
	}
	// Only a call that may run decrypts the key and stamps last_used_at.
	provider, spec, creds, err := s.resolveAI(r.Context(), userID, source)
	if err != nil {
		return aiRun{}, err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), aiProviderTimeout)
	defer cancel()
	res, err := call(ctx, provider, spec, creds)
	if errors.Is(err, errNoProviderCall) {
		return aiRun{Creds: creds, Spec: spec}, err // nothing was sent: nothing to record or log
	}
	s.recordAICalls(ctx, userID, kind, spec.ID, creds.Model, source, res, err)
	run := aiRun{Creds: creds, Spec: spec}
	if err != nil {
		// Never err.Error(): provider errors can carry request details.
		log.Printf("ai %s failed: provider=%s code=%q", kind, spec.ID, ai.Code(err))
		return run, err
	}
	return run, nil
}

// recordAICalls writes one ai_calls row per provider call the action made,
// and adds them to the person's month when they went with the server's
// key. An adapter that reports no Calls made one call.
func (s *server) recordAICalls(ctx context.Context, userID int64, kind, provider, model string, source ai.Source, res ai.CallResult, callErr error) {
	// The call's own context may have ended with its deadline: a call that
	// was sent (and may be billed) is still counted, on the hour and on the
	// server key's budget.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	if res.Model != "" {
		model = res.Model
	}
	calls := res.Calls
	if len(calls) == 0 {
		calls = []ai.CallUsage{{Kind: kind, Usage: res.Usage}}
	}
	for i, c := range calls {
		ok := callErr == nil || i < len(calls)-1
		if rerr := s.ai.Limiter.Record(ctx, ai.Call{UserID: userID, Kind: c.Kind, Model: model, Provider: provider, OK: ok, Usage: c.Usage}); rerr != nil {
			log.Printf("ai: record %s call: %v", c.Kind, rerr)
		}
	}
	if source == ai.SourceServer {
		s.recordServerSpend(ctx, userID, calls)
	}
}

// handleJournalReview serves POST /api/journal/review {workspaceId, entryId}: one AI call with the
// caller's key (or the server's) reviews a journal entry; the corrections are matched to the text
// and stored, and the review answered. 404 for an unknown entry, the journal's AI errors and limits
// otherwise.
func (s *studyAPI) handleJournalReview(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var req struct {
		WorkspaceID int64  `json:"workspaceId"`
		EntryID     string `json:"entryId"`
	}
	if !decodeBody(w, r, &req, maxJournalBody, true) {
		return
	}
	if req.EntryID == "" || len(req.EntryID) > 200 {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return
	}
	t, ok := s.journalTarget(w, r, u.ID, req.WorkspaceID)
	if !ok {
		return
	}
	entry, err := journal.GetEntry(r.Context(), s.db, u.ID, t.ws, req.EntryID)
	if errors.Is(err, journal.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Entry not found.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	text := entry.Text
	switch {
	case utf8.RuneCountInString(text) > maxReviewRunes:
		writeAIError(w, r, errTooLong)
		return
	case strings.TrimSpace(text) == "":
		writeAIError(w, r, errEmptyEntry)
		return
	}

	var reply ai.ReviewReply
	run, err := s.runAI(r, u.ID, "review", func(ctx context.Context, p ai.Provider, _ ai.ProviderSpec, c ai.Credentials) (ai.CallResult, error) {
		var err error
		reply, err = p.Review(ctx, c, ai.ReviewRequest{
			Language: t.language, ExplanationLanguage: t.settings.ExplanationLanguage,
			Guidance: t.settings.Guidance, Text: text,
		})
		return ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}, err
	})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	anns, drop := journal.ResolveAnnotations(text, t.language, reply.Annotations)
	if drop.Total() > 0 {
		log.Printf("review dropped: %+v", drop)
	}
	rev := journal.Review{
		EntryID: entry.ID, TextHash: journal.TextHash(text), Annotations: anns, Overall: reply.Overall,
		Model: reply.Model, Provider: run.Spec.ID, Dropped: drop, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if rev.Annotations == nil {
		rev.Annotations = []journal.Annotation{}
	}
	rev.FallbackFrom = reply.FallbackFrom
	wctx := context.WithoutCancel(r.Context())
	// The entry may have been deleted while the provider worked: PutReview
	// writes nothing then, so no orphaned review is left behind.
	if err := journal.PutReview(wctx, s.db, u.ID, t.ws, rev); errors.Is(err, journal.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Entry not found.")
		return
	} else if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, rev)
}

// handleJournalSuggestions serves POST /api/journal/suggestions {workspaceId}: one AI call with the
// caller's key (or the server's) suggests writing topics for the workspace's language and level;
// they replace the stored suggestions and are answered. The journal's AI errors and limits apply.
func (s *studyAPI) handleJournalSuggestions(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var req struct {
		WorkspaceID int64 `json:"workspaceId"`
	}
	if !decodeBody(w, r, &req, maxJournalBody, true) {
		return
	}
	t, ok := s.journalTarget(w, r, u.ID, req.WorkspaceID)
	if !ok {
		return
	}
	words, recent, err := journal.SuggestionInput(r.Context(), s.db, u.ID, t.ws, time.Now())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	var reply ai.SuggestReply
	run, err := s.runAI(r, u.ID, "suggest", func(ctx context.Context, p ai.Provider, _ ai.ProviderSpec, c ai.Credentials) (ai.CallResult, error) {
		var err error
		reply, err = p.Suggest(ctx, c, ai.SuggestRequest{
			Language: t.language, ExplanationLanguage: t.settings.ExplanationLanguage, Words: words, Recent: recent,
		})
		return ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}, err
	})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	doc := journal.Suggestions{
		Items: journal.FilterSuggestionWords(reply.Items, words), Model: reply.Model, Provider: run.Spec.ID,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if doc.Items == nil {
		doc.Items = []ai.SuggestionItem{}
	}
	if err := journal.PutSuggestions(context.WithoutCancel(r.Context()), s.db, u.ID, t.ws, doc); err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

// handleJournalCapabilities serves GET /api/journal/capabilities?workspace=: what the journal can
// do for the caller in that workspace: their AI status and whether text recognition from photos
// (OCR) is available.
func (s *studyAPI) handleJournalCapabilities(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, err := strconv.ParseInt(r.URL.Query().Get("workspace"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "workspace must be an integer.")
		return
	}
	t, ok := s.journalTarget(w, r, u.ID, id)
	if !ok {
		return
	}
	caps, err := s.readingCapabilities(r.Context(), u.ID, t.language)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, caps)
}
