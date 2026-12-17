package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/ai"
)

// hear posts one recording to POST /api/hearing (#430).
func (e journalEnv) hear(t *testing.T, token string, ws int64, wav []byte, fields map[string]string) (*http.Response, map[string]any) {
	t.Helper()
	return e.hearAt(t, "/api/hearing", token, ws, wav, fields)
}

// transcribeTake posts one spoken reply to POST /api/hearing/transcribe.
func (e journalEnv) transcribeTake(t *testing.T, token string, ws int64, wav []byte) (*http.Response, map[string]any) {
	t.Helper()
	return e.hearAt(t, "/api/hearing/transcribe", token, ws, wav, nil)
}

func (e journalEnv) hearAt(t *testing.T, path, token string, ws int64, wav []byte, fields map[string]string) (*http.Response, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("workspace", strconv.FormatInt(ws, 10))
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("file", "take.wav")
	fw.Write(wav)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, e.url+path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

func (e journalEnv) hearingCaps(t *testing.T, ws int64) map[string]any {
	t.Helper()
	return e.hearingCapsOf(t, e.token, ws)
}

func (e journalEnv) hearingCapsOf(t *testing.T, token string, ws int64) map[string]any {
	t.Helper()
	var c map[string]any
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/hearing?workspace="+strconv.FormatInt(ws, 10), token, nil), &c)
	return c
}

// addKey stores a key for user 1 without making it the active one.
func (e journalEnv) addKey(t *testing.T, provider string) {
	t.Helper()
	svc := testAIService(e.db, ai.Fake{}, ai.SecretOK, 7)
	if err := svc.Keys.Put(context.Background(), 1, provider, aiGoodKey, "m", ai.PutOptions{}); err != nil {
		t.Fatal(err)
	}
}

func (e journalEnv) hearCalls(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM ai_calls WHERE kind = 'hear'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Only a provider that can hear is used: the active Anthropic key cannot,
// so the person's OpenAI key is, and the page is told so first.
func TestHearingPicksAProviderThatHears(t *testing.T) {
	e := newJournalEnvOpts(t, ai.Fake{}, true) // an Anthropic key, active
	if c := e.hearingCaps(t, e.ws); c["available"] != false || c["reason"] != "no_hearing" {
		t.Fatalf("anthropic only: %v", c)
	}
	resp, out := e.hear(t, e.token, e.ws, testWAV(1000), map[string]string{"text": "你好"})
	if resp.StatusCode != http.StatusConflict || out["error"] != "no_hearing" {
		t.Fatalf("anthropic only: %d %v", resp.StatusCode, out)
	}
	if n := e.hearCalls(t); n != 0 {
		t.Fatalf("%d calls without a provider", n)
	}
	e.addKey(t, "openai")
	c := e.hearingCaps(t, e.ws)
	if c["available"] != true || c["provider"] != "openai" || c["providerName"] != "OpenAI" || c["model"] != "gpt-transcribe" || c["source"] != "own" {
		t.Fatalf("with openai: %v", c)
	}
	resp, out = e.hear(t, e.token, e.ws, testWAV(1000), map[string]string{"text": " 你好！ ", "reading": "nǐ hǎo " + strings.Repeat("ā", 200)})
	if resp.StatusCode != 200 || out["heard"] != "你好" || out["understood"] != "all" || out["provider"] != "openai" || out["model"] != "gpt-transcribe" || out["source"] != "own" {
		t.Fatalf("heard: %d %v", resp.StatusCode, out)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control %q", cc)
	}
	if units, _ := out["units"].([]any); len(units) != 2 {
		t.Errorf("units %v", out["units"])
	}
	// Another target: compared as written (no dictionary here), partly.
	_, out = e.hear(t, e.token, e.ws, testWAV(1000), map[string]string{"text": "你们"})
	if out["understood"] != "partly" || out["byReading"] != false {
		t.Errorf("你们: %v", out)
	}
	// Silence: nothing heard.
	_, out = e.hear(t, e.token, e.ws, silentWAV(1000), map[string]string{"text": "你好"})
	if out["understood"] != "nothing_heard" || out["heard"] != "" {
		t.Errorf("silence: %v", out)
	}
	if n := e.hearCalls(t); n != 3 {
		t.Errorf("%d hear calls, want 3", n)
	}
	// Hearing has its own lane: the journal's count holds only the
	// validation of the Anthropic key.
	var st struct {
		Usage struct {
			CallsLastHour int `json:"callsLastHour"`
		} `json:"usage"`
	}
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/ai/status", e.token, nil), &st)
	if st.Usage.CallsLastHour != 1 {
		t.Errorf("journal lane counts %d calls", st.Usage.CallsLastHour)
	}
	// Nothing of the recording or the texts is kept.
	if files := dataFiles(t, e.dataDir); len(files) != 0 {
		t.Errorf("files written: %v", files)
	}
}

func TestHearingRefusals(t *testing.T) {
	e := newJournalEnvOpts(t, ai.Fake{}, false)
	e.addKey(t, "openai")
	stereo := testWAV(1000)
	stereo[22] = 2
	long := make([]byte, 600_000)
	copy(long, testWAV(1000))
	cases := []struct {
		name   string
		ws     int64
		wav    []byte
		fields map[string]string
		status int
		code   string
	}{
		{"no text", e.ws, testWAV(1000), nil, 422, "invalid_request"},
		{"text too long", e.ws, testWAV(1000), map[string]string{"text": string(bytes.Repeat([]byte("好"), 101))}, 422, "invalid_request"},
		{"text of symbols only", e.ws, testWAV(1000), map[string]string{"text": "!!😀"}, 422, "invalid_request"},
		{"reading too long", e.ws, testWAV(1000), map[string]string{"text": "你好", "reading": strings.Repeat("a", 801)}, 422, "invalid_request"},
		{"not a WAV", e.ws, testJPEG(t, 40, 30), map[string]string{"text": "你好"}, 415, "unsupported_audio"},
		{"stereo", e.ws, stereo, map[string]string{"text": "你好"}, 415, "unsupported_audio"},
		{"too short", e.ws, testWAV(200), map[string]string{"text": "你好"}, 422, "recording_too_short"},
		{"too large", e.ws, long, map[string]string{"text": "你好"}, 413, "recording_too_long"},
		{"unknown workspace", 999999, testWAV(1000), map[string]string{"text": "你好"}, 404, "workspace_not_found"},
	}
	for _, c := range cases {
		resp, out := e.hear(t, e.token, c.ws, c.wav, c.fields)
		if resp.StatusCode != c.status || out["error"] != c.code {
			t.Errorf("%s: %d %v, want %d %s", c.name, resp.StatusCode, out, c.status, c.code)
		}
	}
	if n := e.hearCalls(t); n != 0 {
		t.Errorf("%d calls for refused requests", n)
	}
	if resp, _ := e.hear(t, "", e.ws, testWAV(1000), map[string]string{"text": "你好"}); resp.StatusCode != 401 {
		t.Errorf("signed out: %d", resp.StatusCode)
	}
}

// Someone who may not add keys is pointed to the administrator when the
// server's provider cannot hear, and is served by it when it can.
func TestHearingWithTheServerKey(t *testing.T) {
	e := newServerAIEnv(t)
	e.allow(t, "aiServerKey", "allow")
	e.allow(t, "aiOwnKey", "deny")
	e.storeServerKey(t, "anthropic")
	if c := e.hearingCapsOf(t, e.bob, e.bobWS); c["available"] != false || c["reason"] != "no_hearing_server" {
		t.Fatalf("anthropic server key: %v", c)
	}
	if resp, out := e.hear(t, e.bob, e.bobWS, testWAV(1000), map[string]string{"text": "你好"}); resp.StatusCode != http.StatusConflict || out["error"] != "no_hearing_server" {
		t.Fatalf("anthropic server key: %d %v", resp.StatusCode, out)
	}
	e.storeServerKey(t, "openai")
	if c := e.hearingCapsOf(t, e.bob, e.bobWS); c["available"] != true || c["source"] != "server" || c["provider"] != "openai" {
		t.Fatalf("openai server key: %v", c)
	}
	if resp, out := e.hear(t, e.bob, e.bobWS, testWAV(1000), map[string]string{"text": "你好"}); resp.StatusCode != 200 || out["source"] != "server" || out["understood"] != "all" {
		t.Fatalf("openai server key: %d %v", resp.StatusCode, out)
	}
	if calls, _ := e.spent(t); calls != 1 {
		t.Errorf("spent %d calls on the server's budget, want 1", calls)
	}
}

// A spoken reply is written down by the provider that hears, up to a
// minute long, and answered as text with nothing compared or kept.
func TestTranscribe(t *testing.T) {
	e := newJournalEnvOpts(t, ai.Fake{}, true) // an Anthropic key, active: it cannot hear
	if resp, out := e.transcribeTake(t, e.token, e.ws, testWAV(1000)); resp.StatusCode != http.StatusConflict || out["error"] != "no_hearing" {
		t.Fatalf("anthropic only: %d %v", resp.StatusCode, out)
	}
	e.addKey(t, "openai")
	resp, out := e.transcribeTake(t, e.token, e.ws, testWAV(40_000)) // longer than a check takes
	if resp.StatusCode != 200 || out["text"] != "你好" || out["provider"] != "openai" || out["providerName"] != "OpenAI" ||
		out["model"] != "gpt-transcribe" || out["source"] != "own" {
		t.Fatalf("transcribed: %d %v", resp.StatusCode, out)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control %q", cc)
	}
	if _, out := e.transcribeTake(t, e.token, e.ws, silentWAV(1000)); out["text"] != "" {
		t.Errorf("silence: %v", out)
	}
	stereo := testWAV(1000)
	stereo[22] = 2
	large := make([]byte, 2_000_000)
	copy(large, testWAV(1000))
	cases := []struct {
		name   string
		ws     int64
		wav    []byte
		status int
		code   string
	}{
		{"not a WAV", e.ws, testJPEG(t, 40, 30), 415, "unsupported_audio"},
		{"stereo", e.ws, stereo, 415, "unsupported_audio"},
		{"too short", e.ws, testWAV(200), 422, "recording_too_short"},
		{"too large", e.ws, large, 413, "recording_too_long"},
		{"unknown workspace", 999999, testWAV(1000), 404, "workspace_not_found"},
	}
	for _, c := range cases {
		resp, out := e.transcribeTake(t, e.token, c.ws, c.wav)
		if resp.StatusCode != c.status || out["error"] != c.code {
			t.Errorf("%s: %d %v, want %d %s", c.name, resp.StatusCode, out, c.status, c.code)
		}
	}
	if n := e.hearCalls(t); n != 2 {
		t.Errorf("%d hear calls, want 2", n)
	}
	if resp, _ := e.transcribeTake(t, "", e.ws, testWAV(1000)); resp.StatusCode != 401 {
		t.Errorf("signed out: %d", resp.StatusCode)
	}
	if files := dataFiles(t, e.dataDir); len(files) != 0 {
		t.Errorf("files written: %v", files)
	}
}
