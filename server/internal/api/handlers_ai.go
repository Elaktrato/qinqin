package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"qinqin/internal/ai"
	"qinqin/internal/aibudget"
)

const maxAIKeyBody = 4 << 10

// apiError is an error of our own with a stable API code; the provider's
// errors map through ai.Code.
type apiError struct{ code, msg string }

func (e *apiError) Error() string { return e.code }

var (
	errTooLong      = &apiError{"too_long", "The text is longer than 5,000 characters."}
	errInvalidModel = &apiError{"invalid_model", "That model id is not valid. Use letters, digits and . _ : / @ -, up to 200 characters."}
	errInvalidKey   = &apiError{"invalid_key", "That does not look like an API key."}
	errForbidden    = &apiError{"forbidden", "Only an admin can do that."}
	// errNoServerHearing is no_hearing for a person who may not add keys
	// (#430): only the administrator can make a check possible.
	errNoServerHearing = &apiError{"no_hearing_server", "The server's AI provider cannot transcribe speech. Ask your administrator for a provider or an endpoint that can."}
)

// errNoVision is the 409 for reading a photo with a model that cannot see it.
func errNoVision(model, providerName string) error {
	return &apiError{"no_vision", model + " on " + providerName + " can't read photos. Read it offline instead."}
}

// errInvalidEndpoint is the 422 for a refused custom-endpoint field.
func errInvalidEndpoint(why string) error { return &apiError{"invalid_endpoint", why} }

// errAIDisabled is the 409 for a server without a usable secret or provider;
// reason is a Status reason.
func errAIDisabled(reason string) error {
	switch reason {
	case "invalid_secret":
		return &apiError{"ai_disabled", "AI is off because of a problem with the server's setup. Ask your administrator."}
	case "no_provider":
		return &apiError{"ai_disabled", "The AI provider is not configured on the server."}
	}
	return &apiError{"ai_disabled", "AI is not set up on this server. Ask your administrator."}
}

// aiMessages are the user-facing texts per code.
var aiMessages = map[string]string{
	"key_rejected":      "The provider rejected the API key.",
	"quota":             "Your provider account is out of credit or over its quota.",
	"busy":              "The provider is busy. Try again in a moment.",
	"model_unavailable": "This model is not available for your key.",
	"no_access":         "Your key has no access to this model or action. Check the key's permissions with the provider.",
	"refused":           "The AI declined to answer this request.",
	"truncated":         "The answer was cut off. Try a shorter text.",
	"bad_reply":         "The AI answer could not be read. Try again.",
	"bad_request":       "The provider refused the request.",
	"in_flight":         "Another AI request is still running.",
	"no_key":            "Add an API key in Settings → AI first.",
	"key_undecryptable": "Your key can no longer be read. Enter it again.",
	"no_selection":      "Choose which provider to use in Settings → AI.",
	"unknown_provider":  "That provider does not exist.",
	"provider_disabled": "This provider is turned off by the server.",
	"no_speech":         "This provider has no AI voices. Choose OpenAI or Google Gemini.",
	"no_hearing":        "None of your AI providers can transcribe speech. Add an OpenAI or Google Gemini key, or ask your administrator for a transcription endpoint.",
	"endpoint_blocked":  "That address is not allowed.",
	"forbidden":         "Only an admin can do that.",
	"invalid_endpoint":  "That endpoint is not valid.",
}

