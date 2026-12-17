package api

import (
	"context"
	"errors"
	"net/http"

	"qinqin/internal/challenges"
	"qinqin/internal/friends"
	"qinqin/internal/groups"
	"qinqin/internal/model"
	"qinqin/internal/permissions"
	"qinqin/internal/studyday"
)

// Group challenges (#334, docs/contracts/challenges/): challenges of a
// group that members join with their own target in one of their
// workspaces. The challenge routes are gated by the social permission
// (#319, gatedRoutes); the one that shows other people's numbers is
// declared social (#329, socialRoutes), the others are exempt with their
// reason (notSocial). No route takes an access token; the service worker
// caches none.

func (s *server) challengeStore() *challenges.Store {
	return &challenges.Store{DB: s.db, Now: s.now}
}

// challengesFail maps the store's errors to responses.
func (s *server) challengesFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, challenges.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, challenges.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, challenges.ErrTooMany):
		writeError(w, http.StatusConflict, "challenge_limit", "The group already has 20 challenges that have not ended.")
	default:
		writeInternal(w, r, err)
	}
}

type challengeTotalView struct {
	Kind   string `json:"kind"`
	Target int    `json:"target"`
	Amount int    `json:"amount"`
	Met    bool   `json:"met"`
}

type challengeTargetView struct {
	Kind        string `json:"kind"`
	WorkspaceID int64  `json:"workspaceId"`
	Language    string `json:"language"`
	Target      int    `json:"target"`
	Course      string `json:"course"`
	Unit        string `json:"unit"`
	Amount      int    `json:"amount"`
	Met         bool   `json:"met"`
}

type challengeView struct {
	ID           int64                `json:"id"`
	GroupID      int64                `json:"groupId"`
	GroupName    string               `json:"groupName"`
	Name         string               `json:"name"`
	Start        string               `json:"start"`
	End          string               `json:"end"`
	Total        *challenges.Total    `json:"total"`
	Ranking      bool                 `json:"ranking"`
	Mine         bool                 `json:"mine"`
	CanDelete    bool                 `json:"canDelete"`
	Participants int                  `json:"participants"`
	Me           *challengeTargetView `json:"me"`
	Notice       *string              `json:"notice"`
}

type challengePerson struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
	Me       bool   `json:"me"`
	Kind     string `json:"kind"`
	Language string `json:"language"`
	Target   int    `json:"target"`
	Course   string `json:"course"`
	Unit     string `json:"unit"`
	Amount   int    `json:"amount"`
	Met      bool   `json:"met"`
	Rank     *int   `json:"rank"`
}

// challengeDates parses a stored challenge's dates.
func challengeDates(c challenges.Challenge) (studyday.Date, studyday.Date, error) {
	start, err := studyday.ParseDate(c.Start)
	if err != nil {
		return studyday.Date{}, studyday.Date{}, err
	}
	end, err := studyday.ParseDate(c.End)
	return start, end, err
}

// progressOf is a participant's amount and whether it met the target.
func (s *server) progressOf(ctx context.Context, c challenges.Challenge, m challenges.Member) (int, bool, error) {
	start, end, err := challengeDates(c)
	if err != nil {
		return 0, false, err
	}
	n, err := challenges.Amount(ctx, s.db, m.UserID, m.Target, start, end, s.now())
	return n, n >= m.Target.Amount, err
}

func challengeTargetOf(m challenges.Member, amount int, met bool) *challengeTargetView {
	return &challengeTargetView{Kind: m.Target.Kind, WorkspaceID: m.Target.WorkspaceID, Language: m.Language, Target: m.Target.Amount,
		Course: m.Target.Course, Unit: m.Target.Unit, Amount: amount, Met: met}
}

// activeCount counts the participants who are still active members of the group.
func (s *server) activeCount(ctx context.Context, c challenges.Challenge, ms []challenges.Member) (int, error) {
	n := 0
	for _, m := range ms {
		st, err := groups.StandingOf(ctx, s.db, c.GroupID, m.UserID)
		if err != nil {
			return 0, err
		}
		if st.Active() {
			n++
		}
	}
	return n, nil
}

