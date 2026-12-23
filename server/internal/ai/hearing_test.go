package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

// #430: the transcription sends the recording, the model and the language,
// never a prompt (the target text would steer the answer).
func TestOpenAIHearSendsTheRecordingOnly(t *testing.T) {
	wav := []byte("RIFF....WAVEfmt fake-audio")
	var ctype string
	rig := newOARig(t, func(_ int, w http.ResponseWriter, r *http.Request, _ seenReq) {
		ctype = r.Header.Get("Content-Type")
		writeJSON200(w, `{"text":"你好","usage":{"type":"tokens","input_tokens":12,"output_tokens":3}}`)
	})
	ad, sp := oaAdapter(rig, nil)
	rep, err := ad.Hear(context.Background(), oaCreds(sp, "gpt-transcribe"), HearRequest{Audio: wav, Language: "zh-TW"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Text != "你好" || rep.Model != "gpt-transcribe" || rep.Usage.InputTokens != 12 || rep.Usage.OutputTokens != 3 {
		t.Errorf("reply = %+v", rep)
	}
	reqs := rig.requests()
	if len(reqs) != 1 || reqs[0].Method != "POST" || reqs[0].Path != "/audio/transcriptions" || reqs[0].Auth != "Bearer "+oaKey {
		t.Fatalf("requests = %+v", reqs)
	}
	mt, params, err := mime.ParseMediaType(ctype)
	if err != nil || mt != "multipart/form-data" {
		t.Fatalf("content type %q", ctype)
	}
	mr := multipart.NewReader(bytes.NewReader(reqs[0].Raw), params["boundary"])
	fields := map[string]string{}
	for {
		p, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(p)
		if p.FormName() == "file" {
			if p.FileName() != "take.wav" || p.Header.Get("Content-Type") != "audio/wav" || !bytes.Equal(b, wav) {
				t.Errorf("file part %q %q %q", p.FileName(), p.Header.Get("Content-Type"), b)
			}
			continue
		}
		fields[p.FormName()] = string(b)
	}
	want := map[string]string{"model": "gpt-transcribe", "language": "zh", "response_format": "json"}
	if len(fields) != len(want) {
		t.Errorf("fields = %v, want exactly %v", fields, want)
	}
	for k, v := range want {
		if fields[k] != v {
			t.Errorf("%s = %q, want %q", k, fields[k], v)
		}
	}
}

// A Whisper-style server reports seconds, not tokens: they count on the
// server's budget at AudioTokensPerSecond.
func TestOpenAIHearDurationUsage(t *testing.T) {
	rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, _ seenReq) {
		writeJSON200(w, `{"text":"你好","usage":{"type":"duration","seconds":2.5}}`)
	})
	ad, sp := oaAdapter(rig, nil)
	rep, err := ad.Hear(context.Background(), oaCreds(sp, "whisper-1"), HearRequest{Audio: []byte("RIFF....WAVE"), Language: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Usage.InputTokens != 80 || rep.Usage.OutputTokens != 0 {
		t.Errorf("usage = %+v, want 80 input tokens", rep.Usage)
	}
	for sec, want := range map[float64]int64{0: 0, -1: 0, 0.01: 1, 15: 480, 7200: 0} {
		if got := audioTokens(sec); got != want {
			t.Errorf("audioTokens(%v) = %d, want %d", sec, got, want)
		}
	}
}

func TestOpenAIHearErrors(t *testing.T) {
	cases := []struct {
		status int
		body   string
		want   error
	}{
		{401, `{"error":{"code":"invalid_api_key"}}`, ErrKeyRejected},
		{429, `{"error":{"type":"insufficient_quota"}}`, ErrQuota},
		{503, `{}`, ErrBusy},
		{200, `{"no":"text"}`, ErrBadReply},
		{200, `not json`, ErrBadReply},
	}
	for _, c := range cases {
		rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, _ seenReq) {
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		})
		ad, sp := oaAdapter(rig, nil)
		if _, err := ad.Hear(context.Background(), oaCreds(sp, "gpt-transcribe"), HearRequest{Audio: []byte("x"), Language: "ja"}); !errors.Is(err, c.want) {
			t.Errorf("status %d %s: err = %v, want %v", c.status, c.body, err, c.want)
		}
	}
	// A provider that cannot hear never calls out.
	rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, _ seenReq) { t.Error("called") })
	ad, sp := oaAdapterFor(rig, "deepseek", nil)
	if _, err := ad.Hear(context.Background(), oaCreds(sp, ""), HearRequest{Audio: []byte("x")}); !errors.Is(err, ErrNoHearing) {
		t.Errorf("deepseek = %v", err)
	}
}

