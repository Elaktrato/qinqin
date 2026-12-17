package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"qinqin/internal/ai"
	"qinqin/internal/aibudget"
	"qinqin/internal/auth"
)

// Admin-provided AI (#342, docs/contracts/ai-server/): the server's key and
// the monthly budgets. Server administrators only; storing or removing the
// key re-authenticates the acting administrator (it sends people's text to
// a provider account the administrator pays for).

// serverAIView is GET /api/admin/ai/server: the server's key (never the
// key itself), whether it can be used now and why not, and what everyone
// spent of it this month.
type serverAIView struct {
	Key          *ai.ServerKeyInfo `json:"key"`
	ProviderName string            `json:"providerName"`
	// Usable: the key can be sent now. Reason when not: "no_secret",
	// "invalid_secret", "no_provider" (AI is off on the server), "no_key", "key_undecryptable", "unknown_provider" or
	// "provider_disabled".
	Usable bool           `json:"usable"`
	Reason string         `json:"reason"`
	Month  string         `json:"month"`
	Spent  aibudget.Spent `json:"spent"`
}

// aiOffReason is why AI is off on the whole server ("no_secret",
// "invalid_secret", "no_provider"), as aiUsable decides it; "" when it is on.
func (s *adminAPI) aiOffReason() string {
	switch {
	case s.ai == nil:
		return "no_secret"
	case s.ai.Secret == ai.SecretInvalid:
		return "invalid_secret"
	case s.ai.Secret != ai.SecretOK || s.ai.ServerKey == nil || s.ai.Keys == nil:
		return "no_secret"
	case !s.ai.HasProviders():
		return "no_provider"
	}
	return ""
}

func (s *adminAPI) serverAIView(ctx context.Context) (serverAIView, error) {
	v := serverAIView{Month: aibudget.Month(s.now())}
	var err error
	if v.Spent, err = aibudget.SpentTotal(ctx, s.db, v.Month); err != nil {
		return v, err
	}
	if reason := s.aiOffReason(); reason != "" {
		// AI is off, but a stored key is still shown (without opening it),
		// so the administrator can see it and remove it.
		v.Reason = reason
		stored, err := (&ai.ServerKeyStore{DB: s.db}).Info(ctx)
		if err == nil {
			v.Key = stored
		} else if !errors.Is(err, ai.ErrNoKey) {
			return v, err
		}
		return v, nil
	}
	v.Key, err = s.ai.ServerKey.Info(ctx)
	if errors.Is(err, ai.ErrNoKey) {
		v.Reason = "no_key"
		return v, nil
	}
	if err != nil {
		return v, err
	}
	spec, err := s.ai.Lookup(ctx, v.Key.Provider)
	switch {
	case errors.Is(err, ai.ErrUnknownProvider):
		v.Reason = "unknown_provider"
	case errors.Is(err, ai.ErrProviderDisabled):
		v.Reason = "provider_disabled"
	case err != nil:
		return v, err
	case v.Key.State != ai.KeyOK:
		v.ProviderName, v.Reason = spec.Name, "key_undecryptable"
	default:
		v.ProviderName, v.Usable = spec.Name, true
	}
	return v, nil
}

