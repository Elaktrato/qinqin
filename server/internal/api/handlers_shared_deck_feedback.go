package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"qinqin/internal/notify"
	"qinqin/internal/shareddecks"
)

// Ratings and comments on shared decks (#336, docs/contracts/shared-decks/
// README.md "Ratings and comments"): only people who imported a deck here
// rate it (1-5, one rating each) or comment on it; its author replies. Every
// route but the two removals goes through visibleSharedDeck (who sees the
// deck, the block check) and is declared social (shared_decks_social.go).
// No route takes an access token; the service worker caches none.

func deckFeedbackFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, shareddecks.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, shareddecks.ErrNotImported):
		writeError(w, http.StatusForbidden, "shared_deck_not_imported", "Import this deck first to rate it or comment on it.")
	case errors.Is(err, shareddecks.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", strings.TrimPrefix(err.Error(), shareddecks.ErrInput.Error()+": "))
	default:
		writeInternal(w, r)
	}
}

// handleRateSharedDeck serves PUT /api/shared-decks/{id}/rating {stars}:
// {rating, myRating}. Spends the social-rate budget.
func (s *server) handleRateSharedDeck(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	d, ok := s.visibleSharedDeck(w, r, u)
	if !ok {
		return
	}
	var in struct {
		Stars *int `json:"stars"`
	}
	if !decodeBody(w, r, &in, maxShareBody, true) {
		return
	}
	if in.Stars == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "stars is required.")
		return
	}
	if !s.socialBudget(w, u.ID, "rate") {
		return
	}
	rating, err := s.sharedDecks().Rate(r.Context(), d, u.ID, *in.Stars)
	if err != nil {
		deckFeedbackFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rating": rating, "myRating": *in.Stars})
}

// handleUnrateSharedDeck serves DELETE /api/shared-decks/{id}/rating: the
// caller's rating removed (none: nothing changes); {rating, myRating: null}.
// A deck the caller does not see is 404; a block does not stop a removal.
func (s *server) handleUnrateSharedDeck(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "shared deck")
	if !ok {
		return
	}
	st := s.sharedDecks()
	d, err := st.Get(r.Context(), id)
	if err == nil {
		var visible bool
		visible, err = shareddecks.VisibleTo(r.Context(), s.db, u.ID, d)
		if err == nil && !visible {
			err = shareddecks.ErrNotFound
		}
	}
	if err != nil {
		deckFeedbackFail(w, r, err)
		return
	}
	rating, err := st.Unrate(r.Context(), d.ID, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rating": rating, "myRating": nil})
}

// handleSharedDeckComments serves GET /api/shared-decks/{id}/comments:
// {comments}, newest first with their replies; people the caller cannot
// reach (a block either way, or the contact rule: #330 review authz-2) are
// left out, and so are the replies under their comments.
func (s *server) handleSharedDeckComments(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	d, ok := s.visibleSharedDeck(w, r, u)
	if !ok {
		return
	}
	reach := s.reachOf(r, u)
	list, err := s.sharedDecks().Comments(r.Context(), d.ID, u.ID, func(id int64) bool { return !reach.ok(id) })
	if err == nil {
		err = reach.err
	}
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": list})
}

// handleAddSharedDeckComment serves POST /api/shared-decks/{id}/comments
// {text, replyTo?}: 201 {comment}. Spends the social-comment budget.
func (s *server) handleAddSharedDeckComment(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	d, ok := s.visibleSharedDeck(w, r, u)
	if !ok {
		return
	}
	var in struct {
		Text    *string `json:"text"`
		ReplyTo *int64  `json:"replyTo"`
	}
	if !decodeBody(w, r, &in, maxShareBody, true) {
		return
	}
	if in.Text == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "text is required.")
		return
	}
	if in.ReplyTo != nil {
		// The person replied to must be in reach too.
		parent, err := s.sharedDecks().Comments(r.Context(), d.ID, u.ID, nil)
		if err != nil {
			writeInternal(w, r)
			return
		}
		for _, c := range parent {
			if c.ID == *in.ReplyTo && !s.requireInteract(w, r, u, c.UserID) {
				return
			}
		}
	}
	if !s.socialBudget(w, u.ID, "comment") {
		return
	}
	c, err := s.sharedDecks().AddComment(r.Context(), d, u.ID, *in.Text, in.ReplyTo)
	if err != nil {
		deckFeedbackFail(w, r, err)
		return
	}
	// The inbox (#365): a comment tells the deck's author, a reply (only the
	// author may reply) the person replied to.
	deck := strconv.FormatInt(d.ID, 10)
	if in.ReplyTo == nil {
		s.inboxAdd(r.Context(), d.UserID, notify.Event{Kind: notify.DeckComment, Actor: u.ID, Ref: d.ID, Subject: d.Name, Key: "deckComment:" + deck})
	} else if parent := s.deckCommentAuthor(r.Context(), d.ID, u.ID, *in.ReplyTo); parent != 0 {
		s.inboxAdd(r.Context(), parent, notify.Event{Kind: notify.DeckReply, Actor: u.ID, Ref: d.ID, Subject: d.Name, Key: "deckReply:" + deck, Count: 1})
	}
	writeJSON(w, http.StatusCreated, map[string]any{"comment": c})
}

// handleEditSharedDeckComment serves PUT /api/shared-decks/{id}/comments/
// {commentId} {text}: the caller's own comment changed (anyone else's: 404).
func (s *server) handleEditSharedDeckComment(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	d, ok := s.visibleSharedDeck(w, r, u)
	if !ok {
		return
	}
	cid, ok := groupPathID(w, r, "commentId", "comment")
	if !ok {
		return
	}
	var in struct {
		Text *string `json:"text"`
	}
	if !decodeBody(w, r, &in, maxShareBody, true) {
		return
	}
	if in.Text == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "text is required.")
		return
	}
	c, err := s.sharedDecks().EditComment(r.Context(), d.ID, u.ID, cid, *in.Text)
	if err != nil {
		deckFeedbackFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comment": c})
}

// handleDeleteSharedDeckComment serves DELETE /api/shared-decks/{id}/
// comments/{commentId}: the caller's own comment removed with its replies
// (204; anyone else's: 404). Removing needs no sight of the deck.
func (s *server) handleDeleteSharedDeckComment(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "shared deck")
	if !ok {
		return
	}
	cid, ok := groupPathID(w, r, "commentId", "comment")
	if !ok {
		return
	}
	if err := s.sharedDecks().DeleteComment(r.Context(), id, u.ID, cid); err != nil {
		deckFeedbackFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// deckCommentAuthor is the author of comment id on deck (0: none).
func (s *server) deckCommentAuthor(ctx context.Context, deck, viewer, id int64) int64 {
	list, err := s.sharedDecks().Comments(ctx, deck, viewer, nil)
	if err != nil {
		return 0
	}
	for _, c := range list {
		if c.ID == id {
			return c.UserID
		}
	}
	return 0
}