func TestGeminiHear(t *testing.T) {
	var seen seenReq
	rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, rec seenReq) {
		seen = rec
		writeJSON200(w, `{"candidates":[{"content":{"parts":[{"text":"こんにちは"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":50,"candidatesTokenCount":4},"modelVersion":"gemini-3.8-flash-001"}`)
	})
	g := &Gemini{HTTP: NewBuiltinClient(nil), BaseURL: rig.srv.URL + "/v1beta"}
	wav := []byte("RIFF-wav")
	rep, err := g.Hear(context.Background(), Credentials{APIKey: oaKey, Model: "gemini-3.8-flash", Provider: "gemini"}, HearRequest{Audio: wav, Language: "ja"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Text != "こんにちは" || rep.Model != "gemini-3.8-flash-001" || rep.Usage.InputTokens != 50 {
		t.Errorf("reply = %+v", rep)
	}
	if seen.Path != "/v1beta/models/gemini-3.8-flash:generateContent" || seen.Auth != oaKey {
		t.Errorf("request = %s %q", seen.Path, seen.Auth)
	}
	raw := string(seen.Raw)
	for _, want := range []string{`"mimeType":"audio/wav"`, `"data":"` + base64.StdEncoding.EncodeToString(wav) + `"`, "Japanese", "do not correct"} {
		if !strings.Contains(raw, want) {
			t.Errorf("body lacks %s: %s", want, raw)
		}
	}
	for body, want := range map[string]error{
		`{"promptFeedback":{"blockReason":"SAFETY"}}`:                                   ErrRefused,
		`{"candidates":[{"content":{"parts":[]},"finishReason":"PROHIBITED_CONTENT"}]}`: ErrRefused,
		`{"candidates":[]}`: ErrBadReply,
	} {
		rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, _ seenReq) { writeJSON200(w, body) })
		g := &Gemini{HTTP: NewBuiltinClient(nil), BaseURL: rig.srv.URL}
		if _, err := g.Hear(context.Background(), Credentials{APIKey: oaKey, Model: "gemini-3.8-flash"}, HearRequest{Audio: wav}); !errors.Is(err, want) {
			t.Errorf("%s = %v, want %v", body, err, want)
		}
	}
}

func TestFakeHear(t *testing.T) {
	loud := append(make([]byte, 44), 1, 0, 2, 0)
	for lang, want := range map[string]string{"zh-TW": "你好", "ja": "こんにちは", "de": "hello"} {
		if rep, err := (Fake{}).Hear(context.Background(), Credentials{Model: "m"}, HearRequest{Audio: loud, Language: lang}); err != nil || rep.Text != want {
			t.Errorf("%s = %q %v", lang, rep.Text, err)
		}
	}
	if rep, _ := (Fake{}).Hear(context.Background(), Credentials{}, HearRequest{Audio: make([]byte, 1000), Language: "zh"}); rep.Text != "" {
		t.Errorf("silence heard as %q", rep.Text)
	}
}

func TestHearerFor(t *testing.T) {
	ctx := context.Background()
	svc, keys := newTestService(t, nil)
	if _, _, _, err := svc.HearerFor(ctx, 1, "openai"); !errors.Is(err, ErrNoKey) {
		t.Errorf("no key = %v", err)
	}
	if err := keys.Put(ctx, 1, "openai", "sk-test-key-000000000000", "gpt-6-astra", PutOptions{}); err != nil {
		t.Fatal(err)
	}
	h, spec, cr, err := svc.HearerFor(ctx, 1, "openai")
	if err != nil || h == nil || spec.ID != "openai" || cr.Provider != "openai" || cr.APIKey != "sk-test-key-000000000000" {
		t.Fatalf("openai = %v %v %+v", err, spec.ID, cr.Provider)
	}
	if _, _, _, err := svc.HearerFor(ctx, 1, "anthropic"); !errors.Is(err, ErrNoHearing) {
		t.Errorf("anthropic = %v", err)
	}
	if _, _, _, err := svc.HearerFor(ctx, 2, "openai"); !errors.Is(err, ErrNoKey) {
		t.Errorf("other user = %v", err)
	}
	if _, _, _, err := svc.ServerHearerFor(ctx, "openai"); !errors.Is(err, ErrNoServerKey) {
		t.Errorf("no server key = %v", err)
	}
}

func TestLimiterHearingLane(t *testing.T) {
	l, _ := newLimiter(t)
	ctx := context.Background()
	for i := 0; i < HearingHourlyLimit; i++ {
		if err := l.Record(ctx, Call{UserID: 1, Kind: KindHear, OK: true}); err != nil {
			t.Fatal(err)
		}
	}
	var rl *RateLimitedError
	if _, err := l.AcquireHearing(ctx, 1); !errors.As(err, &rl) || rl.Limit != HearingHourlyLimit {
		t.Fatalf("hearing lane full = %v", err)
	}
	// The journal's lane does not count them.
	release, err := l.Acquire(ctx, 1)
	if err != nil {
		t.Fatalf("journal lane = %v", err)
	}
	release()
	if n, _, _ := l.CallsLastHour(ctx, 1); n != 0 {
		t.Errorf("journal calls = %d", n)
	}
}

