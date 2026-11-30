package ai

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// AI voices (#301, docs/contracts/audio/): a provider that can speak turns
// one text into audio. Only the text, the model, the voice and the format
// are sent; the server stores the answer per user (internal/aispeech).

// ErrNoSpeech means the provider has no speech output (Anthropic, or a
// provider the registry does not mark with Speech).
var ErrNoSpeech = errors.New("ai: the provider has no speech output")

// MaxSpeechBytes caps one provider answer (docs/contracts/audio/ai-voice.json
// limits.maxClipBytes).
const MaxSpeechBytes = 8 << 20

// VoiceSpec is one selectable voice of a speech model.
type VoiceSpec struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// SpeechSpec marks a provider that can speak: its speech models and voices
// (every listed voice works with every listed model).
type SpeechSpec struct {
	DefaultModel string      `json:"defaultModel"`
	Models       []ModelSpec `json:"models"`
	DefaultVoice string      `json:"defaultVoice"`
	Voices       []VoiceSpec `json:"voices"`
}

// HasModel reports whether id is one of the speech models.
func (s SpeechSpec) HasModel(id string) bool {
	for _, m := range s.Models {
		if m.ID == id {
			return true
		}
	}
	return false
}

// HasVoice reports whether id is one of the voices.
func (s SpeechSpec) HasVoice(id string) bool {
	for _, v := range s.Voices {
		if v.ID == id {
			return true
		}
	}
	return false
}

// SpeakRequest is one text to speak. The model is Credentials.Model.
// Language is the client's tag ("zh", "zh-TW", "ja"); the providers read the
// language from the text, so it is not sent. Speed is the generation speed
// (1 in this version: the learner's speed is applied on playback).
type SpeakRequest struct {
	Text, Language, Voice string
	Speed                 float64
}

// SpeakReply is the audio: its bytes, type ("audio/mpeg", "audio/wav") and
// file extension ("mp3", "wav").
type SpeakReply struct {
	Audio     []byte
	MediaType string
	Ext       string
	Model     string
	Usage     Usage
}

// Speaker is implemented by adapters whose providers can speak.
type Speaker interface {
	Speak(ctx context.Context, c Credentials, r SpeakRequest) (SpeakReply, error)
}

// speechSpeed is the speed sent to a provider that takes one.
func speechSpeed(s float64) float64 {
	if s <= 0 {
		return 1
	}
	return s
}

// Speak of OpenAI's speech endpoint (POST {base}/audio/speech): JSON in, the
// MP3 itself out. Errors map like the chat calls; nothing of the body or the
// text is logged.
func (o *OpenAICompat) Speak(ctx context.Context, cr Credentials, r SpeakRequest) (SpeakReply, error) {
	spec, err := o.Spec(ctx, cr.Provider)
	if err != nil {
		return SpeakReply{}, err
	}
	if spec.Speech == nil {
		return SpeakReply{}, ErrNoSpeech
	}
	body := map[string]any{
		"model":           cr.Model,
		"input":           r.Text,
		"voice":           r.Voice,
		"response_format": "mp3",
		"speed":           speechSpeed(r.Speed),
	}
	raw, _, err := o.do(ctx, "speak", spec, cr, http.MethodPost, "/audio/speech", body)
	if err != nil {
		return SpeakReply{}, err
	}
	if len(raw) == 0 || len(raw) > MaxSpeechBytes {
		log.Printf("ai: speak provider=%s status=200 code=bad_reply", spec.ID)
		return SpeakReply{}, ErrBadReply
	}
	return SpeakReply{Audio: raw, MediaType: "audio/mpeg", Ext: "mp3", Model: cr.Model}, nil
}

