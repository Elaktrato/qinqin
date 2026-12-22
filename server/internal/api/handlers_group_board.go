package api

import (
	"net/http"

	"qinqin/internal/groupboard"
	"qinqin/internal/groups"
	"qinqin/internal/permissions"
)

// The weekly group board (docs/contracts/group-board/): members of a group
// who opt in see each other's week (days active, reviews, study minutes),
// ranked per measure. Both routes are gated by the social permission (#319,
// gatedRoutes); the board is declared social (#329, socialRoutes). No route
// takes an access token; the service worker caches neither.

func (s *server) boardStore() *groupboard.Store {
	return &groupboard.Store{DB: s.db, Now: s.now}
}

type boardPerson struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
	Me       bool   `json:"me"`
	groupboard.Numbers
	Ranks groupboard.Ranks `json:"ranks"`
}

// handleGroupBoard serves GET /api/groups/{id}/board?week=: the group's
// weekly board, {on, week, others, people}. week is current (the default)
// or last; each person's week is their own learner week. Only someone on
// the board sees the people on it (others counts them for everyone else);
// people the caller cannot reach (a block either way, or the contact
// rule), whose social permission is denied or who left the group are left
// out: not shown, not ranked, not counted.
func (s *socialAPI) handleGroupBoard(w http.ResponseWriter, r *http.Request) {
	u, gid, _, ok := s.requireGroup(w, r, false)
	if !ok {
		return
	}
	week := r.URL.Query().Get("week")
	if week == "" {
		week = groupboard.WeekCurrent
	}
	if week != groupboard.WeekCurrent && week != groupboard.WeekLast {
		writeError(w, http.StatusBadRequest, "bad_request", "week must be current or last.")
		return
	}
	ctx, st := r.Context(), s.boardStore()
	members, err := st.Members(ctx, gid)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	reach := s.reachOf(r, u)
	on := false
	var shown []groupboard.Member
	for _, m := range members {
		if m.UserID == u.ID {
			on = true
			shown = append(shown, m)
			continue
		}
		if !reach.ok(m.UserID) {
			if reach.err != nil {
				writeInternal(w, r, reach.err)
				return
			}
			continue
		}
		ms, err := groups.StandingOf(ctx, s.db, gid, m.UserID)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if !ms.Active() {
			continue
		}
		d, err := permissions.AllowedUser(ctx, s.db, m.UserID, permissions.Social)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if d.Allowed {
			shown = append(shown, m)
		}
	}
	others := len(shown)
	if on {
		others--
	}
	people := []boardPerson{}
	if on {
		rows := make([]groupboard.Numbers, 0, len(shown))
		for _, m := range shown {
			n, err := groupboard.Week(ctx, s.db, m.UserID, week, s.now())
			if err != nil {
				writeInternal(w, r, err)
				return
			}
			rows = append(rows, n)
			people = append(people, boardPerson{UserID: m.UserID, Username: m.Username, Me: m.UserID == u.ID, Numbers: n})
		}
		for i, rk := range groupboard.Rank(rows) {
			people[i].Ranks = rk
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"on": on, "week": week, "others": others, "people": people})
}

// handlePutGroupBoard serves PUT /api/groups/{id}/board/me {on}: the caller
// puts themself on the group's weekly board, or takes themself off; {on}.
func (s *socialAPI) handlePutGroupBoard(w http.ResponseWriter, r *http.Request) {
	u, gid, _, ok := s.requireGroup(w, r, false)
	if !ok {
		return
	}
	var in struct {
		On *bool `json:"on"`
	}
	if !decodeBody(w, r, &in, maxPermissionsBody, true) {
		return
	}
	if in.On == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "on is required.")
		return
	}
	if err := s.boardStore().Set(r.Context(), gid, u.ID, *in.On); err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"on": *in.On})
}
