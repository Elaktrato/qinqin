package ai

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBuiltinSpeech(t *testing.T) {
	has := map[string]bool{}
	for _, b := range Builtins() {
		if b.Speech == nil {
			continue
		}
		has[b.ID] = true
		sp := b.Speech
		if !sp.HasModel(sp.DefaultModel) || !sp.HasVoice(sp.DefaultVoice) || len(sp.Voices) == 0 {
			t.Errorf("%s: the default model %q or voice %q is not listed", b.ID, sp.DefaultModel, sp.DefaultVoice)
		}
		for _, m := range sp.Models {
			if !ValidModelID(m.ID) {
				t.Errorf("%s: speech model %q is not a valid id", b.ID, m.ID)
			}
		}
	}
	if !has["openai"] || !has["gemini"] || has["anthropic"] || len(has) != 2 {
		t.Errorf("speech providers = %v, want openai and gemini only", has)
	}
	if Code(ErrNoSpeech) != "no_speech" {
		t.Errorf("code = %q", Code(ErrNoSpeech))
	}
}

func TestOpenAISpeakSendsOnlyTheText(t *testing.T) {
	audio := []byte("ID3-fake-mp3-bytes")
	rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, _ seenReq) {
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write(audio)
	})
	ad, sp := oaAdapter(rig, nil)
	cr := oaCreds(sp, "gpt-4o-mini-tts")
	rep, err := ad.Speak(context.Background(), cr, SpeakRequest{Text: "你好", Language: "zh", Voice: "coral", Speed: 1})
	if err != nil {
		t.Fatal(err)
	}
	if string(rep.Audio) != string(audio) || rep.MediaType != "audio/mpeg" || rep.Ext != "mp3" || rep.Model != "gpt-4o-mini-tts" {
		t.Errorf("reply = %+v", rep)
	}
	reqs := rig.requests()
	if len(reqs) != 1 || reqs[0].Method != "POST" || reqs[0].Path != "/audio/speech" || reqs[0].Auth != "Bearer "+oaKey {
		t.Fatalf("requests = %+v", reqs)
	}
	body := reqs[0].Body
	want := map[string]any{"model": "gpt-4o-mini-tts", "input": "你好", "voice": "coral", "response_format": "mp3", "speed": float64(1)}
	if len(body) != len(want) {
		t.Errorf("body has %d fields, want exactly %v: %v", len(body), want, body)
	}
	for k, v := range want {
		if body[k] != v {
			t.Errorf("body[%s] = %v, want %v", k, body[k], v)
		}
	}
	if strings.Contains(string(reqs[0].Raw), "zh") {
		t.Errorf("the language tag was sent: %s", reqs[0].Raw)
	}
}

func TestOpenAISpeakErrors(t *testing.T) {
	cases := []struct {
		status int
		body   string
		want   error
	}{
		{401, `{"error":{"code":"invalid_api_key"}}`, ErrKeyRejected},
		{429, `{"error":{"type":"insufficient_quota"}}`, ErrQuota},
		{503, `{}`, ErrBusy},
		{200, ``, ErrBadReply},
	}
	for _, c := range cases {
		rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, _ seenReq) {
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		})
		ad, sp := oaAdapter(rig, nil)
		_, err := ad.Speak(context.Background(), oaCreds(sp, "tts-1"), SpeakRequest{Text: "x", Voice: "nova"})
		if !errors.Is(err, c.want) {
			t.Errorf("status %d: err = %v, want %v", c.status, err, c.want)
		}
	}
	// A provider without speech never calls out.
	rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, _ seenReq) { t.Error("called") })
	ad, sp := oaAdapterFor(rig, "deepseek", nil)
	if _, err := ad.Speak(context.Background(), oaCreds(sp, ""), SpeakRequest{Text: "x"}); !errors.Is(err, ErrNoSpeech) {
		t.Errorf("deepseek = %v", err)
	}
}

