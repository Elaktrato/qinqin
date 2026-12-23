package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
)

// Hearing (#430 stage 3, docs/contracts/hearing/): a provider that can
// transcribe speech turns one recording of the learner into text, so the
// server can say what was understood. Only the recording (a short WAV) and
// the language go to the provider: never the text the learner meant to
// say, which would steer the transcription towards it. Nothing is stored.

// ErrNoHearing means no provider the person may use can transcribe speech
// (Anthropic, or a custom endpoint without a transcription model).
var ErrNoHearing = errors.New("ai: no provider that can transcribe speech")

// KindHear is the ai_calls kind of a transcription of a recording.
const KindHear = "hear"

// KindSubtitles is the ai_calls kind of a transcription of a piece of an
// audio or video file, for its automatic subtitles: the same call as
// KindHear, counted in its own lane (SubtitlesHourlyLimit).
const KindSubtitles = "subtitles"

// HearingSpec marks a provider that can transcribe speech: its
// transcription models (the first is not special; DefaultModel is used).
type HearingSpec struct {
	DefaultModel string      `json:"defaultModel"`
	Models       []ModelSpec `json:"models"`
}

// HearRequest is one recording: a WAV file (16-bit PCM, mono; the hearing
// package checks it) and the client's language tag ("zh", "zh-TW", "ja").
// Media marks a piece of an audio or video file (a podcast, a film) sent
// for subtitles rather than the learner's own voice: the call is counted
// as KindSubtitles, and a chat model is asked for the text with its
// punctuation, which the web app splits into lines.
type HearRequest struct {
	Audio    []byte
	Language string
	Media    bool
}

// kind is the ai_calls kind of the request.
func (r HearRequest) kind() string {
	if r.Media {
		return KindSubtitles
	}
	return KindHear
}

// HearReply is what the provider heard, as it wrote it (untrusted text).
type HearReply struct {
	Text  string
	Model string
	Usage Usage
}

// Hearer is implemented by adapters whose providers can transcribe speech.
type Hearer interface {
	Hear(ctx context.Context, c Credentials, r HearRequest) (HearReply, error)
}

// baseLanguage is the ISO 639-1 part of a tag ("zh-TW" → "zh").
func baseLanguage(tag string) string {
	base, _, _ := strings.Cut(tag, "-")
	return strings.ToLower(base)
}

// Hear of OpenAI's transcription endpoint (POST {base}/audio/transcriptions,
// multipart: file, model, language, response_format json), which
// OpenAI-compatible Whisper servers also offer. No prompt is sent.
func (o *OpenAICompat) Hear(ctx context.Context, cr Credentials, r HearRequest) (HearReply, error) {
	spec, err := o.Spec(ctx, cr.Provider)
	if err != nil {
		return HearReply{}, err
	}
	if spec.Hearing == nil {
		return HearReply{}, ErrNoHearing
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, f := range [][2]string{{"model", cr.Model}, {"language", baseLanguage(r.Language)}, {"response_format", "json"}} {
		if f[1] == "" {
			continue
		}
		if err := mw.WriteField(f[0], f[1]); err != nil {
			return HearReply{}, ErrBadRequest
		}
	}
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="file"; filename="take.wav"`)
	h.Set("Content-Type", "audio/wav")
	part, err := mw.CreatePart(h)
	if err != nil {
		return HearReply{}, ErrBadRequest
	}
	// io.Copy, not part.Write: the part is an io.Writer, and CodeQL's call
	// graph sends a Write on one to every Write method in the module (the
	// API's ResponseWriter wrappers too), so the uploaded audio read as
	// reaching an HTTP answer. bytes.Reader's WriteTo makes the same single
	// Write.
	if _, err := io.Copy(part, bytes.NewReader(r.Audio)); err != nil {
		return HearReply{}, ErrBadRequest
	}
	if err := mw.Close(); err != nil {
		return HearReply{}, ErrBadRequest
	}
	raw, _, err := o.doRaw(ctx, r.kind(), spec, cr, http.MethodPost, "/audio/transcriptions", mw.FormDataContentType(), body.Bytes())
	if err != nil {
		return HearReply{}, err
	}
	var rep struct {
		Text  *string `json:"text"`
		Usage struct {
			Type    string  `json:"type"`
			Input   int64   `json:"input_tokens"`
			Output  int64   `json:"output_tokens"`
			Seconds float64 `json:"seconds"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &rep); err != nil || rep.Text == nil {
		log.Printf("ai: hear provider=%s status=200 code=bad_reply", spec.ID)
		return HearReply{}, ErrBadReply
	}
	use := Usage{InputTokens: rep.Usage.Input, OutputTokens: rep.Usage.Output}
	if rep.Usage.Type == "duration" && use.InputTokens == 0 {
		use.InputTokens = audioTokens(rep.Usage.Seconds)
	}
	return HearReply{Text: *rep.Text, Model: cr.Model, Usage: use}, nil
}

