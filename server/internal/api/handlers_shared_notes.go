package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"qinqin/internal/lexicon"
	"qinqin/internal/notify"
	"qinqin/internal/permissions"
	"qinqin/internal/sharednotes"
)

// Shared mnemonics and notes on entries (#332, docs/contracts/shared-notes/):
// a learner publishes a note on an entry to the whole server or one of their
// groups, named or anonymously; others upvote it. Every route is gated by
// shareNotes (#319, gatedRoutes); the list, publishing and voting are
// declared social (#329, socialRoutes). No route takes an access token; the
// service worker keeps the list per credential (offline, like the entry).

func (s *server) sharedNotesStore() *sharednotes.Store {
	return &sharednotes.Store{DB: s.db, Now: s.now}
}

// noteReach is who may reach whom in shared notes: #329's interaction
// decision and both people's shareNotes permission.
func (s *server) noteReach(ctx context.Context, me, other int64) (bool, error) {
	for _, u := range []int64{me, other} {
		d, err := permissions.AllowedUser(ctx, s.db, u, permissions.ShareNotes)
		if err != nil || !d.Allowed {
			return false, err
		}
	}
	if me == other {
		return true, nil
	}
	return s.safetyStore().CanInteract(ctx, me, other)
}

func sharedNoteFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, sharednotes.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, sharednotes.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	default:
		writeInternal(w, r)
	}
}

type sharedNoteBody struct {
	Text      *string `json:"text"`
	Language  *string `json:"language"`
	GroupID   *int64  `json:"groupId"`
	AllGroups bool    `json:"allGroups"`
	Anonymous bool    `json:"anonymous"`
}

// readNoteInput reads a strict note body; text and language are required.
func readNoteInput(w http.ResponseWriter, r *http.Request) (sharednotes.Input, bool) {
	var in sharedNoteBody
	if !readShareBody(w, r, &in) {
		return sharednotes.Input{}, false
	}
	if in.Text == nil || in.Language == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "text and language are required.")
		return sharednotes.Input{}, false
	}
	if in.AllGroups && in.GroupID != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "allGroups and groupId exclude each other.")
		return sharednotes.Input{}, false
	}
	return sharednotes.Input{Text: *in.Text, Language: *in.Language, GroupID: in.GroupID, AllGroups: in.AllGroups, Anonymous: in.Anonymous}, true
}

// noteAuthors is the list's reach decision per author after blockedPeers,
// one decision per author; failed holds the first error.
type noteAuthors struct {
	s       *server
	r       *http.Request
	me      int64
	blocked map[int64]bool
	seen    map[int64]bool
	failed  error
}

func (a *noteAuthors) keep(author int64) bool {
	if ok, done := a.seen[author]; done {
		return ok
	}
	ok := false
	if !a.blocked[author] && a.failed == nil {
		var err error
		ok, err = a.s.noteReach(a.r.Context(), a.me, author)
		if err != nil {
			a.failed, ok = err, false
		}
	}
	a.seen[author] = ok
	return ok
}

// handleSharedNotes serves GET /api/entries/{id}/shared-notes: {notes: [...]}
// the caller sees on the entry, most votes first, then newest.
func (s *server) handleSharedNotes(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	blocked, err := s.blockedPeers(r, u)
	if err != nil {
		writeInternal(w, r)
		return
	}
	authors := &noteAuthors{s: s, r: r, me: u.ID, blocked: blocked, seen: map[int64]bool{}}
	notes, err := s.sharedNotesStore().List(r.Context(), u.ID, e.ID, authors.keep)
	if err == nil {
		err = authors.failed
	}
	if err != nil {
		sharedNoteFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notes": notes})
}

// handlePublishSharedNote serves POST /api/entries/{id}/shared-notes {text,
// language, groupId?, allGroups?, anonymous}: 201 with the note. Nobody is reached here:
// every reader's list checks reach (the guard's check is blockedPeers).
func (s *server) handlePublishSharedNote(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	in, ok := readNoteInput(w, r)
	if !ok {
		return
	}
	if _, err := s.blockedPeers(r, u); err != nil {
		writeInternal(w, r)
		return
	}
	if !s.socialBudget(w, u.ID, "publish") {
		return
	}
	n, err := s.sharedNotesStore().Publish(r.Context(), u.ID, e.ID, in)
	if err != nil {
		sharedNoteFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, n)
}

// handleUpdateSharedNote serves PUT /api/shared-notes/{id}: the caller's own
// note changed (another's or none: 404).
func (s *server) handleUpdateSharedNote(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "note")
	if !ok {
		return
	}
	in, ok := readNoteInput(w, r)
	if !ok {
		return
	}
	n, err := s.sharedNotesStore().Update(r.Context(), u.ID, id, in)
	if err != nil {
		sharedNoteFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, n)
}

