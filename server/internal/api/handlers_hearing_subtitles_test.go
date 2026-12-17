package api_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"strconv"
	"testing"

	"qinqin/internal/ai"
)

// subtitlePiece posts one piece of an audio file to POST /api/hearing/subtitles.
func (e journalEnv) subtitlePiece(t *testing.T, token string, ws int64, wav []byte) (*http.Response, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("workspace", strconv.FormatInt(ws, 10))
	fw, _ := mw.CreateFormFile("file", "piece.wav")
	fw.Write(wav)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, e.url+"/api/hearing/subtitles", &body)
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

func (e journalEnv) callsOfKind(t *testing.T, kind string) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM ai_calls WHERE kind = ?`, kind).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// A piece of an audio file is written down by the provider that hears, up
// to half a minute long, counted as a subtitles call (not a check), and
// answered as text with nothing kept.
func TestSubtitlePiece(t *testing.T) {
	e := newJournalEnvOpts(t, ai.Fake{}, true) // an Anthropic key, active: it cannot hear
	if resp, out := e.subtitlePiece(t, e.token, e.ws, testWAV(1000)); resp.StatusCode != http.StatusConflict || out["error"] != "no_hearing" {
		t.Fatalf("anthropic only: %d %v", resp.StatusCode, out)
	}
	e.addKey(t, "openai")
	resp, out := e.subtitlePiece(t, e.token, e.ws, testWAV(29_000)) // longer than a check or a spoken reply takes
	if resp.StatusCode != 200 || out["text"] != "你好" || out["provider"] != "openai" || out["providerName"] != "OpenAI" ||
		out["model"] != "gpt-transcribe" || out["source"] != "own" {
		t.Fatalf("written down: %d %v", resp.StatusCode, out)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control %q", cc)
	}
	if _, out := e.subtitlePiece(t, e.token, e.ws, silentWAV(1000)); out["text"] != "" {
		t.Errorf("silence: %v", out)
	}
	stereo := testWAV(1000)
	stereo[22] = 2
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
		{"too long", e.ws, testWAV(30_100), 413, "recording_too_long"},
		{"unknown workspace", 999999, testWAV(1000), 404, "workspace_not_found"},
	}
	for _, c := range cases {
		resp, out := e.subtitlePiece(t, e.token, c.ws, c.wav)
		if resp.StatusCode != c.status || out["error"] != c.code {
			t.Errorf("%s: %d %v, want %d %s", c.name, resp.StatusCode, out, c.status, c.code)
		}
	}
	if n, hear := e.callsOfKind(t, ai.KindSubtitles), e.callsOfKind(t, ai.KindHear); n != 2 || hear != 0 {
		t.Errorf("%d subtitles calls and %d hear calls, want 2 and 0", n, hear)
	}
	if resp, _ := e.subtitlePiece(t, "", e.ws, testWAV(1000)); resp.StatusCode != 401 {
		t.Errorf("signed out: %d", resp.StatusCode)
	}
	if files := dataFiles(t, e.dataDir); len(files) != 0 {
		t.Errorf("files written: %v", files)
	}
}

// The subtitles become a text in the library, so a person who may not
// upload texts may not send pieces either; with the server's key the
// pieces count on the person's budget.
func TestSubtitlePieceWithTheServerKey(t *testing.T) {
	e := newServerAIEnv(t)
	e.allow(t, "aiServerKey", "allow")
	e.allow(t, "aiOwnKey", "deny")
	e.storeServerKey(t, "openai")
	if resp, out := e.subtitlePiece(t, e.bob, e.bobWS, testWAV(1000)); resp.StatusCode != 200 || out["source"] != "server" || out["text"] != "你好" {
		t.Fatalf("openai server key: %d %v", resp.StatusCode, out)
	}
	if calls, _ := e.spent(t); calls != 1 {
		t.Errorf("spent %d calls on the server's budget, want 1", calls)
	}
	e.allow(t, "uploadTexts", "deny")
	if resp, out := e.subtitlePiece(t, e.bob, e.bobWS, testWAV(1000)); resp.StatusCode != http.StatusForbidden || out["error"] != "permission_denied" {
		t.Fatalf("uploadTexts denied: %d %v", resp.StatusCode, out)
	}
	if n := e.callsOfKind(t, ai.KindSubtitles); n != 1 {
		t.Errorf("%d calls, want the 1 before the denial", n)
	}
}
