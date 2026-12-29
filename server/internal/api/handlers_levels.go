package api

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"qinqin/internal/httpcache"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// handleSchemeEntries serves GET /api/schemes/{id}/entries: the scheme's
// member entries — words and derived characters — across all its active
// levels, or only one level's when ?level names it, for a signed-in caller;
// with ?level and direct=1 only the entries the pack lists, without the
// derived characters (a words deck's members). An unknown scheme or level name
// is 404.
func (s *dictAPI) handleSchemeEntries(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Scheme not found.")
		return
	}
	var ids []int64
	switch q := r.URL.Query(); {
	case q.Has("level") && q.Get("direct") == "1":
		ids, err = levels.DirectEntryIDs(r.Context(), s.db, id, q.Get("level"))
	case q.Has("level"):
		ids, err = levels.EntryIDs(r.Context(), s.db, id, q.Get("level"))
	default:
		ids, err = levels.SchemeEntryIDs(r.Context(), s.db, id)
	}
	if errors.Is(err, levels.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Scheme or level not found.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	store := lexicon.Store{DB: s.db}
	es, err := store.GetMany(r.Context(), ids)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	list, err := entryBases(r.Context(), store, es)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleListSchemes serves GET /api/schemes with every installed scheme,
// in install order, each with its ordered levels.
func (s *dictAPI) handleListSchemes(w http.ResponseWriter, r *http.Request) {
	list, err := levels.List(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleUninstallScheme serves DELETE /api/admin/schemes/{id}: the
// scheme, its levels, and its memberships are soft-deleted; entries
// survive. Admin upload routes dispatch packs by manifest type, so
// levels packs install through their own importer — the seed CLI wires
// it.
func (s *dictAPI) handleUninstallScheme(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Scheme not found.")
		return
	}
	// The acting administrator re-authenticates; audited pack_uninstalled (#367).
	if !s.requireAdminReauthBody(w, r, u.ID) {
		return
	}
	s.packMu.Lock()
	defer s.packMu.Unlock()
	// The pack the change hook names; an unknown id is refused just below.
	packID, language, _ := levels.PackOf(r.Context(), s.db, id)
	if err := levels.Uninstall(r.Context(), s.db, id); err != nil {
		if errors.Is(err, levels.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "Scheme not found.")
			return
		}
		writeInternal(w, r, err)
		return
	}
	s.packChanged(pack.TypeLevels, packID, language)
	if err := s.auditUninstall(r, u.ID, pack.TypeLevels, packID); err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// schemeCharsFormat versions the body of GET /api/schemes/{id}/characters
// inside its ETag, so a shape change never earns a 304.
const schemeCharsFormat = 1

// handleSchemeCharacters serves GET /api/schemes/{id}/characters: the
// scheme's active levels in order, each with its Han characters as one
// string (see levels.SchemeCharacters), for the mastery map's scheme
// grouping of a signed-in caller; an unknown, uninstalled
// or malformed scheme id is 404. The body carries a weak ETag over the
// scheme's level and membership stamps and counts, revalidates each visit
// (a match is a bodyless 304) and is gzip-compressed when accepted.
func (s *dictAPI) handleSchemeCharacters(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Scheme not found.")
		return
	}
	version, err := levels.SchemeVersion(r.Context(), s.db, id)
	if errors.Is(err, levels.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Scheme not found.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	sum := sha256.Sum256([]byte(version))
	etag := fmt.Sprintf(`W/"schemechars%d-%d-%s"`, schemeCharsFormat, id, hex.EncodeToString(sum[:8]))
	h := w.Header()
	h.Set("Cache-Control", "private, max-age=0, must-revalidate")
	h.Add("Vary", "Accept-Encoding") // Add: keeps the Origin of a CORS answer (appcors.go)
	h.Set("ETag", etag)
	if httpcache.ETagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	list, err := levels.SchemeCharacters(r.Context(), s.db, id)
	if errors.Is(err, levels.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Scheme not found.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	var raw bytes.Buffer
	enc := json.NewEncoder(&raw)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(struct {
		Levels []levels.LevelChars `json:"levels"`
	}{list}); err != nil {
		writeInternal(w, r, err)
		return
	}
	body := bytes.TrimSuffix(raw.Bytes(), []byte("\n"))
	if httpcache.Accepts(r.Header.Get("Accept-Encoding"), "gzip") {
		var gz bytes.Buffer
		zw := gzip.NewWriter(&gz)
		_, zerr := zw.Write(body)
		if zerr == nil {
			zerr = zw.Close()
		}
		if zerr != nil {
			writeInternal(w, r, zerr)
			return
		}
		h.Set("Content-Encoding", "gzip")
		body = gz.Bytes()
	}
	h.Set("Content-Type", "application/json")
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