// handleWithdrawSharedNote serves DELETE /api/shared-notes/{id}: 204.
func (s *server) handleWithdrawSharedNote(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "note")
	if !ok {
		return
	}
	if err := s.sharedNotesStore().Withdraw(r.Context(), u.ID, id); err != nil {
		sharedNoteFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleVoteSharedNote serves PUT /api/shared-notes/{id}/vote {voted}:
// {votes, voted}. A note out of the caller's sight or reach is 404; their
// own is 422.
func (s *server) handleVoteSharedNote(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "note")
	if !ok {
		return
	}
	var in struct {
		Voted *bool `json:"voted"`
	}
	if !readShareBody(w, r, &in) {
		return
	}
	if in.Voted == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "voted is required.")
		return
	}
	st := s.sharedNotesStore()
	n, err := st.Get(r.Context(), u.ID, id)
	if err != nil {
		sharedNoteFail(w, r, err)
		return
	}
	if n.Mine {
		markSocialChecked(r) // the caller's own note: 422 below, reaches nobody
	} else {
		ok, err := s.noteReach(r.Context(), u.ID, n.AuthorID()) // CanInteract and shareNotes for both
		if err != nil {
			writeInternal(w, r)
			return
		}
		markSocialChecked(r)
		if !ok {
			writeError(w, http.StatusNotFound, "not_found", "Not found.")
			return
		}
	}
	votes, voted, err := st.Vote(r.Context(), u.ID, id, *in.Voted)
	if err != nil {
		sharedNoteFail(w, r, err)
		return
	}
	if *in.Voted && voted && !n.Mine {
		// The inbox (#365): the note's author sees the votes, never who cast them.
		word := ""
		if es, err := (lexicon.Store{DB: s.db}).GetMany(r.Context(), []int64{n.EntryID}); err == nil && len(es) == 1 {
			word = es[0].Headword()
		}
		s.inboxAdd(r.Context(), n.AuthorID(), notify.Event{Kind: notify.Upvote, Ref: n.EntryID, Subject: word,
			Key: "upvote:" + strconv.FormatInt(n.ID, 10), Count: votes})
	}
	writeJSON(w, http.StatusOK, map[string]any{"votes": votes, "voted": voted})
}

// handleNotesForWords serves GET /api/shared-notes?workspace=<id>: {notes},
// the notes other people shared on the entries of the caller's cards in one
// of their workspaces (#364 part 2, the Shared tab's "Mnemonics for your
// words"), each with the word as the caller's card writes it; authors out of
// reach (noteReach) are left out. Another person's workspace is 404.
func (s *server) handleNotesForWords(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	ws, err := strconv.ParseInt(r.URL.Query().Get("workspace"), 10, 64)
	if err != nil || ws <= 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "workspace must be a workspace id.")
		return
	}
	var owner int64
	if err := s.db.QueryRowContext(r.Context(), `SELECT user_id FROM workspaces WHERE id = ?`, ws).Scan(&owner); err != nil || owner != u.ID {
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			writeInternal(w, r)
			return
		}
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	blocked, err := s.blockedPeers(r, u)
	if err != nil {
		writeInternal(w, r)
		return
	}
	authors := &noteAuthors{s: s, r: r, me: u.ID, blocked: blocked, seen: map[int64]bool{}}
	notes, err := s.sharedNotesStore().ForWords(r.Context(), u.ID, ws, authors.keep)
	if err == nil {
		err = authors.failed
	}
	if err != nil {
		sharedNoteFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notes": notes})
}
