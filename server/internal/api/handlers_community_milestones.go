package api

import (
	"net/http"

	"qinqin/internal/socialmilestones"
)

// handleCommunityMilestones serves GET /api/milestones/community: the days
// behind the caller's Community achievements, {days}: per family
// (friends-made, claps-received, deck-importers, challenges-joined,
// challenges-completed) the caller's learner days (YYYY-MM-DD) of its units,
// oldest first, at most the family's highest tier. Only the caller's own rows; gated by the
// social permission.
func (s *socialAPI) handleCommunityMilestones(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	in, err := socialmilestones.Of(r.Context(), s.db, u.ID, s.now())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"days": in})
}
