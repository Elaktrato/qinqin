package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"qinqin/internal/intake"
	"qinqin/internal/themes"
)

// Your themes (#311, docs/contracts/themes/README.md "Your themes"): the
// signed-in learner's own themes. Every route reads and writes the caller's
// rows only; no access token, no administrator route to another user's.

// ownThemeBody is one of your themes as listed: the GET /api/themes shape
// (packId "", builtin false) and own true.
type ownThemeBody struct {
	themeBody
	Own bool `json:"own"`
}

type ownThemesBody struct {
	Themes []ownThemeBody `json:"themes"`
	Limit  int            `json:"limit"`
}

// importedTheme is one theme of an imported file: the draft in the theme
// file's form with its personal id (no packId or builtin: it is no listed
// theme), its review checks and the failing text checks.
type importedTheme struct {
	Theme    json.RawMessage `json:"theme"`
	Checks   []themes.Check  `json:"checks"`
	Blocking []themes.Check  `json:"blocking"`
}

func emptyChecks(c []themes.Check) []themes.Check {
	if c == nil {
		return []themes.Check{}
	}
	return c
}

// writeThemeFileError answers a theme that breaks the theme-file rules.
func writeThemeFileError(w http.ResponseWriter, err error) {
	var fe *themes.FileError
	if errors.As(err, &fe) {
		writeError(w, http.StatusBadRequest, "theme_invalid", "The theme breaks the theme file rules.", map[string]any{"code": fe.Code, "path": fe.Path})
		return
	}
	writeError(w, http.StatusBadRequest, "theme_invalid", "The theme breaks the theme file rules.")
}

// handleListOwnThemes serves GET /api/themes/own: the caller's themes,
// oldest first.
func (s *server) handleListOwnThemes(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	list, err := themes.ListOwn(r.Context(), s.db, u.ID)
	if err != nil {
		log.Printf("own themes: %v", err)
		writeInternal(w, r)
		return
	}
	out := ownThemesBody{Themes: make([]ownThemeBody, 0, len(list)), Limit: themes.MaxOwn}
	for _, t := range list {
		out.Themes = append(out.Themes, ownThemeBody{themeBody: newThemeBody(t, "", false), Own: true})
	}
	writeJSON(w, http.StatusOK, out)
}

// handlePutOwnTheme serves PUT /api/themes/own/{id}: the body is the theme
// (the theme-file form, at most themes.MaxOwnBytes), its id the path's.
// 201 when it is new, 200 when it replaced one.
func (s *server) handlePutOwnTheme(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	body, ok := readBody(w, r, themes.MaxOwnBytes)
	if !ok {
		return
	}
	t, err := themes.ParseOwn(body)
	if err != nil {
		writeThemeFileError(w, err)
		return
	}
	if t.ID != r.PathValue("id") {
		writeError(w, http.StatusBadRequest, "bad_request", "The theme's id is not the one in the path.")
		return
	}
	created, err := themes.PutOwn(r.Context(), s.db, u.ID, t)
	var ce *themes.ContrastError
	switch {
	case errors.As(err, &ce):
		writeError(w, http.StatusUnprocessableEntity, "theme_contrast", "A text colour of the theme is below 4.5:1; it is not saved.",
			map[string]any{"checks": ce.Checks, "blocking": ce.Blocking})
		return
	case errors.Is(err, themes.ErrOwnLimit):
		writeError(w, http.StatusConflict, "theme_limit", "You already keep 32 themes; delete one first.")
		return
	case err != nil:
		log.Printf("own themes: %v", err)
		writeInternal(w, r)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, ownThemeBody{themeBody: newThemeBody(t, "", false), Own: true})
}

// handleDeleteOwnTheme serves DELETE /api/themes/own/{id}.
func (s *server) handleDeleteOwnTheme(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	switch err := themes.DeleteOwn(r.Context(), s.db, u.ID, r.PathValue("id")); {
	case errors.Is(err, themes.ErrOwnNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Theme not found.")
	case err != nil:
		log.Printf("own themes: %v", err)
		writeInternal(w, r)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleImportOwnThemes serves POST /api/themes/own/import: a theme file
// through the shared intake (rule theme), validated as a themes.json and
// answered as drafts with their checks. Nothing is stored.
func (s *server) handleImportOwnThemes(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	up, err := intake.Receive(w, r, intake.Theme, "")
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	list, err := themes.ImportFile(up.Data)
	if err != nil {
		writeThemeFileError(w, err)
		return
	}
	out := struct {
		Themes []importedTheme `json:"themes"`
	}{Themes: make([]importedTheme, 0, len(list))}
	for _, t := range list {
		checks := themes.Review(t)
		raw, err := t.MarshalJSON()
		if err != nil {
			writeInternal(w, r)
			return
		}
		out.Themes = append(out.Themes, importedTheme{Theme: raw, Checks: checks, Blocking: emptyChecks(themes.Blocking(checks))})
	}
	writeJSON(w, http.StatusOK, out)
}

// handleExportOwnTheme serves GET /api/themes/own/{id}/export?as=file|pack:
// a download of a theme file (themes.json, which imports back) or of a
// theme pack zip for an administrator's staged upload.
func (s *server) handleExportOwnTheme(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	as := r.URL.Query().Get("as")
	if as != "file" && as != "pack" {
		writeError(w, http.StatusBadRequest, "bad_request", `Query parameter "as" must be file or pack.`)
		return
	}
	t, err := themes.GetOwn(r.Context(), s.db, u.ID, r.PathValue("id"))
	switch {
	case errors.Is(err, themes.ErrOwnNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Theme not found.")
		return
	case err != nil:
		log.Printf("own themes: %v", err)
		writeInternal(w, r)
		return
	}
	id := themes.ExportID(t.ID) // [a-z0-9-] only: safe in a header
	body, contentType, name := themes.ExportFile(t), "application/json", id+".json"
	if as == "pack" {
		if body, err = themes.ExportPack(t); err != nil {
			log.Printf("own themes: %v", err)
			writeInternal(w, r)
			return
		}
		contentType, name = "application/zip", "theme-"+id+".zip"
	}
	setFileHeaders(w.Header(), contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}
