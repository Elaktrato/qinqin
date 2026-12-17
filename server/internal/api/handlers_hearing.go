package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"qinqin/internal/ai"
	"qinqin/internal/hearing"
	"qinqin/internal/intake"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/permissions"
)

// Pronunciation feedback stages 3 and 4 (#430, docs/contracts/hearing/):
// was a recording understood as the text the learner meant to say? The
// recording goes to a provider that can transcribe speech, with the
// person's own key or the server's; only the recording and the language
// are sent, never the target text. The answer is compared with the target
// here (internal/hearing). Nothing is stored: the recording, the target
// and the answer live in the request.

// hearingPick is the provider a transcription goes to and with whose key.
type hearingPick struct {
	spec   ai.ProviderSpec
	source ai.Source
	model  string
}

// hearingChoice picks the provider: with the person's own keys (when
// their groups allow aiOwnKey) the active provider when it can hear, else
// the first of their other readable keys whose provider can; else the
// server's key (aiServerKey) when its provider can hear. ErrNoHearing
// when none can, errNoServerHearing when none can and the person may not
// add a key; a permission error when the person may use no AI.
func (s *server) hearingChoice(ctx context.Context, userID int64) (hearingPick, error) {
	if err := s.aiUsable(); err != nil {
		return hearingPick{}, err
	}
	if err := s.aiVoiceAllowed(ctx, userID); err != nil {
		return hearingPick{}, err
	}
	own, err := permissions.AllowedUser(ctx, s.db, userID, permissions.AIOwnKey)
	if err != nil {
		return hearingPick{}, err
	}
	if own.Allowed {
		keys, err := s.ai.Keys.List(ctx, userID)
		if err != nil {
			return hearingPick{}, err
		}
		var order []string
		if active, err := s.ai.Selection.Active(ctx, userID); err == nil {
			order = append(order, active)
		}
		for _, k := range keys {
			if k.State == ai.KeyOK {
				order = append(order, k.Provider)
			}
		}
		readable := map[string]bool{}
		for _, k := range keys {
			readable[k.Provider] = k.State == ai.KeyOK
		}
		for _, id := range order {
			if !readable[id] {
				continue
			}
			spec, err := s.ai.Lookup(ctx, id)
			if err != nil || spec.Hearing == nil {
				continue // gone, turned off, or deaf
			}
			return hearingPick{spec: spec, source: ai.SourceOwn, model: spec.Hearing.DefaultModel}, nil
		}
	}
	server, err := s.serverAIAllowed(ctx, userID)
	if err != nil {
		return hearingPick{}, err
	}
	if server {
		spec, _, err := s.ai.ServerSpec(ctx)
		if err == nil && spec.Hearing != nil {
			return hearingPick{spec: spec, source: ai.SourceServer, model: spec.Hearing.DefaultModel}, nil
		}
	}
	if !own.Allowed {
		return hearingPick{}, errNoServerHearing
	}
	return hearingPick{}, ai.ErrNoHearing
}

// hearingCapabilities is GET /api/hearing's answer.
type hearingCapabilities struct {
	Available    bool      `json:"available"`
	Reason       string    `json:"reason"`
	Provider     string    `json:"provider"`
	ProviderName string    `json:"providerName"`
	Model        string    `json:"model"`
	Source       ai.Source `json:"source"`
}

// hearingReason is the code an unavailable check shows (the error code
// POST would answer).
func hearingReason(err error) string {
	var pd *errPermissionDenied
	var ae *apiError
	switch {
	case errors.As(err, &pd):
		return "permission_denied"
	case errors.As(err, &ae):
		return ae.code
	}
	return ai.Code(err)
}

// handleHearingCapabilities serves GET /api/hearing?workspace=: whether a
// recording can be checked there, and by which provider and model (the
// page names them before anything is sent).
func (s *studyAPI) handleHearingCapabilities(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	wsID, ok := parseWorkspaceID(r.URL.Query().Get("workspace"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "workspace must be an integer.")
		return
	}
	if _, ok := s.recognizeLanguage(w, r, u.ID, wsID); !ok {
		return
	}
	pick, err := s.hearingChoice(r.Context(), u.ID)
	caps := hearingCapabilities{Source: pick.source}
	switch reason := hearingReason(err); {
	case err == nil:
		caps.Available, caps.Provider, caps.ProviderName, caps.Model = true, pick.spec.ID, pick.spec.Name, pick.model
	case reason == "":
		writeInternal(w, r, err)
		return
	default:
		caps.Reason = reason
	}
	writeJSON(w, http.StatusOK, caps)
}

