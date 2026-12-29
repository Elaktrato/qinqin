package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strconv"
	"time"

	"qinqin/internal/library/sources"
	"qinqin/internal/library/sources/librivox"
)

// audiobookFetchTimeout bounds the wait for a chapter's recording the server does not hold yet (archive.org may be
// slow; the fetch itself goes on for the next request if this one gives up).
const audiobookFetchTimeout = 3 * time.Minute

// handleAudiobooks serves GET /api/library/audiobooks?language=: the audiobooks shelf
// (docs/contracts/audiobooks/README.md), every language or one: each LibriVox book with its level, readers, length
// and chapters, without text or timings. A language without books is an empty list.
func (s *studyAPI) handleAudiobooks(w http.ResponseWriter, r *http.Request) {
	language := r.URL.Query().Get("language")
	if !validLanguageParam(language) {
		writeError(w, http.StatusBadRequest, "bad_request", "language must be a language code such as de or en.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"books": librivox.Catalogue(language)})
}

// handleAudiobookTiming serves GET /api/library/audiobooks/{id}/timing: the time of every word of a shelf book on
// its recordings, a list per chapter of [paragraph, start, end, startMs, endMs] (offsets in code points of the
// paragraph as the library stores it). An unknown book is 404.
func (s *studyAPI) handleAudiobookTiming(w http.ResponseWriter, r *http.Request) {
	t, ok := librivox.TimingOf(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "No such audiobook.")
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=86400")
	writeJSON(w, http.StatusOK, t)
}

// handleAudiobookAudio serves GET /api/library/audiobooks/{id}/chapters/{n}/audio: chapter n's LibriVox recording
// (MP3, range-capable), fetched from archive.org on its first request and served from the server's cache after. An
// unknown book or chapter is 404; archive.org failing or too slow is 502 source_unavailable.
func (s *studyAPI) handleAudiobookAudio(w http.ResponseWriter, r *http.Request) {
	var src *librivox.Source
	for _, x := range s.sources {
		if l, ok := x.(*librivox.Source); ok {
			src = l
		}
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if src == nil || err != nil {
		writeError(w, http.StatusNotFound, "not_found", "No such audiobook chapter.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), audiobookFetchTimeout)
	defer cancel()
	path, err := src.Audio(ctx, r.PathValue("id"), n)
	switch {
	case errors.Is(err, sources.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such audiobook chapter.")
		return
	case err != nil:
		sourceError(w, err)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		sourceError(w, err)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	h := w.Header()
	setFileHeaders(h, "audio/mpeg")
	h.Set("Cache-Control", "private, max-age=31536000, immutable")
	serveContent(w, r, info.ModTime(), f)
}
