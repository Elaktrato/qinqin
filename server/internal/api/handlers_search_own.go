package api

import (
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"

	"qinqin/internal/search"
	"qinqin/internal/workspaces"
)

// handleSearchOwn serves GET /api/search/own?workspace=&q=&source=&limit=&offset=
// (#308, docs/contracts/search/): the caller's own journal entries, books,
// notes and own sentences that hold the query or what the dictionary says
// it means. Only the caller's content is read; a workspace that is not the
// caller's is 404.
func (s *server) handleSearchOwn(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	params := r.URL.Query()
	wsID, ok := parseWorkspaceID(params.Get("workspace"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "workspace must be a workspace id.")
		return
	}
	query, ok := search.NormalizeQuery(params.Get("q"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "q must be 1 to 100 characters.")
		return
	}
	source := params.Get("source")
	if source != "" && !slices.Contains(search.Sources, source) {
		writeError(w, http.StatusBadRequest, "bad_request", "Unknown source.")
		return
	}
	limit, offset := search.PageDefault, 0
	if raw := params.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > search.PageMax {
			writeError(w, http.StatusBadRequest, "bad_request", "Invalid limit.")
			return
		}
		limit = n
	}
	if raw := params.Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "Invalid offset.")
			return
		}
		offset = n
	}
	language, err := workspaces.Language(r.Context(), s.db, u.ID, wsID)
	if errors.Is(err, workspaces.ErrNotFound) {
		writeError(w, http.StatusNotFound, "workspace_not_found", "No such workspace.")
		return
	}
	if err != nil {
		writeInternal(w, r)
		return
	}
	ans, err := search.Run(r.Context(), s.db, s.lookupService(), s.booksDir(), search.Request{
		UserID: u.ID, WorkspaceID: wsID, Language: language, Query: query, Source: source, Limit: limit, Offset: offset})
	if err != nil {
		writeInternal(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, ans)
}

// booksDir holds the library's content files.
func (s *server) booksDir() string { return filepath.Join(s.dataDir, "books") }

// drainSearchIndex indexes every queued piece once at start (migration 065
// queues all existing content); later writes are indexed by their owner's
// next search.
func (s *server) drainSearchIndex() {
	if err := (search.Indexer{DB: s.db, BooksDir: s.booksDir()}).Drain(s.bg, 0); err != nil {
		log.Printf("search index: %v", err)
	}
}
