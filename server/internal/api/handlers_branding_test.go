package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"qinqin/internal/auth"
)

// Branding and legal pages end to end (#339, docs/contracts/branding/).

type brandingEnv struct {
	*groupEnv
}

func newBrandingEnv(t *testing.T) brandingEnv {
	t.Helper()
	return brandingEnv{newGroupEnv(t)}
}

func (e brandingEnv) putTerms(body string, newVersion bool, status int) string {
	e.t.Helper()
	return e.want("PUT", "/api/admin/legal/terms", e.root, map[string]any{
		"translations": []map[string]string{{"lang": "en", "body": body}}, "newVersion": newVersion}, status)
}

func TestBrandingIsPublicAndAdminOnly(t *testing.T) {
	e := newBrandingEnv(t)
	got := e.want("GET", "/api/branding", "", nil, 200)
	if got != `{"name":"","accentColor":"","logoUrl":null,"pages":[],"termsRequired":false,"termsVersion":0}` {
		t.Errorf("empty branding = %s", got)
	}
	e.want("GET", "/api/legal/terms", "", nil, 404)
	e.want("GET", "/api/legal/nonsense", "", nil, 404)
	e.want("GET", "/api/branding/logo", "", nil, 404)
	e.want("GET", "/api/admin/branding", e.ben, nil, 403)
	e.want("PATCH", "/api/admin/branding", e.ben, map[string]any{"name": "x"}, 403)
	e.want("PUT", "/api/admin/legal/imprint", e.ben, map[string]any{"translations": []any{}}, 403)

	got = e.want("PATCH", "/api/admin/branding", e.root, map[string]any{"name": "  Acme Chinese  ", "accentColor": "#AA3300"}, 200)
	if !strings.Contains(got, `"name":"Acme Chinese"`) || !strings.Contains(got, `"accentColor":"#aa3300"`) || !strings.Contains(got, `"legalPages":[`) {
		t.Errorf("patch = %s", got)
	}
	for _, bad := range []map[string]any{
		{"name": strings.Repeat("é", 61)}, {"name": "a\nb"}, {"accentColor": "red"}, {"accentColor": "#12345"},
	} {
		if got := e.want("PATCH", "/api/admin/branding", e.root, bad, 422); !strings.Contains(got, `"invalid_branding"`) {
			t.Errorf("%v = %s", bad, got)
		}
	}
	// Two changes, two audit rows; a repeat writes none.
	e.want("PATCH", "/api/admin/branding", e.root, map[string]any{"name": "Acme Chinese"}, 200)
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'branding_changed'`).Scan(&n)
	if n != 2 {
		t.Errorf("%d branding_changed rows, want 2", n)
	}
}

func TestLegalPagesPickTheReadersLanguage(t *testing.T) {
	e := newBrandingEnv(t)
	e.want("PUT", "/api/admin/legal/imprint", e.root, map[string]any{"translations": []map[string]string{
		{"lang": "de", "body": "# Impressum\r\n\nAcme GmbH"}, {"lang": "en", "body": "# Imprint\n\nAcme Ltd"}}}, 200)
	for lang, want := range map[string]string{"de": "# Impressum\n\nAcme GmbH", "de-AT": "# Impressum\n\nAcme GmbH", "ja": "# Imprint\n\nAcme Ltd", "": "# Imprint\n\nAcme Ltd"} {
		var p struct {
			Lang, Body string
			Langs      []string
		}
		json.Unmarshal([]byte(e.want("GET", "/api/legal/imprint?lang="+lang, "", nil, 200)), &p)
		if p.Body != want || len(p.Langs) != 2 {
			t.Errorf("lang %q: %+v", lang, p)
		}
	}
	if got := e.want("GET", "/api/branding", "", nil, 200); !strings.Contains(got, `"pages":["imprint"]`) {
		t.Errorf("branding = %s", got)
	}
	// Only the terms have versions; a language twice and an empty text are refused.
	e.want("PUT", "/api/admin/legal/imprint", e.root, map[string]any{"translations": []any{}, "newVersion": true}, 422)
	e.want("PUT", "/api/admin/legal/imprint", e.root, map[string]any{"translations": []map[string]string{{"lang": "en", "body": "a"}, {"lang": "EN", "body": "b"}}}, 422)
	e.want("PUT", "/api/admin/legal/imprint", e.root, map[string]any{"translations": []map[string]string{{"lang": "en", "body": "  "}}}, 422)
	e.want("PUT", "/api/admin/legal/imprint", e.root, map[string]any{}, 400)
	e.want("PUT", "/api/admin/legal/nonsense", e.root, map[string]any{"translations": []any{}}, 404)
	// An empty list removes the page.
	e.want("PUT", "/api/admin/legal/imprint", e.root, map[string]any{"translations": []any{}}, 200)
	e.want("GET", "/api/legal/imprint", "", nil, 404)
}

func TestTermsMustBeAcceptedOncePerVersion(t *testing.T) {
	e := newBrandingEnv(t)
	// Acceptance needs terms.
	if got := e.want("PATCH", "/api/admin/branding", e.root, map[string]any{"termsRequired": true}, 409); !strings.Contains(got, "terms_missing") {
		t.Errorf("required without terms = %s", got)
	}
	if got := e.putTerms("Be kind.", false, 200); !strings.Contains(got, `"version":1`) {
		t.Errorf("first terms = %s", got)
	}
	// Edits keep the version until a new one is published.
	if got := e.putTerms("Be kind, please.", false, 200); !strings.Contains(got, `"version":1`) {
		t.Errorf("edited terms = %s", got)
	}
	// Not required yet: nothing to accept, everyone works.
	e.want("POST", "/api/account/terms", e.ben, map[string]any{"version": 1}, 409)
	e.want("GET", "/api/workspaces", e.ben, nil, 200)
	e.want("PATCH", "/api/admin/branding", e.root, map[string]any{"termsRequired": true}, 200)
	// The administrator is held too, until they accept.
	e.want("GET", "/api/admin/branding", e.root, nil, 403)
	e.want("POST", "/api/account/terms", e.root, map[string]any{"version": 1}, 204)
	// The terms cannot go while they are required.
	e.want("PUT", "/api/admin/legal/terms", e.root, map[string]any{"translations": []any{}}, 409)

	// ben's session (and his access token) is held at the terms.
	tok, _, err := auth.CreateToken(context.Background(), e.db, e.benID, auth.TokenRequest{Name: "t", Scope: "write", ExpiresInDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	if got := e.want("GET", "/api/workspaces", e.ben, nil, 403); !strings.Contains(got, `"terms_acceptance_required"`) {
		t.Errorf("held session = %s", got)
	}
	e.want("GET", "/api/workspaces", tok, nil, 403)
	if got := e.want("GET", "/api/auth/me", e.ben, nil, 200); !strings.Contains(got, `"restriction":"terms_acceptance"`) {
		t.Errorf("me = %s", got)
	}
	// The terms themselves stay readable to the held session.
	if got := e.want("GET", "/api/legal/terms", e.ben, nil, 200); !strings.Contains(got, `"version":1`) {
		t.Errorf("terms = %s", got)
	}
	// A stale version is refused; the current one frees the session.
	e.want("POST", "/api/account/terms", e.ben, map[string]any{"version": 2}, 409)
	e.want("POST", "/api/account/terms", e.ben, map[string]any{"version": 1}, 204)
	e.want("POST", "/api/account/terms", e.ben, map[string]any{"version": 1}, 204) // again: nothing changes
	e.want("GET", "/api/workspaces", e.ben, nil, 200)
	e.want("GET", "/api/workspaces", tok, nil, 200)
	if got := e.want("GET", "/api/auth/me", e.ben, nil, 200); !strings.Contains(got, `"restriction":""`) {
		t.Errorf("me after accepting = %s", got)
	}

	// A new version holds everyone again, the administrator included.
	e.putTerms("Be kind. Version two.", true, 200)
	e.want("GET", "/api/workspaces", e.ben, nil, 403)
	e.want("GET", "/api/admin/branding", e.root, nil, 403)
	e.want("POST", "/api/account/terms", e.ben, map[string]any{"version": 2}, 204)
	e.want("POST", "/api/account/terms", e.root, map[string]any{"version": 2}, 204)
	var rows int
	e.db.QueryRow(`SELECT COUNT(*) FROM terms_acceptances WHERE user_id = ?`, e.benID).Scan(&rows)
	if rows != 2 {
		t.Errorf("ben has %d acceptances, want 2 (one per version)", rows)
	}

	// Switching acceptance off frees everyone.
	e.want("PATCH", "/api/admin/branding", e.root, map[string]any{"termsRequired": false}, 200)
	e.want("GET", "/api/workspaces", e.cat, nil, 200)
}

func TestSignUpAcceptsTheCurrentTerms(t *testing.T) {
	e := newBrandingEnv(t)
	e.putTerms("Be kind.", false, 200)
	e.want("PATCH", "/api/admin/branding", e.root, map[string]any{"termsRequired": true}, 200)
	e.want("POST", "/api/account/terms", e.root, map[string]any{"version": 1}, 204)
	if _, err := e.db.Exec(`UPDATE auth_settings SET registration = 'open'`); err != nil {
		t.Fatal(err)
	}
	reg := func(name string, accept any, status int) string {
		body := map[string]any{"username": name, "password": "Secret-pass-1-" + name}
		if accept != nil {
			body["acceptTerms"] = accept
		}
		return e.want("POST", "/api/auth/register", "", body, status)
	}
	for _, accept := range []any{nil, 0, 2} {
		if got := reg("dora", accept, 422); !strings.Contains(got, `"terms_not_accepted"`) {
			t.Errorf("acceptTerms %v = %s", accept, got)
		}
	}
	reg("dora", 1, 201)
	tok := login(t, e.url, "dora")
	e.want("GET", "/api/workspaces", tok, nil, 200)
	var at string
	e.db.QueryRow(`SELECT accepted_at FROM terms_acceptances t JOIN users u ON u.id = t.user_id WHERE u.username = 'dora' AND version = 1`).Scan(&at)
	if at == "" {
		t.Error("dora's acceptance was not recorded")
	}
	// An administrator creating an account accepts nothing for the person.
	e.want("POST", "/api/auth/register", e.root, map[string]any{"username": "eve", "password": "Secret-pass-1-eve"}, 201)
	e.want("GET", "/api/workspaces", login(t, e.url, "eve"), nil, 403)

	// A waiting sign-up keeps its acceptance until it is approved.
	if _, err := e.db.Exec(`UPDATE auth_settings SET registration = 'approval'`); err != nil {
		t.Fatal(err)
	}
	reg("fay", 1, 202)
	var id string
	e.db.QueryRow(`SELECT id FROM registration_requests WHERE username = 'fay'`).Scan(&id)
	e.want("POST", "/api/admin/registrations/"+id+"/approve", e.root, map[string]any{}, 201)
	e.want("GET", "/api/workspaces", login(t, e.url, "fay"), nil, 200)

	// A bot that fills the honeypot is answered as queued, terms or not, and nothing is stored.
	if got := e.want("POST", "/api/auth/register", "", map[string]any{"username": "bot", "password": "Secret-pass-1-bot", "website": "x"}, 202); !strings.Contains(got, `"pending"`) {
		t.Errorf("honeypot = %s", got)
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM registration_requests WHERE username = 'bot'`).Scan(&n)
	if n != 0 {
		t.Error("the honeypot sign-up was stored")
	}
}