// viewOf is the challenge as u sees it in a list: counts and their own target.
func (s *server) viewOf(ctx context.Context, u *model.User, c challenges.Challenge, admin bool) (challengeView, error) {
	v := challengeView{ID: c.ID, GroupID: c.GroupID, GroupName: c.GroupName, Name: c.Name, Start: c.Start, End: c.End,
		Total: c.Total, Ranking: c.Ranking, Mine: c.CreatedBy == u.ID, CanDelete: c.CreatedBy == u.ID || admin}
	ms, err := s.challengeStore().Members(ctx, c.ID)
	if err != nil {
		return v, err
	}
	if v.Participants, err = s.activeCount(ctx, c, ms); err != nil {
		return v, err
	}
	for _, m := range ms {
		if m.UserID != u.ID {
			continue
		}
		amount, met, err := s.progressOf(ctx, c, m)
		if err != nil {
			return v, err
		}
		v.Me = challengeTargetOf(m, amount, met)
		v.Notice, err = s.noticeOf(ctx, u.ID, c, m, met)
		if err != nil {
			return v, err
		}
	}
	return v, nil
}

// noticeOf is the participant's notice: met once the target is met, else
// endsSoon from two of their learner days before the end; nil once
// dismissed.
func (s *server) noticeOf(ctx context.Context, userID int64, c challenges.Challenge, m challenges.Member, met bool) (*string, error) {
	if met {
		if m.MetSeen {
			return nil, nil
		}
		n := challenges.NoticeMet
		return &n, nil
	}
	if m.EndSeen {
		return nil, nil
	}
	_, today, err := friends.Today(ctx, s.db, userID, s.now())
	if err != nil {
		return nil, err
	}
	_, end, err := challengeDates(c)
	if err != nil {
		return nil, err
	}
	if !end.Before(today) && today.DaysUntil(end) <= 2 {
		n := challenges.NoticeEndsSoon
		return &n, nil
	}
	return nil, nil
}

type challengeGroupView struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	GroupAdmin    bool   `json:"groupAdmin"`
	MembersCreate bool   `json:"membersCreate"`
	CanCreate     bool   `json:"canCreate"`
}

// handleChallenges serves GET /api/challenges: the caller's active groups
// (whether they may create there) and their challenges, each with counts
// and the caller's own target, progress and notice. No other person is
// named.
func (s *socialAPI) handleChallenges(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	ctx, st := r.Context(), s.challengeStore()
	mine, err := groups.MyGroups(ctx, s.db, u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	gv := []challengeGroupView{}
	admin := map[int64]bool{}
	var ids []int64
	for _, g := range mine {
		if g.Status != groups.StatusActive {
			continue
		}
		on, err := st.MembersCreate(ctx, g.ID)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		isAdmin := g.Role == groups.RoleGroupAdmin
		admin[g.ID] = isAdmin
		ids = append(ids, g.ID)
		gv = append(gv, challengeGroupView{ID: g.ID, Name: g.Name, GroupAdmin: isAdmin, MembersCreate: on, CanCreate: isAdmin || on})
	}
	list, err := st.ForGroups(ctx, ids)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := []challengeView{}
	for _, c := range list {
		v, err := s.viewOf(ctx, u, c, admin[c.GroupID])
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": gv, "challenges": out, "kinds": challenges.Kinds})
}

// handleCreateChallenge serves POST /api/groups/{id}/challenges {name,
// start, end, total, ranking}: a group admin, or a member where the
// group's switch is on.
func (s *socialAPI) handleCreateChallenge(w http.ResponseWriter, r *http.Request) {
	u, gid, standing, ok := s.requireGroup(w, r, false)
	if !ok {
		return
	}
	ctx, st := r.Context(), s.challengeStore()
	if !standing.GroupAdmin() {
		on, err := st.MembersCreate(ctx, gid)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if !on {
			writeError(w, http.StatusForbidden, "forbidden", "Only the group's group admins can create challenges here.")
			return
		}
	}
	var in struct {
		Name    string            `json:"name"`
		Start   string            `json:"start"`
		End     string            `json:"end"`
		Total   *challenges.Total `json:"total"`
		Ranking bool              `json:"ranking"`
	}
	if !decodeBody(w, r, &in, maxPermissionsBody, true) {
		return
	}
	if !s.socialBudget(w, u.ID, "challenge") {
		return
	}
	_, today, err := friends.Today(ctx, s.db, u.ID, s.now())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	id, err := st.Create(ctx, u.ID, gid, challenges.New{Name: in.Name, Start: in.Start, End: in.End, Total: in.Total, Ranking: in.Ranking}, today)
	if err != nil {
		s.challengesFail(w, r, err)
		return
	}
	c, err := st.Get(ctx, id)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	v, err := s.viewOf(ctx, u, c, standing.GroupAdmin())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"challenge": v})
}

