package api

import (
	"context"
	"errors"
	"net/http"

	"qinqin/internal/corrections"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/notify"
	"qinqin/internal/pack"
)

// Dictionary corrections (#333, docs/contracts/corrections/): a learner
// suggests a correction of one field of an entry for the server or one of
// their groups; the scope's reviewers (server admins for the server, the
// group's group admins for a group) decide; approved ones are layered on
// the packs in the entry, bases and lookup answers. The queues and
// decisions are declared social (#329: a reviewer and an author who blocked
// each other do not meet; reverting works across a block). No route takes
// an access token.

func (s *server) correctionsStore() *corrections.Store {
	return &corrections.Store{DB: s.db, Now: s.now}
}

func correctionFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, corrections.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, corrections.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, corrections.ErrState):
		writeError(w, http.StatusConflict, "conflict", "The correction is not in a state this decision applies to.")
	default:
		writeInternal(w, r, err)
	}
}

// correctionLayer loads the approved corrections of the entries that the
// request's viewer sees: the server's, and their active groups' (#318's
// viewer); an anonymous caller gets the server's.
func (s *server) correctionLayer(ctx context.Context, ids []int64) (map[int64][]corrections.Correction, error) {
	var groupIDs []int64
	if v, _ := pack.ViewerOf(ctx); v != nil {
		groupIDs = v.Groups
	}
	return s.correctionsStore().Approved(ctx, ids, groupIDs)
}

// correctEntries layers the corrections on each entry (pack values in,
// corrected values out); applied is per entry id.
func (s *server) correctEntries(ctx context.Context, es []lexicon.Entry) ([]lexicon.Entry, map[int64][]corrections.Applied, error) {
	ids := make([]int64, len(es))
	for i, e := range es {
		ids[i] = e.ID
	}
	layer, err := s.correctionLayer(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	out := make([]lexicon.Entry, len(es))
	applied := map[int64][]corrections.Applied{}
	for i, e := range es {
		if len(layer[e.ID]) == 0 {
			out[i] = e
			continue
		}
		var a []corrections.Applied
		out[i], a, _ = corrections.Apply(e, layer[e.ID])
		applied[e.ID] = a
	}
	return out, applied, nil
}

// appliedCorrection is one correction applied to an entry answer: the page
// labels it ("corrected on this server" or "in <group>") and offers Report.
type appliedCorrection struct {
	ID      int64                 `json:"id"`
	Kind    string                `json:"kind"`
	Group   *corrections.GroupRef `json:"group"`
	Example *corrections.Example  `json:"example,omitempty"`
}

// correctedEntryResponse builds the entry answer of e with the viewer's
// correction layer applied (before the caller's personal overlay).
func (s *server) correctedEntryResponse(ctx context.Context, e *lexicon.Entry, viewerID int64, glossLanguage string) (*entryResponse, error) {
	fixed, applied, err := s.correctEntries(ctx, []lexicon.Entry{*e})
	if err != nil {
		return nil, err
	}
	resp, err := buildEntryResponse(ctx, s.db, &fixed[0], viewerID, glossLanguage)
	if err != nil {
		return nil, err
	}
	resp.Corrections = []appliedCorrection{}
	for _, a := range applied[e.ID] {
		v := appliedCorrection{ID: a.ID, Kind: a.Kind, Example: a.Patch.Example}
		if a.GroupID != nil {
			v.Group = &corrections.GroupRef{ID: *a.GroupID, Name: a.GroupName}
		}
		resp.Corrections = append(resp.Corrections, v)
		if a.SenseIndex >= 0 && a.SenseIndex < len(resp.SenseGroups) {
			scope := pack.ScopeServer
			if a.GroupID != nil {
				scope = pack.ScopeGroup
			}
			resp.SenseGroups[a.SenseIndex].Corrected = scope
			resp.SenseGroups[a.SenseIndex].CorrectionID = a.ID
		}
	}
	return resp, nil
}

type correctionBody struct {
	Kind    string            `json:"kind"`
	GroupID *int64            `json:"groupId"`
	Patch   corrections.Patch `json:"patch"`
	Reason  string            `json:"reason"`
	Source  string            `json:"source"`
}

// handleSuggestCorrection serves POST /api/entries/{id}/corrections {kind,
// groupId?, patch, reason, source}: 201 with the suggestion. Nobody is
// reached here: the queues check each author (the guard's check is
// blockedPeers). Budget suggest.
func (s *socialAPI) handleSuggestCorrection(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	var in correctionBody
	if !decodeBody(w, r, &in, maxShareBody, true) {
		return
	}
	if _, err := s.blockedPeers(r, u); err != nil {
		writeInternal(w, r, err)
		return
	}
	if !s.socialBudget(w, u.ID, "suggest") {
		return
	}
	it, err := s.correctionsStore().Suggest(r.Context(), u.ID, e, corrections.Input{
		Kind: in.Kind, GroupID: in.GroupID, Patch: in.Patch, Reason: in.Reason, Source: in.Source})
	if err != nil {
		correctionFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, it)
}

// handleMyCorrections serves GET /api/corrections/mine: {corrections: [...]}
// the caller suggested, newest first, with the status and the note back.
func (s *socialAPI) handleMyCorrections(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	list, err := s.correctionsStore().Mine(r.Context(), u.ID)
	if err != nil {
		correctionFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"corrections": list})
}

