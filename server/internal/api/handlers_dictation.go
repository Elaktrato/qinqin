package api

import (
	"errors"
	"net/http"

	"qinqin/internal/sentences"
	"qinqin/internal/workspaces"
)

// Sentence dictation (docs/contracts/dictation/): the items of the Practice
// drill `sentence-dictation` are the caller's saved sentences of the
// workspace's language. Checking and scheduling are the client's.

// handleDictationSentences serves GET /api/dictation/sentences?workspace=: the
// caller's own saved sentences of the workspace's language to dictate, one per
// text, newest first, as {sentences: [{id, entryIds, text, translation, source?}]}.
func (s *studyAPI) handleDictationSentences(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	language, err := workspaces.Language(r.Context(), s.db, userID, ws)
	if errors.Is(err, workspaces.ErrNotFound) {
		writeError(w, http.StatusNotFound, "workspace_not_found", "No such workspace.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	list, err := sentences.SavedForDictation(r.Context(), s.db, userID, language)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]sentences.DictationSentence{"sentences": list})
}
