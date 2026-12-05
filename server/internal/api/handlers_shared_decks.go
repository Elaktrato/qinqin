package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"qinqin/internal/auth"
	"qinqin/internal/groups"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/shareddecks"
	"qinqin/internal/starter"
	"qinqin/internal/workspaces"
)

// Shared decks (#142, docs/contracts/shared-decks/): publish a deck as a
// list of words, browse and preview what others shared, import it (the copy
// is planned by the client), download or upload the deck file, unpublish,
// and a server admin's approval queue and takedown.

type sharedDeckGroup struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// sharedDeckView is a deck as the API shows it. downloads only for its
// author and server admins; id 0 (omitted) for a deck read from a file.
type sharedDeckView struct {
	ID          int64            `json:"id,omitempty"`
	SourceID    string           `json:"sourceId"`
	Version     int              `json:"version"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Language    string           `json:"language"`
	Level       string           `json:"level"`
	Licence     string           `json:"licence"`
	Author      string           `json:"author"`
	CardTypes   []string         `json:"cardTypes"`
	WordCount   int              `json:"wordCount"`
	Group       *sharedDeckGroup `json:"group"`
	Status      string           `json:"status"`
	Mine        bool             `json:"mine"`
	Hidden      bool             `json:"hidden"`
	Downloads   *int             `json:"downloads,omitempty"`
	UpdatedAt   string           `json:"updatedAt,omitempty"`
	// #336: the ratings and the number of people who imported it here
	// (absent for a deck file).
	Rating  *shareddecks.Rating `json:"rating,omitempty"`
	Imports *int                `json:"imports,omitempty"`
}

func sharedDeckOf(d shareddecks.Deck, viewer *model.User) sharedDeckView {
	v := sharedDeckView{ID: d.ID, SourceID: d.SourceID, Version: d.Version, Name: d.Name, Description: d.Description,
		Language: d.Language, Level: d.Level, Licence: d.Licence, Author: d.Author, CardTypes: shareddecks.CleanCardTypes(d.CardTypes),
		WordCount: d.WordCount, Status: d.Status, Mine: d.UserID == viewer.ID, Hidden: d.Hidden, UpdatedAt: d.UpdatedAt}
	if d.GroupID != nil {
		v.Group = &sharedDeckGroup{ID: *d.GroupID, Name: d.GroupName}
	}
	imports := d.Imports
	v.Rating, v.Imports = &shareddecks.Rating{Average: d.RatingAverage, Count: d.RatingCount}, &imports
	if v.Mine || viewer.Admin {
		n := d.Downloads
		v.Downloads = &n
	}
	return v
}

func sharedDeckOfFile(f shareddecks.File) sharedDeckView {
	return sharedDeckView{SourceID: f.SourceID, Version: f.Version, Name: f.Name, Description: f.Description, Language: f.Language,
		Level: f.Level, Licence: f.Licence, Author: f.Author, CardTypes: f.CardTypes, WordCount: len(f.Words), Status: "file"}
}

// resolvedWord is one word of a preview: entryId null when no dictionary
// here has it (the import skips it and lists it).
type resolvedWord struct {
	Written   string `json:"written"`
	Reading   string `json:"reading"`
	EntryID   *int64 `json:"entryId"`
	Character bool   `json:"character,omitempty"`
}

func (s *server) sharedDecks() *shareddecks.Store {
	return &shareddecks.Store{DB: s.db, Now: s.clock}
}

// writeSharedPreview resolves a deck's words against this server's
// dictionaries (local headwords left out) and answers the preview.
// extra adds members to the answer (a server deck's myRating and imported).
func (s *server) writeSharedPreview(w http.ResponseWriter, r *http.Request, view sharedDeckView, language string, words []shareddecks.Word, extra map[string]any) {
	res, err := shareddecks.Resolve(r.Context(), starter.Lexicon{Store: lexicon.Store{DB: s.db, NoLocal: true}}, language, words)
	if err != nil {
		writeInternal(w, r)
		return
	}
	out := make([]resolvedWord, len(res))
	matched := 0
	for i, x := range res {
		out[i] = resolvedWord{Written: x.Written, Reading: x.Reading, Character: x.Character}
		if x.EntryID != 0 {
			id := x.EntryID
			out[i].EntryID = &id
			matched++
		}
	}
	answer := map[string]any{"deck": view, "words": out, "matched": matched, "unmatched": len(res) - matched}
	for k, v := range extra {
		answer[k] = v
	}
	writeJSON(w, http.StatusOK, answer)
}

// standingOf is the caller's part of a server deck's preview (#336): their
// stars (null: none) and whether they imported it here.
func (s *server) standingOf(r *http.Request, deckID, userID int64) (map[string]any, error) {
	stars, imported, err := s.sharedDecks().Standing(r.Context(), deckID, userID)
	if err != nil {
		return nil, err
	}
	var my any
	if stars > 0 {
		my = stars
	}
	return map[string]any{"myRating": my, "imported": imported}, nil
}

func writeNoSharedDeck(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "not_found", "No such shared deck.")
}

// visibleSharedDeck loads deck {id} for u: unknown, not visible to u, or
// across a block (the interaction check, #329) is 404. False: a response
// was written.
func (s *server) visibleSharedDeck(w http.ResponseWriter, r *http.Request, u *model.User) (shareddecks.Deck, bool) {
	id, ok := groupPathID(w, r, "id", "shared deck")
	if !ok {
		return shareddecks.Deck{}, false
	}
	d, err := s.sharedDecks().Get(r.Context(), id)
	if errors.Is(err, shareddecks.ErrNotFound) {
		writeNoSharedDeck(w)
		return shareddecks.Deck{}, false
	}
	if err != nil {
		writeInternal(w, r)
		return shareddecks.Deck{}, false
	}
	visible, err := shareddecks.VisibleTo(r.Context(), s.db, u.ID, d)
	if err != nil {
		writeInternal(w, r)
		return shareddecks.Deck{}, false
	}
	if !visible {
		writeNoSharedDeck(w)
		return shareddecks.Deck{}, false
	}
	if !s.requireInteract(w, r, u, d.UserID) {
		return shareddecks.Deck{}, false
	}
	return d, true
}

// handleListSharedDecks serves GET /api/shared-decks?q=&language=: the
// decks the caller sees and their own, newest first.
func (s *server) handleListSharedDecks(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	// The listing leaves out people on either side of a block in SQL
	// (safety.NotBlockedSQL), and then the authors the contact rule keeps
	// the caller from (#330 review authz-2: GET /api/shared-decks/{id}
	// answers 404 for those). The page may come out shorter than the limit.
	reach := s.reachOf(r, u)
	q := r.URL.Query()
	lang := strings.ToLower(strings.TrimSpace(q.Get("language")))
	sort := q.Get("sort")
	if sort != "" && !shareddecks.ValidSort(sort) {
		writeError(w, http.StatusBadRequest, "bad_request", "sort is one of: "+strings.Join(shareddecks.Sorts, ", ")+".")
		return
	}
	decks, err := s.sharedDecks().List(r.Context(), u.ID, shareddecks.ListQuery{Language: lang, Text: q.Get("q"), Sort: sort})
	if err != nil {
		writeInternal(w, r)
		return
	}
	out := make([]sharedDeckView, 0, len(decks))
	for _, d := range decks {
		if reach.ok(d.UserID) {
			out = append(out, sharedDeckOf(d, u))
		}
	}
	if reach.err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"decks": out})
}

// handleGetSharedDeck serves GET /api/shared-decks/{id}: the preview.
func (s *server) handleGetSharedDeck(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	d, ok := s.visibleSharedDeck(w, r, u)
	if !ok {
		return
	}
	extra, err := s.standingOf(r, d.ID, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	s.writeSharedPreview(w, r, sharedDeckOf(d, u), d.Language, d.Words, extra)
}

// handleImportSharedDeck serves POST /api/shared-decks/{id}/import: the
// preview again (the client plans the copy from it), counted as a download
// and recorded as the caller's import (#336).
func (s *server) handleImportSharedDeck(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	d, ok := s.visibleSharedDeck(w, r, u)
	if !ok {
		return
	}
	if d.Status != shareddecks.StatusPublished {
		writeError(w, http.StatusConflict, "shared_deck_pending", "This deck waits for an administrator's approval.")
		return
	}
	st := s.sharedDecks()
	if err := st.CountImport(r.Context(), d.ID); err != nil {
		writeInternal(w, r)
		return
	}
	// #336: the record that lets the importer rate and comment (the
	// author's own import too, which rates nothing).
	if err := st.RecordImport(r.Context(), d.ID, u.ID); err != nil {
		writeInternal(w, r)
		return
	}
	d, err := st.Get(r.Context(), d.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	extra, err := s.standingOf(r, d.ID, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	s.writeSharedPreview(w, r, sharedDeckOf(d, u), d.Language, d.Words, extra)
}

// handleSharedDeckFile serves GET /api/shared-decks/{id}/file: the deck
// file (deck-file.json) as a download.
func (s *server) handleSharedDeckFile(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	d, ok := s.visibleSharedDeck(w, r, u)
	if !ok {
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="qinqin-deck-`+d.SourceID+`.qinqin-deck.json"`)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, d.File())
}

