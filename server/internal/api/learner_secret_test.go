package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/auth"
)

// The errors a learner can get when the server secret is missing or unusable
// say that the server is not set up and to ask its administrator; they never
// name the variable (#540, the owner's decision). Admin-only errors (SMTP,
// off-site backup, sign-in providers) keep the name.
func TestLearnerErrorsDoNotNameTheSecret(t *testing.T) {
	cases := map[string]func(w http.ResponseWriter){
		"ai no_secret": func(w http.ResponseWriter) {
			writeAIError(w, httptest.NewRequest("POST", "/", nil), errAIDisabled("no_secret"))
		},
		"ai invalid_secret": func(w http.ResponseWriter) {
			writeAIError(w, httptest.NewRequest("POST", "/", nil), errAIDisabled("invalid_secret"))
		},
		"ai key_undecryptable": func(w http.ResponseWriter) {
			writeAIError(w, httptest.NewRequest("POST", "/", nil), ai.ErrKeyUndecryptable)
		},
		"push_unavailable": writePushUnavailable,
		"mfa secret_unavailable": func(w http.ResponseWriter) {
			(&authAPI{}).writeMFAError(w, httptest.NewRequest("POST", "/api/account/mfa/totp/setup", nil), auth.ErrMFAUnavailable)
		},
	}
	for name, write := range cases {
		rec := httptest.NewRecorder()
		write(rec)
		var e struct{ Error, Message string }
		if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || e.Message == "" {
			t.Fatalf("%s: body %s", name, rec.Body.String())
		}
		if strings.Contains(e.Message, "QINQIN_SECRET") || strings.Contains(strings.ToLower(e.Message), "secret") {
			t.Errorf("%s: %q names the server secret", name, e.Message)
		}
		if name != "ai key_undecryptable" && !strings.Contains(e.Message, "administrator") {
			t.Errorf("%s: %q does not send the learner to the server's administrator", name, e.Message)
		}
	}
}
