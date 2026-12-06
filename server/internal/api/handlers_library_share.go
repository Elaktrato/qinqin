package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"

	"qinqin/internal/library"
	"qinqin/internal/libraryshare"
	"qinqin/internal/model"
	"qinqin/internal/permissions"
)

// The shared reading library (#322, docs/contracts/library-sharing/): a
// learner shares a library book with their groups; members read it through
// a linked copy in their own library. Every route but the group admin's
// removal is gated by shareTexts (#319, gatedRoutes) and declared social
// (#329, socialRoutes) or exempted with its reason (notSocial). No route
// takes an access token; the service worker caches none.

func (s *server) libraryShareStore() *libraryshare.Store {
	return &libraryshare.Store{DB: s.db, Books: s.library(), Now: s.now}
}

// libraryReach is who may reach whom in the shared library: #329's
// interaction decision and both people's shareTexts permission (the reader
// routes are not gated, so the caller's own is checked here too).
func (s *server) libraryReach(ctx context.Context, me, other int64) (bool, error) {
	for _, u := range []int64{me, other} {
		d, err := permissions.AllowedUser(ctx, s.db, u, permissions.ShareTexts)
		if err != nil || !d.Allowed {
			return false, err
		}
	}
	if me == other {
		return true, nil
	}
	return s.safetyStore().CanInteract(ctx, me, other)
}

// linkedBook is library.Store.Linked: a member's linked copy reads the
// original while it is shared with them and they reach its owner.
func (s *server) linkedBook(ctx context.Context, userID int64, b library.Book) (int64, int64, error) {
	owner, id, err := (&libraryshare.Store{DB: s.db}).Resolve(ctx, userID, b)
	if err != nil {
		return 0, 0, err
	}
	ok, err := s.libraryReach(ctx, userID, owner)
	if err != nil {
		return 0, 0, err
	}
	if !ok {
		return 0, 0, library.ErrNotFound
	}
	return owner, id, nil
}

// libraryShareFail maps the store's errors to responses.
func libraryShareFail(w http.ResponseWriter, r *http.Request, err error) {
	var mismatch *library.LanguageMismatchError
	switch {
	case errors.Is(err, libraryshare.ErrNotFound), errors.Is(err, library.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, libraryshare.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, library.ErrWorkspaceNotFound), errors.As(err, &mismatch):
		libraryError(w, err)
	default:
		writeInternal(w, r)
	}
}

// pruneCopies removes the linked copies of book id whose readers lost it;
// a failure is logged (the copies are unreadable anyway).
func (s *server) pruneCopies(ctx context.Context, id int64) {
	keep := func(user, owner int64) bool {
		ok, err := s.libraryReach(ctx, user, owner)
		return err == nil && ok
	}
	if _, err := s.libraryShareStore().Prune(ctx, id, keep); err != nil {
		log.Printf("libraryshare: prune copies of %d: %v", id, err)
	}
}

// handleGetBookShare serves GET /api/library/books/{id}/share: {share: … |
// null}, the caller's own book's groups.
func (s *server) handleGetBookShare(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "book")
	if !ok {
		return
	}
	sh, err := s.libraryShareStore().ShareOf(r.Context(), u.ID, id)
	if err != nil {
		libraryShareFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"share": sh})
}

// handlePutBookShare serves PUT /api/library/books/{id}/share {groups:
// [{id, highlights}]}: shares the caller's book with exactly these groups
// (an empty list stops: {share: null}). A group the caller is not an active
// member of is 404. Members out of the caller's reach never see it (the
// list and the reader check each one).
func (s *server) handlePutBookShare(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "book")
	if !ok {
		return
	}
	var in struct {
		Groups *[]libraryshare.Choice `json:"groups"`
	}
	if !decodeBody(w, r, &in, maxShareBody, true) {
		return
	}
	if in.Groups == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "groups is required.")
		return
	}
	ctx := r.Context()
	st := s.libraryShareStore()
	before, err := st.ShareOf(ctx, u.ID, id)
	if err != nil {
		libraryShareFail(w, r, err)
		return
	}
	if _, err := s.blockedPeers(r, u); err != nil {
		writeInternal(w, r)
		return
	}
	adds := slices.ContainsFunc(*in.Groups, func(c libraryshare.Choice) bool {
		return before == nil || !slices.ContainsFunc(before.Groups, func(g libraryshare.Group) bool { return g.ID == c.ID })
	})
	if adds && !s.socialBudget(w, u.ID, "share") {
		return
	}
	sh, _, err := st.SetShare(ctx, u.ID, id, *in.Groups)
	if err != nil {
		libraryShareFail(w, r, err)
		return
	}
	s.pruneCopies(ctx, id)
	writeJSON(w, http.StatusOK, map[string]any{"share": sh})
}

// handleDeleteBookShare serves DELETE /api/library/books/{id}/share: stops
// sharing the caller's book (204); the members' copies go.
func (s *server) handleDeleteBookShare(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "book")
	if !ok {
		return
	}
	if err := s.libraryShareStore().Unshare(r.Context(), u.ID, id); err != nil {
		libraryShareFail(w, r, err)
		return
	}
	s.pruneCopies(r.Context(), id)
	w.WriteHeader(http.StatusNoContent)
}