func uploadLogo(t *testing.T, url, token string, file []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "logo.png")
	fw.Write(file)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, url+"/api/admin/branding/logo", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestLogoIsDrawnAgainAndServedToEveryone(t *testing.T) {
	e := newBrandingEnv(t)
	img := image.NewNRGBA(image.Rect(0, 0, 1024, 256))
	img.Set(0, 0, color.NRGBA{255, 0, 0, 255}) // the rest stays transparent
	var b bytes.Buffer
	png.Encode(&b, img)
	resp := uploadLogo(t, e.url, e.root, b.Bytes())
	if resp.StatusCode != 200 {
		t.Fatalf("upload = %d %s", resp.StatusCode, readAll(t, resp))
	}
	var v struct {
		LogoURL string `json:"logoUrl"`
	}
	decodeJSON(t, resp, &v)
	if !strings.HasPrefix(v.LogoURL, "/api/branding/logo?v=") {
		t.Fatalf("logoUrl %q", v.LogoURL)
	}
	got := doJSON(t, "GET", e.url, v.LogoURL, "", nil)
	data := []byte(readAll(t, got))
	if got.StatusCode != 200 || got.Header.Get("Content-Type") != "image/png" ||
		got.Header.Get("Cache-Control") != "public, max-age=31536000, immutable" || got.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("logo = %d %v", got.StatusCode, got.Header)
	}
	out, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if out.Bounds().Dx() != 512 || out.Bounds().Dy() != 128 {
		t.Errorf("logo is %v, want 512×128", out.Bounds())
	}
	if _, _, _, a := out.At(511, 127).RGBA(); a != 0 {
		t.Error("transparency was lost")
	}
	// Without the current hash it is revalidated.
	if got := doJSON(t, "GET", e.url, "/api/branding/logo", "", nil); got.Header.Get("Cache-Control") != "no-cache" {
		t.Errorf("logo without v: %v", got.Header)
	}
	// SVG is not a picture the server draws.
	if r := uploadLogo(t, e.url, e.root, []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)); r.StatusCode != 415 {
		t.Errorf("svg = %d", r.StatusCode)
	}
	if r := uploadLogo(t, e.url, e.ben, b.Bytes()); r.StatusCode != 403 {
		t.Errorf("member upload = %d", r.StatusCode)
	}
	e.want("DELETE", "/api/admin/branding/logo", e.root, nil, 200)
	e.want("GET", "/api/branding/logo", "", nil, 404)
}

