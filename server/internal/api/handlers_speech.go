package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"

	"qinqin/internal/lexicon"
	"qinqin/internal/overlay"
	"qinqin/internal/speech"
	"qinqin/internal/speechpack"
)

// maxNaturalVoiceBody caps the POST /api/speech body (api.json limits.maxBodyBytes).
const maxNaturalVoiceBody = 4 << 10

// speechClipFile is the clip route's file name (api.json clip.keyPattern
// with the extension); only the key it captures ever names a file.
var speechClipFile = regexp.MustCompile(`^([0-9a-f]{64})\.wav$`)

// initSpeech builds the speech service once the options are applied: the
// engine of WithSpeechEngine (*engine.Manager is a speech.Engine too),
// QINQIN_SECRET's sealer, and the clip cache of WithSpeechCache, so Server
// admin → Speech reports and empties the cache the routes fill. Without
// WithSpeechCache both get a new *speech.Cache with the default cap; a cache
// of another type (a test's) leaves the service its own.
func (s *speechAPI) initSpeech() {
	cache, ok := s.fetchArea.cache.(*speech.Cache)
	if !ok {
		cache = speech.NewCache(s.db, s.dataDir, 0)
		if s.fetchArea.cache == nil {
			s.fetchArea.cache = cache
		}
	}
	eng, _ := s.fetchArea.engine.(speech.Engine)
	s.svc = speech.NewService(speech.Options{DB: s.db, DataDir: s.dataDir, Engine: eng, Sealer: s.sealCur, Cache: cache,
		Logf: log.Printf, Entry: s.speechEntry})
}

// speechEntry is the entry as GET /api/entries/{id} shows it to user: the
// visibility check of entryFromPath, the server's and the groups'
// corrections, and user's own patch of the written form and the readings.
func (s *speechAPI) speechEntry(ctx context.Context, user, id int64) (speech.EntryView, error) {
	e, err := s.visibleEntry(ctx, id)
	if errors.Is(err, lexicon.ErrNotFound) {
		return speech.EntryView{}, speech.ErrNoEntry
	}
	if err != nil {
		return speech.EntryView{}, err
	}
	fixed, _, err := s.correctEntries(ctx, []lexicon.Entry{*e})
	if err != nil {
		return speech.EntryView{}, err
	}
	base := entryBase(fixed[0], nil)
	if err := overlay.Apply(ctx, s.db, user, &base); err != nil {
		return speech.EntryView{}, err
	}
	return speech.EntryView{Language: base.Language, Written: base.Written, Readings: base.Readings}, nil
}

// speechPackBody credits a language's pack (api.json status.packKeys).
type speechPackBody struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	Licence     string `json:"licence"`
	Attribution string `json:"attribution"`
}

// speechStatusLanguage is one language the natural voice speaks.
type speechStatusLanguage struct {
	Lang   string                    `json:"lang"`
	Voices []string                  `json:"voices"`
	Pack   speechPackBody            `json:"pack"`
	Packs  map[string]speechPackBody `json:"packs"`
}

// speechStatusBody is GET /api/speech (api.json status.keys).
type speechStatusBody struct {
	Enabled      bool                   `json:"enabled"`
	Languages    []speechStatusLanguage `json:"languages"`
	MaxTextRunes int                    `json:"maxTextRunes"`
}

// handleSpeechStatus serves GET /api/speech: whether the natural voice is
// offered (the engine found at start, a usable QINQIN_SECRET, the switch on,
// a pack installed with its files) and its languages.
func (s *speechAPI) handleSpeechStatus(w http.ResponseWriter, r *http.Request) {
	st, err := s.svc.Status(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := speechStatusBody{Enabled: st.Enabled, Languages: []speechStatusLanguage{}, MaxTextRunes: speech.MaxTextRunes}
	if st.Enabled {
		body := func(p speechpack.Ready) speechPackBody {
			return speechPackBody{ID: p.PackID, Version: p.Version, Licence: p.License, Attribution: p.Attribution}
		}
		for _, l := range st.Languages {
			packs := map[string]speechPackBody{}
			for _, v := range l.Voices {
				packs[v] = body(l.Packs[v])
			}
			out.Languages = append(out.Languages, speechStatusLanguage{Lang: l.Lang, Voices: l.Voices,
				Pack: body(l.Pack), Packs: packs})
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// speakBody is the POST /api/speech body (api.json speak), decoded
// strictly: an unknown member is 400 bad_request.
type speakBody struct {
	Lang    string  `json:"lang"`
	Text    *string `json:"text"`
	EntryID *int64  `json:"entryId"`
	Reading *string `json:"reading"`
	Voice   string  `json:"voice"`
}

// handleSpeak serves POST /api/speech: the clip of a text (with an optional
// reading) or of an entry, made or found in the shared cache, as
// {clip, seconds}. Every refusal is a code of auth/errors.json with a fixed
// message; neither this handler nor the service logs or answers the text.
func (s *speechAPI) handleSpeak(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var body speakBody
	if !decodeBody(w, r, &body, maxNaturalVoiceBody, true) {
		return
	}
	res, err := s.svc.Speak(r.Context(), u.ID, speech.Request{Lang: body.Lang, Text: body.Text, EntryID: body.EntryID,
		Reading: body.Reading, Voice: body.Voice})
	var se *speech.Error
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]any{"clip": res.Clip(), "seconds": res.Seconds})
	case errors.As(err, &se):
		if se.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(se.RetryAfter))
		}
		writeError(w, se.Status, se.Code, se.Message)
	default:
		// The service logged the failure with its codes and counts only.
		writeInternal(w, r, err)
	}
}

// handleSpeechClip serves GET /api/speech/clips/{file}: a cached clip,
// immutable and range-capable, with the headers of api.json clip. A file
// name that is not a key is 404 not_found; a key whose clip is no longer
// cached is 404 speech_clip_gone, and the client asks again with POST.
func (s *speechAPI) handleSpeechClip(w http.ResponseWriter, r *http.Request) {
	m := speechClipFile.FindStringSubmatch(r.PathValue("file"))
	if m == nil {
		writeError(w, http.StatusNotFound, "not_found", "No such clip.")
		return
	}
	key := m[1]
	path, ok := s.svc.Cache().Path(key)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "No such clip.")
		return
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		writeError(w, http.StatusNotFound, "speech_clip_gone", "The clip is no longer cached. Ask for it again.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		if err == nil {
			err = errors.New("speech clip is not a regular file")
		}
		writeInternal(w, r, err)
		return
	}
	h := w.Header()
	setFileHeaders(h, "audio/wav")
	h.Set("Cache-Control", "private, max-age=31536000, immutable")
	h.Set("ETag", `"`+key+`"`)
	serveContent(w, r, info.ModTime(), f)
}