// handleResolveDeckFile serves POST /api/shared-decks/file: a deck file
// read and resolved like a server deck; nothing is stored.
func (s *server) handleResolveDeckFile(w http.ResponseWriter, r *http.Request) {
	if s.requireUser(w, r) == nil {
		return
	}
	body, ok := readBody(w, r, shareddecks.MaxFileBytes)
	if !ok {
		return
	}
	f, err := shareddecks.ParseFile(body)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", strings.TrimPrefix(err.Error(), shareddecks.ErrInvalid.Error()+": "))
		return
	}
	s.writeSharedPreview(w, r, sharedDeckOfFile(f), f.Language, f.Words, nil)
}

// handlePublishSharedDeck serves POST /api/shared-decks: publish (201) or
// update (200) the shared deck of one of the caller's decks. Gated by
// publishDecks (gatedRoutes) and the social-publish budget.
func (s *server) handlePublishSharedDeck(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		WorkspaceID int64  `json:"workspaceId"`
		DeckID      string `json:"deckId"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Level       string `json:"level"`
		Licence     string `json:"licence"`
		Author      string `json:"author"`
		GroupID     *int64 `json:"groupId"`
	}
	body, ok := readBody(w, r, 16<<10)
	if !ok {
		return
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return
	}
	language, err := workspaces.Language(r.Context(), s.db, u.ID, in.WorkspaceID)
	if err != nil || language == "" {
		writeError(w, http.StatusNotFound, "not_found", "No such workspace.")
		return
	}
	p := shareddecks.Publication{UserID: u.ID, WorkspaceID: in.WorkspaceID, DeckID: in.DeckID, Language: language}
	f := shareddecks.File{}
	var valid [4]bool
	f.Name, valid[0] = shareddecks.CleanText(in.Name, shareddecks.MaxName, true, false)
	f.Description, valid[1] = shareddecks.CleanText(in.Description, shareddecks.MaxDescription, false, true)
	f.Level, valid[2] = shareddecks.CleanText(in.Level, shareddecks.MaxLevel, false, false)
	f.Author, valid[3] = shareddecks.CleanText(in.Author, shareddecks.MaxAuthor, true, false)
	switch {
	case in.DeckID == "" || len(in.DeckID) > 128:
		writeError(w, http.StatusNotFound, "not_found", "No such deck.")
		return
	case !valid[0] || !valid[1] || !valid[2] || !valid[3]:
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "Name and author need 1 to 100 characters, the level at most 40, the description at most 2,000; no control characters.")
		return
	case !validLicence(in.Licence):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "Choose one of the licences: "+strings.Join(shareddecks.Licences, ", ")+".")
		return
	}
	p.Name, p.Description, p.Level, p.Author, p.Licence = f.Name, f.Description, f.Level, f.Author, in.Licence
	if in.GroupID != nil {
		st, err := groups.StandingOf(r.Context(), s.db, *in.GroupID, u.ID)
		if err != nil && !errors.Is(err, groups.ErrNotFound) {
			writeInternal(w, r)
			return
		}
		if err != nil || !st.Active() {
			writeError(w, http.StatusNotFound, "not_found", "No such group.")
			return
		}
		p.GroupID = in.GroupID
	}
	words, kinds, err := shareddecks.Snapshot(r.Context(), s.db, u.ID, in.WorkspaceID, in.DeckID)
	switch {
	case errors.Is(err, shareddecks.ErrNoDeck):
		writeError(w, http.StatusNotFound, "not_found", "No such deck.")
		return
	case err != nil:
		writeInternal(w, r)
		return
	case len(words) == 0:
		writeError(w, http.StatusUnprocessableEntity, "shared_deck_empty", "This deck has no words to share.")
		return
	case len(words) > shareddecks.MaxWords:
		writeError(w, http.StatusUnprocessableEntity, "shared_deck_too_large", "A shared deck holds at most 2,000 words.")
		return
	}
	if p.Words, err = shareddecks.CleanWords(words); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "A word of this deck cannot be shared (a written form or reading over 100 characters).")
		return
	}
	p.CardTypes = kinds
	if !s.socialBudget(w, u.ID, "publish") {
		return
	}
	d, created, err := s.sharedDecks().Publish(r.Context(), p)
	if err != nil {
		writeInternal(w, r)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]any{"deck": sharedDeckOf(d, u)})
}

func validLicence(l string) bool {
	for _, x := range shareddecks.Licences {
		if x == l {
			return true
		}
	}
	return false
}

// handleDeleteSharedDeck serves DELETE /api/shared-decks/{id}: its author
// unpublishes it. Anyone else's: 404.
func (s *server) handleDeleteSharedDeck(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	s.deleteSharedDeck(w, r, u, false)
}

// handleAdminDeleteSharedDeck serves DELETE /api/admin/shared-decks/{id}: a
// server admin takes anyone's deck down (audited shared_deck_removed), after
// re-authenticating (#367).
func (s *server) handleAdminDeleteSharedDeck(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	if _, ok := groupPathID(w, r, "id", "shared deck"); !ok {
		return
	}
	if !s.requireAdminReauthBody(w, r, u.ID) {
		return
	}
	s.deleteSharedDeck(w, r, u, true)
}

func (s *server) deleteSharedDeck(w http.ResponseWriter, r *http.Request, u *model.User, admin bool) {
	id, ok := groupPathID(w, r, "id", "shared deck")
	if !ok {
		return
	}
	st := s.sharedDecks()
	d, err := st.Get(r.Context(), id)
	if errors.Is(err, shareddecks.ErrNotFound) || (err == nil && !admin && d.UserID != u.ID) {
		writeNoSharedDeck(w)
		return
	}
	if err != nil {
		writeInternal(w, r)
		return
	}
	if err := st.Delete(r.Context(), id); err != nil {
		writeInternal(w, r)
		return
	}
	if admin {
		owner := d.UserID
		if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "shared_deck_removed", ActorID: u.ID, TargetID: &owner,
			Detail: map[string]any{"deckId": d.ID}}); err != nil {
			writeInternal(w, r)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleAdminSharedDecks serves GET /api/admin/shared-decks: the approval
// switch and the decks waiting for approval.
func (s *server) handleAdminSharedDecks(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	on, err := shareddecks.RequireApproval(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	pending, err := s.sharedDecks().Pending(r.Context())
	if err != nil {
		writeInternal(w, r)
		return
	}
	out := make([]sharedDeckView, len(pending))
	for i, d := range pending {
		out[i] = sharedDeckOf(d, u)
	}
	writeJSON(w, http.StatusOK, map[string]any{"requireApproval": on, "pending": out})
}

// handlePutSharedDeckSettings serves PUT /api/admin/shared-decks/settings
// {requireApproval}.
func (s *server) handlePutSharedDeckSettings(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	var in struct {
		RequireApproval *bool `json:"requireApproval"`
	}
	if !readAccountBodyStrict(w, r, &in) {
		return
	}
	if in.RequireApproval == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "requireApproval is required.")
		return
	}
	if err := shareddecks.SetRequireApproval(r.Context(), s.db, *in.RequireApproval); err != nil {
		writeInternal(w, r)
		return
	}
	if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "shared_deck_approval_changed", ActorID: u.ID,
		Detail: map[string]any{"enabled": *in.RequireApproval}}); err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requireApproval": *in.RequireApproval})
}

// handleApproveSharedDeck serves POST /api/admin/shared-decks/{id}/approve:
// a waiting deck is published (404 when none waits).
func (s *server) handleApproveSharedDeck(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "shared deck")
	if !ok {
		return
	}
	d, err := s.sharedDecks().Approve(r.Context(), id)
	if errors.Is(err, shareddecks.ErrNotFound) {
		writeNoSharedDeck(w)
		return
	}
	if err != nil {
		writeInternal(w, r)
		return
	}
	owner := d.UserID
	if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "shared_deck_approved", ActorID: u.ID, TargetID: &owner,
		Detail: map[string]any{"deckId": d.ID}}); err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deck": sharedDeckOf(d, u)})
}