// hearingAnswer is POST /api/hearing's answer.
type hearingAnswer struct {
	Heard        string             `json:"heard"`
	Understood   hearing.Understood `json:"understood"`
	ByReading    bool               `json:"byReading"`
	Units        []hearing.Unit     `json:"units"`
	Provider     string             `json:"provider"`
	ProviderName string             `json:"providerName"`
	Model        string             `json:"model"`
	Source       ai.Source          `json:"source"`
}

// handleHearing serves POST /api/hearing (multipart: file, a 16 kHz mono
// WAV of at most 15 s; workspace; text, what the learner meant to say;
// reading, optional, its pinyin or kana): the recording is transcribed by
// the provider hearingChoice picks (the hearing lane: 120 an hour, one in
// flight) and compared with the text.
func (s *studyAPI) handleHearing(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	up, err := intake.Receive(w, r, intake.Hearing, "")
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
	text, reading := strings.TrimSpace(formField(up, r, "text")), strings.TrimSpace(formField(up, r, "reading"))
	if !hearing.Readable(text) || !hearing.HasUnits(text) || (reading != "" && !hearing.ReadableReading(reading)) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "text must be 1 to 100 characters with at least one letter, and reading at most 800.")
		return
	}
	switch _, err := hearing.CheckWAV(up.Data); {
	case errors.Is(err, hearing.ErrTooShort):
		writeError(w, http.StatusUnprocessableEntity, "recording_too_short", "That recording is too short to check.")
		return
	case errors.Is(err, hearing.ErrTooLong):
		writeError(w, http.StatusRequestEntityTooLarge, "recording_too_long", "That recording is longer than 15 seconds.")
		return
	case err != nil:
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_audio", "Send the recording as a 16 kHz mono WAV.")
		return
	}
	pick, err := s.hearingChoice(r.Context(), u.ID)
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	reply, err := s.hearFresh(r, u.ID, pick, ai.HearRequest{Audio: up.Data, Language: lang})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	heard := hearing.Clean(reply.Text)
	spelled := hearing.SpellNumbers(lang, text, heard) // 25 heard against 二十五 meant
	res := hearing.Compare(lang, hearing.Text{Written: text, Reading: s.readingFor(r.Context(), lang, text, reading)},
		hearing.Text{Written: spelled, Reading: s.readingFor(r.Context(), lang, spelled, "")})
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, hearingAnswer{Heard: heard, Understood: res.Understood, ByReading: res.ByReading, Units: res.Units,
		Provider: pick.spec.ID, ProviderName: pick.spec.Name, Model: reply.Model, Source: pick.source})
}

// transcription is POST /api/hearing/transcribe's answer.
type transcription struct {
	Text         string    `json:"text"`
	Provider     string    `json:"provider"`
	ProviderName string    `json:"providerName"`
	Model        string    `json:"model"`
	Source       ai.Source `json:"source"`
}

// handleTranscribe serves POST /api/hearing/transcribe (multipart: file,
// a 16 kHz mono WAV of at most 60 s; workspace): a reply the learner
// spoke in a conversation with the AI partner, written down by the same
// provider and lane as a check (hearingChoice, hearFresh) and answered as
// text, nothing compared. The web app puts it in the message field, where
// the learner reads and sends it; nothing is stored here.
func (s *studyAPI) handleTranscribe(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	up, err := intake.Receive(w, r, intake.Transcribe, "")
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
	switch _, err := hearing.CheckSpokenWAV(up.Data); {
	case errors.Is(err, hearing.ErrTooShort):
		writeError(w, http.StatusUnprocessableEntity, "recording_too_short", "That recording is too short to write down.")
		return
	case errors.Is(err, hearing.ErrTooLong):
		writeError(w, http.StatusRequestEntityTooLarge, "recording_too_long", "That recording is longer than 60 seconds.")
		return
	case err != nil:
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_audio", "Send the recording as a 16 kHz mono WAV.")
		return
	}
	pick, err := s.hearingChoice(r.Context(), u.ID)
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	reply, err := s.hearFresh(r, u.ID, pick, ai.HearRequest{Audio: up.Data, Language: lang})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, transcription{Text: hearing.CleanSpoken(reply.Text), Provider: pick.spec.ID, ProviderName: pick.spec.Name,
		Model: reply.Model, Source: pick.source})
}