// Speak of Gemini's speech models: generateContent with the AUDIO modality
// and a prebuilt voice; the answer is base64 PCM (16-bit, mono, the rate in
// its mime type), wrapped here as WAV.
func (g *Gemini) Speak(ctx context.Context, cr Credentials, r SpeakRequest) (SpeakReply, error) {
	mp, ok := modelPath(cr.Model)
	if !ok {
		return SpeakReply{}, ErrBadRequest
	}
	body := map[string]any{
		"contents": []gemTurn{{Role: "user", Parts: []any{gemText(r.Text)}}},
		"generationConfig": map[string]any{
			"responseModalities": []string{"AUDIO"},
			"speechConfig": map[string]any{
				"voiceConfig": map[string]any{"prebuiltVoiceConfig": map[string]any{"voiceName": r.Voice}},
			},
		},
	}
	raw, err := g.do(ctx, "speak", cr, http.MethodPost, "/models/"+mp+":generateContent", body)
	if err != nil {
		return SpeakReply{}, err
	}
	var rep struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					InlineData *struct {
						MimeType string `json:"mimeType"`
						Data     string `json:"data"`
					} `json:"inlineData"`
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
		return SpeakReply{}, ErrBadReply
	}
	usage := Usage{InputTokens: rep.UsageMetadata.Prompt, OutputTokens: rep.UsageMetadata.Output}
	model := rep.ModelVersion
	if model == "" {
		model = cr.Model
	}
	if rep.PromptFeedback.BlockReason != "" {
		log.Printf("ai: speak provider=%s blocked", geminiProvider)
		return SpeakReply{Model: model, Usage: usage}, ErrRefused
	}
	var pcm []byte
	rate := 24000
	for _, c := range rep.Candidates {
		switch c.FinishReason {
		case "SAFETY", "RECITATION", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII":
			log.Printf("ai: speak provider=%s finish=%s", geminiProvider, c.FinishReason)
			return SpeakReply{Model: model, Usage: usage}, ErrRefused
		}
		for _, p := range c.Content.Parts {
			if p.InlineData == nil {
				continue
			}
			b, err := base64.StdEncoding.DecodeString(p.InlineData.Data)
			if err != nil {
				return SpeakReply{Model: model, Usage: usage}, ErrBadReply
			}
			if r, ok := pcmRate(p.InlineData.MimeType); ok {
				rate = r
			}
			pcm = append(pcm, b...)
		}
		break
	}
	if len(pcm) == 0 || len(pcm)+44 > MaxSpeechBytes {
		log.Printf("ai: speak provider=%s status=200 code=bad_reply", geminiProvider)
		return SpeakReply{Model: model, Usage: usage}, ErrBadReply
	}
	return SpeakReply{Audio: WAV(pcm, rate), MediaType: "audio/wav", Ext: "wav", Model: model, Usage: usage}, nil
}

// pcmRate reads rate=N from a mime type such as
// "audio/L16;codec=pcm;rate=24000".
func pcmRate(mime string) (int, bool) {
	for _, part := range strings.Split(mime, ";") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if ok && strings.EqualFold(k, "rate") {
			n, err := strconv.Atoi(v)
			if err == nil && n >= 8000 && n <= 96000 {
				return n, true
			}
		}
	}
	return 0, false
}

// WAV wraps 16-bit little-endian mono PCM in a RIFF/WAVE header.
func WAV(pcm []byte, rate int) []byte {
	out := make([]byte, 44, 44+len(pcm))
	copy(out[0:], "RIFF")
	binary.LittleEndian.PutUint32(out[4:], uint32(36+len(pcm)))
	copy(out[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(out[16:], 16)
	binary.LittleEndian.PutUint16(out[20:], 1) // PCM
	binary.LittleEndian.PutUint16(out[22:], 1) // mono
	binary.LittleEndian.PutUint32(out[24:], uint32(rate))
	binary.LittleEndian.PutUint32(out[28:], uint32(rate*2))
	binary.LittleEndian.PutUint16(out[32:], 2)
	binary.LittleEndian.PutUint16(out[34:], 16)
	copy(out[36:], "data")
	binary.LittleEndian.PutUint32(out[40:], uint32(len(pcm)))
	return append(out, pcm...)
}

// FakeSpeechRate is the sample rate of the fake's silent WAV.
const FakeSpeechRate = 8000

// Speak of the fake: a silent WAV of 60 ms per code point (0.3 s to 3 s);
// [[fake:401]] a rejected key, [[fake:busy]] busy (30 s), [[fake:quota]] out
// of credit.
func (Fake) Speak(_ context.Context, c Credentials, r SpeakRequest) (SpeakReply, error) {
	switch {
	case strings.Contains(r.Text, "[[fake:401]]"):
		return SpeakReply{}, ErrKeyRejected
	case strings.Contains(r.Text, "[[fake:busy]]"):
		return SpeakReply{}, &BusyError{RetryAfter: 30 * time.Second}
	case strings.Contains(r.Text, "[[fake:quota]]"):
		return SpeakReply{}, ErrQuota
	}
	ms := min(max(60*len([]rune(r.Text)), 300), 3000)
	samples := FakeSpeechRate * ms / 1000
	return SpeakReply{Audio: WAV(make([]byte, samples*2), FakeSpeechRate), MediaType: "audio/wav", Ext: "wav", Model: c.Model}, nil
}
