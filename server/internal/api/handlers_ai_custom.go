package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"

	"qinqin/internal/ai"
	"qinqin/internal/auth"
)

const maxCustomBody = 4 << 10

// requireCustomAdmin is the access of the custom-endpoint routes
// (enforceAccess, accAdminSignedIn): 401 without a session (the shared auth
// rule), 403 JSON for a non-admin in the AI routes' own words.
func (s *server) requireCustomAdmin(w http.ResponseWriter, r *http.Request) (*auth.Principal, bool) {
	p := s.requirePrincipal(w, r)
	if p == nil {
		return nil, false
	}
	// Admin-only: an access token never manages endpoints (tokenGate refuses
	// it first; this holds even if the route row were marked).
	if p.ViaToken() {
		writeError(w, http.StatusForbidden, "token_not_allowed", "Access tokens cannot be used on this route.")
		return nil, false
	}
	if !p.User.Admin {
		writeAIError(w, r, errForbidden)
		return nil, false
	}
	return p, true
}

// customEndpointsOn answers 409 provider_disabled when the operator turned
// custom endpoints off; false means it wrote that.
func (s *server) customEndpointsOn(w http.ResponseWriter, r *http.Request) bool {
	if s.ai == nil || s.ai.Registry == nil || s.ai.Registry.Custom == nil || !s.ai.CustomEnabled() {
		writeAIError(w, r, ai.ErrProviderDisabled)
		return false
	}
	return true
}

// writeCustomError maps the store's refusals; a blocked URL says which rule
// refused it, without echoing the URL.
func writeCustomError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ai.ErrEndpointBlocked):
		writeAIError(w, r, &apiError{"endpoint_blocked", blockedMessage(err)})
	case errors.Is(err, ai.ErrInvalidEndpoint):
		writeAIError(w, r, errInvalidEndpoint(strings.TrimPrefix(err.Error(), "ai: invalid custom endpoint: ")))
	default:
		writeAIError(w, r, err)
	}
}

func blockedMessage(err error) string {
	switch {
	case strings.Contains(err.Error(), "scheme"):
		return "Use an https address. http is only accepted for local addresses when QINQIN_AI_ALLOW_PRIVATE=1 is set."
	case strings.Contains(err.Error(), "userinfo"), strings.Contains(err.Error(), "query"):
		return "The address must not contain a user name, password, query or fragment."
	case strings.Contains(err.Error(), "host"):
		return "Use a host name or a plain IP address."
	}
	return "That address is never allowed (link-local, cloud metadata, multicast or unspecified)."
}

// privateOrNever tells a private address (blocked only by the switch) from
// one that is never allowed, to give the admin the right hint.
func privateOrNever(raw string, err error) error {
	if !errors.Is(err, ai.ErrEndpointBlocked) || !strings.Contains(err.Error(), "address") {
		return err
	}
	if _, e := ai.CheckEndpointURL(raw, ai.GuardPolicy{AllowPrivate: true}); e == nil {
		return &apiError{"endpoint_blocked", "Private network addresses are off. Set QINQIN_AI_ALLOW_PRIVATE=1 to allow them."}
	}
	return err
}

// handleCreateCustomProvider serves POST /api/ai/custom-providers.
func (s *studyAPI) handleCreateCustomProvider(w http.ResponseWriter, r *http.Request) {
	if !s.customEndpointsOn(w, r) {
		return
	}
	u := userOf(r)
	var req struct {
		Name            string        `json:"name"`
		BaseURL         string        `json:"baseUrl"`
		DefaultModel    string        `json:"defaultModel"`
		Vision          bool          `json:"vision"`
		KeyRequired     bool          `json:"keyRequired"`
		Structured      ai.Structured `json:"structured"`
		MaxOutputTokens *int          `json:"maxOutputTokens"`
	}
	if !decodeBody(w, r, &req, maxCustomBody, true) {
		return
	}
	sp, err := s.ai.Registry.Custom.Create(context.WithoutCancel(r.Context()), u.ID, ai.CustomInput{
		Name: req.Name, BaseURL: req.BaseURL, DefaultModel: req.DefaultModel, Vision: req.Vision,
		KeyRequired: req.KeyRequired, Structured: req.Structured, MaxOutputTokens: req.MaxOutputTokens})
	if err != nil {
		if errors.Is(err, ai.ErrEndpointBlocked) {
			if perr := privateOrNever(req.BaseURL, err); perr != err {
				writeAIError(w, r, perr)
				return
			}
		}
		writeCustomError(w, r, err)
		return
	}
	// Audited with the server-made id only, never the URL (#583).
	if err := s.auditEndpoint(context.WithoutCancel(r.Context()), u.ID, "ai_endpoint_created", sp.ID, ""); err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, sp)
}

