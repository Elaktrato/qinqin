package api

import (
	"errors"
	"net/http"

	"qinqin/internal/library"
	"qinqin/internal/readnext"
)

const (
	// maxReadNextBody caps POST /api/library/read-next: a workspace and the known entry ids.
	maxReadNextBody = 2 << 20
	// maxKnownIDs caps the known entry ids of one request.
	maxKnownIDs = 200000
)

// readNextRequest is the body of POST /api/library/read-next.
type readNextRequest struct {
	Workspace int64    `json:"workspace"`
	Known     *[]int64 `json:"known"`
}

// handleReadNext serves POST /api/library/read-next (docs/contracts/readnext/README.md): the counted candidates of
// one of the caller's workspaces with their figures against the posted known entries, and how many are still
// pending. A language the segmenter does not serve has no candidates.
func (s *studyAPI) handleReadNext(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var req readNextRequest
	if !decodeBody(w, r, &req, maxReadNextBody, true) {
		return
	}
	if req.Workspace <= 0 || req.Known == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "workspace and known are required.")
		return
	}
	if len(*req.Known) > maxKnownIDs {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "known lists more than 200000 entries.")
		return
	}
	known := make(readnext.Known, len(*req.Known))
	for _, id := range *req.Known {
		if id <= 0 {
			writeError(w, http.StatusUnprocessableEntity, "invalid_request", "known entries are positive ids.")
			return
		}
		known[id] = true
	}
	books := s.library()
	language, err := books.WorkspaceLanguage(r.Context(), u.ID, req.Workspace)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	if !segmentable(language) {
		writeJSON(w, http.StatusOK, readnext.Answer{Candidates: []readnext.Candidate{}})
		return
	}
	svc := readnext.Service{DB: s.db, Books: books, Segment: s.segmenter(), Memory: &s.readNext,
		Build: s.build.Version + "+" + s.build.Commit, Budget: s.test.readNextBudget}
	ans, err := svc.Suggest(r.Context(), u.ID, req.Workspace, known)
	if errors.Is(err, library.ErrWorkspaceNotFound) {
		libraryError(w, r, err)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, ans)
}
