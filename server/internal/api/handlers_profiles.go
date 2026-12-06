package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"qinqin/internal/friends"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/profiles"
	"qinqin/internal/shareddecks"
)

// Profiles (#364, docs/contracts/profiles/): the caller's own profile, what
// they write on it, who sees each part (the audience table), a preview of
// what others see, and another person's profile as far as their audiences
// let the caller see it. A profile opens only for someone the person is
// linked to (a friend, a group admin or member their groups show them, an
// open friend request): nobody can open a profile by an id alone. No route
// takes an access token; the service worker caches none.

func (s *server) profilesStore() *profiles.Store { return &profiles.Store{DB: s.db, Now: s.now} }

func (s *server) profilesFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, profiles.ErrInput) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
		return
	}
	writeInternal(w, r)
}

// profileView builds owner's profile as a viewer with standing st sees it.
// groups false leaves the groups out (the preview: no real viewer).
func (s *server) profileView(ctx context.Context, viewer, owner int64, st profiles.Standing, groups bool) (profiles.View, error) {
	store := s.profilesStore()
	v := profiles.View{UserID: owner, Relation: st.Relation, FriendsSince: st.FriendsSince, Request: st.Request,
		Languages: []string{}, Groups: []profiles.GroupRef{}}
	name, err := s.friendsStore().Username(ctx, owner)
	if err != nil {
		return v, err
	}
	v.Username = name
	p, err := store.PrivacyOf(ctx, owner)
	if err != nil {
		return v, err
	}
	if profiles.Visible(p.About, st.Relation) {
		f, err := store.FieldsOf(ctx, owner)
		if err != nil {
			return v, err
		}
		v.Name, v.About, v.Languages, v.Tint = f.Name, f.About, f.Languages, f.Tint
		if v.Joined, err = store.Joined(ctx, owner); err != nil {
			return v, err
		}
		if v.AvatarURL, err = s.avatarURLOf(ctx, owner); err != nil {
			return v, err
		}
	}
	if v.Shared, err = friends.Numbers(ctx, s.db, owner, profiles.Sharing(p, st.Relation), s.now()); err != nil {
		return v, err
	}
	if groups {
		if v.Groups, err = store.SharedGroups(ctx, viewer, owner); err != nil {
			return v, err
		}
	}
	if profiles.Visible(p.Shared, st.Relation) {
		if v.SharedItems, err = s.sharedItemsOf(ctx, viewer, owner, !groups); err != nil {
			return v, err
		}
	}
	return v, nil
}