// AudioTokensPerSecond is what a second of audio counts on the server's
// budget when a Whisper-style endpoint reports its usage as a duration
// rather than tokens (Gemini's rate for audio).
const AudioTokensPerSecond = 32

// audioTokens is the token estimate for seconds of audio, rounded up.
func audioTokens(seconds float64) int64 {
	if seconds <= 0 || seconds > 3600 {
		return 0
	}
	return int64(math.Ceil(seconds * AudioTokensPerSecond))
}

// hearInstruction asks a chat model that hears audio for a verbatim
// transcription. It names the language, never the intended text.
func hearInstruction(language string) string {
	return "Transcribe exactly what is spoken in this recording. The speaker is practising " + LanguageName(baseLanguage(language)) +
		". Write it as a native writer would, in that language's usual script. Write only the words you hear, as you hear them: " +
		"do not correct mistakes, guess what was meant, translate or comment. If no words can be made out, answer with nothing."
}

// mediaInstruction asks a chat model that hears audio for the words of a
// piece of an audio or video file, punctuated, so they can be split into
// subtitle lines.
func mediaInstruction(language string) string {
	return "Transcribe what is spoken in this piece of audio, which is in " + LanguageName(baseLanguage(language)) +
		". Write it as a native writer would, in that language's usual script, with its usual punctuation at the end of each sentence. " +
		"Write only the spoken words: no timestamps, speaker names, translations, notes or descriptions of music and sounds. " +
		"If no words can be made out, answer with nothing."
}

// Hear of Gemini: generateContent with the recording inline (audio/wav) and
// the instruction; the answer is the text of the first candidate.
func (g *Gemini) Hear(ctx context.Context, cr Credentials, r HearRequest) (HearReply, error) {
	mp, ok := modelPath(cr.Model)
	if !ok {
		return HearReply{}, ErrBadRequest
	}
	instruction := hearInstruction(r.Language)
	if r.Media {
		instruction = mediaInstruction(r.Language)
	}
	body := map[string]any{
		"contents": []gemTurn{{Role: "user", Parts: []any{
			map[string]any{"inlineData": map[string]any{"mimeType": "audio/wav", "data": base64.StdEncoding.EncodeToString(r.Audio)}},
			gemText(instruction),
		}}},
		"generationConfig": map[string]any{"temperature": 0},
	}
	raw, err := g.do(ctx, r.kind(), cr, http.MethodPost, "/models/"+mp+":generateContent", body)
	if err != nil {
		return HearReply{}, err
	}
	var rep struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
			FinishReason string `json:"finishReason"`
		} `json:"candidates"`
		PromptFeedback struct {
			BlockReason string `json:"blockReason"`
		} `json:"promptFeedback"`
		ModelVersion  string `json:"modelVersion"`
		UsageMetadata struct {
			Prompt int64 `json:"promptTokenCount"`
			Output int64 `json:"candidatesTokenCount"`
		} `json:"usageMetadata"`
	}
	if err := json.Unmarshal(raw, &rep); err != nil {
		return HearReply{}, ErrBadReply
	}
	model := rep.ModelVersion
	if model == "" {
		model = cr.Model
	}
	out := HearReply{Model: model, Usage: Usage{InputTokens: rep.UsageMetadata.Prompt, OutputTokens: rep.UsageMetadata.Output}}
	if rep.PromptFeedback.BlockReason != "" {
		log.Printf("ai: hear provider=%s blocked", geminiProvider)
		return out, ErrRefused
	}
	if len(rep.Candidates) == 0 {
		return out, ErrBadReply
	}
	c := rep.Candidates[0]
	switch c.FinishReason {
	case "SAFETY", "RECITATION", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII":
		log.Printf("ai: hear provider=%s finish=%s", geminiProvider, c.FinishReason)
		return out, ErrRefused
	}
	var b strings.Builder
	for _, p := range c.Content.Parts {
		b.WriteString(p.Text)
	}
	out.Text = b.String()
	return out, nil
}