// A person who does not accept new terms can still take their data and leave:
// the export, the deletion preview and the deletion pass the restriction.
func TestHeldAtTheTermsCanExportAndDelete(t *testing.T) {
	e := newBrandingEnv(t)
	e.putTerms("Be kind.", false, 200)
	e.want("PATCH", "/api/admin/branding", e.root, map[string]any{"termsRequired": true}, 200)
	e.want("POST", "/api/account/terms", e.root, map[string]any{"version": 1}, 204)
	e.want("GET", "/api/workspaces", e.ben, nil, 403)
	e.want("GET", "/api/account/deletion-preview", e.ben, nil, 200)
	// The emailed code a deletion asks of an email-step account passes too (ben has no email step: 409, not 403).
	if got := e.want("POST", "/api/account/confirm/code", e.ben, nil, 409); !strings.Contains(got, `"no_email_step"`) {
		t.Errorf("confirm/code = %s", got)
	}
	// So does a passkey confirmation (409 here for want of a passkey setup, not the restriction's 403).
	for _, path := range []string{"/api/account/passkeys/confirm/begin", "/api/account/passkeys/confirm/finish"} {
		if got := e.want("POST", path, e.ben, map[string]any{}, 409); strings.Contains(got, "terms_acceptance_required") {
			t.Errorf("%s = %s", path, got)
		}
	}
	if got := e.want("POST", "/api/account/export", e.ben, nil, 200); !strings.Contains(got, `"url":"/api/account/export/`) {
		t.Errorf("export = %s", got)
	}
	e.want("DELETE", "/api/account", e.ben, map[string]any{"password": "Secret-pass-1-ben", "confirm": "ben"}, 204)
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username = 'ben'`).Scan(&n)
	if n != 0 {
		t.Error("ben is still there")
	}
}