// writeAIError is the single mapping from AI errors to HTTP. It never
// answers 401: the web client logs the user out on any 401.
func writeAIError(w http.ResponseWriter, r *http.Request, err error) {
	var ae *apiError
	var rl *ai.RateLimitedError
	var busy *ai.BusyError
	var pd *errPermissionDenied
	var ex *aibudget.ExhaustedError
	code, msg := "", ""
	switch {
	case errors.As(err, &pd):
		writePermissionDenied(w, pd.key) // #319
		return
	case errors.As(err, &ex):
		writeBudgetExhausted(w, ex) // #342
		return
	case errors.Is(err, ai.ErrNoServerKey):
		code = "no_key" // the server's key went away between the status and the call
	case errors.As(err, &ae):
		code, msg = ae.code, ae.msg
	case errors.Is(err, ai.ErrNoKey):
		code = "no_key"
	case errors.Is(err, ai.ErrKeyUndecryptable):
		code = "key_undecryptable"
	default:
		code = ai.Code(err)
	}
	if code == "" {
		writeInternal(w, r, err)
		return
	}
	status := http.StatusUnprocessableEntity
	switch code {
	case "no_key", "ai_disabled", "key_undecryptable", "in_flight", "no_selection", "no_vision", "no_speech", "no_hearing", "no_hearing_server", "provider_disabled":
		status = http.StatusConflict
	case "unknown_provider":
		status = http.StatusNotFound
	case "forbidden":
		status = http.StatusForbidden
	case "too_long":
		status = http.StatusRequestEntityTooLarge
	case "rate_limited":
		status = http.StatusTooManyRequests
		wait, limit := time.Minute, ai.HourlyLimit
		if errors.As(err, &rl) {
			wait = rl.RetryAfter
			if rl.Limit > 0 {
				limit = rl.Limit
			}
		}
		w.Header().Set("Retry-After", strconv.Itoa(secondsCeil(wait)))
		msg = fmt.Sprintf("You have used %d AI calls this hour. Try again in %d minutes.", limit, max(1, int(math.Ceil(wait.Minutes()))))
	case "busy":
		status = http.StatusServiceUnavailable
		wait := 30 * time.Second
		if errors.As(err, &busy) {
			wait = busy.RetryAfter
		}
		w.Header().Set("Retry-After", strconv.Itoa(secondsCeil(wait)))
	}
	if msg == "" {
		msg = aiMessages[code]
	}
	writeError(w, status, code, msg)
}

// writeBudgetExhausted answers 429 budget_exhausted (#342): the person's
// monthly budget of the server's key, or the server's total, is used up
// until resetsAt (Retry-After counts the seconds to it).
func writeBudgetExhausted(w http.ResponseWriter, ex *aibudget.ExhaustedError) {
	w.Header().Set("Retry-After", strconv.Itoa(secondsCeil(ex.ResetsAt.Sub(ex.At))))
	msg := "You have used your AI budget for this month. It starts again next month."
	if ex.Scope == aibudget.ScopeTotal {
		msg = "This server's AI budget for the month is used up. It starts again next month."
	}
	extra := map[string]any{"scope": ex.Scope, "key": ex.Key, "resetsAt": ex.ResetsAt.UTC().Format(time.RFC3339)}
	// The total's numbers are the administrator's: a person learns only
	// that it is used up.
	if ex.Scope != aibudget.ScopeTotal {
		extra["used"], extra["limit"] = ex.Used, ex.Limit
	}
	writeError(w, http.StatusTooManyRequests, "budget_exhausted", msg, extra)
}

func secondsCeil(d time.Duration) int { return max(1, int(math.Ceil(d.Seconds()))) }

// aiUsable reports why the AI cannot store or use keys, as an error, or nil.
func (s *server) aiUsable() error {
	if s.ai == nil {
		return errAIDisabled("no_secret")
	}
	switch {
	case s.ai.Secret == ai.SecretInvalid:
		return errAIDisabled("invalid_secret")
	case s.ai.Secret != ai.SecretOK || s.ai.Keys == nil:
		return errAIDisabled("no_secret")
	case !s.ai.HasProviders():
		return errAIDisabled("no_provider")
	}
	return nil
}

