package api_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/api"
	"qinqin/internal/dbtest"
)

type speechEnv struct {
	ts    *httptest.Server
	db    *sql.DB
	data  string
	admin string // user 1
	bob   string // user 2
}

func newSpeechEnv(t *testing.T) *speechEnv {
	t.Helper()
	sqlDB := dbtest.Open(t)
	svc := testAIService(sqlDB, ai.Fake{}, ai.SecretOK, 7)
	svc.Fake = true
	data := t.TempDir()
	ts := newTestServer(sqlDB, api.New(sqlDB, data, nil, api.WithAI(svc)))
	t.Cleanup(ts.Close)
	admin := registerUser(t, ts.URL, "root", "")
	bob := registerUser(t, ts.URL, "bobby", admin)
	return &speechEnv{ts: ts, db: sqlDB, data: data, admin: admin, bob: bob}
}

func (e *speechEnv) speak(t *testing.T, tok string, body any) *http.Response {
	t.Helper()
	return doJSON(t, http.MethodPost, e.ts.URL, "/api/ai/speech", tok, body)
}

func (e *speechEnv) speechCalls(t *testing.T, user int64) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM ai_calls WHERE user_id = ? AND kind = 'speak'`, user).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

type speechUsage struct {
	Bytes    int64 `json:"bytes"`
	Clips    int   `json:"clips"`
	CapBytes int64 `json:"capBytes"`
}

func (e *speechEnv) usage(t *testing.T, tok string) speechUsage {
	t.Helper()
	var u speechUsage
	decodeJSON(t, doJSON(t, http.MethodGet, e.ts.URL, "/api/ai/speech", tok, nil), &u)
	return u
}

func TestAISpeechRoutesNeedASignedInUser(t *testing.T) {
	e := newSpeechEnv(t)
	for _, m := range []string{http.MethodPost, http.MethodGet, http.MethodDelete} {
		r := doJSON(t, m, e.ts.URL, "/api/ai/speech", "", map[string]string{"text": "你好", "lang": "zh", "provider": "openai"})
		if r.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s without a session: %d", m, r.StatusCode)
		}
	}
}

// #301: a clip is made once per user with their own key, answered from the
// cache afterwards, and one user's cache is never another's.
func TestAISpeechCachesPerUser(t *testing.T) {
	e := newSpeechEnv(t)
	storeActiveKey(t, e.db, 1, "openai", aiGoodKey)
	body := map[string]string{"text": " 你好 ", "lang": "zh", "provider": "openai"}

	r := e.speak(t, e.admin, body)
	audio := aiBodyOf(t, r)
	if r.StatusCode != 200 || r.Header.Get("Content-Type") != "audio/wav" || r.Header.Get("X-Qinqin-Speech") != "miss" || !strings.HasPrefix(audio, "RIFF") {
		t.Fatalf("first: %d %s %s %q", r.StatusCode, r.Header.Get("Content-Type"), r.Header.Get("X-Qinqin-Speech"), audio[:min(len(audio), 40)])
	}
	if cc := r.Header.Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Errorf("Cache-Control %q", cc)
	}
	// #324: a stored file is never sniffed or rendered as a page.
	if r.Header.Get("X-Content-Type-Options") != "nosniff" || r.Header.Get("Content-Security-Policy") != fileCSP {
		t.Errorf("file headers %v", r.Header)
	}
	// The same text (trimmed alike) with the defaults spelled out is the same clip.
	r = e.speak(t, e.admin, map[string]string{"text": "你好", "lang": "zh", "provider": "openai", "model": "gpt-4o-mini-tts", "voice": "coral"})
	if again := aiBodyOf(t, r); r.StatusCode != 200 || r.Header.Get("X-Qinqin-Speech") != "hit" || again != audio {
		t.Fatalf("second: %d %s", r.StatusCode, r.Header.Get("X-Qinqin-Speech"))
	}
	if n := e.speechCalls(t, 1); n != 1 {
		t.Errorf("%d speech calls, want 1 (the hit is free)", n)
	}
	// Another voice is another clip.
	if r := e.speak(t, e.admin, map[string]string{"text": "你好", "lang": "zh", "provider": "openai", "voice": "nova"}); r.Header.Get("X-Qinqin-Speech") != "miss" {
		t.Errorf("another voice: %d %s", r.StatusCode, r.Header.Get("X-Qinqin-Speech"))
	}
	u := e.usage(t, e.admin)
	if u.Clips != 2 || u.Bytes <= 0 || u.CapBytes != 200_000_000 {
		t.Errorf("usage %+v", u)
	}
	files, _ := os.ReadDir(filepath.Join(e.data, "ai-speech", "1"))
	if len(files) != 2 {
		t.Errorf("%d files", len(files))
	}

	// Bob has no key: user 1's clip does not serve him.
	r = e.speak(t, e.bob, body)
	var eb aiErrBody
	decodeJSON(t, r, &eb)
	if r.StatusCode != 409 || eb.Error != "no_key" {
		t.Errorf("bob: %d %+v", r.StatusCode, eb)
	}
	if u := e.usage(t, e.bob); u.Clips != 0 || u.Bytes != 0 {
		t.Errorf("bob's usage %+v", u)
	}
	// Bob's clear leaves user 1's cache; user 1's clear empties it.
	if r := doJSON(t, http.MethodDelete, e.ts.URL, "/api/ai/speech", e.bob, nil); r.StatusCode != 204 {
		t.Fatalf("bob clear: %d", r.StatusCode)
	}
	if u := e.usage(t, e.admin); u.Clips != 2 {
		t.Errorf("bob's clear touched user 1: %+v", u)
	}
	if r := doJSON(t, http.MethodDelete, e.ts.URL, "/api/ai/speech", e.admin, nil); r.StatusCode != 204 {
		t.Fatalf("clear: %d", r.StatusCode)
	}
	if u := e.usage(t, e.admin); u.Clips != 0 || u.Bytes != 0 {
		t.Errorf("after clear %+v", u)
	}
	if _, err := os.Stat(filepath.Join(e.data, "ai-speech", "1")); !os.IsNotExist(err) {
		t.Errorf("folder left: %v", err)
	}
}

func TestAISpeechRefusals(t *testing.T) {
	e := newSpeechEnv(t)
	storeActiveKey(t, e.db, 1, "openai", aiGoodKey)
	storeActiveKey(t, e.db, 1, "anthropic", aiGoodKey)
	cases := []struct {
		name   string
		body   any
		status int
		code   string
	}{
		{"not JSON fields", map[string]any{"text": 5, "lang": "zh", "provider": "openai"}, 400, "bad_request"},
		{"no provider", map[string]any{"text": "你好", "lang": "zh"}, 400, "bad_request"},
		{"empty text", map[string]any{"text": "  ", "lang": "zh", "provider": "openai"}, 422, "invalid_request"},
		{"301 code points", map[string]any{"text": strings.Repeat("好", 301), "lang": "zh", "provider": "openai"}, 422, "invalid_request"},
		{"a bad language tag", map[string]any{"text": "你好", "lang": "zh_CN!", "provider": "openai"}, 422, "invalid_request"},
		{"an unknown provider", map[string]any{"text": "你好", "lang": "zh", "provider": "nope"}, 404, "unknown_provider"},
		{"a provider without speech", map[string]any{"text": "你好", "lang": "zh", "provider": "anthropic"}, 409, "no_speech"},
		{"a voice it does not offer", map[string]any{"text": "你好", "lang": "zh", "provider": "openai", "voice": "Kore"}, 422, "invalid_request"},
		{"a model it does not offer", map[string]any{"text": "你好", "lang": "zh", "provider": "gemini", "model": "tts-1"}, 422, "invalid_request"},
		{"no key for gemini", map[string]any{"text": "你好", "lang": "zh", "provider": "gemini"}, 409, "no_key"},
		{"the provider rejects the key", map[string]any{"text": "[[fake:401]] 你好", "lang": "zh", "provider": "openai"}, 422, "key_rejected"},
		{"the provider is busy", map[string]any{"text": "[[fake:busy]]", "lang": "zh", "provider": "openai"}, 503, "busy"},
	}
	for _, c := range cases {
		r := e.speak(t, e.admin, c.body)
		var eb aiErrBody
		decodeJSON(t, r, &eb)
		if r.StatusCode != c.status || eb.Error != c.code {
			t.Errorf("%s: %d %+v, want %d %s", c.name, r.StatusCode, eb, c.status, c.code)
		}
	}
	// Failed calls are counted, and nothing was stored.
	if n := e.speechCalls(t, 1); n != 2 {
		t.Errorf("%d speech calls recorded, want the 2 failed ones", n)
	}
	if u := e.usage(t, e.admin); u.Clips != 0 {
		t.Errorf("a failure stored a clip: %+v", u)
	}
}

func TestAISpeechRateLimitSparesHits(t *testing.T) {
	e := newSpeechEnv(t)
	storeActiveKey(t, e.db, 1, "openai", aiGoodKey)
	if r := e.speak(t, e.admin, map[string]string{"text": "你好", "lang": "zh", "provider": "openai"}); r.StatusCode != 200 {
		t.Fatalf("first: %d", r.StatusCode)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for i := 0; i < ai.SpeechHourlyLimit; i++ {
		if _, err := e.db.Exec(`INSERT INTO ai_calls (user_id, kind, model, provider, ok, at) VALUES (1, 'speak', 'tts-1', 'openai', 1, ?)`, now); err != nil {
			t.Fatal(err)
		}
	}
	r := e.speak(t, e.admin, map[string]string{"text": "再见", "lang": "zh", "provider": "openai"})
	var eb aiErrBody
	decodeJSON(t, r, &eb)
	if r.StatusCode != 429 || eb.Error != "rate_limited" || r.Header.Get("Retry-After") == "" || !strings.Contains(eb.Message, "200") {
		t.Errorf("over the limit: %d %+v %q", r.StatusCode, eb, r.Header.Get("Retry-After"))
	}
	if r := e.speak(t, e.admin, map[string]string{"text": "你好", "lang": "zh", "provider": "openai"}); r.StatusCode != 200 || r.Header.Get("X-Qinqin-Speech") != "hit" {
		t.Errorf("a hit over the limit: %d %s", r.StatusCode, r.Header.Get("X-Qinqin-Speech"))
	}
	// The journal's lane is untouched.
	if st := statusOf(t, e.ts, e.admin); st.Usage.CallsLastHour != 0 {
		t.Errorf("status counts speech calls: %+v", st.Usage)
	}
}

func TestAIProvidersListSpeech(t *testing.T) {
	e := newSpeechEnv(t)
	var out struct {
		Providers []struct {
			ID     string          `json:"id"`
			Speech json.RawMessage `json:"speech"`
		} `json:"providers"`
	}
	decodeJSON(t, doJSON(t, http.MethodGet, e.ts.URL, "/api/ai/providers", e.admin, nil), &out)
	got := map[string]bool{}
	for _, p := range out.Providers {
		if len(p.Speech) > 0 {
			got[p.ID] = true
			var sp ai.SpeechSpec
			if err := json.Unmarshal(p.Speech, &sp); err != nil || sp.DefaultVoice == "" || len(sp.Voices) == 0 {
				t.Errorf("%s speech %s", p.ID, p.Speech)
			}
		}
	}
	if !got["openai"] || !got["gemini"] || len(got) != 2 {
		t.Errorf("providers with speech %v", got)
	}
}
