package api_test

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
)

// docs/contracts/audio/ai-voice.json (#301): the limits as the routes apply
// them (the cache key and the eviction are pinned in internal/aispeech).
func TestContractAIVoiceLimits(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/audio/ai-voice.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Rule   string `json:"rule"`
		Limits struct {
			CapBytes     int64 `json:"capBytes"`
			MaxTextRunes int   `json:"maxTextRunes"`
		} `json:"limits"`
	}
	if err := json.Unmarshal(raw, &f); err != nil || f.Rule != "audio/ai-voice" {
		t.Fatalf("fixture: %v %q", err, f.Rule)
	}
	e := newSpeechEnv(t)
	storeActiveKey(t, e.db, 1, "openai", aiGoodKey)
	if u := e.usage(t, e.admin); u.CapBytes != f.Limits.CapBytes {
		t.Errorf("capBytes %d, fixture %d", u.CapBytes, f.Limits.CapBytes)
	}
	at := e.speak(t, e.admin, map[string]string{"text": strings.Repeat("好", f.Limits.MaxTextRunes), "lang": "zh", "provider": "openai"})
	over := e.speak(t, e.admin, map[string]string{"text": strings.Repeat("好", f.Limits.MaxTextRunes+1), "lang": "zh", "provider": "openai"})
	if at.StatusCode != http.StatusOK || over.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("%d code points: %d; one more: %d", f.Limits.MaxTextRunes, at.StatusCode, over.StatusCode)
	}

	errs, err := os.ReadFile("../../../docs/contracts/auth/errors.json")
	if err != nil {
		t.Fatal(err)
	}
	var cat map[string]json.RawMessage
	if err := json.Unmarshal(errs, &cat); err != nil {
		t.Fatal(err)
	}
	var code struct {
		Status int `json:"status"`
	}
	if json.Unmarshal(cat["no_speech"], &code) != nil || code.Status != http.StatusConflict {
		t.Error("auth/errors.json has no no_speech (409)")
	}
}