// handlePutChallengeSettings serves PUT /api/groups/{id}/challenge-settings
// {membersCreate}: the group admins' switch.
func (s *socialAPI) handlePutChallengeSettings(w http.ResponseWriter, r *http.Request) {
	gid := groupOf(r)
	var in struct {
		MembersCreate *bool `json:"membersCreate"`
	}
	if !decodeBody(w, r, &in, maxPermissionsBody, true) {
		return
	}
	if in.MembersCreate == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "membersCreate is required.")
		return
	}
	if err := s.challengeStore().SetMembersCreate(r.Context(), gid, *in.MembersCreate); err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"membersCreate": *in.MembersCreate})
}

// requireChallenge reads the challenge {id} of a group the caller is an
// active member of: false means 404 (or 500) was written.
func (s *server) requireChallenge(w http.ResponseWriter, r *http.Request) (*model.User, challenges.Challenge, groups.Standing, bool) {
	u := userOf(r)
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return nil, challenges.Challenge{}, groups.Standing{}, false
	}
	c, err := s.challengeStore().Get(r.Context(), id)
	if err != nil {
		s.challengesFail(w, r, err)
		return nil, challenges.Challenge{}, groups.Standing{}, false
	}
	st, err := groups.StandingOf(r.Context(), s.db, c.GroupID, u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return nil, challenges.Challenge{}, groups.Standing{}, false
	}
	if !st.Active() {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return nil, challenges.Challenge{}, groups.Standing{}, false
	}
	return u, c, st, true
}

