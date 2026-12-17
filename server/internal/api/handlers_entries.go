package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/overlay"
	"qinqin/internal/pack"
)

// handleGetEntry serves GET /api/entries/{id} with the lexicon entry, its
// forms, senses, variants, scheme badges, and example sentences (see
// entryResponse). Unknown and malformed ids are 404. An authenticated
// caller sees the entry with their own patch applied; everyone else sees
// the shared entry.
func (s *dictAPI) handleGetEntry(w http.ResponseWriter, r *http.Request) {
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	// The caller's patch layers on the shared entry and their own example
	// sentences join the pack's; callers without a valid token — anonymous
	// or unknown — see the shared entry and pack sentences only.
	u := s.optionalUser(r)
	var viewerID int64
	if u != nil {
		viewerID = u.ID
	}
	varyGlossPreference(w)
	resp, err := s.correctedEntryResponse(r.Context(), e, viewerID, s.glossPreferenceOf(r, viewerID))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if u != nil {
		if err := overlay.Apply(r.Context(), s.db, u.ID, &resp.EntryBase); err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleCharsUnderRadical serves GET /api/entries/{id}/chars with the
// active characters classified under the radical entry {id}, ordered by
// headword. A radical without characters answers an empty array;
// unknown and malformed ids are 404.
func (s *dictAPI) handleCharsUnderRadical(w http.ResponseWriter, r *http.Request) {
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	store := lexicon.Store{DB: s.db}
	chars, err := store.CharsUnder(r.Context(), e.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	list, err := entryBases(r.Context(), store, chars)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handlePutEntry serves PUT /api/entries/{id}: it stores the
// authenticated caller's patch of the entry — nil fields revert that
// field to the shared value — and responds with the caller's patched
// view. Unknown and malformed ids are 404 (checked before the body, which
// is then 400 when invalid), unauthenticated calls 401.
func (s *dictAPI) handlePutEntry(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	// The entry is checked first: an unknown id is 404 even when the
	// body would also be rejected (404 before 400).
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	var patch model.EntryPatch
	// Ruling (#411): lenient. Unknown members are ignored here by contract
	// (docs/contracts/overlays/, "unknown body members are ignored": only
	// written and readings are read).
	if !decodeBody(w, r, &patch, maxEntryBody, false) {
		return
	}
	if patch.Written != nil && strings.TrimSpace(*patch.Written) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "written must not be empty.")
		return
	}
	for _, reading := range patch.Readings {
		if strings.TrimSpace(reading.Type) == "" || strings.TrimSpace(reading.Value) == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "Each reading needs a type and a value.")
			return
		}
	}

	if err := overlay.Put(r.Context(), s.db, u.ID, e.ID, patch); err != nil {
		writeInternal(w, r, err)
		return
	}
	varyGlossPreference(w)
	resp, err := s.correctedEntryResponse(r.Context(), e, u.ID, s.glossPreferenceOf(r, u.ID))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if err := overlay.Apply(r.Context(), s.db, u.ID, &resp.EntryBase); err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// entryFromPath loads the active lexicon entry named by the {id} path
// value. It answers 404 for malformed and unknown ids and 500 for other
// errors, reporting false when it wrote a response.
func (s *server) entryFromPath(w http.ResponseWriter, r *http.Request) (*lexicon.Entry, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "Entry not found.")
		return nil, false
	}
	e, err := s.visibleEntry(r.Context(), id)
	if errors.Is(err, lexicon.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Entry not found.")
		return nil, false
	}
	if err != nil {
		writeInternal(w, r, err)
		return nil, false
	}
	return e, true
}

// visibleEntry is the lexicon entry id as ctx's dictionary viewer may see
// it, lexicon.ErrNotFound otherwise (also POST /api/speech's entryId).
func (s *server) visibleEntry(ctx context.Context, id int64) (*lexicon.Entry, error) {
	e, err := lexicon.Store{DB: s.db}.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	// A headword a local dictionary made is part of that dictionary: a caller
	// who may not see local packs finds no such entry (yomitan/README.md).
	if pack.LocalHidden(ctx) && strings.HasPrefix(e.Key, lexicon.LocalKeyPrefix) {
		return nil, lexicon.ErrNotFound
	}
	return e, nil
}