func (s *adminAPI) writeServerAI(w http.ResponseWriter, r *http.Request) {
	v, err := s.serverAIView(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

// handleGetServerAI serves GET /api/admin/ai/server: the server's own AI key that members may use
// (#342): its provider and model (never the key itself), whether it is usable, and this month's
// spending.
func (s *adminAPI) handleGetServerAI(w http.ResponseWriter, r *http.Request) { s.writeServerAI(w, r) }

// handlePutServerAI serves PUT /api/admin/ai/server {provider, key, model,
// currentPassword...}. A key is checked against the provider (one call
// toward the administrator's hourly limit) and stored; without a key, for
// the provider already stored, only the model changes. Re-authenticates
// after validation (a typo spends no attempt), before the provider call.
func (s *adminAPI) handlePutServerAI(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var req struct {
		Provider string `json:"provider"`
		Key      string `json:"key"`
		Model    string `json:"model"`
		adminProof
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if err := s.aiUsable(); err != nil || s.ai.ServerKey == nil {
		if err == nil {
			err = errAIDisabled("no_secret")
		}
		writeAIError(w, r, err)
		return
	}
	if req.Provider == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return
	}
	ctx := context.WithoutCancel(r.Context())
	spec, err := s.ai.Lookup(ctx, req.Provider)
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	if req.Model != "" && !ai.ValidModelID(req.Model) {
		writeAIError(w, r, errInvalidModel)
		return
	}
	existing, err := s.ai.ServerKey.Info(ctx)
	if err != nil && !errors.Is(err, ai.ErrNoKey) {
		writeInternal(w, r, err)
		return
	}
	sameProvider := existing != nil && existing.Provider == spec.ID
	key := strings.TrimSpace(req.Key)
	modelOnly := key == "" && (spec.KeyRequired || (sameProvider && existing.State == ai.KeyOK))
	switch {
	case modelOnly && !sameProvider:
		writeAIError(w, r, errInvalidKey) // a new provider needs its key
		return
	case modelOnly && existing.State != ai.KeyOK:
		writeAIError(w, r, errInvalidKey) // an unreadable key must be entered again
		return
	case key != "" && (len(key) < 20 || len(key) > 400 || strings.IndexFunc(key, unicode.IsSpace) >= 0):
		writeAIError(w, r, errInvalidKey)
		return
	}
	model := req.Model
	if model == "" {
		model = spec.DefaultModel
		if sameProvider && ai.ValidModelID(existing.Model) {
			model = existing.Model
		}
	}
	if !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	if modelOnly {
		err = s.ai.ServerKey.SetModel(ctx, model)
	} else {
		if err := s.validateAIKey(ctx, admin.ID, spec, key, model); err != nil {
			writeAIError(w, r, err)
			return
		}
		err = s.ai.ServerKey.Put(ctx, spec.ID, key, model, ai.PutOptions{AllowEmptyKey: !spec.KeyRequired})
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.auditServerAI(ctx, admin.ID, "saved", spec.ID)
	s.writeServerAI(w, r)
}

// handleDeleteServerAI serves DELETE /api/admin/ai/server {currentPassword...}:
// members without a key of their own lose AI at once. Removing nothing is
// fine (204).
func (s *adminAPI) handleDeleteServerAI(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	if !s.requireAdminReauthBody(w, r, admin.ID) {
		return
	}
	// Straight on the table: removing must work without a usable secret.
	if err := ai.DeleteServerKey(r.Context(), s.db); err != nil {
		writeInternal(w, r, err)
		return
	}
	s.auditServerAI(r.Context(), admin.ID, "removed", "")
	w.WriteHeader(http.StatusNoContent)
}

// auditServerAI records a change of the server's key: "saved" with the
// provider id, or "removed". Never the key or its hint.
func (s *adminAPI) auditServerAI(ctx context.Context, adminID int64, to, provider string) {
	detail := map[string]any{"field": "aiServerKey", "to": to}
	if provider != "" {
		detail["provider"] = provider
	}
	if err := auth.Audit(ctx, s.db, auth.AuditEvent{Action: "settings_changed", ActorID: adminID, Detail: detail}); err != nil {
		log.Printf("ai: audit of the server's key failed: %v", err)
	}
}

// handleAdminAIBudgets serves GET /api/admin/ai/budgets: every budget set
// (the server default, the total, each group's and each override, with
// names) and this month's spending: everyone's together, per person (with
// the limits that apply to them) and per group.
func (s *adminAPI) handleAdminAIBudgets(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := s.now()
	month := aibudget.Month(now)
	server, total, groups, users, err := aibudget.Budgets(ctx, s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	all, err := aibudget.SpentTotal(ctx, s.db, month)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	people, err := aibudget.SpentByPerson(ctx, s.db, month)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	byGroup, err := aibudget.SpentByGroup(ctx, s.db, month)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"server": server, "total": total, "groups": groups, "users": users,
		"month": month, "resetsAt": aibudget.NextMonth(now), "nearShare": aibudget.NearShare,
		"spent": map[string]any{"total": all, "people": people, "groups": byGroup},
	})
}

// handleAdminPutAIBudget serves PUT /api/admin/ai/budgets/server, /total,
// /groups/{id} and /users/{id} {limits: {calls, tokens}}: replaces that
// budget (both null removes it); audited as ai_budget_changed. 404 for an
// unknown group or user.
func (s *adminAPI) handleAdminPutAIBudget(scope string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin := userOf(r)
		var id int64
		if scope == "group" || scope == "user" {
			n, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
			if err != nil || n <= 0 {
				writeError(w, http.StatusNotFound, "not_found", "No such "+scope+".")
				return
			}
			id = n
		}
		var body struct {
			Limits aibudget.Limits `json:"limits"`
		}
		if !decodeBody(w, r, &body, quotaBodyMax, true) {
			return
		}
		l := body.Limits
		if !l.Valid() {
			writeError(w, http.StatusBadRequest, "bad_request", "A limit is 0 (no limit) or more, or null (not set).")
			return
		}
		ctx := r.Context()
		var err error
		switch scope {
		case "server":
			err = aibudget.SetServerDefault(ctx, s.db, l, s.now())
		case "total":
			err = aibudget.SetTotal(ctx, s.db, l, s.now())
		case "group":
			err = aibudget.SetGroup(ctx, s.db, id, l, s.now())
		default:
			err = aibudget.SetUser(ctx, s.db, id, l, s.now())
		}
		switch {
		case errors.Is(err, aibudget.ErrNoSuchGroup), errors.Is(err, aibudget.ErrNoSuchUser):
			writeError(w, http.StatusNotFound, "not_found", "No such "+scope+".")
			return
		case err != nil:
			writeInternal(w, r, err)
			return
		}
		detail := map[string]any{"scope": scope}
		if l.Calls != nil {
			detail["calls"] = *l.Calls
		}
		if l.Tokens != nil {
			detail["tokens"] = *l.Tokens
		}
		ev := auth.AuditEvent{Action: "ai_budget_changed", ActorID: admin.ID, Detail: detail}
		switch scope {
		case "group":
			detail["groupId"] = id
		case "user":
			ev.TargetID = &id
		}
		if err := auth.Audit(ctx, s.db, ev); err != nil {
			writeInternal(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"limits": l})
	}
}
