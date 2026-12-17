package api

import (
	"net/http"

	"qinqin/internal/socialmilestones"
)

// handleCommunityMilestones serves GET /api/milestones/community: the
// instants behind the caller's Community achievements, {instants}: per
// family (friends-made, claps-received, deck-importers, challenges-joined,
// challenges-completed) the RFC 3339 instants of its units, oldest first, at
// most the family's highest tier. Only the caller's own rows; gated by the
// social permission.
func (s *socialAPI) handleCommunityMilestones(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	in, err := socialmilestones.Of(r.Context(), s.db, u.ID, s.now())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"instants": in})
}
