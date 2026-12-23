package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/imaging"
	"qinqin/internal/intake"
	"qinqin/internal/journal"
)

// normalizeBounded waits for one of the server's decode slots
// (imaging.AcquireDecode, shared with the profile pictures), normalises the
// photo and always gives the slot back.
func normalizeBounded(ctx context.Context, data []byte) ([]byte, error) {
	release, err := imaging.AcquireDecode(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	return journal.NormalizePhoto(data)
}

func (s *server) photos() journal.Photos {
	return journal.Photos{DB: s.db, Dir: filepath.Join(s.dataDir, "journal")}
}

// handleUploadPhoto serves POST /api/journal/photos: the caller uploads a photo of handwriting
// (multipart, with a workspace form field) for a journal entry; it counts towards their storage
// quota, at most 10 drafts are open at once (409 too_many_photos) and uploads per hour are limited.
func (s *studyAPI) handleUploadPhoto(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	up, err := intake.Receive(w, r, intake.Photo, "")
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	if s.refuseOverQuota(w, r, u.ID, intake.Photo, up.Size) {
		return
	}
	wsID, ok := parseWorkspaceID(formField(up, r, "workspace"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "Form field \"workspace\" with a workspace id required.")
		return
	}
	if _, ok := s.journalTarget(w, r, u.ID, wsID); !ok {
		return
	}
	// Cheap refusals first: the pending cap and the hourly limit come before
	// any pixel is decoded. Create still enforces the cap atomically.
	if n, err := s.photos().Count(r.Context(), u.ID); err == nil && n >= journal.MaxPendingPhotos {
		writeError(w, http.StatusConflict, "too_many_photos", "You have 10 photo drafts open. Finish or discard one first.")
		return
	}
	if ok, wait := s.uploadUse.take(u.ID, time.Now(), photoUploadsHour); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(secondsCeil(wait)))
		writeError(w, http.StatusTooManyRequests, "rate_limited", "You have uploaded "+strconv.Itoa(photoUploadsHour)+" photos this hour. Try again later.")
		return
	}
	data := up.Data
	jpegData, err := normalizeBounded(r.Context(), data)
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return

	case errors.Is(err, journal.ErrUnsupportedImage):
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_image", "Choose a JPEG, PNG or WebP photo.")
		return
	case errors.Is(err, journal.ErrImageTooLarge):
		writeError(w, http.StatusUnprocessableEntity, "image_too_large", "That photo is larger than 25 megapixels.")
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	}
	ph, err := s.photos().Create(r.Context(), u.ID, wsID, jpegData)
	switch {
	case errors.Is(err, journal.ErrTooManyPhotos):
		writeError(w, http.StatusConflict, "too_many_photos", "You have 10 photo drafts open. Finish or discard one first.")
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"photoId": ph.ID})
}

func photoNotFound(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, journal.ErrPhotoNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Photo not found.")
		return
	}
	writeInternal(w, r, err)
}

