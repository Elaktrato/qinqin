package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/friends"
	"qinqin/internal/model"
	"qinqin/internal/notify"
	"qinqin/internal/permissions"
	"qinqin/internal/studyday"
)

// Friends (#236, docs/contracts/friends/): requests, friendships, what each
// person shares, nudges and a shared goal per pair. Every route is gated by
// the social permission (#319, gatedRoutes) and declared social (#329,
// socialRoutes) or exempted with its reason (notSocial). No route takes an
// access token; the service worker caches none.

func (s *server) friendsStore() *friends.Store { return &friends.Store{DB: s.db, Now: s.now} }

// friendsFail maps the store's errors to responses.
func (s *server) friendsFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, friends.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, friends.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, friends.ErrTooMany):
		writeError(w, http.StatusConflict, "friend_limit", "You already have 100 friends.")
	default:
		writeInternal(w, r, err)
	}
}

// canReach is who may reach whom among friends: #329's interaction
// decision (blocks, disabled accounts, the contact rule) and the other
// person's social permission (switched off, they are out of reach).
func (s *server) canReach(ctx context.Context, me, other int64) (bool, error) {
	ok, err := s.safetyStore().CanInteract(ctx, me, other)
	if err != nil || !ok || me == other {
		return ok, err
	}
	d, err := permissions.AllowedUser(ctx, s.db, other, permissions.Social)
	return d.Allowed, err
}

// requireReach is requireInteract with the other person's social
// permission: false means 404 (or 500) was written.
func (s *server) requireReach(w http.ResponseWriter, r *http.Request, me *model.User, other int64) bool {
	ok, err := s.canReach(r.Context(), me.ID, other)
	if err != nil {
		writeInternal(w, r, err)
		return false
	}
	markSocialChecked(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return false
	}
	return true
}

type friendGoalSide struct {
	Days int `json:"days"`
}

type friendGoalView struct {
	Minutes      int             `json:"minutes"`
	Week         string          `json:"week"`
	ProposedByMe bool            `json:"proposedByMe"`
	Accepted     bool            `json:"accepted"`
	Me           *friendGoalSide `json:"me"`
	Friend       *friendGoalSide `json:"friend"`
}

type friendView struct {
	friends.Friend
	Shared friends.Shared  `json:"shared"`
	Goal   *friendGoalView `json:"goal"`
}

