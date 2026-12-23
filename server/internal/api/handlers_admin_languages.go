package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"qinqin/internal/auth"
	"qinqin/internal/lang"
)

const maxLanguageBody = 4 << 10 // POST /api/admin/languages: one code

// handleRegisterLanguage serves POST /api/admin/languages {code}: an
// admin adds a data-only language on purpose (lang.AddDataThen, audited
// language_added in the same transaction, #583). Code-pack
// languages are 409, an existing row 200, a new row 201 (name = code).
func (s *adminAPI) handleRegisterLanguage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if !decodeBody(w, r, &req, maxLanguageBody, true) {
		return
	}
	// A new language is audited with its row, in one transaction (#583); an
	// existing one changed nothing.
	li, created, err := lang.AddDataThen(context.WithoutCancel(r.Context()), s.db, req.Code, func(ctx context.Context, tx *sql.Tx, code string) error {
		return auth.Audit(ctx, tx, auth.AuditEvent{Action: "language_added", ActorID: userOf(r).ID,
			Detail: map[string]any{"language": auditPackID(code)}})
	})
	var builtIn *lang.BuiltInError
	switch {
	case errors.Is(err, lang.ErrInvalidCode):
		writeError(w, http.StatusUnprocessableEntity, "invalid_language", "language must be a code like es or pt-br.")
	case errors.As(err, &builtIn):
		writeError(w, http.StatusConflict, "language_built_in", builtIn.Error())
	case err != nil:
		writeInternal(w, r, err)
	case created:
		writeJSON(w, http.StatusCreated, toLanguageInfo(li))
	default:
		writeJSON(w, http.StatusOK, toLanguageInfo(li))
	}
}

// handleDeleteLanguage serves DELETE /api/admin/languages/{code}: it
// removes an unused data-only language (lang.Remove: the stored code is
// matched exactly, then lowercased; the delete re-checks every
// dependency). A language in use is a 409 naming what uses it, with the
// counts beside the code, never who uses it. The acting administrator
// re-authenticates; audited language_removed (#367).
func (s *adminAPI) handleDeleteLanguage(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	if !s.requireAdminReauthBody(w, r, u.ID) {
		return
	}
	s.langMu.Lock()
	defer s.langMu.Unlock()
	err := lang.Remove(r.Context(), s.db, r.PathValue("code"))
	var builtIn *lang.BuiltInError
	var inUse *lang.InUseError
	switch {
	case err == nil:
		if aerr := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "language_removed", ActorID: u.ID,
			Detail: map[string]any{"language": auditPackID(strings.ToLower(r.PathValue("code")))}}); aerr != nil {
			writeInternal(w, r, aerr)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, lang.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such language.")
	case errors.As(err, &builtIn):
		writeError(w, http.StatusConflict, "language_built_in", builtIn.Error())
	case errors.As(err, &inUse):
		writeError(w, http.StatusConflict, "language_in_use", inUse.Error(),
			map[string]any{"usage": inUse.Use.Counts()})
	default:
		writeInternal(w, r, err)
	}
}

// handleLanguageUsage serves GET /api/admin/languages/usage: the number
// of workspaces of all users per language, sorted by code.
func (s *adminAPI) handleLanguageUsage(w http.ResponseWriter, r *http.Request) {
	counts, err := lang.WorkspaceCounts(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	type usageJSON struct {
		Code       string `json:"code"`
		Workspaces int    `json:"workspaces"`
	}
	list := make([]usageJSON, 0, len(counts))
	for _, c := range counts {
		list = append(list, usageJSON{c.Code, c.Workspaces})
	}
	writeJSON(w, http.StatusOK, list)
}