// A custom endpoint names its transcription model (#430): a Whisper server.
func TestCustomHearingModel(t *testing.T) {
	ctx := context.Background()
	cs, _ := newCustom(t)
	cs.Policy = GuardPolicy{AllowPrivate: true}
	sp, err := cs.Create(ctx, 1, CustomInput{Name: "Whisper box", BaseURL: "http://192.168.1.5:8000/v1", DefaultModel: "chat", HearingModel: "Systran/faster-whisper-small"})
	if err != nil {
		t.Fatal(err)
	}
	if sp.Hearing == nil || sp.Hearing.DefaultModel != "Systran/faster-whisper-small" {
		t.Fatalf("hearing = %+v", sp.Hearing)
	}
	empty := ""
	if sp, err = cs.Update(ctx, 1, sp.ID, CustomPatch{HearingModel: &empty}); err != nil || sp.Hearing != nil {
		t.Fatalf("cleared = %v %+v", err, sp.Hearing)
	}
	other := "whisper-large"
	if sp, err = cs.Update(ctx, 1, sp.ID, CustomPatch{HearingModel: &other}); err != nil || sp.Hearing == nil ||
		len(sp.Hearing.Models) != 1 || sp.Hearing.Models[0].ID != other {
		t.Fatalf("patched = %v %+v", err, sp.Hearing)
	}
	bad := "bad model id with spaces"
	if _, err := cs.Update(ctx, 1, sp.ID, CustomPatch{HearingModel: &bad}); !errors.Is(err, ErrInvalidEndpoint) {
		t.Errorf("bad id = %v", err)
	}
	if _, err := cs.Create(ctx, 1, CustomInput{Name: "Other box", BaseURL: "http://192.168.1.6/v1", DefaultModel: "chat", HearingModel: bad}); !errors.Is(err, ErrInvalidEndpoint) {
		t.Errorf("bad id on create = %v", err)
	}
}

// A piece of an audio file sent for subtitles asks Gemini for the spoken
// words with their punctuation, not a learner's take, and is counted in
// its own kind.
func TestGeminiHearMedia(t *testing.T) {
	var seen seenReq
	rig := newOARig(t, func(_ int, w http.ResponseWriter, _ *http.Request, rec seenReq) {
		seen = rec
		writeJSON200(w, `{"candidates":[{"content":{"parts":[{"text":"大家好。今天我们聊天。"}]},"finishReason":"STOP"}]}`)
	})
	g := &Gemini{HTTP: NewBuiltinClient(nil), BaseURL: rig.srv.URL + "/v1beta"}
	rep, err := g.Hear(context.Background(), Credentials{APIKey: oaKey, Model: "gemini-3.8-flash", Provider: "gemini"},
		HearRequest{Audio: []byte("RIFF-wav"), Language: "zh", Media: true})
	if err != nil || rep.Text != "大家好。今天我们聊天。" {
		t.Fatalf("reply = %+v %v", rep, err)
	}
	raw := string(seen.Raw)
	for _, want := range []string{"Chinese", "punctuation", "no timestamps"} {
		if !strings.Contains(raw, want) {
			t.Errorf("body lacks %q: %s", want, raw)
		}
	}
	if strings.Contains(raw, "practising") {
		t.Errorf("a media piece was described as a learner's take: %s", raw)
	}
	if k := (HearRequest{Media: true}).kind(); k != KindSubtitles {
		t.Errorf("kind = %q", k)
	}
	if k := (HearRequest{}).kind(); k != KindHear {
		t.Errorf("kind = %q", k)
	}
}

// The pieces of a long podcast have their own lane: they neither use up
// the pronunciation checks nor the journal's calls.
func TestLimiterSubtitlesLane(t *testing.T) {
	l, _ := newLimiter(t)
	ctx := context.Background()
	for i := 0; i < SubtitlesHourlyLimit; i++ {
		if err := l.Record(ctx, Call{UserID: 1, Kind: KindSubtitles, OK: true}); err != nil {
			t.Fatal(err)
		}
	}
	var rl *RateLimitedError
	if _, err := l.AcquireSubtitles(ctx, 1); !errors.As(err, &rl) || rl.Limit != SubtitlesHourlyLimit {
		t.Fatalf("subtitles lane full = %v", err)
	}
	for name, acquire := range map[string]func(context.Context, int64) (func(), error){"hearing": l.AcquireHearing, "journal": l.Acquire} {
		release, err := acquire(ctx, 1)
		if err != nil {
			t.Fatalf("%s lane = %v", name, err)
		}
		release()
	}
	if n, _, _ := l.CallsLastHour(ctx, 1); n != 0 {
		t.Errorf("journal calls = %d", n)
	}
}