func TestGeminiSpeakWrapsPCMAsWAV(t *testing.T) {
	pcm := []byte{1, 0, 2, 0, 3, 0, 4, 0}
	var seen seenReq
	rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, rec seenReq) {
		seen = rec
		writeJSON200(w, `{"candidates":[{"content":{"parts":[{"inlineData":{"mimeType":"audio/L16;codec=pcm;rate=24000","data":"`+
			base64.StdEncoding.EncodeToString(pcm)+`"}}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":5,"candidatesTokenCount":40},"modelVersion":"gemini-2.5-flash-preview-tts"}`)
	})
	g := &Gemini{HTTP: NewBuiltinClient(nil), BaseURL: rig.srv.URL + "/v1beta"}
	cr := Credentials{APIKey: oaKey, Model: "gemini-2.5-flash-preview-tts", Provider: "gemini"}
	rep, err := g.Speak(context.Background(), cr, SpeakRequest{Text: "今日は", Language: "ja", Voice: "Kore"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.MediaType != "audio/wav" || rep.Ext != "wav" || len(rep.Audio) != 44+len(pcm) || string(rep.Audio[:4]) != "RIFF" {
		t.Fatalf("reply = %s %s %d bytes", rep.MediaType, rep.Ext, len(rep.Audio))
	}
	if rate := binary.LittleEndian.Uint32(rep.Audio[24:]); rate != 24000 {
		t.Errorf("rate = %d", rate)
	}
	if string(rep.Audio[44:]) != string(pcm) || rep.Usage.OutputTokens != 40 {
		t.Errorf("pcm or usage wrong: %+v", rep.Usage)
	}
	if seen.Path != "/v1beta/models/gemini-2.5-flash-preview-tts:generateContent" || seen.Auth != oaKey {
		t.Errorf("request = %s %q", seen.Path, seen.Auth)
	}
	raw := string(seen.Raw)
	for _, want := range []string{`"responseModalities":["AUDIO"]`, `"voiceName":"Kore"`, `"text":"今日は"`} {
		if !strings.Contains(raw, want) {
			t.Errorf("body lacks %s: %s", want, raw)
		}
	}
	if strings.Contains(raw, "systemInstruction") || strings.Contains(raw, `"ja"`) {
		t.Errorf("more than the text was sent: %s", raw)
	}
}

func TestGeminiSpeakWithoutAudioIsABadReply(t *testing.T) {
	rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, _ seenReq) {
		writeJSON200(w, `{"candidates":[{"content":{"parts":[{"text":"no audio"}]},"finishReason":"STOP"}]}`)
	})
	g := &Gemini{HTTP: NewBuiltinClient(nil), BaseURL: rig.srv.URL}
	_, err := g.Speak(context.Background(), Credentials{APIKey: oaKey, Model: "gemini-2.5-flash-preview-tts"}, SpeakRequest{Text: "x", Voice: "Kore"})
	if !errors.Is(err, ErrBadReply) {
		t.Errorf("err = %v", err)
	}
}

func TestFakeSpeak(t *testing.T) {
	rep, err := Fake{}.Speak(context.Background(), Credentials{Model: "m"}, SpeakRequest{Text: "你好世界"})
	if err != nil || rep.MediaType != "audio/wav" || string(rep.Audio[:4]) != "RIFF" {
		t.Fatalf("fake = %v %+v", err, rep.MediaType)
	}
	// 4 runes: below the floor, 0.3 s at 8 kHz, 16 bit.
	if n := len(rep.Audio) - 44; n != FakeSpeechRate*300/1000*2 {
		t.Errorf("pcm bytes = %d", n)
	}
	for marker, want := range map[string]error{"[[fake:401]]": ErrKeyRejected, "[[fake:busy]]": ErrBusy, "[[fake:quota]]": ErrQuota} {
		if _, err := (Fake{}).Speak(context.Background(), Credentials{}, SpeakRequest{Text: marker}); !errors.Is(err, want) {
			t.Errorf("%s = %v", marker, err)
		}
	}
}