// handleFriends serves GET /api/friends: the caller's switches, their
// friends (each with what they share and the pair's goal) and the waiting
// requests both ways. People out of reach are left out.
func (s *socialAPI) handleFriends(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	ctx, st, now := r.Context(), s.friendsStore(), s.now()
	sharing, err := st.SharingOf(ctx, u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	list, err := st.Friends(ctx, u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	myDay, err := friends.DayOf(ctx, s.db, u.ID, now)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := []friendView{}
	for _, f := range list {
		ok, err := s.canReach(ctx, u.ID, f.UserID)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if !ok {
			continue
		}
		view, err := s.friendViewOf(ctx, u.ID, f, myDay, now)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		out = append(out, view)
	}
	in, outgoing, err := st.Requests(ctx, u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	incoming := []friends.Incoming{}
	for _, q := range in {
		ok, err := s.canReach(ctx, u.ID, q.UserID)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if ok {
			incoming = append(incoming, q)
		}
	}
	markSocialChecked(r)
	writeJSON(w, http.StatusOK, map[string]any{"sharing": sharing, "friends": out, "incoming": incoming, "outgoing": outgoing})
}

// friendViewOf builds one friend's entry. Each person's learner days are
// read once: mine by the caller for the whole list, the friend's here
// (#589).
func (s *server) friendViewOf(ctx context.Context, me int64, f friends.Friend, myDay friends.Day, now time.Time) (friendView, error) {
	st := s.friendsStore()
	view := friendView{Friend: f}
	sh, err := st.SharingOf(ctx, f.UserID)
	if err != nil {
		return view, err
	}
	theirDay, err := friends.DayOf(ctx, s.db, f.UserID, now)
	if err != nil {
		return view, err
	}
	if view.Shared, err = friends.NumbersOn(ctx, s.db, f.UserID, sh, theirDay); err != nil {
		return view, err
	}
	week := friends.Monday(myDay.Today)
	if theirs := friends.Monday(theirDay.Today); theirs.Before(week) {
		week = theirs
	}
	g, err := st.GoalOf(ctx, me, f.UserID, week.String())
	if err != nil || g == nil {
		return view, err
	}
	gv := &friendGoalView{Minutes: g.Minutes, Week: g.Week, ProposedByMe: g.ProposedBy == me, Accepted: g.Accepted}
	if g.Accepted {
		monday, err := studyday.ParseDate(g.Week)
		if err != nil {
			return view, err
		}
		a, err := friends.DaysReachedOn(ctx, s.db, me, myDay, monday, g.Minutes)
		if err != nil {
			return view, err
		}
		b, err := friends.DaysReachedOn(ctx, s.db, f.UserID, theirDay, monday, g.Minutes)
		if err != nil {
			return view, err
		}
		gv.Me, gv.Friend = &friendGoalSide{Days: a}, &friendGoalSide{Days: b}
	}
	view.Goal = gv
	return view, nil
}

// handlePutFriendSharing serves PUT /api/friends/sharing {streak, goal,
// week, course}: the caller's switches (every member required).
func (s *socialAPI) handlePutFriendSharing(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Streak *bool `json:"streak"`
		Goal   *bool `json:"goal"`
		Week   *bool `json:"week"`
		Course *bool `json:"course"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if in.Streak == nil || in.Goal == nil || in.Week == nil || in.Course == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "streak, goal, week and course are required.")
		return
	}
	sh := friends.Sharing{Streak: *in.Streak, Goal: *in.Goal, Week: *in.Week, Course: *in.Course}
	if err := s.friendsStore().SetSharing(r.Context(), u.ID, sh); err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sharing": sh})
}

// handleFriendCandidates serves GET /api/friends/candidates: the people
// the caller's groups already show them (their group admins, the members
// of groups they lead), in reach, not yet friends or asked.
func (s *socialAPI) handleFriendCandidates(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	list, err := s.friendsStore().Candidates(r.Context(), u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := []friends.Candidate{}
	for _, c := range list {
		ok, err := s.canReach(r.Context(), u.ID, c.UserID)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if ok {
			out = append(out, c)
		}
	}
	markSocialChecked(r)
	writeJSON(w, http.StatusOK, map[string]any{"candidates": out})
}

// handleFriendRequest serves POST /api/friend-requests {userId} (a
// candidate) or {name} (an exact user name or email): 202 {} whatever
// happened, so the form never tells whether an account exists, blocked
// the caller or switched friends off. An id that is not a candidate is
// 404 (like an unknown id).
func (s *socialAPI) handleFriendRequest(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		UserID *int64  `json:"userId"`
		Name   *string `json:"name"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if (in.UserID == nil) == (in.Name == nil) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "Give userId or name.")
		return
	}
	ctx, st := r.Context(), s.friendsStore()
	var target int64
	var label string
	if in.UserID != nil {
		var ok bool
		var err error
		ok, err = st.IsCandidate(ctx, u.ID, *in.UserID)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if !ok {
			writeError(w, http.StatusNotFound, "not_found", "Not found.")
			return
		}
		if label, err = st.Username(ctx, *in.UserID); err != nil {
			s.friendsFail(w, r, err)
			return
		}
		target = *in.UserID
	} else {
		name, err := friends.CleanLabel(*in.Name)
		if err != nil {
			s.friendsFail(w, r, err)
			return
		}
		label = name
		key, email := "", ""
		if strings.Contains(name, "@") {
			if _, n, err := auth.NormalizeEmail(name); err == nil {
				email = n
			}
		} else {
			key = model.UsernameKey(name)
		}
		if target, err = st.FindByName(ctx, key, email); err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	if n, err := st.Friends(ctx, u.ID); err != nil {
		writeInternal(w, r, err)
		return
	} else if len(n) >= friends.MaxFriends {
		s.friendsFail(w, r, friends.ErrTooMany)
		return
	}
	if !s.socialBudget(w, u.ID, "friend-request") {
		return
	}
	if target == u.ID {
		target = 0
	}
	if target != 0 {
		ok, err := s.canReach(ctx, u.ID, target)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if !ok {
			target = 0 // silent: stored as a request that reached nobody
		}
	}
	markSocialChecked(r)
	became, err := st.Request(ctx, u.ID, target, label)
	if err != nil && !errors.Is(err, friends.ErrTooMany) {
		writeInternal(w, r, err)
		return
	}
	if err == nil && target != 0 && !became {
		// The inbox (#365): the person asked sees the request (a repeat moves it up).
		s.inboxAdd(ctx, target, notify.Event{Kind: notify.FriendRequest, Actor: u.ID, Key: "friendRequest:" + strconv.FormatInt(u.ID, 10), Count: 1})
	}
	writeJSON(w, http.StatusAccepted, map[string]any{})
}

// handleAcceptFriendRequest serves POST /api/friend-requests/{id}/accept:
// 204; 404 for a request that is not to the caller (or whose sender is out
// of reach); 409 friend_limit.
func (s *socialAPI) handleAcceptFriendRequest(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := groupPathID(w, r, "id", "request")
	if !ok {
		return
	}
	st := s.friendsStore()
	from, err := st.IncomingFrom(r.Context(), u.ID, id)
	if err != nil {
		s.friendsFail(w, r, err)
		return
	}
	if !s.requireReach(w, r, u, from) {
		return
	}
	if err := st.Accept(r.Context(), u.ID, id); err != nil {
		s.friendsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleDeleteFriendRequest serves DELETE /api/friend-requests/{id}:
// decline a request to the caller or cancel one of theirs.
func (s *socialAPI) handleDeleteFriendRequest(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := groupPathID(w, r, "id", "request")
	if !ok {
		return
	}
	if err := s.friendsStore().DeleteRequest(r.Context(), u.ID, id); err != nil {
		s.friendsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleUnfriend serves DELETE /api/friends/{userId}: always possible,
// also across a block.
func (s *socialAPI) handleUnfriend(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := groupPathID(w, r, "userId", "friend")
	if !ok {
		return
	}
	if err := s.friendsStore().Unfriend(r.Context(), u.ID, id); err != nil {
		s.friendsFail(w, r, err)
		return
	}
	// Recipients of a journal share are friends (#424): the pair's direct
	// shares with each other end with the friendship.
	if err := s.shareStore().DropPeople(r.Context(), u.ID, id); err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleMuteFriend serves PUT /api/friends/{userId}/mute {muted}: the caller mutes or unmutes a
// friend, whose activity then leaves or returns to their feed; the friendship stays.
func (s *socialAPI) handleMuteFriend(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := groupPathID(w, r, "userId", "friend")
	if !ok {
		return
	}
	var in struct {
		Muted *bool `json:"muted"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if in.Muted == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "muted is required.")
		return
	}
	if err := s.friendsStore().SetMuted(r.Context(), u.ID, id, *in.Muted); err != nil {
		s.friendsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// friendInReach is the common start of the routes about one friend: 404
// unless the two are friends and in reach.
func (s *server) friendInReach(w http.ResponseWriter, r *http.Request, u *model.User) (int64, bool) {
	id, ok := groupPathID(w, r, "userId", "friend")
	if !ok {
		return 0, false
	}
	yes, err := s.friendsStore().AreFriends(r.Context(), u.ID, id)
	if err != nil {
		writeInternal(w, r, err)
		return 0, false
	}
	if !yes {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return 0, false
	}
	return id, s.requireReach(w, r, u, id)
}

// handleNudgeFriend serves POST /api/friends/{userId}/nudges {kind}: 204
// (also when the friend muted the caller); 429 past the daily budget.
func (s *socialAPI) handleNudgeFriend(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Kind string `json:"kind"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if !friends.ValidNudge(in.Kind) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "kind must be keepGoing or studyTogether.")
		return
	}
	id, ok := s.friendInReach(w, r, u)
	if !ok {
		return
	}
	if !s.socialBudget(w, u.ID, "nudge") {
		return
	}
	if err := s.friendsStore().Nudge(r.Context(), u.ID, id, in.Kind); err != nil {
		s.friendsFail(w, r, err)
		return
	}
	// The inbox (#365): a cheer, unless the friend muted the sender (then nothing arrives, as with the banner).
	if muted, err := s.friendsStore().Muted(r.Context(), id, u.ID); err == nil && !muted {
		s.inboxAdd(r.Context(), id, notify.Event{Kind: notify.Cheer, Actor: u.ID, Phase: in.Kind, Key: "cheer:" + strconv.FormatInt(u.ID, 10), Count: 1})
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleFriendNudges serves GET /api/friends/nudges: the caller's unseen
// nudges from friends in reach.
func (s *socialAPI) handleFriendNudges(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	list, err := s.friendsStore().Nudges(r.Context(), u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := []friends.NudgeView{}
	for _, n := range list {
		ok, err := s.canReach(r.Context(), u.ID, n.UserID)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if ok {
			out = append(out, n)
		}
	}
	markSocialChecked(r)
	writeJSON(w, http.StatusOK, map[string]any{"nudges": out})
}

// handleSeeFriendNudge serves POST /api/friends/nudges/{id}/seen: 204;
// another's nudge is 404.
func (s *socialAPI) handleSeeFriendNudge(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := groupPathID(w, r, "id", "nudge")
	if !ok {
		return
	}
	if err := s.friendsStore().SeeNudge(r.Context(), u.ID, id); err != nil {
		s.friendsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handlePutFriendGoal serves PUT /api/friends/{userId}/goal {minutes}:
// proposes minutes a day for the caller's current ISO week, or accepts the
// friend's waiting proposal of the same minutes. 204.
func (s *socialAPI) handlePutFriendGoal(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Minutes int `json:"minutes"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	id, ok := s.friendInReach(w, r, u)
	if !ok {
		return
	}
	now := s.now()
	_, today, err := friends.Today(r.Context(), s.db, u.ID, now)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	// The goal the list shows (the earlier of the two current weeks) is the
	// one the same minutes accept, also across an ISO-week boundary.
	_, theirToday, err := friends.Today(r.Context(), s.db, id, now)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	week := friends.Monday(today)
	shown := week
	if theirs := friends.Monday(theirToday); theirs.Before(shown) {
		shown = theirs
	}
	if _, err := s.friendsStore().SetGoal(r.Context(), u.ID, id, in.Minutes, week.String(), shown.String()); err != nil {
		s.friendsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleEndFriendGoal serves DELETE /api/friends/{userId}/goal: 204 (also
// without a goal); 404 for someone who is not a friend.
func (s *socialAPI) handleEndFriendGoal(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := groupPathID(w, r, "userId", "friend")
	if !ok {
		return
	}
	if err := s.friendsStore().EndGoal(r.Context(), u.ID, id); err != nil {
		s.friendsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