// sharedItemsOf is the profile's Shared part (#364 part 2): owner's decks and
// named mnemonics as viewer already sees them in the shared lists; serverOnly
// (the preview, which has no real viewer) keeps only the server-wide ones.
// The mnemonics need shareNotes for both (noteReach); one on an entry the
// viewer cannot open (a local dictionary they may not see) is left out.
func (s *server) sharedItemsOf(ctx context.Context, viewer, owner int64, serverOnly bool) (*profiles.SharedItems, error) {
	out := &profiles.SharedItems{Decks: []profiles.SharedDeck{}, Notes: []profiles.SharedNote{}}
	decks, err := shareddecks.ByAuthor(ctx, s.db, viewer, owner, serverOnly, profiles.SharedDecksMax)
	if err != nil {
		return nil, err
	}
	for _, d := range decks {
		out.Decks = append(out.Decks, profiles.SharedDeck{ID: d.ID, Name: d.Name, Language: d.Language, Words: d.WordCount,
			RatingAverage: d.RatingAverage, RatingCount: d.RatingCount})
	}
	ok, err := s.noteReach(ctx, viewer, owner)
	if err != nil || !ok {
		return out, err
	}
	notes, total, err := s.sharedNotesStore().ByAuthor(ctx, viewer, owner, serverOnly, profiles.SharedNotesMax)
	if err != nil {
		return nil, err
	}
	out.NoteCount = total
	lx := lexicon.Store{DB: s.db}
	for _, n := range notes {
		e, err := lx.Get(ctx, n.EntryID)
		if errors.Is(err, lexicon.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if pack.LocalHidden(ctx) && strings.HasPrefix(e.Key, lexicon.LocalKeyPrefix) {
			continue
		}
		head := e.Key
		if len(e.Forms) > 0 {
			head = e.Forms[0].Text
		}
		out.Notes = append(out.Notes, profiles.SharedNote{ID: n.ID, EntryID: n.EntryID, Headword: head, Votes: n.Votes})
	}
	return out, nil
}

// mineAnswer is the caller's own profile with their audience table.
func (s *server) mineAnswer(ctx context.Context, userID int64) (profiles.MineAnswer, error) {
	v, err := s.profileView(ctx, userID, userID, profiles.Standing{Relation: profiles.Self}, true)
	if err != nil {
		return profiles.MineAnswer{}, err
	}
	p, err := s.profilesStore().PrivacyOf(ctx, userID)
	if err != nil {
		return profiles.MineAnswer{}, err
	}
	langs, err := s.profilesStore().WorkspaceLanguages(ctx, userID)
	if err != nil {
		return profiles.MineAnswer{}, err
	}
	return profiles.MineAnswer{Profile: v, Privacy: p, WorkspaceLanguages: langs}, nil
}

// handleGetProfile serves GET /api/profile: the caller's own profile (every
// part), their audience table and the languages of their workspaces.
func (s *server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	a, err := s.mineAnswer(r.Context(), u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// handlePutProfile serves PUT /api/profile {name, about, tint, languages}:
// what the caller writes on their profile (name, about and languages
// required; tint null or absent is the default colour).
func (s *server) handlePutProfile(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		Name      *string   `json:"name"`
		About     *string   `json:"about"`
		Tint      *int      `json:"tint"`
		Languages *[]string `json:"languages"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if in.Name == nil || in.About == nil || in.Languages == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "name, about and languages are required.")
		return
	}
	ctx, store := r.Context(), s.profilesStore()
	langs, err := store.WorkspaceLanguages(ctx, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	f, err := profiles.Clean(profiles.Fields{Name: *in.Name, About: *in.About, Tint: in.Tint, Languages: *in.Languages}, langs)
	if err != nil {
		s.profilesFail(w, r, err)
		return
	}
	if err := store.SetFields(ctx, u.ID, f); err != nil {
		writeInternal(w, r)
		return
	}
	a, err := s.mineAnswer(ctx, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// handlePutProfilePrivacy serves PUT /api/profile/privacy {about, streak,
// goal, week, course, groupRequests}: the caller's audience table (every
// member required; an audience is me, friends, groups or everyone).
func (s *server) handlePutProfilePrivacy(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		About         *string `json:"about"`
		Streak        *string `json:"streak"`
		Goal          *string `json:"goal"`
		Week          *string `json:"week"`
		Course        *string `json:"course"`
		Shared        *string `json:"shared"`
		GroupRequests *bool   `json:"groupRequests"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if in.GroupRequests == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "about, streak, goal, week, course and groupRequests are required.")
		return
	}
	p := profiles.Privacy{GroupRequests: *in.GroupRequests}
	// shared is optional (#364 part 2): a client that does not know the part
	// keeps the stored audience.
	if in.Shared == nil {
		cur, err := s.profilesStore().PrivacyOf(r.Context(), u.ID)
		if err != nil {
			writeInternal(w, r)
			return
		}
		p.Shared = cur.Shared
	} else {
		a, ok := profiles.ParseAudience(*in.Shared)
		if !ok {
			writeError(w, http.StatusUnprocessableEntity, "invalid_request", "An audience is me, friends, groups or everyone.")
			return
		}
		p.Shared = a
	}
	for _, f := range []struct {
		raw *string
		to  *profiles.Audience
	}{{in.About, &p.About}, {in.Streak, &p.Streak}, {in.Goal, &p.Goal}, {in.Week, &p.Week}, {in.Course, &p.Course}} {
		if f.raw == nil {
			writeError(w, http.StatusUnprocessableEntity, "invalid_request", "about, streak, goal, week, course and groupRequests are required.")
			return
		}
		a, ok := profiles.ParseAudience(*f.raw)
		if !ok {
			writeError(w, http.StatusUnprocessableEntity, "invalid_request", "An audience is me, friends, groups or everyone.")
			return
		}
		*f.to = a
	}
	if err := s.profilesStore().SetPrivacy(r.Context(), u.ID, p); err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"privacy": p})
}

// handleProfilePreview serves GET /api/profile/preview?as=friend|group|
// requester: the caller's own profile as a person with that relation sees
// it (no groups: there is no real viewer).
func (s *server) handleProfilePreview(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	rel, ok := profiles.PreviewRelation(r.URL.Query().Get("as"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "as is friend, group or requester.")
		return
	}
	v, err := s.profileView(r.Context(), u.ID, u.ID, profiles.Standing{Relation: rel}, false)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, profiles.PersonAnswer{Profile: v})
}

// handleGetPerson serves GET /api/people/{id}: another person's profile as
// far as their audiences let the caller see it. 404 for an unknown id, a
// person out of reach (#329, their social permission) or one the caller is
// not linked to, all alike. The caller's own id is their own profile.
func (s *server) handleGetPerson(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	ctx := r.Context()
	if id != u.ID && !s.requireReach(w, r, u, id) {
		return
	}
	markSocialChecked(r)
	st, err := s.profilesStore().RelationOf(ctx, u.ID, id)
	if err != nil {
		writeInternal(w, r)
		return
	}
	if st.Relation == profiles.None {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	v, err := s.profileView(ctx, u.ID, id, st, true)
	if errors.Is(err, friends.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, profiles.PersonAnswer{Profile: v})
}