// pieceText is POST /api/hearing/subtitles's answer.
type pieceText struct {
	Text         string    `json:"text"`
	Provider     string    `json:"provider"`
	ProviderName string    `json:"providerName"`
	Model        string    `json:"model"`
	Source       ai.Source `json:"source"`
}

// handleSubtitlePiece serves POST /api/hearing/subtitles (multipart: file,
// a 16 kHz mono WAV of at most 30 s; workspace): one piece of an audio or
// video file on the learner's device, which the web app cuts at pauses to
// make the file's subtitles itself (docs/contracts/hearing/README.md
// "Automatic subtitles"). The piece is written down by the provider
// hearingChoice picks, in the subtitles lane (450 an hour, one in
// flight), and answered as text; nothing is stored here, and the web app
// imports the finished subtitles as a video text (so the route is gated by
// uploadTexts, as the import is).
func (s *studyAPI) handleSubtitlePiece(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	up, err := intake.Receive(w, r, intake.SubtitlePiece, "")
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
	switch _, err := hearing.CheckPieceWAV(up.Data); {
	case errors.Is(err, hearing.ErrTooShort):
		writeError(w, http.StatusUnprocessableEntity, "recording_too_short", "That piece is too short to write down.")
		return
	case errors.Is(err, hearing.ErrTooLong):
		writeError(w, http.StatusRequestEntityTooLarge, "recording_too_long", "That piece is longer than 30 seconds.")
		return
	case err != nil:
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_audio", "Send the piece as a 16 kHz mono WAV.")
		return
	}
	pick, err := s.hearingChoice(r.Context(), u.ID)
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	reply, err := s.hearFresh(r, u.ID, pick, ai.HearRequest{Audio: up.Data, Language: lang, Media: true})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, pieceText{Text: hearing.CleanPiece(reply.Text), Provider: pick.spec.ID, ProviderName: pick.spec.Name,
		Model: reply.Model, Source: pick.source})
}

// hearFresh takes the hearing lane (the subtitles lane for a piece of a
// file), resolves the key and makes the one transcription; it is recorded like every AI call (and on the server's
// budget with its key). Neither the recording nor the answer is logged.
func (s *studyAPI) hearFresh(r *http.Request, userID int64, pick hearingPick, req ai.HearRequest) (ai.HearReply, error) {
	acquire, kind := s.ai.Limiter.AcquireHearing, ai.KindHear
	if req.Media {
		acquire, kind = s.ai.Limiter.AcquireSubtitles, ai.KindSubtitles
	}
	release, err := acquire(r.Context(), userID)
	if err != nil {
		return ai.HearReply{}, err
	}
	defer release()
	var hearer ai.Hearer
	var spec ai.ProviderSpec
	var creds ai.Credentials
	if pick.source == ai.SourceServer {
		if err = s.checkBudget(r.Context(), userID); err == nil {
			hearer, spec, creds, err = s.ai.ServerHearerFor(r.Context(), pick.spec.ID)
		}
	} else {
		hearer, spec, creds, err = s.ai.HearerFor(r.Context(), userID, pick.spec.ID)
	}
	if err != nil {
		return ai.HearReply{}, err
	}
	creds.Model = pick.model
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), aiProviderTimeout)
	defer cancel()
	reply, err := hearer.Hear(ctx, creds, req)
	s.recordAICalls(ctx, userID, kind, spec.ID, pick.model, pick.source, ai.CallResult{Model: reply.Model, Usage: reply.Usage}, err)
	if err != nil {
		// Never err.Error(): provider errors can carry request details.
		log.Printf("ai hear failed: provider=%s code=%q", spec.ID, ai.Code(err))
		return ai.HearReply{}, err
	}
	if reply.Model == "" {
		reply.Model = pick.model
	}
	return reply, nil
}

// readingFor is the reading Compare uses for text: given (the card's own
// reading of the target) when it fits the text, else the server's
// dictionaries' reading (hearing.ReadingOf), else "" (compared as written).
func (s *server) readingFor(ctx context.Context, lang, text, given string) string {
	if given != "" && hearing.ReadingFits(lang, text, given) {
		return given
	}
	store := lexicon.Store{DB: s.db, NoLocal: pack.LocalHidden(ctx)}
	lookup := store.KanaReadings
	if strings.HasPrefix(lang, "zh") {
		lookup = store.PinyinReadings
	}
	reading, ok := hearing.ReadingOf(lang, text, func(forms []string) (map[string]string, error) { return lookup(ctx, forms) })
	if !ok {
		return ""
	}
	return reading
}
