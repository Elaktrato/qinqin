package api

import (
	"context"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/aispeech"
)

// AI voices (#301, docs/contracts/audio/): the audio of a text spoken by the
// provider the learner chose, with their own key, made once and kept in their
// cache (internal/aispeech). Only the text, the model and the voice go to
// the provider.

// maxSpeechBody caps POST /api/ai/speech: 300 code points of text (4 bytes
// each, JSON-escaped at worst 12) and short ids.
const maxSpeechBody = 8 << 10

// speechLang is a language tag as the clients speak it ("zh", "zh-TW", "ja").
var speechLang = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8}){0,3}$`)

// handleAISpeak serves POST /api/ai/speech {text, lang, provider, model?,
// voice?}: 200 with the audio. A clip in the caller's cache answers at once
// (X-Qinqin-Speech: hit): no key is decrypted and nothing is counted.
// Otherwise one speech call (the limiter's speech lane: 200 an hour, one in
// flight) makes it with the caller's key for that provider; it is stored,
// evicting the least recently used clips over 200 MB, and answered (miss).
func (s *studyAPI) handleAISpeak(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Text     *string `json:"text"`
		Lang     *string `json:"lang"`
		Provider *string `json:"provider"`
		Model    string  `json:"model"`
		Voice    string  `json:"voice"`
	}
	if !decodeBody(w, r, &in, maxSpeechBody, true) {
		return
	}
	if in.Text == nil || in.Lang == nil || in.Provider == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "The body must be {text, lang, provider} with strings, and optionally model and voice.")
		return
	}
	text := aispeech.Normalize(*in.Text)
	if n := utf8.RuneCountInString(text); n == 0 || n > aispeech.MaxTextRunes {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "The text must be 1 to "+strconv.Itoa(aispeech.MaxTextRunes)+" characters.")
		return
	}
	lang := *in.Lang
	if len(lang) > 16 || !speechLang.MatchString(lang) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "lang must be a language tag such as zh, zh-TW or ja.")
		return
	}
	if err := s.aiUsable(); err != nil {
		writeAIError(w, r, err)
		return
	}
	// #319 as before #342: without aiOwnKey and aiServerKey no AI voice is
	// served, not even a cached clip.
	if err := s.aiVoiceAllowed(r.Context(), u.ID); err != nil {
		writeAIError(w, r, err)
		return
	}
	spec, err := s.ai.Lookup(r.Context(), *in.Provider)
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	if spec.Speech == nil {
		writeAIError(w, r, ai.ErrNoSpeech)
		return
	}
	model, voice := in.Model, in.Voice
	if model == "" {
		model = spec.Speech.DefaultModel
	}
	if voice == "" {
		voice = spec.Speech.DefaultVoice
	}
	if !spec.Speech.HasModel(model) || !spec.Speech.HasVoice(voice) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", spec.Name+" does not offer that speech model or voice.")
		return
	}
	key := aispeech.Key(text, lang, spec.ID, model, voice, aispeech.GenerationSpeed)
	audio, mediaType, hit, err := s.speech.Get(r.Context(), u.ID, key)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if hit {
		writeSpeech(w, mediaType, audio, "hit")
		return
	}
	clip, err := s.speakFresh(r, u.ID, spec, speechAsk{text: text, lang: lang, model: model, voice: voice, key: key})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	writeSpeech(w, clip.mediaType, clip.audio, clip.cache)
}

// speechAsk is what a fresh clip is made from.
type speechAsk struct {
	text, lang, model, voice, key string
}

// spokenClip is the audio a speech call made, or a clip found after the
// server's key forced its default model (cache "hit").
type spokenClip struct {
	audio            []byte
	mediaType, cache string
}

// speakFresh takes the speech lane, makes one speech call and stores the clip.
// The lane is released when it returns, before the answer is written, as
// runAI does, so a request the learner sends on the answer is not refused as
// still in flight.
func (s *studyAPI) speakFresh(r *http.Request, userID int64, spec ai.ProviderSpec, in speechAsk) (spokenClip, error) {
	release, err := s.ai.Limiter.AcquireSpeech(r.Context(), userID)
	if err != nil {
		return spokenClip{}, err
	}
	defer release()
	// Only a call that may run decrypts the key. #319 and #342, as runAI:
	// the person's own key for the voice's provider, else the server's.
	source, err := s.speechSource(r.Context(), userID, spec.ID)
	if err != nil {
		return spokenClip{}, err
	}
	model, key := in.model, in.key
	// #342: on the server's key the provider's default speech model speaks,
	// as the administrator's model choice does for text: a member cannot
	// pick a pricier model on the administrator's account.
	if source == ai.SourceServer && model != spec.Speech.DefaultModel {
		model = spec.Speech.DefaultModel
		key = aispeech.Key(in.text, in.lang, spec.ID, model, in.voice, aispeech.GenerationSpeed)
		cached, cachedType, hit, err := s.speech.Get(r.Context(), userID, key)
		if err != nil {
			return spokenClip{}, err
		}
		if hit {
			return spokenClip{audio: cached, mediaType: cachedType, cache: "hit"}, nil
		}
	}
	var speaker ai.Speaker
	var creds ai.Credentials
	if source == ai.SourceServer {
		if err = s.checkBudget(r.Context(), userID); err == nil {
			speaker, spec, creds, err = s.ai.ServerSpeakerFor(r.Context(), spec.ID)
		}
	} else {
		speaker, spec, creds, err = s.ai.SpeakerFor(r.Context(), userID, spec.ID)
	}
	if err != nil {
		return spokenClip{}, err
	}
	creds.Model = model
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), aiProviderTimeout)
	defer cancel()
	reply, err := speaker.Speak(ctx, creds, ai.SpeakRequest{Text: in.text, Language: in.lang, Voice: in.voice, Speed: 1})
	if err == nil && (len(reply.Audio) == 0 || len(reply.Audio) > ai.MaxSpeechBytes || (reply.Ext != "mp3" && reply.Ext != "wav")) {
		err = ai.ErrBadReply
	}
	s.recordAICalls(ctx, userID, ai.KindSpeak, spec.ID, model, source, ai.CallResult{Model: reply.Model, Usage: reply.Usage}, err)
	if err != nil {
		// Never err.Error(): provider errors can carry request details.
		log.Printf("ai speak failed: provider=%s code=%q", spec.ID, ai.Code(err))
		return spokenClip{}, err
	}
	clip := aispeech.Clip{Key: key, Provider: spec.ID, Model: model, Voice: in.voice, Lang: in.lang, MediaType: reply.MediaType, Ext: reply.Ext}
	if err := s.speech.Put(ctx, userID, clip, reply.Audio); err != nil {
		// The learner still hears it; the next play makes it again.
		log.Printf("ai speak: store the clip of user %d: %v", userID, err)
	}
	return spokenClip{audio: reply.Audio, mediaType: reply.MediaType, cache: "miss"}, nil
}

func writeSpeech(w http.ResponseWriter, mediaType string, audio []byte, cache string) {
	h := w.Header()
	setFileHeaders(h, mediaType)
	h.Set("Content-Length", strconv.Itoa(len(audio)))
	h.Set("Cache-Control", "private, no-store")
	h.Set("X-Qinqin-Speech", cache)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(audio)
}

// handleAISpeechUsage serves GET /api/ai/speech: the caller's cache.
func (s *studyAPI) handleAISpeechUsage(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	bytes, clips, err := s.speech.Usage(r.Context(), u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bytes": bytes, "clips": clips, "capBytes": aispeech.CapBytes})
}

// handleAISpeechClear serves DELETE /api/ai/speech: the caller's clips go,
// rows and files (204).
func (s *studyAPI) handleAISpeechClear(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	if err := s.speech.Clear(r.Context(), u.ID); err != nil {
		log.Printf("ai speech: clear the cache of user %d: %v", u.ID, err)
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
