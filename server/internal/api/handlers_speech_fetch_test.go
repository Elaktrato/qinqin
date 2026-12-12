package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"qinqin/internal/packs"
	"qinqin/internal/speechpack"
)

// A speech pack whose files are missing after a restore is reported, never
// fetched on its own (plan D2): the start-up reconcile marks it, Available
// to install shows "Files missing", the natural voice does not offer its
// language, and nothing of it reaches the fetcher until an administrator
// asks.
func TestMissingSpeechPackIsNeverFetchedOnItsOwn(t *testing.T) {
	f := newStepFetcher()
	s, h, a, _ := fetchServer(t, f)
	ctx := context.Background()
	if _, err := s.db.Exec(`INSERT INTO speech_packs (pack_id, language, name, version, license, attribution, files, state, created_at, updated_at)
		VALUES ('kokoro-zh', 'zh', 'Kokoro Chinese voice', '1.1-zh-6cc0f0d2', 'Apache-2.0', 'a',
		'[{"name":"model_quantized.onnx","role":"model","bytes":3,"sha256":"` + zeros64 + `"}]', 'ready', 't', 't')`); err != nil {
		t.Fatal(err)
	}
	marked, err := speechpack.Reconcile(ctx, s.db, packs.SpeechStore(s.dataDir))
	if err != nil || len(marked) != 1 {
		t.Fatalf("reconcile: %v %v", marked, err)
	}

	code, body := call(t, h, http.MethodGet, "/api/admin/packs/available", a.admin, "")
	var list struct {
		Packs []struct {
			ID           string `json:"id"`
			FilesMissing bool   `json:"filesMissing"`
		} `json:"packs"`
	}
	if err := json.Unmarshal(body, &list); err != nil || code != http.StatusOK {
		t.Fatalf("available: %d %s", code, body)
	}
	missing := false
	for _, p := range list.Packs {
		missing = missing || (p.ID == "kokoro-zh" && p.FilesMissing)
	}
	if !missing {
		t.Errorf("Available to install does not say files missing: %s", body)
	}
	if code, body := call(t, h, http.MethodGet, "/api/speech", a.user, ""); code != http.StatusOK || string(body) != `{"enabled":false,"languages":[],"maxTextRunes":200}` {
		t.Errorf("status: %d %s", code, body)
	}
	if code, body := call(t, h, http.MethodPost, "/api/speech", a.user, `{"lang":"zh","text":"学校","voice":"female"}`); code != http.StatusNotFound || errorCode(body) != "speech_unavailable" {
		t.Errorf("speak: %d %s", code, body)
	}
	f.mu.Lock()
	calls := f.calls
	f.mu.Unlock()
	if calls != 0 {
		t.Errorf("the fetcher was called %d times without an administrator asking", calls)
	}
}

const zeros64 = "0000000000000000000000000000000000000000000000000000000000000000"