// handleGetPhoto serves GET /api/journal/photos/{id}: the JPEG bytes of one of the caller's journal
// photos (never cached); 404 for an unknown one.
func (s *studyAPI) handleGetPhoto(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	_, data, err := s.photos().Get(r.Context(), u.ID, r.PathValue("id"))
	if err != nil {
		photoNotFound(w, r, err)
		return
	}
	setFileHeaders(w.Header(), "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

// handlePhotoKeepalive serves PUT /api/journal/photos/{id}/keepalive: marks one of the caller's
// uploaded journal photos as still in use, so the sweep does not delete it while the entry is being
// written; 204, 404 for an unknown one.
func (s *studyAPI) handlePhotoKeepalive(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	if err := s.photos().Touch(r.Context(), u.ID, r.PathValue("id")); err != nil {
		photoNotFound(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleDeletePhoto serves DELETE /api/journal/photos/{id}: deletes one of the caller's journal
// photos; 204, 404 for an unknown one.
func (s *studyAPI) handleDeletePhoto(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	if err := s.photos().Delete(r.Context(), u.ID, r.PathValue("id")); err != nil {
		photoNotFound(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

const (
	maxTranscribeBody = 4 << 10
	offlineReadsHour  = 60
	photoUploadsHour  = 30
)

// hourlyUse counts actions per user over a rolling hour, in memory. It is
// a rate, not a count of work running, so it is not a perUserSlots (#411):
// a taken action stays counted for the hour after the request ended.
type hourlyUse struct {
	mu        sync.Mutex
	at        map[int64][]time.Time
	lastSweep time.Time
}

// take records an action, or reports how long until one is free. Users who
// have been quiet for an hour are dropped from the map now and then.
func (o *hourlyUse) take(userID int64, now time.Time, limit int) (ok bool, wait time.Duration) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.at == nil {
		o.at = map[int64][]time.Time{}
	}
	cutoff := now.Add(-time.Hour)
	if now.Sub(o.lastSweep) >= time.Minute {
		o.lastSweep = now
		for id, ts := range o.at {
			if len(ts) == 0 || !ts[len(ts)-1].After(cutoff) {
				delete(o.at, id)
			}
		}
	}
	kept := o.at[userID][:0]
	for _, t := range o.at[userID] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		o.at[userID] = kept
		return false, kept[0].Add(time.Hour).Sub(now)
	}
	o.at[userID] = append(kept, now)
	return true, 0
}

// refund gives back the action taken at now (a read that never ran).
func (o *hourlyUse) refund(userID int64, now time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	ts := o.at[userID]
	for i := len(ts) - 1; i >= 0; i-- {
		if ts[i].Equal(now) {
			o.at[userID] = append(ts[:i], ts[i+1:]...)
			return
		}
	}
}

func (s *server) ocrAvailable() bool { return s.ocr != nil && s.ocr.Available() }

// handleJournalTranscribe serves POST /api/journal/transcribe. Neither engine
// writes anything but the photo's last_seen_at, and there is no fallback from
// one engine to the other: the learner picks.
func (s *studyAPI) handleJournalTranscribe(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var req struct {
		WorkspaceID int64  `json:"workspaceId"`
		PhotoID     string `json:"photoId"`
		Engine      string `json:"engine"`
		Layout      string `json:"layout"` // "", "horizontal" or "vertical" (#152)
	}
	if !decodeBody(w, r, &req, maxTranscribeBody, true) {
		return
	}
	if req.PhotoID == "" || len(req.PhotoID) > 64 || (req.Engine != "ai" && req.Engine != "offline") {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return
	}
	t, ok := s.journalTarget(w, r, u.ID, req.WorkspaceID)
	if !ok {
		return
	}
	// Vertical Japanese is an offline model; the AI reads either direction.
	if !journal.ValidLayout(t.language, req.Layout) || (req.Layout == journal.LayoutVertical && req.Engine != "offline") {
		writeError(w, http.StatusBadRequest, "bad_request", "layout must be \"horizontal\", or \"vertical\" for offline reading in a Japanese workspace.")
		return
	}
	ph, jpegData, err := s.photos().Get(r.Context(), u.ID, req.PhotoID)
	if err == nil && ph.WorkspaceID != t.ws {
		err = journal.ErrPhotoNotFound
	}
	if err != nil {
		photoNotFound(w, r, err)
		return
	}

	if req.Engine == "ai" {
		// A model that cannot see photos is refused before any provider call
		// (a bad selection or key surfaces from runAI as usual).
		if spec, model, err := s.activeSpec(r.Context(), u.ID); err == nil && !spec.VisionFor(model) {
			writeAIError(w, r, errNoVision(model, spec.Name))
			return
		}
		var reply ai.TranscribeReply
		_, err := s.runAI(r, u.ID, "transcribe", func(ctx context.Context, p ai.Provider, _ ai.ProviderSpec, c ai.Credentials) (ai.CallResult, error) {
			var err error
			reply, err = p.Transcribe(ctx, c, ai.TranscribeRequest{Language: t.language, Image: jpegData, MediaType: "image/jpeg"})
			return ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}, err
		})
		if err != nil {
			writeAIError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"text": reply.Text, "engine": "ai", "unreadable": reply.Unreadable})
		return
	}

	if !s.ocrAvailable() {
		writeError(w, http.StatusConflict, "ocr_unavailable", "Offline reading is not installed on this server.")
		return
	}
	langs := journal.OCRModels(t.language, req.Layout)
	modelFor := ai.LanguageName(t.language)
	if req.Layout == journal.LayoutVertical {
		modelFor = "vertical " + modelFor
	}
	languageMissing := func() {
		writeError(w, http.StatusConflict, "ocr_language_missing", "Offline reading has no model for "+modelFor+".")
	}
	if !s.ocr.HasLanguages(langs) {
		languageMissing()
		return
	}
	usedAt := time.Now()
	if ok, wait := s.ocrUse.take(u.ID, usedAt, offlineReadsHour); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(secondsCeil(wait)))
		writeError(w, http.StatusTooManyRequests, "rate_limited", "You have used "+strconv.Itoa(offlineReadsHour)+" offline reads this hour. Try again later.")
		return
	}
	text, err := s.ocr.Recognize(r.Context(), jpegData, langs)
	switch {
	case errors.Is(err, journal.ErrOCRBusy):
		s.ocrUse.refund(u.ID, usedAt) // the read never ran
		w.Header().Set("Retry-After", "10")
		writeError(w, http.StatusServiceUnavailable, "busy", "Offline reading is busy. Try again in a moment.")
		return
	case errors.Is(err, journal.ErrOCRUnavailable):
		writeError(w, http.StatusConflict, "ocr_unavailable", "Offline reading is not installed on this server.")
		return
	case errors.Is(err, journal.ErrOCRLanguageMissing):
		languageMissing()
		return
	case err != nil:
		if r.Context().Err() == nil {
			log.Printf("journal: offline OCR failed")
		}
		writeError(w, http.StatusUnprocessableEntity, "ocr_failed", "Offline reading failed on this photo.")
		return
	}
	text = strings.TrimSpace(text)
	writeJSON(w, http.StatusOK, map[string]any{"text": text, "engine": "offline", "unreadable": text == ""})
}
