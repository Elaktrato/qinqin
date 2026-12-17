package api

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"qinqin/internal/avatar"
	"qinqin/internal/branding"
	"qinqin/internal/intake"
)

// Branding and legal pages (#339, docs/contracts/branding/): the server's
// own name, accent colour and logo, its terms of use, privacy policy and
// imprint, and the acceptance of the terms.

// maxLegalBody caps PUT /api/admin/legal/{kind}: eight languages of at most
// 50,000 characters (3 bytes each in CJK text, more for escapes), with room
// for the JSON around them.
const maxLegalBody = 4 << 20

// adminBrandingView is what the admin routes answer: the branding and every
// legal page with all its languages.
type adminBrandingView struct {
	branding.Branding
	LegalPages []branding.PageSet `json:"legalPages"`
}

func (s *adminAPI) brandingView(ctx context.Context) (adminBrandingView, error) {
	b, err := branding.Load(ctx, s.db)
	if err != nil {
		return adminBrandingView{}, err
	}
	pages, err := branding.Pages(ctx, s.db)
	if err != nil {
		return adminBrandingView{}, err
	}
	return adminBrandingView{b, pages}, nil
}

func (s *adminAPI) writeBrandingView(w http.ResponseWriter, r *http.Request) {
	v, err := s.brandingView(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// writeBrandingError answers the domain's refusals.
func writeBrandingError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, branding.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_branding", strings.TrimPrefix(err.Error(), branding.ErrInput.Error()+": "))
	case errors.Is(err, branding.ErrNoTerms):
		writeError(w, http.StatusConflict, "terms_missing", "Write the terms of use first: acceptance needs published terms, and the terms stay while it is required.")
	case errors.Is(err, branding.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such legal page.")
	default:
		writeInternal(w, r, err)
	}
}

// handleGetBranding serves GET /api/branding (public): the name, accent
// colour, logo, which legal pages exist and whether the terms must be
// accepted. Never cached: an administrator's change shows at once.
func (s *adminAPI) handleGetBranding(w http.ResponseWriter, r *http.Request) {
	b, err := branding.Load(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, b)
}

// handleGetBrandingLogo serves GET /api/branding/logo[?v=hash] (public): the
// logo as a PNG. With the current hash in v it may be kept for a year (the
// address changes with the logo); without it, or with an old one, it is
// revalidated on every use.
func (s *adminAPI) handleGetBrandingLogo(w http.ResponseWriter, r *http.Request) {
	data, hash, err := branding.Logo(r.Context(), s.db)
	if errors.Is(err, branding.ErrNoLogo) {
		writeError(w, http.StatusNotFound, "not_found", "This server has no logo.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	h := w.Header()
	setFileHeaders(h, "image/png")
	if r.URL.Query().Get("v") == hash {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
		varyOrigin(h)
	} else {
		h.Set("Cache-Control", "no-cache")
	}
	h.Set("ETag", `"`+hash+`"`)
	serveContent(w, r, time.Time{}, bytes.NewReader(data))
}

// handleGetLegalPage serves GET /api/legal/{kind}?lang= (public): one legal
// page in the language closest to lang (else English, else the first
// written), its Markdown as written. 404 for a page with no text.
func (s *adminAPI) handleGetLegalPage(w http.ResponseWriter, r *http.Request) {
	p, err := branding.ReadPage(r.Context(), s.db, r.PathValue("kind"), r.URL.Query().Get("lang"))
	if err != nil {
		writeBrandingError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, p)
}

// handleGetAdminBranding serves GET /api/admin/branding: the server's name, accent colour and logo,
// its legal pages, and whether the terms must be accepted (with their version), for the
// administrator's branding screen (#339).
func (s *adminAPI) handleGetAdminBranding(w http.ResponseWriter, r *http.Request) {
	s.writeBrandingView(w, r)
}

// handlePatchAdminBranding serves PATCH /api/admin/branding with any of
// name, accentColor and termsRequired; each change is audited
// (branding_changed). Turning acceptance on needs published terms (409
// terms_missing).
func (s *adminAPI) handlePatchAdminBranding(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name          *string `json:"name"`
		AccentColor   *string `json:"accentColor"`
		TermsRequired *bool   `json:"termsRequired"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	_, err := branding.Update(r.Context(), s.db, branding.Actor{ID: userOf(r).ID},
		branding.Patch{Name: req.Name, AccentColor: req.AccentColor, TermsRequired: req.TermsRequired}, s.now())
	if err != nil {
		writeBrandingError(w, r, err)
		return
	}
	s.writeBrandingView(w, r)
}

// handleUploadBrandingLogo serves POST /api/admin/branding/logo: the
// multipart field "file", a JPEG, PNG or WebP of at most 5 MB, drawn again
// as a PNG of at most 512 px a side (internal/branding).
func (s *adminAPI) handleUploadBrandingLogo(w http.ResponseWriter, r *http.Request) {
	up, err := intake.Receive(w, r, intake.Logo, "")
	if err != nil {
		writeUploadError(w, r, err)
		return
	}
	png, err := branding.NormalizeLogo(r.Context(), up.Data)
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		writeClientGone(w)
		return
	case errors.Is(err, avatar.ErrAnimated):
		writeError(w, http.StatusUnsupportedMediaType, "animated_image", "Animated pictures cannot be used. Choose a still JPEG, PNG or WebP.")
		return
	case errors.Is(err, avatar.ErrUnsupported):
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_image", "Choose a JPEG, PNG or WebP picture.")
		return
	case errors.Is(err, avatar.ErrTooLarge):
		writeError(w, http.StatusUnprocessableEntity, "image_too_large", "That picture is larger than 25 megapixels or 8192 pixels a side.")
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	}
	if _, err := branding.SetLogo(r.Context(), s.db, branding.Actor{ID: userOf(r).ID}, png, s.now()); err != nil {
		writeInternal(w, r, err)
		return
	}
	s.writeBrandingView(w, r)
}

// handleRemoveBrandingLogo serves DELETE /api/admin/branding/logo; removing
// no logo answers the same.
func (s *adminAPI) handleRemoveBrandingLogo(w http.ResponseWriter, r *http.Request) {
	if _, err := branding.RemoveLogo(r.Context(), s.db, branding.Actor{ID: userOf(r).ID}, s.now()); err != nil {
		writeInternal(w, r, err)
		return
	}
	s.writeBrandingView(w, r)
}

// handlePutLegalPage serves PUT /api/admin/legal/{kind} {translations:
// [{lang, body}], newVersion}: the page's languages replace the stored ones
// (an empty list removes the page). For the terms, the first text publishes
// version 1 and newVersion the next one, which every account accepts again
// while acceptance is required. Audited (legal_page_changed).
func (s *adminAPI) handlePutLegalPage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Translations []branding.Text `json:"translations"`
		NewVersion   bool            `json:"newVersion"`
	}
	if !decodeBody(w, r, &req, maxLegalBody, true) {
		return
	}
	if req.Translations == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "translations is required.")
		return
	}
	kind := r.PathValue("kind")
	if !branding.ValidKind(kind) {
		writeBrandingError(w, r, branding.ErrNotFound)
		return
	}
	if req.NewVersion && kind != branding.KindTerms {
		writeError(w, http.StatusUnprocessableEntity, "invalid_branding", "Only the terms of use have versions.")
		return
	}
	if _, err := branding.SavePage(r.Context(), s.db, branding.Actor{ID: userOf(r).ID}, kind, req.Translations, req.NewVersion, s.now()); err != nil {
		writeBrandingError(w, r, err)
		return
	}
	s.writeBrandingView(w, r)
}

// handleAcceptTerms serves POST /api/account/terms {version}: the signed-in
// account accepts the current terms of use (also the session restricted by
// them, which it frees). 409 terms_changed when version is not the current
// one (the terms changed while they were shown), 409 terms_not_required
// when the server asks no acceptance. 204.
func (s *authAPI) handleAcceptTerms(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version int `json:"version"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	err := branding.Accept(r.Context(), s.db, principalOf(r).User.ID, req.Version, s.now())
	switch {
	case errors.Is(err, branding.ErrVersion):
		writeError(w, http.StatusConflict, "terms_changed", "The terms of use changed while you read them. Read the new version and accept it.")
	case errors.Is(err, branding.ErrNotRequired):
		writeError(w, http.StatusConflict, "terms_not_required", "This server does not ask you to accept terms of use.")
	case err != nil:
		writeInternal(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// signUpTerms checks the terms accepted on a sign-up form (#339): while
// the server requires acceptance, accepted must be the current version
// (422 terms_not_accepted otherwise, the form reloads them). It answers the
// version to record with the account, 0 when none is required.
func (s *authAPI) signUpTerms(w http.ResponseWriter, r *http.Request, accepted int) (int, bool) {
	b, err := branding.Load(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return 0, false
	}
	if !b.TermsRequired {
		return 0, true
	}
	if accepted != b.TermsVersion {
		writeError(w, http.StatusUnprocessableEntity, "terms_not_accepted", "Accept the current terms of use to create an account.")
		return 0, false
	}
	return accepted, true
}