func TestSpeakerFor(t *testing.T) {
	ctx := context.Background()
	svc, keys := newTestService(t, nil)
	if _, _, _, err := svc.SpeakerFor(ctx, 1, "openai"); !errors.Is(err, ErrNoKey) {
		t.Errorf("no key = %v", err)
	}
	if err := keys.Put(ctx, 1, "openai", "sk-test-key-000000000000", "gpt-6-astra", PutOptions{}); err != nil {
		t.Fatal(err)
	}
	sp, spec, cr, err := svc.SpeakerFor(ctx, 1, "openai")
	if err != nil || sp == nil || spec.ID != "openai" || cr.Provider != "openai" || cr.APIKey != "sk-test-key-000000000000" {
		t.Fatalf("openai = %v %v %+v", err, spec.ID, cr.Provider)
	}
	if _, _, _, err := svc.SpeakerFor(ctx, 1, "anthropic"); !errors.Is(err, ErrNoSpeech) {
		t.Errorf("anthropic = %v", err)
	}
	if _, _, _, err := svc.SpeakerFor(ctx, 1, "nope"); !errors.Is(err, ErrUnknownProvider) {
		t.Errorf("unknown = %v", err)
	}
	// Another user has no key for it.
	if _, _, _, err := svc.SpeakerFor(ctx, 2, "openai"); !errors.Is(err, ErrNoKey) {
		t.Errorf("other user = %v", err)
	}
	svc.Registry.Enabled = map[string]bool{"anthropic": true}
	if _, _, _, err := svc.SpeakerFor(ctx, 1, "openai"); !errors.Is(err, ErrProviderDisabled) {
		t.Errorf("disabled = %v", err)
	}
}

func TestLimiterSpeechLane(t *testing.T) {
	l, c := newLimiter(t)
	l.SpeechPerHour = 3
	ctx := context.Background()
	// The journal's calls neither count for speech nor the other way round.
	for i := 0; i < 30; i++ {
		if err := l.Record(ctx, Call{UserID: 1, Kind: "review", Model: DefaultModel, OK: true}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := l.Acquire(ctx, 1); err == nil {
		t.Fatal("the journal lane should be full")
	}
	for i := 0; i < 3; i++ {
		rel, err := l.AcquireSpeech(ctx, 1)
		if err != nil {
			t.Fatalf("speech %d: %v", i, err)
		}
		// One speech call in flight; a text call may run beside it.
		if _, err := l.AcquireSpeech(ctx, 1); !errors.Is(err, ErrInFlight) {
			t.Errorf("second speech in flight = %v", err)
		}
		rel()
		if err := l.Record(ctx, Call{UserID: 1, Kind: KindSpeak, Model: "tts-1", Provider: "openai", OK: true}); err != nil {
			t.Fatal(err)
		}
	}
	_, err := l.AcquireSpeech(ctx, 1)
	var rl *RateLimitedError
	if !errors.As(err, &rl) || rl.Limit != 3 {
		t.Fatalf("speech over the limit = %v", err)
	}
	if n, _, _ := l.CallsLastHour(ctx, 1); n != 30 {
		t.Errorf("CallsLastHour = %d, want the journal's 30 only", n)
	}
	c.t = c.t.Add(time.Hour + time.Second)
	rel, err := l.AcquireSpeech(ctx, 1)
	if err != nil {
		t.Fatalf("after an hour: %v", err)
	}
	rel()
	// The default speech limit.
	l2, _ := newLimiter(t)
	for i := 0; i < SpeechHourlyLimit-1; i++ {
		_ = l2.Record(ctx, Call{UserID: 1, Kind: KindSpeak, Model: "tts-1", OK: true})
	}
	if rel, err := l2.AcquireSpeech(ctx, 1); err != nil {
		t.Errorf("below the default: %v", err)
	} else {
		rel()
	}
	_ = l2.Record(ctx, Call{UserID: 1, Kind: KindSpeak, Model: "tts-1", OK: true})
	if _, err := l2.AcquireSpeech(ctx, 1); !errors.As(err, &rl) || rl.Limit != SpeechHourlyLimit {
		t.Errorf("at the default = %v", err)
	}
}