// handleChallenge serves GET /api/challenges/{id}: the challenge, the
// total over the participants the caller sees, and, for participants and
// the group's group admins, each participant's progress (numbers only)
// with the ranking. People the caller cannot reach (a block either way, or
// the contact rule: #330 review authz-2), whose social permission is denied
// or who left the group are left out: not named, not ranked, not counted in
// the total.
func (s *socialAPI) handleChallenge(w http.ResponseWriter, r *http.Request) {
	u, c, standing, ok := s.requireChallenge(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	reach := s.reachOf(r, u)
	v, err := s.viewOf(ctx, u, c, standing.GroupAdmin())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	ms, err := s.challengeStore().Members(ctx, c.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	start, end, err := challengeDates(c)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	people := []challengePerson{}
	var rows []challenges.RankRow
	var total *challengeTotalView
	if c.Total != nil {
		total = &challengeTotalView{Kind: c.Total.Kind, Target: c.Total.Amount}
	}
	for _, m := range ms {
		if m.UserID != u.ID {
			if !reach.ok(m.UserID) {
				if reach.err != nil {
					writeInternal(w, r, reach.err)
					return
				}
				continue
			}
			st, err := groups.StandingOf(ctx, s.db, c.GroupID, m.UserID)
			if err != nil {
				writeInternal(w, r, err)
				return
			}
			if !st.Active() {
				continue
			}
			d, err := permissions.AllowedUser(ctx, s.db, m.UserID, permissions.Social)
			if err != nil {
				writeInternal(w, r, err)
				return
			}
			if !d.Allowed {
				continue
			}
		}
		amount, met, err := s.progressOf(ctx, c, m)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if total != nil {
			n := amount
			if m.Target.Kind != c.Total.Kind {
				t := challenges.Target{Kind: c.Total.Kind, WorkspaceID: m.Target.WorkspaceID}
				if n, err = challenges.Amount(ctx, s.db, m.UserID, t, start, end, s.now()); err != nil {
					writeInternal(w, r, err)
					return
				}
			}
			total.Amount += n
		}
		people = append(people, challengePerson{UserID: m.UserID, Username: m.Username, Me: m.UserID == u.ID, Kind: m.Target.Kind,
			Language: m.Language, Target: m.Target.Amount, Course: m.Target.Course, Unit: m.Target.Unit, Amount: amount, Met: met})
		rows = append(rows, challenges.RankRow{Kind: m.Target.Kind, Language: m.Language, Target: m.Target.Amount, Amount: amount})
	}
	if total != nil {
		total.Met = total.Amount >= total.Target
	}
	if c.Ranking {
		for i, rank := range challenges.Rank(rows) {
			if rank > 0 {
				people[i].Rank = &rank
			}
		}
	}
	v.Participants = len(people)
	canSee := v.Me != nil || standing.GroupAdmin()
	if !canSee {
		people = []challengePerson{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"challenge": v, "total": total, "canSeePeople": canSee, "people": people})
}

// handleDeleteChallenge serves DELETE /api/challenges/{id}: its creator or
// a group admin of its group.
func (s *socialAPI) handleDeleteChallenge(w http.ResponseWriter, r *http.Request) {
	u, c, standing, ok := s.requireChallenge(w, r)
	if !ok {
		return
	}
	if c.CreatedBy != u.ID && !standing.GroupAdmin() {
		writeError(w, http.StatusForbidden, "forbidden", "Only its creator or the group's group admins can delete a challenge.")
		return
	}
	if err := s.challengeStore().Delete(r.Context(), c.ID); err != nil {
		s.challengesFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleJoinChallenge serves PUT /api/challenges/{id}/me {workspaceId,
// kind, amount, course, unit}: join with (or change) the caller's target,
// until the challenge's end.
func (s *socialAPI) handleJoinChallenge(w http.ResponseWriter, r *http.Request) {
	u, c, _, ok := s.requireChallenge(w, r)
	if !ok {
		return
	}
	var in challenges.Target
	if !decodeBody(w, r, &in, maxPermissionsBody, true) {
		return
	}
	ctx := r.Context()
	_, today, err := friends.Today(ctx, s.db, u.ID, s.now())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if _, end, err := challengeDates(c); err != nil || end.Before(today) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "The challenge has ended.")
		return
	}
	if err := s.challengeStore().Join(ctx, c.ID, u.ID, in); err != nil {
		s.challengesFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleLeaveChallenge serves DELETE /api/challenges/{id}/me: the caller leaves a challenge they
// joined; 204.
func (s *socialAPI) handleLeaveChallenge(w http.ResponseWriter, r *http.Request) {
	u, c, _, ok := s.requireChallenge(w, r)
	if !ok {
		return
	}
	if err := s.challengeStore().Leave(r.Context(), c.ID, u.ID); err != nil {
		s.challengesFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleChallengeSeen serves POST /api/challenges/{id}/seen {notice}: the caller has seen one of
// the challenge's notices (its start or its result), so the app stops showing it.
func (s *socialAPI) handleChallengeSeen(w http.ResponseWriter, r *http.Request) {
	u, c, _, ok := s.requireChallenge(w, r)
	if !ok {
		return
	}
	var in struct {
		Notice string `json:"notice"`
	}
	if !decodeBody(w, r, &in, maxPermissionsBody, true) {
		return
	}
	if err := s.challengeStore().Seen(r.Context(), c.ID, u.ID, in.Notice); err != nil {
		s.challengesFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