// handlePatchCustomProvider serves PATCH /api/ai/custom-providers/{id}: the
// default model, vision flag, structured mode and token cap only.
func (s *studyAPI) handlePatchCustomProvider(w http.ResponseWriter, r *http.Request) {
	if !s.customEndpointsOn(w, r) {
		return
	}
	// Ruling (#411): an unknown member is not the generic 400 here but the
	// 422 below that names what can change (the rest is fixed at creation),
	// so the body is read as a map first.
	var fields map[string]json.RawMessage
	if !decodeBody(w, r, &fields, maxCustomBody, true) {
		return
	}
	for f := range fields {
		switch f {
		case "defaultModel", "vision", "structured", "maxOutputTokens":
		default:
			writeAIError(w, r, errInvalidEndpoint("Only the default model, photo reading, structured mode and token limit can be changed. Delete and re-add the endpoint to change anything else."))
			return
		}
	}
	var req struct {
		DefaultModel    *string        `json:"defaultModel"`
		Vision          *bool          `json:"vision"`
		Structured      *ai.Structured `json:"structured"`
		MaxOutputTokens *int           `json:"maxOutputTokens"`
	}
	known, _ := json.Marshal(fields) // only the four members above are left
	if err := json.Unmarshal(known, &req); err != nil {
		writeMalformed(w)
		return
	}
	clear := string(bytes.TrimSpace(fields["maxOutputTokens"])) == "null" // a JSON null removes the cap
	sp, err := s.ai.Registry.Custom.Update(context.WithoutCancel(r.Context()), r.PathValue("id"), ai.CustomPatch{
		DefaultModel: req.DefaultModel, Vision: req.Vision, Structured: req.Structured, MaxOutputTokens: req.MaxOutputTokens,
		ClearMaxOutputTokens: clear})
	if err != nil {
		writeCustomError(w, r, err)
		return
	}
	if len(fields) > 0 { // an empty PATCH changed nothing
		if err := s.auditEndpoint(context.WithoutCancel(r.Context()), userOf(r).ID, "ai_endpoint_changed", sp.ID, changedFields(fields)); err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, sp)
}

// auditEndpoint writes an AI endpoint's audit row (#583): the endpoint's
// server-made id in "provider" (never its name or URL) and, for a change,
// the members it changed in "field".
func (s *studyAPI) auditEndpoint(ctx context.Context, adminID int64, action, id, field string) error {
	d := map[string]any{"provider": auditPackID(id)}
	if field != "" {
		d["field"] = field
	}
	return auth.Audit(ctx, s.db, auth.AuditEvent{Action: action, ActorID: adminID, Detail: d})
}

// changedFields names the members a PATCH sent, sorted, comma-separated
// (at most the four the route accepts).
func changedFields(fields map[string]json.RawMessage) string {
	names := slices.Sorted(maps.Keys(fields))
	return strings.Join(names, ",")
}

// handleDeleteCustomProvider serves DELETE /api/ai/custom-providers/{id}: the
// endpoint, every user's key for it and every selection on it go together.
// The acting administrator re-authenticates; audited ai_endpoint_removed with
// the endpoint's server-made id (#367).
func (s *studyAPI) handleDeleteCustomProvider(w http.ResponseWriter, r *http.Request) {
	if !s.customEndpointsOn(w, r) {
		return
	}
	u := userOf(r)
	if !s.requireAdminReauthBody(w, r, u.ID) {
		return
	}
	id := r.PathValue("id")
	ctx := context.WithoutCancel(r.Context())
	err := ai.DeleteCustomProvider(ctx, s.db, id)
	if errors.Is(err, ai.ErrUnknownProvider) {
		writeAIError(w, r, err)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if err := auth.Audit(ctx, s.db, auth.AuditEvent{Action: "ai_endpoint_removed", ActorID: u.ID,
		Detail: map[string]any{"provider": auditPackID(id)}}); err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
