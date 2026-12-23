package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"qinqin/internal/httpcache"
	"qinqin/internal/offlinedict"
)

// Offline dictionaries (#455, docs/contracts/offline/): the catalogue of the dictionaries the caller may see, their
// chunks, the stroke files and the corrections overlay. A full session only (noTok): a personal dictionary is private
// content. Another user's dictionary answers 404 exactly like an unknown id.

// offlineChunk is a chunk index path segment: a non-negative decimal integer without sign or leading zero.
var offlineChunk = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})$`)

// offlineDictionaryID is a dictionary id path segment.
var offlineDictionaryID = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)

// offlineStore is the offline dictionary files over <data>/offline; with the builder (WithPackages) the catalogue
// queues the builds it finds missing.
func (s *server) offlineStore() offlinedict.Store {
	st := offlinedict.Store{DB: s.db, Dir: filepath.Join(s.dataDir, "offline")}
	if s.packages != nil {
		st.Kick = s.packages.Kick
	}
	return st
}

// offlineScopedChanged queues the rebuild of a group or personal dictionary after a re-import, when someone keeps
// it (it has a file); a first import waits for its first request.
func (s *server) offlineScopedChanged(ctx context.Context, id int64) {
	if s.packages == nil {
		return
	}
	if ok, err := s.offlineStore().HasFile(ctx, id); err == nil && ok {
		s.packages.Kick(offlinedict.DictionaryKey(id))
	}
}

// offlineSweep queues a reconcile after a purge, so the files of a removed group or personal dictionary leave the
// disk soon (nothing serves them meanwhile: their rows are gone).
func (s *server) offlineSweep() {
	if s.packages != nil {
		s.packages.KickReconcile()
	}
}

// handleOfflineCatalogue serves GET /api/offline/dictionaries: the dictionaries the caller may see and the stroke
// files, with ETag and If-None-Match.
func (s *dictAPI) handleOfflineCatalogue(w http.ResponseWriter, r *http.Request) {
	cat, err := s.offlineStore().Catalogue(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	h := w.Header()
	h.Set("ETag", cat.ETag)
	h.Set("Cache-Control", "private, no-cache")
	if httpcache.ETagMatches(r.Header.Get("If-None-Match"), cat.ETag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, http.StatusOK, cat)
}

// offlineNotFound is the answer for every chunk the caller cannot have.
func offlineNotFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "not_found", "Not found.")
}

// offlineRevisionAndChunk reads the {revision} and {chunk} segments.
func offlineRevisionAndChunk(r *http.Request) (revision, chunk int, ok bool) {
	rev, n := r.PathValue("revision"), r.PathValue("chunk")
	if !packageRevision.MatchString(rev) || !offlineChunk.MatchString(n) {
		return 0, 0, false
	}
	revision, err1 := strconv.Atoi(rev)
	chunk, err2 := strconv.Atoi(n)
	return revision, chunk, err1 == nil && err2 == nil
}

// handleOfflineDictionaryChunk serves GET /api/offline/dictionaries/{id}/{revision}/{chunk}: one
// gzip chunk of a dictionary the caller may see, for offline lookups (#455): the stored bytes,
// checked by the client against the catalogue's SHA-256; 404 for an unknown or another user's
// dictionary, revision or chunk.
func (s *dictAPI) handleOfflineDictionaryChunk(w http.ResponseWriter, r *http.Request) {
	raw := r.PathValue("id")
	revision, chunk, ok := offlineRevisionAndChunk(r)
	if !ok || !offlineDictionaryID.MatchString(raw) {
		offlineNotFound(w)
		return
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		offlineNotFound(w)
		return
	}
	st := s.offlineStore()
	visible, err := st.Visible(r.Context(), id)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if !visible {
		offlineNotFound(w)
		return
	}
	f, info, err := st.OpenDictionaryChunk(r.Context(), id, revision, chunk)
	s.serveOfflineChunk(w, r, f, info, err)
}

// handleOfflineStrokesChunk serves GET /api/offline/strokes/{lang}/{revision}/{chunk}: one gzip
// chunk of a language's stroke-order files for offline use (#455), as the catalogue lists it; 404
// for an unknown language, revision or chunk.
func (s *dictAPI) handleOfflineStrokesChunk(w http.ResponseWriter, r *http.Request) {
	revision, chunk, ok := offlineRevisionAndChunk(r)
	if !ok || !offlinedict.ValidLanguage(r.PathValue("lang")) {
		offlineNotFound(w)
		return
	}
	f, info, err := s.offlineStore().OpenStrokesChunk(r.Context(), r.PathValue("lang"), revision, chunk)
	s.serveOfflineChunk(w, r, f, info, err)
}

// serveOfflineChunk answers an opened chunk: the gzip bytes as stored (no Content-Encoding: the client checks the
// SHA-256 of what it received), at most two downloads per user together with the package downloads.
func (s *dictAPI) serveOfflineChunk(w http.ResponseWriter, r *http.Request, f *os.File, info offlinedict.FileInfo, err error) {
	switch {
	case errors.Is(err, offlinedict.ErrNotFound):
		offlineNotFound(w)
		return
	case errors.Is(err, offlinedict.ErrGone):
		writeError(w, http.StatusGone, "package_revision_gone", "That revision was replaced. Read the catalogue and download the current one.")
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	}
	defer f.Close()
	release, ok := s.downloads.acquire(userOf(r).ID, maxDownloadsPerUser)
	if !ok {
		w.Header().Set("Retry-After", "5")
		writeError(w, http.StatusTooManyRequests, "download_busy",
			"Two downloads are already running for this account. Try again when one has finished.")
		return
	}
	defer release()
	h := w.Header()
	h.Set("ETag", `"`+info.SHA256+`"`)
	h.Set("Cache-Control", "private, no-cache")
	setFileHeaders(h, "application/gzip")
	serveContent(w, r, time.Time{}, f)
}

// handleOfflineCorrections serves GET /api/offline/corrections?language=: the corrections overlay the caller sees on
// the language's entries, with ETag and If-None-Match.
func (s *dictAPI) handleOfflineCorrections(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("language")
	if !offlinedict.ValidLanguage(lang) {
		writeError(w, http.StatusBadRequest, "bad_request", "language must be a language code.")
		return
	}
	o, err := offlinedict.BuildOverlay(r.Context(), s.db, lang)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	h := w.Header()
	h.Set("ETag", o.ETag)
	h.Set("Cache-Control", "private, no-cache")
	if httpcache.ETagMatches(r.Header.Get("If-None-Match"), o.ETag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, http.StatusOK, o)
}