// handleAIStatus serves GET /api/ai/status: the caller's AI state: their stored keys, the active
// provider and its models, this month's usage, whether AI is available (and the reason when not),
// and its source, their own key or the server's with the budget left (#342).
func (s *studyAPI) handleAIStatus(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	st, err := s.aiStatus(r.Context(), u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// providerOut is a provider as the API lists it. Built-in base URLs are never
// shown; a custom endpoint shows its host to everyone and its full URL to
// admins.
type providerOut struct {
	ai.ProviderSpec
	Host string `json:"host,omitempty"`
}

// handleAIProviders serves GET /api/ai/providers: the AI providers the caller can pick, built-in
// and the server's custom endpoints ({providers}; a custom endpoint shows its host, its full base
// URL only to administrators, a built-in never), canManageCustom (an administrator on a server that
// allows custom endpoints) and privateAllowed (whether custom endpoints may point at private
// addresses).
func (s *studyAPI) handleAIProviders(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	out := struct {
		Providers       []providerOut `json:"providers"`
		CanManageCustom bool          `json:"canManageCustom"`
		PrivateAllowed  bool          `json:"privateAllowed"`
	}{Providers: []providerOut{}}
	if s.ai == nil {
		for _, b := range ai.Builtins() {
			b.BaseURL = ""
			out.Providers = append(out.Providers, providerOut{ProviderSpec: b})
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	all, err := s.ai.AllProviders(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for _, p := range all {
		po := providerOut{ProviderSpec: p}
		if p.Custom {
			if pu, err := url.Parse(p.BaseURL); err == nil {
				po.Host = pu.Host
			}
		}
		if !p.Custom || !u.Admin {
			po.BaseURL = ""
		}
		out.Providers = append(out.Providers, po)
	}
	out.CanManageCustom = u.Admin && s.ai.CustomEnabled()
	out.PrivateAllowed = s.ai.PrivateAllowed()
	writeJSON(w, http.StatusOK, out)
}

// aiProvider resolves the {provider} path value to a usable spec, writing
// the AI error when it is unknown or turned off.
func (s *server) aiProvider(w http.ResponseWriter, r *http.Request) (ai.ProviderSpec, bool) {
	if err := s.aiUsable(); err != nil {
		writeAIError(w, r, err)
		return ai.ProviderSpec{}, false
	}
	spec, err := s.ai.Lookup(r.Context(), r.PathValue("provider"))
	if err != nil {
		writeAIError(w, r, err)
		return ai.ProviderSpec{}, false
	}
	return spec, true
}

// validateAIKey checks credentials against the provider: it takes the hourly
// limit and the in-flight lock, makes one call and records it.
func (s *server) validateAIKey(ctx context.Context, userID int64, spec ai.ProviderSpec, apiKey, model string) error {
	release, err := s.ai.Limiter.Acquire(ctx, userID)
	if err != nil {
		return err
	}
	defer release()
	adapter, err := s.ai.Adapter(spec)
	if err != nil {
		return err
	}
	vctx, cancel := context.WithTimeout(ctx, aiProviderTimeout)
	defer cancel()
	creds := ai.Credentials{APIKey: apiKey, Model: model, BaseURL: spec.BaseURL, Provider: spec.ID}
	calls, verr := 1, error(nil)
	if cc, ok := adapter.(ai.CallCounter); ok {
		calls, verr = cc.ValidateCounted(vctx, creds)
	} else {
		verr = adapter.Validate(vctx, creds)
	}
	// One row per provider call: a fallback to a second call counts twice.
	// A row that cannot be written is logged, not returned: the key check
	// went through, and the user is not failed for our bookkeeping (#408).
	for i := 1; i <= max(calls, 1); i++ {
		ok := verr == nil || i < calls
		if rerr := s.ai.Limiter.Record(ctx, ai.Call{UserID: userID, Kind: "validate", Model: model, Provider: spec.ID, OK: ok}); rerr != nil {
			log.Printf("ai: record validate call: %v", rerr)
		}
	}
	if verr != nil {
		log.Printf("ai validate failed: provider=%s code=%q", spec.ID, ai.Code(verr))
	}
	return verr
}

// handlePutAIKey serves PUT /api/ai/keys/{provider}. With a key it is checked
// against the provider (one call toward the hourly limit) and stored; without
// one only the model changes. The first stored key becomes the active one.
func (s *studyAPI) handlePutAIKey(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var req struct {
		Key   string `json:"key"`
		Model string `json:"model"`
	}
	if !decodeBody(w, r, &req, maxAIKeyBody, true) {
		return
	}
	spec, ok := s.aiProvider(w, r)
	if !ok {
		return
	}
	if req.Model != "" && !ai.ValidModelID(req.Model) {
		writeAIError(w, r, errInvalidModel)
		return
	}
	ctx := context.WithoutCancel(r.Context())
	existing, ierr := s.ai.Keys.Info(ctx, u.ID, spec.ID)
	if ierr != nil && !errors.Is(ierr, ai.ErrNoKey) {
		writeInternal(w, r, ierr)
		return
	}
	hasKey := ierr == nil
	key := strings.TrimSpace(req.Key)
	if key == "" && (spec.KeyRequired || hasKey) {
		// Model only.
		if req.Model == "" {
			writeAIError(w, r, errInvalidModel)
			return
		}
		if err := s.ai.Keys.SetModel(ctx, u.ID, spec.ID, req.Model); err != nil {
			writeAIError(w, r, err)
			return
		}
		s.writeAIStatus(w, r, u.ID)
		return
	}
	if key != "" && (len(key) < 20 || len(key) > 400 || strings.IndexFunc(key, unicode.IsSpace) >= 0) {
		writeAIError(w, r, errInvalidKey)
		return
	}
	model := req.Model
	if model == "" {
		model = spec.DefaultModel
		if hasKey && ai.ValidModelID(existing.Model) {
			model = existing.Model // a new key keeps the model the learner chose
		}
	}
	if err := s.validateAIKey(ctx, u.ID, spec, key, model); err != nil {
		writeAIError(w, r, err)
		return
	}
	if err := s.ai.Keys.Put(ctx, u.ID, spec.ID, key, model, ai.PutOptions{AllowEmptyKey: !spec.KeyRequired}); err != nil {
		writeInternal(w, r, err)
		return
	}
	if _, err := s.ai.Selection.Active(ctx, u.ID); errors.Is(err, ai.ErrNoSelection) {
		if err := s.ai.Selection.SetActive(ctx, u.ID, spec.ID); err != nil {
			log.Printf("ai: first key became active: %v", err)
		}
	}
	s.writeAIStatus(w, r, u.ID)
}

// handleTestAIKey serves POST /api/ai/keys/{provider}/test: the stored key is
// validated again (one call toward the hourly limit).
func (s *studyAPI) handleTestAIKey(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	spec, ok := s.aiProvider(w, r)
	if !ok {
		return
	}
	ctx := context.WithoutCancel(r.Context())
	creds, err := s.ai.Keys.Credentials(ctx, u.ID, spec.ID)
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	if err := s.validateAIKey(ctx, u.ID, spec, creds.APIKey, creds.Model); err != nil {
		writeAIError(w, r, err)
		return
	}
	s.writeAIStatus(w, r, u.ID)
}

// handleSetActiveAI serves PUT /api/ai/active {provider}: the caller picks which of their AI
// providers with a stored key the AI features use.
func (s *studyAPI) handleSetActiveAI(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var req struct {
		Provider string `json:"provider"`
	}
	if !decodeBody(w, r, &req, maxAIKeyBody, true) {
		return
	}
	if req.Provider == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return
	}
	if err := s.aiUsable(); err != nil {
		writeAIError(w, r, err)
		return
	}
	spec, err := s.ai.Lookup(r.Context(), req.Provider)
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	if err := s.ai.Selection.SetActive(context.WithoutCancel(r.Context()), u.ID, spec.ID); err != nil {
		writeAIError(w, r, err)
		return
	}
	s.writeAIStatus(w, r, u.ID)
}

func (s *server) writeAIStatus(w http.ResponseWriter, r *http.Request, userID int64) {
	st, err := s.aiStatus(r.Context(), userID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// handleDeleteAIKey serves DELETE /api/ai/keys/{provider}; deleting nothing is
// fine. A selection on that provider is cleared, never moved to another one.
func (s *studyAPI) handleDeleteAIKey(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id := r.PathValue("provider")
	// Straight on the tables (ai.DeleteUserKey): deleting must work without
	// a usable secret and for a provider that no longer exists.
	if err := ai.DeleteUserKey(r.Context(), s.db, u.ID, id); err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
