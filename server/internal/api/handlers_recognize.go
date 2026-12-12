package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/intake"
	"qinqin/internal/journal"
	"qinqin/internal/recognize"
	"qinqin/internal/workspaces"
)

// recognizeLanguage answers the workspace's language, or writes 404.
func (s *studyAPI) recognizeLanguage(w http.ResponseWriter, r *http.Request, userID, workspaceID int64) (string, bool) {
	lang, err := workspaces.Language(r.Context(), s.db, userID, workspaceID)
	if errors.Is(err, workspaces.ErrNotFound) {
		writeError(w, http.StatusNotFound, "workspace_not_found", "No such workspace.")
		return "", false
	}
	if err != nil {
		writeInternal(w, r)
		return "", false
	}
	return lang, true
}

// readingCapabilities is what a photo read can use in a workspace language:
// the caller's AI and the server's offline models (GET /api/recognize and the
// journal's capabilities).
func (s *server) readingCapabilities(ctx context.Context, userID int64, language string) (map[string]any, error) {
	st, err := s.aiStatus(ctx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"ai": st,
		"ocr": map[string]any{
			"available":     s.ocrAvailable(),
			"languageReady": s.ocrAvailable() && s.ocr.HasLanguages(journal.OCRLanguages(language)),
			"verticalReady": s.ocrAvailable() && s.ocr.HasLanguages(journal.OCRModels(language, journal.LayoutVertical)),
			"language":      language,
		},
	}, nil
}

// handleRecognizeCapabilities serves GET /api/recognize?workspace=: what a
// read of a photo can use in that workspace (the AI, the offline models).
func (s *studyAPI) handleRecognizeCapabilities(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, err := strconv.ParseInt(r.URL.Query().Get("workspace"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "workspace must be an integer.")
		return
	}
	lang, ok := s.recognizeLanguage(w, r, u.ID, id)
	if !ok {
		return
	}
	caps, err := s.readingCapabilities(r.Context(), u.ID, lang)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, caps)
}

// handleRecognize serves POST /api/recognize (#467,
// docs/contracts/recognize/): the text of one photo, read by the server's
// Tesseract (engine "offline") or the caller's AI provider ("ai"). The photo
// is read in memory and dropped with the request: it is never written to
// the data directory (Tesseract reads a temporary copy that is removed when
// it is done). An offline read counts toward the same hourly limit as the
// journal's; an AI read toward the AI calls. There is no fallback from one
// engine to the other.
func (s *studyAPI) handleRecognize(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	up, err := intake.Receive(w, r, intake.Recognize, "")
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	wsID, ok := parseWorkspaceID(formField(up, r, "workspace"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "Form field \"workspace\" with a workspace id required.")
		return
	}
	lang, ok := s.recognizeLanguage(w, r, u.ID, wsID)
	if !ok {
		return
	}
	opts, err := recognize.ParseOptions(lang, formField(up, r, "engine"), formField(up, r, "layout"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "engine must be \"offline\" or \"ai\"; layout \"horizontal\", or \"vertical\" for offline reading in a Japanese workspace.")
		return
	}
	if opts.Engine == recognize.EngineAI {
		s.recognizeAI(w, r, u.ID, lang, up.Data)
		return
	}
	s.recognizeOffline(w, r, u.ID, lang, opts, up.Data)
}

// normalizeForRead decodes the photo within the server's decode slots
// (upright, no metadata, shrunk: journal.NormalizePhoto) and writes the
// refusal of one that cannot be read.
func normalizeForRead(w http.ResponseWriter, r *http.Request, data []byte) ([]byte, bool) {
	jpegData, err := normalizeBounded(r.Context(), data)
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return nil, false
	case errors.Is(err, journal.ErrUnsupportedImage):
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_image", "Choose a JPEG, PNG or WebP photo.")
		return nil, false
	case errors.Is(err, journal.ErrImageTooLarge):
		writeError(w, http.StatusUnprocessableEntity, "image_too_large", "That photo is larger than 25 megapixels.")
		return nil, false
	case err != nil:
		log.Printf("recognize: normalise photo: %v", err)
		writeInternal(w, r)
		return nil, false
	}
	return jpegData, true
}

func (s *studyAPI) recognizeAI(w http.ResponseWriter, r *http.Request, userID int64, lang string, data []byte) {
	// A model that cannot see photos is refused before any decode or call.
	if spec, model, err := s.ai.ActiveSpec(r.Context(), userID); err == nil && !spec.VisionFor(model) {
		writeAIError(w, errNoVision(model, spec.Name))
		return
	}
	jpegData, ok := normalizeForRead(w, r, data)
	if !ok {
		return
	}
	var reply ai.TranscribeReply
	_, err := s.runAI(r, userID, "transcribe", func(ctx context.Context, p ai.Provider, _ ai.ProviderSpec, c ai.Credentials) (ai.CallResult, error) {
		var err error
		reply, err = p.Transcribe(ctx, c, ai.TranscribeRequest{Language: lang, Image: jpegData, MediaType: "image/jpeg"})
		return ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}, err
	})
	if err != nil {
		writeAIError(w, err)
		return
	}
	writeRecognized(w, recognize.Answer{Result: recognize.Clean(reply.Text), Engine: recognize.EngineAI, Model: reply.Model, Unreadable: reply.Unreadable})
}

func (s *studyAPI) recognizeOffline(w http.ResponseWriter, r *http.Request, userID int64, lang string, opts recognize.Options, data []byte) {
	if !s.ocrAvailable() {
		writeError(w, http.StatusConflict, "ocr_unavailable", "Offline reading is not installed on this server.")
		return
	}
	modelFor := ai.LanguageName(lang)
	if opts.Layout == journal.LayoutVertical {
		modelFor = "vertical " + modelFor
	}
	languageMissing := func() {
		writeError(w, http.StatusConflict, "ocr_language_missing", "Offline reading has no model for "+modelFor+".")
	}
	if !s.ocr.HasLanguages(opts.Models) {
		languageMissing()
		return
	}
	// The hourly limit comes before any pixel is decoded; a read that never
	// ran is given back.
	usedAt := time.Now()
	if ok, wait := s.ocrUse.take(userID, usedAt, recognize.OfflineReadsHour); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(secondsCeil(wait)))
		writeError(w, http.StatusTooManyRequests, "rate_limited", "You have used "+strconv.Itoa(recognize.OfflineReadsHour)+" offline reads this hour. Try again later.")
		return
	}
	jpegData, ok := normalizeForRead(w, r, data)
	if !ok {
		s.ocrUse.refund(userID, usedAt)
		return
	}
	text, err := s.ocr.Recognize(r.Context(), jpegData, opts.Models)
	switch {
	case errors.Is(err, journal.ErrOCRBusy):
		s.ocrUse.refund(userID, usedAt)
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
			log.Printf("recognize: offline OCR failed")
		}
		writeError(w, http.StatusUnprocessableEntity, "ocr_failed", "Offline reading failed on this photo.")
		return
	}
	writeRecognized(w, recognize.Answer{Result: recognize.Clean(text), Engine: recognize.EngineOffline})
}

// writeRecognized answers a read; the text is the person's and is never cached.
func writeRecognized(w http.ResponseWriter, a recognize.Answer) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, a.JSON())
}
