package api

import (
	"context"
	"errors"
	"net/http"

	"qinqin/internal/activityfeed"
	"qinqin/internal/permissions"
)

// The group activity feed (#335, docs/contracts/activity-feed/): a person's
// milestones, opt-in per kind (all off), shown to the members of the groups
// they share with; one reaction, no comments. Every route is gated by
// shareActivity (#319, gatedRoutes); the feed and the reaction are declared
// social (#329, activity_social.go). No route takes an access token; the
// service worker caches none.

func (s *server) activityStore() *activityfeed.Store {
	return &activityfeed.Store{DB: s.db, Now: s.now}
}

// activityReach is who may reach whom in the feed: #329's interaction
// decision and both people's shareActivity permission.
func (s *server) activityReach(ctx context.Context, me, other int64) (bool, error) {
	for _, u := range []int64{me, other} {
		d, err := permissions.AllowedUser(ctx, s.db, u, permissions.ShareActivity)
		if err != nil || !d.Allowed {
			return false, err
		}
	}
	if me == other {
		return true, nil
	}
	return s.safetyStore().CanInteract(ctx, me, other)
}

func activityFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, activityfeed.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, activityfeed.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	default:
		writeInternal(w, r, err)
	}
}

// handleActivitySharing serves GET /api/activity/sharing: what the caller shares with their friends
// and groups in the activity feed, {sharing}: the kinds of activity and the groups that see them.
func (s *socialAPI) handleActivitySharing(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	sh, err := s.activityStore().Sharing(r.Context(), u.ID)
	if err != nil {
		activityFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sharing": sh})
}

// handlePutActivitySharing serves PUT /api/activity/sharing {kinds,
// groups}: both required; groups must be the caller's active memberships.
func (s *socialAPI) handlePutActivitySharing(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Kinds  *activityfeed.KindSet `json:"kinds"`
		Groups *[]int64              `json:"groups"`
	}
	if !decodeBody(w, r, &in, maxShareBody, true) {
		return
	}
	if in.Kinds == nil || in.Groups == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "kinds and groups are required.")
		return
	}
	sh, err := s.activityStore().SetSharing(r.Context(), u.ID, activityfeed.Sharing{Kinds: *in.Kinds, Groups: *in.Groups})
	if err != nil {
		activityFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sharing": sh})
}

// handleGroupActivity serves GET /api/groups/{id}/activity: {items} of the
// members who share with the group and are in the caller's reach.
func (s *socialAPI) handleGroupActivity(w http.ResponseWriter, r *http.Request) {
	u, gid, _, ok := s.requireGroup(w, r, false)
	if !ok {
		return
	}
	blocked, err := s.blockedPeers(r, u)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	var failed error
	seen := map[int64]bool{}
	keep := func(author int64) bool {
		if done, ok := seen[author]; ok {
			return done
		}
		allowed := false
		if !blocked[author] && failed == nil {
			allowed, failed = s.activityReach(r.Context(), u.ID, author)
		}
		seen[author] = allowed
		return allowed
	}
	items, err := s.activityStore().Feed(r.Context(), u.ID, gid, keep)
	if err == nil {
		err = failed
	}
	if err != nil {
		activityFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": feedItems(items)})
}

// handleActivityPreview serves GET /api/groups/{id}/activity/preview: every
// item of the caller's, of every kind, as the group would see it.
func (s *socialAPI) handleActivityPreview(w http.ResponseWriter, r *http.Request) {
	u, gid, _, ok := s.requireGroup(w, r, false)
	if !ok {
		return
	}
	items, err := s.activityStore().Preview(r.Context(), u.ID, gid)
	if err != nil {
		activityFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": feedItems(items)})
}

// handleActivityReaction serves PUT /api/groups/{id}/activity/reaction
// {userId, item, reacted}: {reactions, reacted}. An item the caller does not
// see in the group, or its author out of reach: 404; one's own: 422.
func (s *socialAPI) handleActivityReaction(w http.ResponseWriter, r *http.Request) {
	u, gid, _, ok := s.requireGroup(w, r, false)
	if !ok {
		return
	}
	var in struct {
		UserID  *int64  `json:"userId"`
		Item    *string `json:"item"`
		Reacted *bool   `json:"reacted"`
	}
	if !decodeBody(w, r, &in, maxShareBody, true) {
		return
	}
	if in.UserID == nil || in.Item == nil || in.Reacted == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "userId, item and reacted are required.")
		return
	}
	if *in.UserID != u.ID {
		reach, err := s.activityReach(r.Context(), u.ID, *in.UserID)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if !reach {
			markSocialChecked(r)
			writeError(w, http.StatusNotFound, "not_found", "Not found.")
			return
		}
		if !s.requireInteract(w, r, u, *in.UserID) {
			return
		}
	} else {
		markSocialChecked(r) // one's own item: 422 below, nobody reached
	}
	n, reacted, err := s.activityStore().React(r.Context(), u.ID, gid, *in.UserID, *in.Item, *in.Reacted)
	if err != nil {
		activityFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reactions": n, "reacted": reacted})
}

func feedItems(items []activityfeed.Item) []activityfeed.Item {
	if items == nil {
		return []activityfeed.Item{}
	}
	return items
}