// handleSharedBooks serves GET /api/library/shared: {withMe, mine}, the
// books others in reach share with the caller and the caller's own shared
// books. The caller's copies that lost their book are pruned first.
func (s *server) handleSharedBooks(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	ctx := r.Context()
	if _, err := s.blockedPeers(r, u); err != nil {
		writeInternal(w, r)
		return
	}
	memo := map[int64]bool{}
	reach := func(owner int64) bool {
		if v, ok := memo[owner]; ok {
			return v
		}
		ok, err := s.libraryReach(ctx, u.ID, owner)
		if err != nil {
			log.Printf("libraryshare: reach: %v", err)
		}
		memo[owner] = ok && err == nil
		return memo[owner]
	}
	st := s.libraryShareStore()
	if err := st.PruneMine(ctx, u.ID, reach); err != nil {
		writeInternal(w, r)
		return
	}
	all, err := st.SharedWith(ctx, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	withMe := []libraryshare.Listed{}
	for _, l := range all {
		if reach(l.Owner.UserID) {
			withMe = append(withMe, l)
		}
	}
	mine, err := st.Mine(ctx, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"withMe": withMe, "mine": mine})
}

// handleOpenSharedBook serves POST /api/library/shared/{id}/open
// {workspace}: the caller's linked copy of the shared book {id} in one of
// their workspaces of its language (201 made, 200 already there).
func (s *server) handleOpenSharedBook(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "book")
	if !ok {
		return
	}
	var in struct {
		Workspace int64 `json:"workspace"`
	}
	if !decodeBody(w, r, &in, maxShareBody, true) {
		return
	}
	ctx := r.Context()
	st := s.libraryShareStore()
	owner, err := st.OwnerOf(ctx, id)
	if err != nil && !errors.Is(err, libraryshare.ErrNotFound) {
		writeInternal(w, r)
		return
	}
	if err != nil || owner == u.ID {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	reach, err := s.libraryReach(ctx, u.ID, owner)
	if err != nil {
		writeInternal(w, r)
		return
	}
	markSocialChecked(r)
	if !reach {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	b, created, err := st.Open(ctx, u.ID, id, in.Workspace)
	if err != nil {
		libraryShareFail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, b)
}

// handleSharedHighlights serves GET /api/library/books/{id}/shared-highlights:
// the group highlights on the caller's book (their text or a linked copy),
// those of people out of reach left out.
func (s *server) handleSharedHighlights(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "book")
	if !ok {
		return
	}
	ctx := r.Context()
	h, err := s.libraryShareStore().Highlights(ctx, u.ID, id)
	if err != nil {
		libraryShareFail(w, r, err)
		return
	}
	if !s.filterHighlights(w, r, u, &h) {
		return
	}
	writeJSON(w, http.StatusOK, h)
}

// filterHighlights leaves out the highlights of people out of the caller's
// reach; false means 500 was written.
func (s *server) filterHighlights(w http.ResponseWriter, r *http.Request, u *model.User, h *libraryshare.Highlights) bool {
	if _, err := s.blockedPeers(r, u); err != nil {
		writeInternal(w, r)
		return false
	}
	memo := map[int64]bool{}
	kept := []libraryshare.Authored{}
	for _, a := range h.Highlights {
		v, seen := memo[a.Author.UserID]
		if !seen {
			ok, err := s.libraryReach(r.Context(), u.ID, a.Author.UserID)
			if err != nil {
				writeInternal(w, r)
				return false
			}
			v, memo[a.Author.UserID] = ok, ok
		}
		if v {
			kept = append(kept, a)
		}
	}
	h.Highlights = kept
	return true
}

// handleShowSharedHighlights serves PUT /api/library/books/{id}/shared-highlights
// {show}: whether the caller's highlights on this book show to its groups;
// answers the group highlights as GET does.
func (s *server) handleShowSharedHighlights(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "book")
	if !ok {
		return
	}
	var in struct {
		Show *bool `json:"show"`
	}
	if !decodeBody(w, r, &in, maxShareBody, true) {
		return
	}
	if in.Show == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "show is required.")
		return
	}
	st := s.libraryShareStore()
	if err := st.SetShow(r.Context(), u.ID, id, *in.Show); err != nil {
		libraryShareFail(w, r, err)
		return
	}
	h, err := st.Highlights(r.Context(), u.ID, id)
	if err != nil {
		libraryShareFail(w, r, err)
		return
	}
	if !s.filterHighlights(w, r, u, &h) {
		return
	}
	writeJSON(w, http.StatusOK, h)
}

// handleRemoveGroupBook serves DELETE /api/groups/{id}/shared-books/{bookId}:
// a group admin removes a book from their group (204); the members' copies
// that lost it go.
func (s *server) handleRemoveGroupBook(w http.ResponseWriter, r *http.Request) {
	_, group, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	id, ok := groupPathID(w, r, "bookId", "book")
	if !ok {
		return
	}
	if err := s.libraryShareStore().RemoveFromGroup(r.Context(), group, id); err != nil {
		libraryShareFail(w, r, err)
		return
	}
	s.pruneCopies(r.Context(), id)
	w.WriteHeader(http.StatusNoContent)
}