// handleWithdrawCorrection serves DELETE /api/corrections/{id}: the caller's
// own waiting suggestion goes (another's, a decided one or none: 404).
func (s *socialAPI) handleWithdrawCorrection(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := groupPathID(w, r, "id", "correction")
	if !ok {
		return
	}
	if err := s.correctionsStore().Withdraw(r.Context(), u.ID, id); err != nil {
		correctionFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// correctionQueue answers a scope's queue (group nil: the server's),
// leaving out the authors the reviewer blocked or is blocked by.
func (s *server) correctionQueue(w http.ResponseWriter, r *http.Request, me *model.User, group *int64) {
	blocked, err := s.blockedPeers(r, me)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	list, err := s.correctionsStore().Queue(r.Context(), group, r.URL.Query().Get("status"), func(author int64) bool { return !blocked[author] })
	if err != nil {
		correctionFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"corrections": list})
}

// correctionDecision applies a reviewer's decision {action, patch?, note}
// to correction id of the scope. Approving or rejecting needs the reviewer
// and the author in reach (else 404, like an unknown id); reverting removes
// content and works across a block.
func (s *server) correctionDecision(w http.ResponseWriter, r *http.Request, me *model.User, group *int64, id int64) {
	var d corrections.Decision
	if !decodeBody(w, r, &d, maxShareBody, true) {
		return
	}
	var failed error
	d.Allow = func(author int64) bool {
		ok, err := s.safetyStore().CanInteract(r.Context(), me.ID, author)
		failed = err
		return ok && err == nil
	}
	// Reverting reaches nobody new (it ends contact); the other actions
	// check the author through Allow. Either way the decision was made.
	markSocialChecked(r)
	it, err := s.correctionsStore().Decide(r.Context(), me.ID, group, id, d)
	if failed != nil {
		err = failed
	}
	if err != nil {
		correctionFail(w, r, err)
		return
	}
	if d.Action == corrections.ActionApprove && it.Status == corrections.StatusApproved && it.AuthorID() != 0 {
		// The inbox (#365): the author hears their correction was accepted.
		detail := ""
		if it.Group != nil {
			detail = it.Group.Name
		}
		s.inboxAdd(r.Context(), it.AuthorID(), notify.Event{Kind: notify.CorrectionAccepted, Ref: it.ID, Subject: it.Entry.Written, Detail: detail})
	}
	writeJSON(w, http.StatusOK, it)
}

// correctionExport answers a scope's approved corrections as a JSON file
// (no person is named; each carries its licence).
func (s *server) correctionExport(w http.ResponseWriter, r *http.Request, group *int64, name string) {
	list, err := s.correctionsStore().Export(r.Context(), group)
	if err != nil {
		correctionFail(w, r, err)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	writeJSON(w, http.StatusOK, map[string]any{
		"format":       "qinqin-corrections",
		"version":      1,
		"exportedAt":   s.now().UTC().Format("2006-01-02T15:04:05Z"),
		"contributors": "contributors of this server",
		"corrections":  list,
	})
}

// handleAdminCorrections serves GET /api/admin/corrections?status=: the
// server scope's queue.
func (s *socialAPI) handleAdminCorrections(w http.ResponseWriter, r *http.Request) {
	s.correctionQueue(w, r, userOf(r), nil)
}

// handleAdminCorrectionDecision serves POST /api/admin/corrections/{id}/decision {action, patch?,
// note}: an administrator approves, rejects or reverts a server-wide correction
// (correctionDecision); an author out of reach is 404 like an unknown id.
func (s *socialAPI) handleAdminCorrectionDecision(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := groupPathID(w, r, "id", "correction")
	if !ok {
		return
	}
	s.correctionDecision(w, r, u, nil, id)
}

// handleAdminCorrectionExport serves GET /api/admin/corrections/export: the server's approved
// corrections as a JSON file download (no person named; each carries its licence).
func (s *socialAPI) handleAdminCorrectionExport(w http.ResponseWriter, r *http.Request) {
	s.correctionExport(w, r, nil, "qinqin-corrections.json")
}

// handleGroupCorrections serves GET /api/groups/{id}/corrections?status=:
// the group's queue, for its group admins.
func (s *socialAPI) handleGroupCorrections(w http.ResponseWriter, r *http.Request) {
	gid := groupOf(r)
	s.correctionQueue(w, r, userOf(r), &gid)
}

// handleGroupCorrectionDecision serves POST /api/groups/{id}/corrections/{correctionId}/decision
// {action, patch?, note}: a group admin approves, rejects or reverts a correction made in the group
// (correctionDecision); an author out of reach is 404 like an unknown id.
func (s *socialAPI) handleGroupCorrectionDecision(w http.ResponseWriter, r *http.Request) {
	u, gid := userOf(r), groupOf(r)
	id, ok := groupPathID(w, r, "correctionId", "correction")
	if !ok {
		return
	}
	s.correctionDecision(w, r, u, &gid, id)
}

// handleGroupCorrectionExport serves GET /api/groups/{id}/corrections/export: the group's approved
// corrections as a JSON file download (no person named; each carries its licence).
func (s *socialAPI) handleGroupCorrectionExport(w http.ResponseWriter, r *http.Request) {
	gid := groupOf(r)
	s.correctionExport(w, r, &gid, "qinqin-group-corrections.json")
}
