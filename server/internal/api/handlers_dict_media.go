package api

import (
	"errors"
	"net/http"
	"strconv"

	"qinqin/internal/dict"
	"qinqin/internal/yomitan"
)

// handleDictionaryMedia serves GET /api/dictionaries/{id}/media?path=: a
// picture of a dictionary's structured content (docs/contracts/yomitan/),
// to signed-in users only (a local dictionary is the server's own copy).
// Only the stored PNG, JPEG, GIF and WebP pictures exist; anything else is
// 404. The body is never sniffed and runs nothing.
func (s *server) handleDictionaryMedia(w http.ResponseWriter, r *http.Request) {
	if u := s.requireUser(w, r); u == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	path := r.URL.Query().Get("path")
	if err != nil || id <= 0 || !yomitan.CleanPath(path) {
		writeError(w, http.StatusNotFound, "not_found", "Picture not found.")
		return
	}
	mime, data, err := dict.Media(r.Context(), s.db, id, path)
	switch {
	case errors.Is(err, dict.ErrNoMedia):
		writeError(w, http.StatusNotFound, "not_found", "Picture not found.")
		return
	case err != nil:
		writeInternal(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", mime)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Cache-Control", "private, max-age=86400")
	h.Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}