// Hear of the fake provider: a fixed phrase in the language (你好 for
// Chinese, こんにちは for Japanese, "hello" otherwise); a WAV whose
// samples are all zero (after its 44-byte header) is heard as nothing.
func (Fake) Hear(_ context.Context, c Credentials, r HearRequest) (HearReply, error) {
	silent := true
	for _, b := range r.Audio[min(len(r.Audio), 44):] {
		if b != 0 {
			silent = false
			break
		}
	}
	if silent {
		return HearReply{Model: c.Model}, nil
	}
	text := "hello"
	switch baseLanguage(r.Language) {
	case "zh":
		text = "你好"
	case "ja":
		text = "こんにちは"
	}
	return HearReply{Text: text, Model: c.Model}, nil
}

// HearerFor resolves a transcription (#430) with the person's own key for
// providerID: the spec must carry Hearing (ErrNoHearing), the adapter must
// hear, and the key is decrypted (ErrNoKey without one). The model is
// left for the caller to set.
func (s *Service) HearerFor(ctx context.Context, userID int64, providerID string) (Hearer, ProviderSpec, Credentials, error) {
	if s == nil || s.Keys == nil {
		return nil, ProviderSpec{}, Credentials{}, ErrNoKey
	}
	spec, err := s.registry().Lookup(ctx, providerID)
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	h, err := s.hearerOf(spec)
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	creds, err := s.Keys.Credentials(ctx, userID, providerID)
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	creds.BaseURL, creds.Provider = spec.BaseURL, spec.ID
	return h, spec, creds, nil
}

// ServerHearerFor resolves a transcription with the server key, whose
// provider must be providerID (ErrNoServerKey otherwise) and hear.
func (s *Service) ServerHearerFor(ctx context.Context, providerID string) (Hearer, ProviderSpec, Credentials, error) {
	spec, _, err := s.ServerSpec(ctx)
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	if spec.ID != providerID {
		return nil, ProviderSpec{}, Credentials{}, ErrNoServerKey
	}
	h, err := s.hearerOf(spec)
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	creds, provider, err := s.ServerKey.Credentials(ctx)
	if errors.Is(err, ErrNoKey) || errors.Is(err, ErrKeyUndecryptable) || (err == nil && provider != spec.ID) {
		return nil, ProviderSpec{}, Credentials{}, ErrNoServerKey
	}
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	creds.BaseURL, creds.Provider = spec.BaseURL, spec.ID
	return h, spec, creds, nil
}

func (s *Service) hearerOf(spec ProviderSpec) (Hearer, error) {
	if spec.Hearing == nil {
		return nil, ErrNoHearing
	}
	adapter, err := s.Adapter(spec)
	if err != nil {
		return nil, err
	}
	h, ok := adapter.(Hearer)
	if !ok {
		return nil, ErrNoHearing
	}
	return h, nil
}
